//go:build darwin

package launcher

import (
	"context"
	"fmt"
	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"os"
	"path/filepath"
	"strings"
)

const (
	wineRunnerSystem    = "system"
	wineRunnerCrossover = "crossover"
)

type nativeAppStrategy struct{}
type nativeExecutableStrategy struct{}
type steamDarwinStrategy struct {
	steamExecutable string
}
type wineSystemStrategy struct {
	cfg *appconf.AppConfig
}
type wineCrossoverStrategy struct {
	cfg *appconf.AppConfig
}

func supportsPlatformSteamLaunch(_ *models.Game) bool {
	return true
}

func builtinCompatibilityRunners() []CompatibilityRunner {
	return []CompatibilityRunner{wineSystemRunner{}, wineCrossoverRunner{}}
}

type wineSystemRunner struct{}

func (wineSystemRunner) Meta() RunnerMeta     { return builtinWineMeta(wineRunnerSystem, "Wine", "darwin") }
func (wineSystemRunner) Match(id string) bool { return id == wineRunnerSystem }
func (wineSystemRunner) Strategy(_ string, cfg *appconf.AppConfig) LauncherStrategy {
	return wineSystemStrategy{cfg: cfg}
}

type wineCrossoverRunner struct{}

func (wineCrossoverRunner) Meta() RunnerMeta {
	return builtinWineMeta(wineRunnerCrossover, "CrossOver", "darwin")
}
func (wineCrossoverRunner) Match(id string) bool { return id == wineRunnerCrossover }
func (wineCrossoverRunner) Strategy(_ string, cfg *appconf.AppConfig) LauncherStrategy {
	return wineCrossoverStrategy{cfg: cfg}
}

func selectPlatformLauncherStrategy(game *models.Game, opts LaunchOptions, cfg *appconf.AppConfig, runners RunnerRegistry) (LauncherStrategy, error) {
	if ShouldUseSteamLaunch(game, opts) {
		return steamDarwinStrategy{}, nil
	}

	path := strings.TrimSpace(game.Path)
	ext := strings.ToLower(filepath.Ext(path))
	useCompatibility := enums.NormalizeLaunchMode(game.LaunchMode) == enums.LaunchModeCompatibility
	if opts.UseCompatibility != nil {
		useCompatibility = *opts.UseCompatibility
	} else if opts.WineRunner != nil {
		useCompatibility = strings.TrimSpace(*opts.WineRunner) != ""
	}

	if useCompatibility {
		runnerID := EffectiveString(opts.WineRunner, game.WineRunner)
		if runnerID == "" {
			return nil, newStrategyError("missing-config", "wine_runner", "请选择 Wine 或 CrossOver 启动器", fmt.Sprintf("path=%s", path))
		}
		runner, ok := ResolveCompatibilityRunner("darwin", runnerID, runners)
		if !ok {
			return nil, newStrategyError("invalid-config", "wine_runner", "未知的兼容层启动器类型", fmt.Sprintf("wine_runner=%s", runnerID))
		}
		meta := runner.Meta()
		if !meta.SupportsExtension(ext) {
			message := "兼容层启动仅支持 Windows 可执行文件"
			if len(meta.Extensions) > 0 {
				message = fmt.Sprintf("%s 支持的扩展名为 %s", meta.Name, strings.Join(meta.Extensions, ", "))
			}
			return nil, newStrategyError("invalid-config", "launch_mode", message, fmt.Sprintf("path=%s", path))
		}
		return runner.Strategy(runnerID, cfg), nil
	}

	if ext == ".app" {
		return nativeAppStrategy{}, nil
	}

	if ext == ".exe" || ext == ".bat" {
		return nil, newStrategyError("invalid-config", "launch_mode", "Windows 可执行文件需要使用兼容层启动", fmt.Sprintf("path=%s", path))
	}
	return nativeExecutableStrategy{}, nil
}

func (s steamDarwinStrategy) Plan(ctx context.Context, game *models.Game, opts LaunchOptions) (LaunchPlan, error) {
	launchID := strings.TrimSpace(game.SteamLaunchID)
	if launchID == "" {
		return LaunchPlan{}, fmt.Errorf("此游戏尚未关联 Steam")
	}

	steamExecutable := strings.TrimSpace(s.steamExecutable)
	if steamExecutable == "" {
		var err error
		steamExecutable, err = findSteamExecutable()
		if err != nil {
			return LaunchPlan{}, err
		}
	}

	launchDirectory := strings.TrimSpace(game.Path)
	if launchDirectory != "" {
		if info, err := os.Stat(launchDirectory); err != nil || !info.IsDir() {
			launchDirectory = filepath.Dir(launchDirectory)
		}
	}
	if launchDirectory == "" || launchDirectory == "." {
		launchDirectory = strings.TrimSpace(game.GameDirectory)
	}
	detectionDir := EffectiveProcessDetectionDir(game.GameDirectory, launchDirectory)
	if detectionDir == "" || detectionDir == "." {
		return LaunchPlan{}, fmt.Errorf("Steam 启动需要游戏安装目录用于进程检测")
	}

	steamURL := "steam://rungameid/" + launchID
	steamArgs := []string{"-silent", steamURL}
	steamDir := filepath.Dir(steamExecutable)
	return LaunchPlan{
		Strategy:      "steam",
		File:          steamExecutable,
		Args:          steamArgs,
		Dir:           steamDir,
		DetectionDir:  detectionDir,
		DetectionMode: DetectionSteamDirectory,
		DisplayName:   "steam_osx",
		SteamPlan: &SteamPlan{
			Enabled:       true,
			File:          steamExecutable,
			Args:          append([]string(nil), steamArgs...),
			Dir:           steamDir,
			LaunchID:      launchID,
			LaunchKind:    strings.TrimSpace(game.SteamLaunchKind),
			UserID:        strings.TrimSpace(game.SteamUserID),
			LaunchOptions: strings.TrimSpace(game.SteamLaunchOptions),
			URL:           steamURL,
		},
		ActiveTrack: ActiveTrack{
			Kind: ActiveTrackProcessTree,
		},
	}, nil
}

func findSteamExecutable() (string, error) {
	homeDir, _ := os.UserHomeDir()
	candidates := []string{
		filepath.Join(string(filepath.Separator), "Applications", "Steam.app", "Contents", "MacOS", "steam_osx"),
	}
	if strings.TrimSpace(homeDir) != "" {
		candidates = append(candidates,
			filepath.Join(homeDir, "Applications", "Steam.app", "Contents", "MacOS", "steam_osx"),
			filepath.Join(homeDir, "Library", "Application Support", "Steam", "Steam.AppBundle", "Steam", "Contents", "MacOS", "steam_osx"),
		)
	}

	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err == nil && !info.IsDir() && info.Mode().Perm()&0o111 != 0 {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("未找到 Steam 客户端可执行文件")
}

func (s nativeAppStrategy) Plan(ctx context.Context, game *models.Game, opts LaunchOptions) (LaunchPlan, error) {
	return LaunchPlan{
		Strategy:      "native",
		File:          game.Path,
		Dir:           filepath.Dir(game.Path),
		DetectionDir:  game.Path,
		DetectionMode: DetectionLauncherOnly,
		DisplayName:   filepath.Base(game.Path),
		ActiveTrack: ActiveTrack{
			Kind:       ActiveTrackBundlePath,
			BundlePath: game.Path,
		},
	}, nil
}

func (s nativeExecutableStrategy) Plan(ctx context.Context, game *models.Game, opts LaunchOptions) (LaunchPlan, error) {
	return LaunchPlan{
		Strategy:      "native",
		File:          game.Path,
		Dir:           filepath.Dir(game.Path),
		DetectionDir:  filepath.Dir(game.Path),
		DetectionMode: DetectionLauncherOnly,
		DisplayName:   filepath.Base(game.Path),
		ActiveTrack: ActiveTrack{
			Kind: ActiveTrackLauncherPID,
		},
	}, nil
}

func (s wineSystemStrategy) Plan(ctx context.Context, game *models.Game, opts LaunchOptions) (LaunchPlan, error) {
	winePath := ""
	if s.cfg != nil {
		winePath = strings.TrimSpace(s.cfg.WineRunnerPath)
	}
	winePath, err := resolveCompatibilityBinaryPath(winePath, "wine_runner_path", "Wine")
	if err != nil {
		return LaunchPlan{}, err
	}

	prefix := EffectiveString(opts.WinePrefix, game.WinePrefix)
	if prefix == "" && s.cfg != nil {
		prefix = strings.TrimSpace(s.cfg.WinePrefix)
	}

	env := []string{"WINEDEBUG=-all"}
	if prefix != "" {
		env = append(env, "WINEPREFIX="+prefix)
	}

	wineEnv, wineArgs := parseWineCommandOptions(EffectiveString(opts.WineArgs, game.WineArgs))
	env = append(env, wineEnv...)
	args := append([]string{game.Path}, wineArgs...)
	return LaunchPlan{
		Strategy:      "wine",
		Runner:        wineRunnerSystem,
		File:          winePath,
		Args:          args,
		Dir:           filepath.Dir(game.Path),
		DetectionDir:  filepath.Dir(game.Path),
		Env:           env,
		DetectionMode: DetectionLauncherOnly,
		DisplayName:   filepath.Base(game.Path),
		ActiveTrack: ActiveTrack{
			Kind:           ActiveTrackWineRootPID,
			ExecutablePath: game.Path,
			WinePrefix:     prefix,
		},
	}, nil
}

func (s wineCrossoverStrategy) Plan(ctx context.Context, game *models.Game, opts LaunchOptions) (LaunchPlan, error) {
	winePath := ""
	if s.cfg != nil {
		winePath = strings.TrimSpace(s.cfg.CrossOverRunnerPath)
	}
	if strings.EqualFold(filepath.Ext(winePath), ".app") {
		return LaunchPlan{}, newStrategyError("invalid-config", "crossover_runner_path", "CrossOver 启动器路径应选择 bundle 内的 bin/wine，而不是 .app 本身", fmt.Sprintf("path=%s", winePath))
	}
	winePath, err := resolveCompatibilityBinaryPath(winePath, "crossover_runner_path", "CrossOver")
	if err != nil {
		return LaunchPlan{}, err
	}

	bottle := EffectiveString(opts.WinePrefix, game.WinePrefix)
	if bottle == "" && s.cfg != nil {
		bottle = strings.TrimSpace(s.cfg.CrossOverBottle)
	}

	env := []string{"WINEDEBUG=-all"}
	if bottle != "" {
		env = append(env, "CX_BOTTLE="+bottle)
	}

	wineEnv, wineArgs := parseWineCommandOptions(EffectiveString(opts.WineArgs, game.WineArgs))
	env = append(env, wineEnv...)
	args := append([]string{game.Path}, wineArgs...)
	return LaunchPlan{
		Strategy:      "crossover",
		Runner:        wineRunnerCrossover,
		File:          winePath,
		Args:          args,
		Dir:           filepath.Dir(game.Path),
		DetectionDir:  filepath.Dir(game.Path),
		Env:           env,
		DetectionMode: DetectionLauncherOnly,
		DisplayName:   filepath.Base(game.Path),
		ActiveTrack: ActiveTrack{
			Kind:           ActiveTrackWineRootPID,
			ExecutablePath: game.Path,
			Bottle:         bottle,
		},
	}, nil
}

func resolveCompatibilityBinaryPath(path string, configKey string, runnerName string) (string, error) {
	path = strings.TrimSpace(path)
	if path == "" {
		return "", newStrategyError("missing-config", configKey, fmt.Sprintf("请先在设置中配置 %s 可执行文件路径", runnerName), configKey+" is empty")
	}
	info, err := os.Stat(path)
	if err != nil {
		return "", newStrategyError("missing-config", configKey, fmt.Sprintf("%s 可执行文件路径不存在：%s", runnerName, path), err.Error())
	}
	if info.IsDir() {
		return "", newStrategyError("invalid-config", configKey, fmt.Sprintf("%s 路径必须是可执行文件而不是目录：%s", runnerName, path), "compatibility runner path is a directory")
	}
	return path, nil
}
