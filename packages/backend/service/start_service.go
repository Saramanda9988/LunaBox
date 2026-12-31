package service

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io/fs"
	"lunabox/backend/appconf"
	"lunabox/backend/applog"
	"lunabox/backend/common/hooks"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/gamehelper"
	launcherpkg "lunabox/backend/service/launcher"
	"lunabox/backend/utils/audioutils"
	"lunabox/backend/utils/processutils"
	"lunabox/backend/utils/steamutils"
	"lunabox/backend/utils/timerutils"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"lunabox/backend/appruntime"
)

const (
	homeRefreshRequestedEvent = "home:refresh-requested"
	gameRuntimeChangedEvent   = "game-runtime:changed"
	sessionHeartbeatInterval  = 15 * time.Second
)

type GameRuntimeState string

const (
	GameRuntimeStateLaunching GameRuntimeState = "launching"
	GameRuntimeStatePlaying   GameRuntimeState = "playing"
	GameRuntimeStateEnding    GameRuntimeState = "ending"
	GameRuntimeStateIdle      GameRuntimeState = "idle"
)

type GameRuntimeTimingMode string

const (
	GameRuntimeTimingModeWallClock GameRuntimeTimingMode = "wall-clock"
	GameRuntimeTimingModeActive    GameRuntimeTimingMode = "active"
)

type GameRuntimeChangedEvent struct {
	GameID        string                `json:"game_id"`
	Game          *models.Game          `json:"game,omitempty"`
	SessionID     string                `json:"session_id,omitempty"`
	StartTime     time.Time             `json:"start_time,omitempty"`
	State         GameRuntimeState      `json:"state"`
	Reason        string                `json:"reason,omitempty"`
	TimingMode    GameRuntimeTimingMode `json:"timing_mode,omitempty"`
	ActiveSeconds *int                  `json:"active_seconds,omitempty"`
	IsFocused     *bool                 `json:"is_focused,omitempty"`
}

type StartService struct {
	ctx                context.Context
	config             *appconf.AppConfig
	backupService      *BackupService
	gameService        *GameService
	integrationService *IntegrationService
	sessionService     *SessionService
	hookBus            hooks.Bus
	runnerRegistry     launcherpkg.RunnerRegistry
	activeTimeTracker  *timerutils.ActiveTimeTracker
	runtime            appruntime.Runtime

	activeSessions   map[string]*activePlaySession
	activeSessionsMu sync.Mutex
	setProcessMuted  func(uint32, bool) (bool, error)
}

type launchedProcess struct {
	PID      uint32
	Name     string
	Handle   uintptr
	ExitChan <-chan struct{}
}

// maxProcessHandoffs 限制单次会话内的进程接力次数，防止异常进程链导致会话永不结束。
const maxProcessHandoffs = 5

// processHandoffState 携带进程接力检测所需的上下文。
// 为 nil 时表示该监控路径不启用接力（如 DetectionLauncherOnly 模式）。
type processHandoffState struct {
	launchDir        string
	savedProcessName string
	exitWatch        launcherpkg.ExitWatch
	handoffs         int
	// verifier 在检测截止前持续校验已提前确认的进程，可能要求换绑到更可信的进程。
	verifier *launcherpkg.ProcessVerifier
}

func (h *processHandoffState) verifiedRetargets() <-chan processutils.ProcessInfo {
	if h == nil {
		return nil
	}
	return h.verifier.Retargets()
}

type activePlaySession struct {
	sessionID string
	gameID    string
	startTime time.Time
	game      models.Game
	done      chan struct{}
	finalOnce sync.Once
	// activeSeconds 由活跃窗口计时回调更新，供 15 秒心跳持久化读取。
	activeSeconds   atomic.Int64
	audioMu         sync.Mutex
	audioPID        uint32
	audioMuted      bool
	audioStateKnown bool
	audioLastError  string
	audioStopped    bool
}

func intPtr(value int) *int {
	return &value
}

func boolPtr(value bool) *bool {
	return &value
}

func NewStartService() *StartService {
	return &StartService{
		activeSessions:  make(map[string]*activePlaySession),
		runtime:         appruntime.Unavailable(),
		setProcessMuted: audioutils.SetProcessMuted,
		// activeTimeTracker 将在 Init 时创建
	}
}

//wails:ignore
func (s *StartService) Init(ctx context.Context, db *sql.DB, config *appconf.AppConfig) {
	s.ctx = ctx
	if s.setProcessMuted == nil {
		s.setProcessMuted = audioutils.SetProcessMuted
	}
	// db 不再使用，但保留参数以保持与其他服务的接口一致性
	s.config = config
	// 初始化内部服务
	s.activeTimeTracker = timerutils.NewActiveTimeTracker(ctx, db)
	s.activeTimeTracker.SetUpdateHandler(s.handleActiveTimeUpdate)
	s.activeTimeTracker.SetFocusUpdateHandler(s.handleFocusUpdate)
	s.activeTimeTracker.SetIdlePauseEnabled(func() bool {
		return s.config != nil && s.config.RecordActiveTimeOnly && s.config.PauseActiveTimeWhenIdle
	})
	if s.activeSessions == nil {
		s.activeSessions = make(map[string]*activePlaySession)
	}
}

//wails:ignore
func (s *StartService) SetRuntime(runtime appruntime.Runtime) {
	if runtime != nil {
		s.runtime = runtime
	}
}

// SetBackupService 设置备份服务（用于自动备份）
//
//wails:ignore
func (s *StartService) SetBackupService(backupService *BackupService) {
	s.backupService = backupService
}

// SetGameService 设置游戏服务（用于获取游戏信息）
//
//wails:ignore
func (s *StartService) SetGameService(gameService *GameService) {
	s.gameService = gameService
}

// SetIntegrationService 设置本机平台集成服务。
//
//wails:ignore
func (s *StartService) SetIntegrationService(integrationService *IntegrationService) {
	s.integrationService = integrationService
}

// SetSessionService 设置会话服务（用于管理游玩记录）
//
//wails:ignore
func (s *StartService) SetSessionService(sessionService *SessionService) {
	s.sessionService = sessionService
}

//wails:ignore
func (s *StartService) SetHookBus(bus hooks.Bus) {
	s.hookBus = hooks.SafeBus(bus)
}

//wails:ignore
func (s *StartService) SetRunnerRegistry(reg launcherpkg.RunnerRegistry) {
	s.runnerRegistry = reg
}

// StartGameWithTracking 启动游戏并自动追踪游玩时长
// 当游戏进程退出时，自动保存游玩记录到数据库
func (s *StartService) StartGameWithTracking(gameID string) (bool, error) {
	return s.startGame(gameID, launcherpkg.LaunchOptions{})
}

// StartGameWithOptions 使用指定选项启动游戏
// 供 CLI 调用，支持覆盖 LE 和 Magpie 设置
func (s *StartService) StartGameWithOptions(gameID string, options launcherpkg.LaunchOptions) (bool, error) {
	return s.startGame(gameID, options)
}

// HandleProtocolLaunch validates and dispatches a protocol-triggered game launch.
func (s *StartService) HandleProtocolLaunch(req vo.ProtocolLaunchRequest) error {
	gameID := strings.TrimSpace(req.GameID)
	if gameID == "" {
		err := fmt.Errorf("missing required parameter: game_id")
		s.emitProtocolLaunchError("快捷启动失败", err.Error(), "", "", "")
		return err
	}

	if s.gameService == nil {
		err := fmt.Errorf("game service is not initialized")
		s.emitProtocolLaunchError("快捷启动失败", err.Error(), gameID, "", "")
		return err
	}

	game, err := s.gameService.GetGameByID(gameID)
	if err != nil {
		wrappedErr := fmt.Errorf("failed to resolve target game: %w", err)
		s.emitProtocolLaunchError("未找到该游戏快捷方式对应的游戏记录", err.Error(), gameID, "", "")
		return wrappedErr
	}

	started, err := s.StartGameWithTracking(gameID)
	if err != nil {
		wrappedErr := fmt.Errorf("start game via protocol: %w", err)
		s.emitProtocolLaunchErrorFromError(fmt.Sprintf("启动《%s》失败", game.Name), err, gameID)
		return wrappedErr
	}
	if !started {
		err := fmt.Errorf("game failed to start")
		s.emitProtocolLaunchError(fmt.Sprintf("启动《%s》失败", game.Name), err.Error(), gameID, "", "")
		return err
	}

	return nil
}

// ResolveLaunchPlan 解析游戏的完整启动计划（含 Steam、Magpie、Locale Emulator 与检测配置），
// 不弹出文件选择对话框，也不实际启动进程，供插件查询。
func (s *StartService) ResolveLaunchPlan(gameID string, options launcherpkg.LaunchOptions) (hooks.LaunchPlan, error) {
	if s.gameService == nil {
		return hooks.LaunchPlan{}, fmt.Errorf("game service is not initialized")
	}
	game, err := s.gameService.GetGameByID(gameID)
	if err != nil {
		return hooks.LaunchPlan{}, fmt.Errorf("failed to get game: %w", err)
	}
	useSteamLaunch := launcherpkg.SupportsSteamLaunch(&game, options)
	if useSteamLaunch {
		if s.integrationService == nil {
			return hooks.LaunchPlan{}, fmt.Errorf("Steam integration service is not initialized")
		}
		steamStatus, statusErr := s.integrationService.GetGameSteamStatus(gameID)
		if statusErr != nil {
			return hooks.LaunchPlan{}, fmt.Errorf("resolve Steam launch identity: %w", statusErr)
		}
		if !steamStatus.Ready {
			return hooks.LaunchPlan{}, fmt.Errorf("此游戏尚未加入 Steam")
		}
		game.SteamLaunchID = steamStatus.LaunchID
		game.SteamLaunchKind = steamStatus.LaunchKind
		game.SteamUserID = steamStatus.UserID
	}
	strategy, err := launcherpkg.SelectLauncherStrategyWithRunners(&game, options, s.config, s.runnerRegistry)
	if err != nil {
		return hooks.LaunchPlan{}, err
	}
	plan, err := strategy.Plan(s.ctx, &game, options)
	if err != nil {
		return hooks.LaunchPlan{}, err
	}
	s.normalizeLaunchPlan(&game, options, &plan)
	return toHookLaunchPlan(plan), nil
}

// normalizeLaunchPlan 补全启动计划的默认字段与 Magpie/LE/Steam 伴随信息，确保插件在 launch/plan、
// game/before-launch 与 ResolveLaunchPlan 中都能拿到完整计划。
func (s *StartService) normalizeLaunchPlan(game *models.Game, options launcherpkg.LaunchOptions, plan *launcherpkg.LaunchPlan) {
	if strings.TrimSpace(plan.DisplayName) == "" && strings.TrimSpace(plan.File) != "" {
		plan.DisplayName = filepath.Base(plan.File)
	}
	if strings.TrimSpace(plan.DetectionDir) == "" {
		launchDir := ""
		if strings.TrimSpace(game.Path) != "" {
			launchDir = filepath.Dir(game.Path)
		}
		plan.DetectionDir = launcherpkg.EffectiveProcessDetectionDir(game.GameDirectory, launchDir)
	}
	if strings.TrimSpace(plan.ExitWatch.DetectionDir) == "" {
		plan.ExitWatch.DetectionDir = plan.DetectionDir
	}
	if plan.MagpiePlan == nil {
		useMagpie := plan.Magpie || launcherpkg.EffectiveBool(options.UseMagpie, game.UseMagpie)
		if useMagpie || (s.config != nil && strings.TrimSpace(s.config.MagpiePath) != "") {
			plan.MagpiePlan = launcherpkg.BuildMagpiePlan(plan.Magpie, s.config)
		}
	}
}

// startGame 内部启动方法，支持通过 options 覆盖配置
func (s *StartService) startGame(gameID string, options launcherpkg.LaunchOptions) (bool, error) {
	if s.gameService == nil {
		return false, fmt.Errorf("game service is not initialized")
	}

	game, err := s.gameService.GetGameByID(gameID)
	if err != nil {
		applog.LogErrorf(s.ctx, "failed to get game path: %v", err)
		return false, fmt.Errorf("failed to get game path: %w", err)
	}
	if bus := hooks.SafeBus(s.hookBus); bus.HasListeners(hooks.EventLaunchPrepare) {
		next, cancelled, reason := s.interceptLaunchPrepare(bus, game, options)
		if cancelled {
			return false, errors.New(reason)
		}
		options = next
	}
	path := game.Path
	processName := game.ProcessName
	useSteamLaunch := launcherpkg.SupportsSteamLaunch(&game, options)
	var releaseLaunch func()
	if useSteamLaunch {
		releaseLaunch, err = steamutils.MarkDesktopLaunch(gameID)
		if err != nil {
			return false, fmt.Errorf("标记 Steam 启动失败: %w", err)
		}
		defer func() {
			if releaseLaunch != nil {
				releaseLaunch()
			}
		}()
	}

	if useSteamLaunch {
		if s.integrationService == nil {
			return false, fmt.Errorf("Steam integration service is not initialized")
		}
		steamStatus, statusErr := s.integrationService.GetGameSteamStatus(gameID)
		if statusErr != nil {
			return false, fmt.Errorf("resolve Steam launch identity: %w", statusErr)
		}
		if !steamStatus.Ready {
			return false, fmt.Errorf("此游戏尚未加入 Steam")
		}
		game.SteamLaunchID = steamStatus.LaunchID
		game.SteamLaunchKind = steamStatus.LaunchKind
		game.SteamUserID = steamStatus.UserID
		if !game.LocalExists {
			if _, syncErr := s.gameService.SetGameLocalExists(gameID, true); syncErr != nil {
				applog.LogWarningf(s.ctx, "failed to mark Steam game %s local_exists=true: %v", gameID, syncErr)
			} else {
				game.LocalExists = true
			}
		}
	}

	// 如果未配置路径或配置的是文件夹，则在首次启动时要求用户选择可执行文件并写回游戏路径
	requiresPath := !useSteamLaunch
	if modeID := launcherpkg.RequestedPluginLaunchMode(&game, options); modeID != "" {
		if mr, ok := s.runnerRegistry.(launcherpkg.LaunchModeRegistry); ok {
			if mode, found := mr.ResolveMode(runtime.GOOS, modeID); !found || !mode.Meta().RequiresPath {
				requiresPath = false
			}
		} else {
			requiresPath = false
		}
	}
	if requiresPath {
		resolvedPath, resolvedProcessName, cancelled, err := s.resolveExecutablePath(gameID, path, processName)
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) && gamehelper.CheckGamePath(game) == gamehelper.LocalPathMissing {
				if _, syncErr := s.gameService.SetGameLocalExists(gameID, false); syncErr != nil {
					applog.LogWarningf(s.ctx, "failed to mark game %s local_exists=false: %v", gameID, syncErr)
				}
			}
			applog.LogErrorf(s.ctx, "failed to resolve executable path: %v", err)
			return false, fmt.Errorf("failed to resolve executable path: %w", err)
		}
		if cancelled {
			applog.LogInfof(s.ctx, "user cancelled executable selection for game: %s", gameID)
			return false, nil
		}
		path = resolvedPath
		if !game.LocalExists {
			if _, syncErr := s.gameService.SetGameLocalExists(gameID, true); syncErr != nil {
				applog.LogWarningf(s.ctx, "failed to mark game %s local_exists=true: %v", gameID, syncErr)
			} else {
				game.LocalExists = true
			}
		}
		if strings.TrimSpace(resolvedProcessName) != "" {
			processName = resolvedProcessName
		}
		if strings.TrimSpace(processName) == "" {
			processName = filepath.Base(path)
		}
	}
	game.Path = path
	game.ProcessName = processName

	if s.config.AutoRestoreCloudSave && game.SavePath != "" && cloudprovider.IsConfigured(s.config) {
		if s.backupService == nil {
			return false, fmt.Errorf("backup service is not initialized")
		}
		if _, err := s.backupService.RestoreLatestCloudGameBackupIfNewer(gameID); err != nil {
			applog.LogErrorf(s.ctx, "failed to synchronize cloud save before launch: %v", err)
			return false, fmt.Errorf("启动前同步云端存档失败: %w", err)
		}
	}

	strategy, err := launcherpkg.SelectLauncherStrategyWithRunners(&game, options, s.config, s.runnerRegistry)
	if err != nil {
		applog.LogErrorf(s.ctx, "failed to select launcher strategy: %v", err)
		return false, err
	}
	plan, err := strategy.Plan(s.ctx, &game, options)
	if err != nil {
		applog.LogErrorf(s.ctx, "failed to build launch plan: %v", err)
		return false, err
	}
	s.normalizeLaunchPlan(&game, options, &plan)
	if bus := hooks.SafeBus(s.hookBus); bus.HasListeners(hooks.EventLaunchPlan) {
		cancelled, reason := s.interceptLaunchPlan(bus, game, &plan)
		if cancelled {
			return false, errors.New(reason)
		}
	}
	s.normalizeLaunchPlan(&game, options, &plan)
	launcherExeName := filepath.Base(plan.File)

	if bus := hooks.SafeBus(s.hookBus); bus.HasListeners(hooks.EventGameBeforeLaunch) {
		bus.Emit(hooks.EventGameBeforeLaunch, hooks.GameBeforeLaunchPayload{
			Game: game,
			Plan: toHookLaunchPlan(plan),
		})
	}

	var startedProcess *processutils.StartedProcess
	if plan.RunAsAdmin {
		applog.LogInfof(s.ctx, "Starting game as administrator: %s", gameID)
		startedProcess, err = processutils.StartProcessElevated(plan.File, plan.Args, plan.Dir)
	} else if len(plan.Env) > 0 {
		startedProcess, err = processutils.StartProcessWithEnv(plan.File, plan.Args, plan.Dir, plan.Env)
	} else {
		startedProcess, err = processutils.StartProcess(plan.File, plan.Args, plan.Dir)
	}
	if err != nil {
		applog.LogErrorf(s.ctx, "failed to start game: %v", err)
		return false, fmt.Errorf("failed to start game: %w", err)
	}

	// 如果启用了 Magpie，在游戏启动后启动 Magpie
	if plan.Magpie {
		magpiePlan := plan.MagpiePlan
		if magpiePlan == nil && s.config != nil && strings.TrimSpace(s.config.MagpiePath) != "" {
			magpiePlan = launcherpkg.BuildMagpiePlan(true, s.config)
		}
		if magpiePlan != nil && strings.TrimSpace(magpiePlan.File) != "" {
			go s.startMagpie(*magpiePlan)
		}
	}

	if (plan.ActiveTrack.Kind == launcherpkg.ActiveTrackWineRootPID || plan.ActiveTrack.Kind == launcherpkg.ActiveTrackProcessTree) && plan.ActiveTrack.RootPID == 0 {
		plan.ActiveTrack.RootPID = startedProcess.PID
	}
	if plan.ActiveTrack.Kind == launcherpkg.ActiveTrackLauncherPID && plan.ActiveTrack.LauncherPID == 0 {
		plan.ActiveTrack.LauncherPID = startedProcess.PID
	}

	launcher := launchedProcess{
		PID:      startedProcess.PID,
		Name:     plan.DisplayName,
		Handle:   startedProcess.Handle,
		ExitChan: startedProcess.ExitChan,
	}

	startTime := time.Now()
	sessionID, err := s.sessionService.CreatePendingSession(gameID, startTime)
	if err != nil {
		processutils.CloseProcessHandle(startedProcess.Handle)
		return false, fmt.Errorf("failed to create play session: %w", err)
	}

	session := s.registerActiveSession(sessionID, gameID, startTime, game)
	if releaseLaunch != nil {
		go func(release func()) { <-session.done; release() }(releaseLaunch)
		releaseLaunch = nil
	}
	s.emitGameRuntimeChanged(GameRuntimeChangedEvent{
		GameID:    gameID,
		Game:      &game,
		SessionID: sessionID,
		StartTime: startTime,
		State:     GameRuntimeStateLaunching,
		Reason:    "launched",
	})

	// 启动进程检测和监控 goroutine
	go s.detectAndMonitorProcess(session, launcher, launcherExeName, plan.DetectionDir, processName, plan)

	if bus := hooks.SafeBus(s.hookBus); bus.HasListeners(hooks.EventGameLaunched) {
		bus.Emit(hooks.EventGameLaunched, hooks.GameLaunchedPayload{
			Game:      game,
			SessionID: sessionID,
		})
	}

	// pending session 已创建，Home 数据已发生变化，立即通知前端刷新
	s.requestHomeRefresh()

	// 启动成功，返回 true 给前端
	return true, nil
}

// detectAndMonitorProcess 检测实际游戏进程并开始监控。
func (s *StartService) detectAndMonitorProcess(session *activePlaySession, launcher launchedProcess, launcherExeName string, launchDir string, savedProcessName string, plan launcherpkg.LaunchPlan) {
	sessionID := session.sessionID
	gameID := session.gameID

	if plan.DetectionMode == launcherpkg.DetectionLauncherOnly {
		s.monitorLauncherOnly(session, launcher, plan)
		return
	}

	processDetectionTimeoutSec := appconf.DefaultProcessDetectionTimeoutSec
	if s.config != nil {
		processDetectionTimeoutSec = appconf.NormalizeProcessDetectionTimeoutSec(s.config.ProcessDetectionTimeoutSec)
	}
	detectionInput := launcherpkg.StagedProcessDetectionInput{
		GameID: gameID,
		Launcher: launcherpkg.LaunchedProcessInfo{
			PID:  launcher.PID,
			Name: launcher.Name,
		},
		LauncherExeName:   launcherExeName,
		LaunchDir:         launchDir,
		SavedProcessName:  savedProcessName,
		SessionStart:      session.startTime,
		DetectionDeadline: session.startTime.Add(time.Duration(processDetectionTimeoutSec) * time.Second),
		Done:              session.done,
	}

	var result launcherpkg.StagedProcessDetectionResult
	if plan.DetectionMode == launcherpkg.DetectionSteamDirectory {
		result = launcherpkg.DetectSteamDirectoryProcess(detectionInput, serviceDetectionLogger{ctx: s.ctx})
	} else {
		result = launcherpkg.DetectStagedProcess(detectionInput, serviceDetectionLogger{ctx: s.ctx})
	}
	select {
	case <-session.done:
		s.closeLauncherHandle(launcher)
		return
	default:
	}

	handoff := &processHandoffState{
		launchDir:        launchDir,
		savedProcessName: savedProcessName,
		exitWatch:        plan.ExitWatch,
		verifier:         result.Verifier,
	}

	if strings.TrimSpace(result.PersistProcessName) != "" {
		if err := s.updateGameProcessName(gameID, result.PersistProcessName); err != nil {
			applog.LogWarningf(s.ctx, "Failed to update detected process name for game %s: %v", gameID, err)
		} else {
			handoff.savedProcessName = result.PersistProcessName
		}
	}
	if result.CloseLauncherHandle {
		s.closeLauncherHandle(launcher)
	}
	if result.RequireProcessSelection {
		applog.LogWarningf(s.ctx, "Process detection failed for game %s; ending monitoring so the process can be configured manually before relaunch", gameID)
		s.deleteShortOrCancelledSession(session, "process-detection-failed")
		return
	}
	if result.ProcessID == 0 {
		applog.LogWarningf(s.ctx, "Staged process detection returned no process for game %s; ending monitoring", gameID)
		s.deleteShortOrCancelledSession(session, "process-detection-failed")
		return
	}

	s.emitGameRuntimePlaying(session, "process-detected")
	s.emitGameRunning(session, result.ProcessID, result.ProcessName, "process-detected")
	s.startGameFocusTracking(sessionID, gameID, result.ProcessID, plan.ActiveTrack)

	if result.UseLauncherHandle && launcher.Handle != 0 {
		s.monitorProcessByHandle(session, result.ProcessID, result.ProcessName, launcher.Handle, handoff)
		return
	}
	s.monitorProcessByPID(session, result.ProcessID, result.ProcessName, handoff)
}

type serviceDetectionLogger struct {
	ctx context.Context
}

func (l serviceDetectionLogger) Infof(format string, args ...any) {
	applog.LogInfof(l.ctx, format, args...)
}

func (l serviceDetectionLogger) Warningf(format string, args ...any) {
	applog.LogWarningf(l.ctx, format, args...)
}

func (s *StartService) closeLauncherHandle(launcher launchedProcess) {
	if launcher.Handle == 0 {
		return
	}
	if err := processutils.CloseProcessHandle(launcher.Handle); err != nil {
		applog.LogWarningf(s.ctx, "Failed to close launcher process handle for %s (PID %d): %v", launcher.Name, launcher.PID, err)
	}
}

func (s *StartService) monitorLauncherOnly(session *activePlaySession, launcher launchedProcess, plan launcherpkg.LaunchPlan) {
	s.emitGameRuntimePlaying(session, "launcher-monitoring")
	s.emitGameRunning(session, launcher.PID, launcher.Name, "launcher-monitoring")
	s.startGameFocusTracking(session.sessionID, session.gameID, launcher.PID, plan.ActiveTrack)
	var handoff *processHandoffState
	if plan.EnableProcessHandoff {
		handoff = &processHandoffState{
			launchDir:        plan.DetectionDir,
			savedProcessName: session.game.ProcessName,
			exitWatch:        plan.ExitWatch,
		}
	}
	if launcher.Handle != 0 {
		s.monitorProcessByHandleWithExitWatch(session, launcher.PID, launcher.Name, launcher.Handle, plan.ExitWatch, handoff)
		return
	}
	if launcher.ExitChan != nil {
		exitChan := s.withExitWatch(session, launcher.PID, launcher.Name, launcher.ExitChan, plan.ExitWatch)
		s.waitForProcessExit(session, launcher.Name, launcher.PID, exitChan, handoff)
		return
	}
	s.monitorProcessByPIDWithExitWatch(session, launcher.PID, launcher.Name, plan.ExitWatch, handoff)
}

func (s *StartService) startGameFocusTracking(sessionID string, gameID string, processID uint32, activeTrack launcherpkg.ActiveTrack) {
	shouldTrackFocusForMute := s.config.MuteGameInBackground && audioutils.IsProcessMuteSupported()
	if !s.config.RecordActiveTimeOnly && !shouldTrackFocusForMute {
		return
	}

	_, err := s.activeTimeTracker.StartTrackingWithActiveTrack(sessionID, gameID, processID, activeTrack)
	if err != nil {
		applog.LogWarningf(s.ctx, "Failed to start active time tracking: %v", err)
	}
}

func (s *StartService) persistSelectedProcessName(gameID string, selectedProcessName string) {
	if !launcherpkg.IsPersistableProcessName(selectedProcessName) {
		applog.LogInfof(s.ctx, "Selected non-exe process for game %s will not be persisted as process_name: %s", gameID, selectedProcessName)
		return
	}
	if err := s.updateGameProcessName(gameID, selectedProcessName); err != nil {
		applog.LogWarningf(s.ctx, "Failed to update selected process name for game %s: %v", gameID, err)
	}
}

func (s *StartService) emitProtocolLaunchError(message string, detail string, gameID string, kind string, configKey string) {
	if s.ctx == nil {
		return
	}
	s.runtime.Emit("protocol-launch:error", vo.ProtocolLaunchErrorEvent{
		Message:   strings.TrimSpace(message),
		Detail:    strings.TrimSpace(detail),
		GameID:    strings.TrimSpace(gameID),
		Kind:      strings.TrimSpace(kind),
		ConfigKey: strings.TrimSpace(configKey),
	})
}

func (s *StartService) emitProtocolLaunchErrorFromError(message string, err error, gameID string) {
	detail := ""
	if err != nil {
		detail = err.Error()
	}
	var strategyErr *launcherpkg.StrategyError
	if errors.As(err, &strategyErr) && strategyErr != nil {
		if strings.TrimSpace(strategyErr.UserMessage) != "" {
			message = strategyErr.UserMessage
		}
		s.emitProtocolLaunchError(message, detail, gameID, strategyErr.Kind, strategyErr.ConfigKey)
		return
	}
	s.emitProtocolLaunchError(message, detail, gameID, "", "")
}

// monitorProcessByPID 通过PID监控外部进程直到退出。
// 优先使用平台原生退出通知；不可用时退回进程快照轮询。
func (s *StartService) monitorProcessByPID(session *activePlaySession, processID uint32, processName string, handoff *processHandoffState) {
	exitWatch := launcherpkg.ExitWatch{}
	if handoff != nil {
		exitWatch = handoff.exitWatch
	}
	s.monitorProcessByPIDWithExitWatch(session, processID, processName, exitWatch, handoff)
}

func (s *StartService) monitorProcessByPIDWithExitWatch(session *activePlaySession, processID uint32, processName string, exitWatch launcherpkg.ExitWatch, handoff *processHandoffState) {
	applog.LogInfof(s.ctx, "Starting to monitor external process %s (PID %d) using native process exit notification", processName, processID)

	// 创建进程监控器
	pm, exitChan, err := processutils.WaitForProcessExitAsync(processID)
	if err != nil {
		applog.LogWarningf(s.ctx, "Failed to open process monitor for %s (PID %d), falling back to process snapshot polling: %v", processName, processID, err)
		snapshotMonitor, snapshotExitChan := processutils.WaitForProcessExitBySnapshotAsync(processID)
		defer snapshotMonitor.Stop()
		s.waitForProcessExit(session, processName, processID, s.withExitWatch(session, processID, processName, snapshotExitChan, exitWatch), handoff)
		return
	}
	defer pm.Stop()

	s.waitForProcessExit(session, processName, processID, s.withExitWatch(session, processID, processName, exitChan, exitWatch), handoff)
}

func (s *StartService) monitorProcessByHandle(session *activePlaySession, processID uint32, processName string, processHandle uintptr, handoff *processHandoffState) {
	exitWatch := launcherpkg.ExitWatch{}
	if handoff != nil {
		exitWatch = handoff.exitWatch
	}
	s.monitorProcessByHandleWithExitWatch(session, processID, processName, processHandle, exitWatch, handoff)
}

func (s *StartService) monitorProcessByHandleWithExitWatch(session *activePlaySession, processID uint32, processName string, processHandle uintptr, exitWatch launcherpkg.ExitWatch, handoff *processHandoffState) {
	applog.LogInfof(s.ctx, "Starting to monitor launched process %s (PID %d) using ShellExecuteEx handle", processName, processID)

	pm, exitChan, err := processutils.WaitForProcessHandleExitAsync(processID, processHandle)
	if err != nil {
		applog.LogWarningf(s.ctx, "Failed to monitor process handle for %s (PID %d), falling back to PID monitor: %v", processName, processID, err)
		s.monitorProcessByPIDWithExitWatch(session, processID, processName, exitWatch, handoff)
		return
	}
	defer pm.Stop()

	s.waitForProcessExit(session, processName, processID, s.withExitWatch(session, processID, processName, exitChan, exitWatch), handoff)
}

func (s *StartService) withExitWatch(session *activePlaySession, processID uint32, processName string, exitChan <-chan struct{}, exitWatch launcherpkg.ExitWatch) <-chan struct{} {
	watchChan, ok := launcherpkg.StartExitWatch(launcherpkg.ExitWatchInput{
		RootPID:     processID,
		ProcessName: processName,
		SessionID:   session.sessionID,
		Config:      exitWatch,
		Done:        session.done,
	}, serviceDetectionLogger{ctx: s.ctx})
	if !ok {
		return exitChan
	}

	combined := make(chan struct{})
	go func() {
		select {
		case <-exitChan:
			close(combined)
		case <-watchChan:
			close(combined)
		case <-session.done:
		}
	}()
	return combined
}

func (s *StartService) waitForProcessExit(session *activePlaySession, processName string, processID uint32, exitChan <-chan struct{}, handoff *processHandoffState) {
	// 等待进程退出或超时（24小时）
	maxRuntime := time.NewTimer(24 * time.Hour)
	defer maxRuntime.Stop()
	for {
		select {
		case <-exitChan:
			applog.LogInfof(s.ctx, "Game process %s (PID %d) has exited", processName, processID)
			// Restore audio before successor detection waits for another process.
			s.restoreSessionAudio(session)
			// 进程退出不一定是游戏结束：彩窗/启动器可能已把控制权交给了新进程
			// （spawn 子进程后自退、同名 re-exec 等），先做一轮继任者检测。
			if successor, ok := s.detectSuccessorProcess(session, processID, processName, handoff); ok {
				s.continueMonitoringSuccessor(session, successor, handoff)
				return
			}
		case next := <-handoff.verifiedRetargets():
			// 检测窗口内的后台验证发现了接管的进程（如启动器/设置窗未退出而游戏另起进程）。
			if s.switchToVerifiedProcess(session, processID, processName, next, handoff) {
				return
			}
			continue
		case <-session.done:
			applog.LogInfof(s.ctx, "Game runtime tracking for %s was stopped manually", session.gameID)
			return
		case <-maxRuntime.C:
			applog.LogWarningf(s.ctx, "Game %s exceeded maximum runtime (24h), forcing cleanup", session.gameID)
		}
		break
	}

	// 执行统一的会话清理逻辑
	s.finalizePlaySession(session, "process-exited")
}

// switchToVerifiedProcess 把监控切换到验证阶段确认的新进程。
// 返回 true 表示已在新 goroutine 中接管监控，当前等待应直接返回以释放旧监控器。
func (s *StartService) switchToVerifiedProcess(session *activePlaySession, currentPID uint32, currentName string, next processutils.ProcessInfo, handoff *processHandoffState) bool {
	if next.PID == 0 || next.PID == currentPID || !processutils.IsProcessPresentByPID(next.PID) {
		handoff.verifier.SetTarget(currentPID)
		return false
	}
	select {
	case <-session.done:
		return false
	default:
	}

	applog.LogInfof(s.ctx, "Game %s process verification: switching from %s (PID %d) to %s (PID %d)", session.gameID, currentName, currentPID, next.Name, next.PID)
	go s.continueMonitoringProcess(session, next, handoff, "process-verified")
	return true
}

// detectSuccessorProcess 在被监控进程退出后，于短暂宽限期内寻找接管的游戏进程。
func (s *StartService) detectSuccessorProcess(session *activePlaySession, exitedPID uint32, exitedName string, handoff *processHandoffState) (processutils.ProcessInfo, bool) {
	if handoff == nil {
		return processutils.ProcessInfo{}, false
	}
	if handoff.handoffs >= maxProcessHandoffs {
		applog.LogWarningf(s.ctx, "Game %s reached process hand-off limit (%d), finalizing session", session.gameID, maxProcessHandoffs)
		return processutils.ProcessInfo{}, false
	}

	input := launcherpkg.SuccessorDetectionInput{
		GameID:            session.gameID,
		ExitedPID:         exitedPID,
		ExitedProcessName: exitedName,
		LaunchDir:         handoff.launchDir,
		SavedProcessName:  handoff.savedProcessName,
		SessionStart:      session.startTime,
		SelfPID:           uint32(os.Getpid()),
	}
	return launcherpkg.DetectSuccessorProcess(input, serviceDetectionLogger{ctx: s.ctx})
}

// continueMonitoringSuccessor 把会话的追踪与监控切换到继任进程上。
func (s *StartService) continueMonitoringSuccessor(session *activePlaySession, successor processutils.ProcessInfo, handoff *processHandoffState) {
	// 继任检测有数秒宽限期，期间会话可能已被手动结束，此时不能再接力。
	select {
	case <-session.done:
		applog.LogInfof(s.ctx, "Game %s session ended during successor detection, skipping hand-off to %s (PID %d)", session.gameID, successor.Name, successor.PID)
		return
	default:
	}

	handoff.handoffs++
	applog.LogInfof(s.ctx, "Game %s process hand-off #%d: continuing session with %s (PID %d)", session.gameID, handoff.handoffs, successor.Name, successor.PID)
	s.continueMonitoringProcess(session, successor, handoff, "process-handoff")
}

// continueMonitoringProcess 把会话的追踪与监控切换到新进程上（继任接力或验证换绑）。
func (s *StartService) continueMonitoringProcess(session *activePlaySession, next processutils.ProcessInfo, handoff *processHandoffState, reason string) {
	// 只换绑已存在的追踪，不新建：若会话在此期间被结束，新建的追踪将无人回收。
	s.restoreSessionAudio(session)
	if s.activeTimeTracker.IsTracking(session.gameID) {
		s.activeTimeTracker.RetargetTracking(session.gameID, next.PID)
	}
	handoff.verifier.SetTarget(next.PID)

	// 记住真实游戏进程名，下次启动可直接命中 saved process_name 快捷路径。
	if name := launcherpkg.ProcessNameForPersistence("", next.Name); name != "" && !strings.EqualFold(name, handoff.savedProcessName) {
		if err := s.updateGameProcessName(session.gameID, name); err != nil {
			applog.LogWarningf(s.ctx, "Failed to persist process name %s for game %s: %v", name, session.gameID, err)
		} else {
			handoff.savedProcessName = name
		}
	}

	s.emitGameRuntimePlaying(session, reason)
	s.emitGameRunning(session, next.PID, next.Name, reason)
	s.monitorProcessByPID(session, next.PID, next.Name, handoff)
}

// finalizePlaySession 完成游玩会话的最终处理
// 包括停止追踪、计算时长、更新数据库、自动备份等
func (s *StartService) finalizePlaySession(session *activePlaySession, reason string) {
	session.finalOnce.Do(func() {
		s.finalizePlaySessionOnce(session, reason)
	})
}

func (s *StartService) finalizePlaySessionOnce(session *activePlaySession, reason string) {
	sessionID := session.sessionID
	gameID := session.gameID
	startTime := session.startTime

	close(session.done)
	s.unregisterActiveSession(gameID, sessionID)
	s.stopSessionAudio(session)

	// 确保停止追踪（无论如何都要执行）
	activeSeconds := s.activeTimeTracker.StopTracking(gameID)

	s.emitGameRuntimeChanged(GameRuntimeChangedEvent{
		GameID:        gameID,
		Game:          &session.game,
		SessionID:     sessionID,
		StartTime:     startTime,
		State:         GameRuntimeStateEnding,
		Reason:        reason,
		TimingMode:    s.runtimeTimingMode(),
		ActiveSeconds: s.runtimeActiveSeconds(activeSeconds),
	})

	endTime := time.Now()

	// 如果启用活跃时间追踪，使用累加的活跃时长
	// 否则使用整个运行时长
	var duration int
	if s.config.RecordActiveTimeOnly {
		duration = activeSeconds
		applog.LogInfof(s.ctx, "Game %s active play time: %d seconds", gameID, duration)
	} else {
		duration = int(endTime.Sub(startTime).Seconds())
		applog.LogInfof(s.ctx, "Game %s total runtime: %d seconds", gameID, duration)
	}

	// 如果游玩时长小于1分钟，删除临时会话记录
	if duration < 60 {
		err := s.sessionService.DeletePlaySession(sessionID)
		if err != nil {
			applog.LogErrorf(s.ctx, "Failed to delete short play session %s: %v", sessionID, err)
			s.emitGameRuntimeIdle(session, "short-session-delete-failed")
		} else {
			s.emitGameRuntimeIdle(session, "short-session-deleted")
			s.requestHomeRefresh()
		}
		if bus := hooks.SafeBus(s.hookBus); bus.HasListeners(hooks.EventSessionEnded) {
			bus.Emit(hooks.EventSessionEnded, hooks.SessionEndedPayload{
				GameID:    gameID,
				SessionID: sessionID,
				Duration:  duration,
			})
		}
		return
	}

	// 更新会话记录
	playSession := models.PlaySession{
		ID:        sessionID,
		GameID:    gameID,
		StartTime: startTime,
		EndTime:   endTime,
		Duration:  duration,
	}
	err := s.sessionService.UpdatePlaySession(playSession)
	if err != nil {
		applog.LogErrorf(s.ctx, "Failed to update play session %s: %v", sessionID, err)
		s.emitGameRuntimeIdle(session, "session-finalize-failed")
		return
	}

	s.emitGameRuntimeIdle(session, "session-finalized")
	s.requestHomeRefresh()

	if bus := hooks.SafeBus(s.hookBus); bus.HasListeners(hooks.EventSessionEnded) {
		bus.Emit(hooks.EventSessionEnded, hooks.SessionEndedPayload{
			GameID:    gameID,
			SessionID: sessionID,
			Duration:  duration,
		})
	}

	if s.gameService != nil {
		go s.gameService.pushExternalPlaytimeForGame(gameID)
	}

	// 自动备份游戏存档
	if s.config.AutoBackupGameSave && s.backupService != nil {
		s.autoBackupGameSave(gameID)
	}
}

// EndCurrentPlaySession manually ends LunaBox tracking for the active game.
// It does not terminate the external game process; it finalizes the current
// play session and stops monitoring so later process exit cannot write twice.
func (s *StartService) EndCurrentPlaySession(gameID string) error {
	gameID = strings.TrimSpace(gameID)
	if gameID == "" {
		return fmt.Errorf("game id is required")
	}

	session := s.getActiveSession(gameID)
	if session == nil {
		return fmt.Errorf("没有正在游玩的游戏: %s", gameID)
	}

	s.finalizePlaySession(session, "manual-ended")
	return nil
}

func (s *StartService) registerActiveSession(sessionID string, gameID string, startTime time.Time, game models.Game) *activePlaySession {
	session := &activePlaySession{
		sessionID: sessionID,
		gameID:    gameID,
		startTime: startTime,
		game:      game,
		done:      make(chan struct{}),
	}

	s.activeSessionsMu.Lock()
	s.activeSessions[gameID] = session
	s.activeSessionsMu.Unlock()

	go s.persistSessionHeartbeats(session)

	return session
}

func (s *StartService) persistSessionHeartbeats(session *activePlaySession) {
	ticker := time.NewTicker(sessionHeartbeatInterval)
	defer ticker.Stop()

	for {
		select {
		case <-session.done:
			return
		case heartbeatAt := <-ticker.C:
			duration := int(heartbeatAt.Sub(session.startTime).Seconds())
			if s.config != nil && s.config.RecordActiveTimeOnly {
				duration = int(session.activeSeconds.Load())
			}
			if duration < 0 {
				duration = 0
			}

			if s.sessionService == nil {
				continue
			}
			if err := s.sessionService.saveSessionHeartbeat(session.sessionID, duration, heartbeatAt); err != nil {
				applog.LogWarningf(s.ctx, "Failed to save play session heartbeat %s: %v", session.sessionID, err)
			}
		}
	}
}

func (s *StartService) getActiveSession(gameID string) *activePlaySession {
	s.activeSessionsMu.Lock()
	defer s.activeSessionsMu.Unlock()
	return s.activeSessions[gameID]
}

func (s *StartService) unregisterActiveSession(gameID string, sessionID string) {
	s.activeSessionsMu.Lock()
	defer s.activeSessionsMu.Unlock()

	current := s.activeSessions[gameID]
	if current != nil && current.sessionID == sessionID {
		delete(s.activeSessions, gameID)
	}
}

func (s *StartService) activeSessionSnapshot() []*activePlaySession {
	s.activeSessionsMu.Lock()
	defer s.activeSessionsMu.Unlock()

	sessions := make([]*activePlaySession, 0, len(s.activeSessions))
	for _, session := range s.activeSessions {
		sessions = append(sessions, session)
	}
	return sessions
}

func (s *StartService) deleteShortOrCancelledSession(session *activePlaySession, reason string) {
	session.finalOnce.Do(func() {
		close(session.done)
		s.unregisterActiveSession(session.gameID, session.sessionID)
		s.stopSessionAudio(session)
		if err := s.sessionService.DeletePlaySession(session.sessionID); err != nil {
			applog.LogErrorf(s.ctx, "Failed to delete cancelled play session %s: %v", session.sessionID, err)
		}
		s.activeTimeTracker.StopTracking(session.gameID)
		s.emitGameRuntimeIdle(session, reason)
		s.requestHomeRefresh()
		if bus := hooks.SafeBus(s.hookBus); bus.HasListeners(hooks.EventSessionEnded) {
			bus.Emit(hooks.EventSessionEnded, hooks.SessionEndedPayload{
				GameID:    session.gameID,
				SessionID: session.sessionID,
				Duration:  0,
			})
		}
	})
}

func (s *StartService) emitGameRuntimePlaying(session *activePlaySession, reason string) {
	s.emitGameRuntimeChanged(GameRuntimeChangedEvent{
		GameID:        session.gameID,
		Game:          &session.game,
		SessionID:     session.sessionID,
		StartTime:     session.startTime,
		State:         GameRuntimeStatePlaying,
		Reason:        reason,
		TimingMode:    s.runtimeTimingMode(),
		ActiveSeconds: s.runtimeActiveSeconds(0),
	})
}

func (s *StartService) emitGameRuntimeIdle(session *activePlaySession, reason string) {
	s.emitGameRuntimeChanged(GameRuntimeChangedEvent{
		GameID:    session.gameID,
		Game:      &session.game,
		SessionID: session.sessionID,
		StartTime: session.startTime,
		State:     GameRuntimeStateIdle,
		Reason:    reason,
	})
}

func (s *StartService) emitGameRuntimeChanged(event GameRuntimeChangedEvent) {
	if s.ctx == nil {
		return
	}
	s.runtime.Emit(gameRuntimeChangedEvent, event)
}

func (s *StartService) handleActiveTimeUpdate(update timerutils.ActiveTimeUpdate) {
	session := s.getActiveSession(update.GameID)
	if session == nil || session.sessionID != update.SessionID {
		return
	}
	if s.config == nil || !s.config.RecordActiveTimeOnly {
		return
	}
	session.activeSeconds.Store(int64(update.ActiveSeconds))

	s.emitGameRuntimeChanged(GameRuntimeChangedEvent{
		GameID:        session.gameID,
		Game:          &session.game,
		SessionID:     session.sessionID,
		StartTime:     session.startTime,
		State:         GameRuntimeStatePlaying,
		Reason:        "active-time-updated",
		TimingMode:    GameRuntimeTimingModeActive,
		ActiveSeconds: intPtr(update.ActiveSeconds),
		IsFocused:     boolPtr(update.IsFocused),
	})
}

func (s *StartService) handleFocusUpdate(update timerutils.FocusUpdate) {
	if !audioutils.IsProcessMuteSupported() {
		return
	}

	session := s.getActiveSession(update.GameID)
	if session == nil || session.sessionID != update.SessionID {
		return
	}

	session.audioMu.Lock()
	defer session.audioMu.Unlock()
	if session.audioStopped {
		s.restoreSessionAudioLocked(session)
		return
	}
	select {
	case <-session.done:
		s.restoreSessionAudioLocked(session)
		return
	default:
	}

	if s.config == nil || !s.config.MuteGameInBackground {
		s.restoreSessionAudioLocked(session)
		return
	}

	// 进程退出时，焦点追踪器可能会先发出一次“失去前台”通知。
	// Windows 音频会话的生命周期可能晚于进程本身，因此仍需先尝试解除静音。
	if !update.IsFocused && !processutils.IsProcessPresentByPID(update.ProcessID) {
		if session.audioStateKnown && session.audioPID == update.ProcessID {
			s.restoreSessionAudioLocked(session)
		}
		return
	}

	shouldMute := !update.IsFocused
	// Keep discovering sessions while in the background: games can recreate
	// their audio streams or move to a different output device without focus changes.
	if !shouldMute && session.audioStateKnown && session.audioPID == update.ProcessID && !session.audioMuted && session.audioLastError == "" {
		return
	}

	if session.audioStateKnown && session.audioPID != update.ProcessID {
		s.restoreSessionAudioLocked(session)
		if session.audioStateKnown {
			// Keep the old PID until restoration succeeds so it remains recoverable.
			return
		}
	}

	matched, err := s.setProcessMuted(update.ProcessID, shouldMute)
	// Enumeration may change some sessions before another session fails.
	// Record those changes even when the overall operation returns an error.
	if matched {
		session.audioPID = update.ProcessID
		// An error can follow successful changes to only some sessions. Keep the
		// state marked muted until a later retry proves that every session changed.
		session.audioMuted = shouldMute || err != nil
		session.audioStateKnown = true
	}
	if err != nil {
		s.logAudioErrorLocked(session, update.ProcessID, err)
		return
	}
	if !matched {
		return
	}

	session.audioPID = update.ProcessID
	session.audioMuted = shouldMute
	session.audioStateKnown = true
	session.audioLastError = ""
}

func (s *StartService) restoreSessionAudio(session *activePlaySession) {
	if session == nil || !audioutils.IsProcessMuteSupported() {
		return
	}
	session.audioMu.Lock()
	defer session.audioMu.Unlock()
	s.restoreSessionAudioLocked(session)
}

// stopSessionAudio prevents in-flight focus callbacks from muting again during
// final cleanup. Brief retries cover transient failures while sessions exist.
func (s *StartService) stopSessionAudio(session *activePlaySession) {
	if session == nil || !audioutils.IsProcessMuteSupported() {
		return
	}
	session.audioMu.Lock()
	defer session.audioMu.Unlock()
	session.audioStopped = true
	for attempt := 0; attempt < 3; attempt++ {
		s.restoreSessionAudioLocked(session)
		if !session.audioStateKnown {
			return
		}
		if attempt < 2 {
			time.Sleep(100 * time.Millisecond)
		}
	}
}

func (s *StartService) restoreSessionAudioLocked(session *activePlaySession) {
	if !session.audioStateKnown {
		return
	}
	if session.audioMuted {
		matched, err := s.setProcessMuted(session.audioPID, false)
		if err != nil {
			s.logAudioErrorLocked(session, session.audioPID, err)
			return
		}
		if !matched {
			s.logAudioErrorLocked(session, session.audioPID, fmt.Errorf("no audio session found while restoring process audio"))
			return
		}
	}
	session.audioPID = 0
	session.audioMuted = false
	session.audioStateKnown = false
	session.audioLastError = ""
}

func (s *StartService) logAudioErrorLocked(session *activePlaySession, processID uint32, err error) {
	message := err.Error()
	if session.audioLastError == message {
		return
	}
	session.audioLastError = message
	applog.LogWarningf(s.ctx, "Failed to update background mute for game %s (PID %d): %v", session.gameID, processID, err)
}

func (s *StartService) runtimeTimingMode() GameRuntimeTimingMode {
	if s.config != nil && s.config.RecordActiveTimeOnly {
		return GameRuntimeTimingModeActive
	}
	return GameRuntimeTimingModeWallClock
}

func (s *StartService) runtimeActiveSeconds(activeSeconds int) *int {
	if s.config != nil && s.config.RecordActiveTimeOnly {
		return intPtr(activeSeconds)
	}
	return nil
}

func (s *StartService) requestHomeRefresh() {
	if s.ctx == nil {
		return
	}

	s.runtime.Emit(homeRefreshRequestedEvent)
}

// updateGameProcessName 更新游戏的进程名
func (s *StartService) updateGameProcessName(gameID string, processName string) error {
	return s.gameService.UpdateGameProcessName(gameID, processName)
}

// CleanupPendingSessions 清理所有待定的游戏会话。
func (s *StartService) CleanupPendingSessions() {
	activeSessions := s.activeSessionSnapshot()
	activeDurations := make(map[string]int)
	for _, session := range activeSessions {
		s.stopSessionAudio(session)
	}

	// 停止所有活跃时间追踪
	if s.activeTimeTracker != nil {
		activeDurations = s.activeTimeTracker.StopAllTracking()
		applog.LogInfof(s.ctx, "Stopped all active time tracking")
	}

	// 结束当前进程内仍在追踪的会话
	if s.sessionService != nil && len(activeSessions) > 0 {
		endTime := time.Now()
		applog.LogInfof(s.ctx, "Completing %d active play sessions during shutdown", len(activeSessions))
		for _, session := range activeSessions {
			duration := int(endTime.Sub(session.startTime).Seconds())
			if s.config.RecordActiveTimeOnly {
				duration = activeDurations[session.gameID]
			}

			session.finalOnce.Do(func() {
				close(session.done)
				s.unregisterActiveSession(session.gameID, session.sessionID)
				if err := s.sessionService.completeUnfinishedSessionWithDuration(session.sessionID, endTime, duration); err != nil {
					applog.LogErrorf(s.ctx, "Failed to complete active session %s during shutdown: %v", session.sessionID, err)
				}
			})
		}
	}

	// 清理数据库中未完成的会话
	if s.sessionService != nil {
		err := s.sessionService.CleanupUnfinishedSessions()
		if err != nil {
			applog.LogErrorf(s.ctx, "Failed to cleanup unfinished sessions: %v", err)
		} else {
			applog.LogInfof(s.ctx, "Successfully cleaned up unfinished sessions")
		}
	}
}

// autoBackupGameSave 自动备份游戏存档
func (s *StartService) autoBackupGameSave(gameID string) {
	// 检查是否设置了存档目录
	game, err := s.gameService.GetGameByID(gameID)
	if err != nil || game.SavePath == "" {
		applog.LogDebugf(s.ctx, "Game %s has no save path configured, skipping auto backup", gameID)
		return
	}

	// 执行备份
	applog.LogInfof(s.ctx, "Auto backing up game save for: %s", gameID)
	backup, err := s.backupService.CreateBackup(gameID)
	if err != nil {
		applog.LogErrorf(s.ctx, "Failed to auto backup game save: %v", err)
		return
	}

	// 如果启用了游戏存档自动上传到云端
	if s.config.AutoUploadSaveToCloud && cloudprovider.IsConfigured(s.config) {
		applog.LogInfof(s.ctx, "Auto uploading backup to cloud: %s", backup.Path)
		err = s.backupService.UploadGameBackupToCloud(gameID, backup.Path)
		if err != nil {
			applog.LogErrorf(s.ctx, "Failed to auto upload backup to cloud: %v", err)
		} else {
			applog.LogInfof(s.ctx, "Successfully uploaded backup to cloud: %s", backup.Path)
		}
	}
	applog.LogInfof(s.ctx, "Auto backup completed for game: %s", gameID)
}

// getGamePathAndProcess 获取游戏路径和已保存的进程名
func (s *StartService) getGamePathAndProcess(gameID string) (path string, processName string, err error) {
	if s.gameService == nil {
		return "", "", fmt.Errorf("game service is not initialized")
	}
	game, err := s.gameService.GetGameByID(gameID)
	if err != nil {
		return "", "", err
	}
	return game.Path, game.ProcessName, nil
}

// resolveExecutablePath 当路径为空或路径是目录时，引导用户选择可执行文件并保存到游戏配置
func (s *StartService) resolveExecutablePath(gameID string, path string, processName string) (string, string, bool, error) {
	trimmedPath := strings.TrimSpace(path)
	if trimmedPath == "" {
		applog.LogInfof(s.ctx, "game path is empty for game %s, prompting executable selection", gameID)
		selection, err := s.gameService.SelectGameExecutable("")
		if err != nil {
			return "", "", false, fmt.Errorf("open executable dialog failed: %w", err)
		}
		return s.saveSelectedExecutablePath(gameID, selection, processName)
	}

	normalizedPath, err := filepath.Abs(filepath.Clean(trimmedPath))
	if err != nil {
		return "", "", false, fmt.Errorf("normalize game path failed: %w", err)
	}

	info, err := os.Stat(normalizedPath)
	if err != nil {
		return "", "", false, fmt.Errorf("stat game path: %w", err)
	}
	if !info.IsDir() || gamehelper.IsMacAppBundlePath(normalizedPath) {
		return normalizedPath, strings.TrimSpace(processName), false, nil
	}

	selection, err := s.gameService.ResolveExecutablePathForImport(normalizedPath)
	if err != nil {
		return "", "", false, fmt.Errorf("open executable dialog failed: %w", err)
	}
	if selection == "" {
		return "", "", true, nil
	}

	return s.saveSelectedExecutablePath(gameID, selection, processName)
}

func (s *StartService) saveSelectedExecutablePath(gameID string, selection string, processName string) (string, string, bool, error) {
	if s.gameService == nil {
		return "", "", false, fmt.Errorf("game service is not initialized")
	}

	selection = strings.TrimSpace(selection)
	if selection == "" {
		return "", "", true, nil
	}

	resolvedSelection, err := filepath.Abs(filepath.Clean(selection))
	if err != nil {
		return "", "", false, fmt.Errorf("normalize selected executable failed: %w", err)
	}
	selectionInfo, err := os.Stat(resolvedSelection)
	if err != nil {
		return "", "", false, fmt.Errorf("stat selected executable failed: %w", err)
	}
	if selectionInfo.IsDir() && !gamehelper.IsMacAppBundlePath(resolvedSelection) {
		return "", "", false, fmt.Errorf("selected path is a directory, not executable")
	}

	game, err := s.gameService.GetGameByID(gameID)
	if err != nil {
		return "", "", false, fmt.Errorf("failed to load game for path update: %w", err)
	}

	resolvedProcessName := strings.TrimSpace(processName)
	if resolvedProcessName == "" {
		resolvedProcessName = filepath.Base(resolvedSelection)
	}

	game.Path = resolvedSelection
	if strings.TrimSpace(game.ProcessName) == "" {
		game.ProcessName = resolvedProcessName
	}
	if err := s.gameService.UpdateGame(game); err != nil {
		return "", "", false, fmt.Errorf("failed to save selected executable: %w", err)
	}

	return resolvedSelection, resolvedProcessName, false, nil
}

// getGameLaunchConfig 获取游戏的启动配置
func (s *StartService) getGameLaunchConfig(gameID string) (useLE bool, useMagpie bool, err error) {
	game, err := s.gameService.GetGameByID(gameID)
	if err != nil {
		return false, false, err
	}
	return game.UseLocaleEmulator, game.UseMagpie, nil
}

// startMagpie 按启动计划中的 Magpie 配置启动 Magpie 程序
func (s *StartService) startMagpie(magpiePlan launcherpkg.MagpiePlan) {
	// 延迟一小段时间，确保游戏窗口已经创建
	time.Sleep(1 * time.Second)

	magpieFile := strings.TrimSpace(magpiePlan.File)
	if magpieFile == "" {
		return
	}

	// 检查 Magpie 是否已经在运行
	isRunning, err := processutils.CheckIfProcessRunning(filepath.Base(magpieFile))
	if err != nil {
		applog.LogErrorf(s.ctx, "Failed to check Magpie process: %v", err)
		return
	}

	if isRunning {
		applog.LogInfof(s.ctx, "Magpie is already running")
		return
	}

	args := magpiePlan.Args
	if args == nil {
		args = []string{"-t"}
	}
	dir := strings.TrimSpace(magpiePlan.Dir)
	if dir == "" {
		dir = filepath.Dir(magpieFile)
	}

	// 启动 Magpie
	applog.LogInfof(s.ctx, "Starting Magpie: %s %v", magpieFile, args)
	cmd := exec.Command(magpieFile, args...)
	cmd.Dir = dir

	if err := cmd.Start(); err != nil {
		applog.LogErrorf(s.ctx, "Failed to start Magpie: %v", err)
		return
	}

	// 分离进程，避免阻塞
	if cmd.Process != nil {
		cmd.Process.Release()
	}

	applog.LogInfof(s.ctx, "Magpie started successfully")
}
