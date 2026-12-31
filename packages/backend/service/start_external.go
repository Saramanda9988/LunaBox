package service

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"lunabox/backend/applog"
	launcherpkg "lunabox/backend/service/launcher"
	"lunabox/backend/utils/processutils"
)

// 外部启动检测：开启 DetectExternalLaunches 后，LunaBox 运行期间（包括最小化到托盘）定期扫描进程，
// 发现库中有启动路径的游戏被其他方式启动（Steam、其他启动器、快捷方式）时，自动开始一条游玩记录，
// 进程退出时结束。由 LunaBox 自己启动或正在检测的游戏已有活跃会话，会被跳过，避免重复计时。
const (
	externalLaunchScanInterval    = 5 * time.Second
	externalLaunchRefreshInterval = time.Minute
	// linuxCommNameLength 是 Linux /proc/<pid>/stat 里进程名的最大长度，更长的名字会被截断。
	linuxCommNameLength = 15
)

// externalLaunchCandidate 是一个可被检测的游戏：进程名之一匹配，且进程位于 Dirs 之一下（可执行文件、工作目录或命令行）。
type externalLaunchCandidate struct {
	GameID string
	Names  []string // 小写的可执行文件名与已保存的进程名
	Dirs   []string // 启动路径所在目录与游戏目录
}

// externalLaunchGame 是构建候选所需的游戏字段。
type externalLaunchGame struct {
	ID            string
	Path          string
	GameDirectory string
	ProcessName   string
}

type externalLaunchWatcher struct {
	once       sync.Once
	candidates []externalLaunchCandidate
	refreshed  time.Time
}

// StartExternalLaunchWatcher 启动外部启动检测循环；只在第一次调用时启动。是否扫描每轮按配置决定，
// 所以在设置里开关后无需重启。
func (s *StartService) StartExternalLaunchWatcher() {
	s.externalWatcher.once.Do(func() {
		go s.runExternalLaunchWatcher()
	})
}

func (s *StartService) runExternalLaunchWatcher() {
	ticker := time.NewTicker(externalLaunchScanInterval)
	defer ticker.Stop()
	enabled := false
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
		}
		if s.config == nil || !s.config.DetectExternalLaunches {
			enabled = false
			continue
		}
		if !enabled {
			enabled = true
			s.externalWatcher.refreshed = time.Time{}
			applog.LogInfof(s.ctx, "External launch detection enabled")
		}
		s.scanExternalLaunches()
	}
}

func (s *StartService) scanExternalLaunches() {
	w := &s.externalWatcher
	if time.Since(w.refreshed) >= externalLaunchRefreshInterval {
		games, err := s.gameService.listExternalLaunchGames()
		if err != nil {
			applog.LogWarningf(s.ctx, "External launch detection: failed to list games: %v", err)
			return
		}
		w.candidates = buildExternalLaunchCandidates(games, isDirectory)
		w.refreshed = time.Now()
	}
	if len(w.candidates) == 0 {
		return
	}

	processes, err := processutils.GetRunningProcesses()
	if err != nil {
		applog.LogWarningf(s.ctx, "External launch detection: failed to list processes: %v", err)
		return
	}
	for _, candidate := range w.candidates {
		if s.getActiveSession(candidate.GameID) != nil {
			continue
		}
		// GetRunningProcesses 每个名字只给一个 PID，这里只用它快速排除没在运行的游戏。
		if len(processesMatchingNames(processes, candidate.Names)) == 0 {
			continue
		}
		// 名字相同还不够（如 BGI.exe、game.exe 很常见）：在这个游戏目录下的进程里按名字找。
		for _, dir := range candidate.Dirs {
			inDir, err := processutils.GetProcessesByExecutableDir(dir)
			if err != nil {
				continue
			}
			if matched := processesMatchingNames(inDir, candidate.Names); len(matched) > 0 {
				s.beginExternalSession(candidate.GameID, matched[0])
				break
			}
		}
	}
}

// beginExternalSession 为外部启动的游戏创建游玩记录，并像 LunaBox 启动的游戏一样监控进程直到退出。
func (s *StartService) beginExternalSession(gameID string, process processutils.ProcessInfo) {
	game, err := s.gameService.GetGameByID(gameID)
	if err != nil {
		applog.LogWarningf(s.ctx, "External launch detection: failed to load game %s: %v", gameID, err)
		return
	}
	startTime := time.Now()
	sessionID, err := s.sessionService.CreatePendingSession(gameID, startTime)
	if err != nil {
		applog.LogWarningf(s.ctx, "External launch detection: failed to create play session for %s: %v", gameID, err)
		return
	}
	applog.LogInfof(s.ctx, "Detected externally launched game %s (%s, PID %d), recording play time", game.Name, process.Name, process.PID)

	session := s.registerActiveSession(sessionID, gameID, startTime, game)
	s.emitGameRuntimePlaying(session, "external-launch")
	s.emitGameRunning(session, process.PID, process.Name, "external-launch")
	s.startGameFocusTracking(sessionID, gameID, process.PID, launcherpkg.ActiveTrack{})
	go s.monitorProcessByPID(session, process.PID, process.Name, nil)
	s.requestHomeRefresh()
}

// buildExternalLaunchCandidates 把有启动路径的游戏转成候选。启动路径是文件夹时（如 Steam 游戏的安装目录）
// 只能靠已保存的进程名匹配；没有任何名字可用的游戏跳过。
func buildExternalLaunchCandidates(games []externalLaunchGame, isDir func(string) bool) []externalLaunchCandidate {
	candidates := make([]externalLaunchCandidate, 0, len(games))
	for _, game := range games {
		path := strings.TrimSpace(game.Path)
		if path == "" {
			continue
		}
		var names []string
		dirs := []string{filepath.Dir(path)}
		if isDir(path) {
			dirs[0] = path
		} else {
			names = appendUniqueName(names, filepath.Base(path))
		}
		names = appendUniqueName(names, game.ProcessName)
		if gameDir := filepath.Clean(strings.TrimSpace(game.GameDirectory)); gameDir != "." && gameDir != dirs[0] {
			dirs = append(dirs, gameDir)
		}
		if len(names) == 0 {
			continue
		}
		candidates = append(candidates, externalLaunchCandidate{GameID: game.ID, Names: names, Dirs: dirs})
	}
	return candidates
}

func appendUniqueName(names []string, name string) []string {
	name = strings.ToLower(strings.TrimSpace(name))
	if name == "" {
		return names
	}
	for _, existing := range names {
		if existing == name {
			return names
		}
	}
	return append(names, name)
}

// processNameMatches 比较进程名与游戏的可执行文件名，不区分大小写。Linux 的进程名最长 15 个字符，
// 所以 15 个字符的进程名也匹配以它开头的更长名字（sakuranotoki.ex 对应 sakuranotoki.exe）。
func processNameMatches(processName string, name string) bool {
	processName = strings.ToLower(strings.TrimSpace(processName))
	if processName == "" || name == "" {
		return false
	}
	if processName == name {
		return true
	}
	return len(processName) == linuxCommNameLength && strings.HasPrefix(name, processName)
}

func processesMatchingNames(processes []processutils.ProcessInfo, names []string) []processutils.ProcessInfo {
	var matched []processutils.ProcessInfo
	for _, process := range processes {
		for _, name := range names {
			if processNameMatches(process.Name, name) {
				matched = append(matched, process)
				break
			}
		}
	}
	return matched
}

func isDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// listExternalLaunchGames 返回所有设置了启动路径的游戏，供外部启动检测使用。
func (s *GameService) listExternalLaunchGames() ([]externalLaunchGame, error) {
	rows, err := s.db.QueryContext(s.ctx, `
		SELECT id, COALESCE(path, ''), COALESCE(game_directory, ''), COALESCE(process_name, '')
		FROM games
		WHERE TRIM(COALESCE(path, '')) <> ''
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var games []externalLaunchGame
	for rows.Next() {
		var game externalLaunchGame
		if err := rows.Scan(&game.ID, &game.Path, &game.GameDirectory, &game.ProcessName); err != nil {
			return nil, err
		}
		games = append(games, game)
	}
	return games, rows.Err()
}
