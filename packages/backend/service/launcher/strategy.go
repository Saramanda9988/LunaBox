package launcher

import (
	"context"
	"fmt"
	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/utils/timerutils"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type DetectionMode int

const (
	DetectionStaged DetectionMode = iota
	DetectionLauncherOnly
	DetectionSteamDirectory
)

func (m DetectionMode) String() string {
	switch m {
	case DetectionLauncherOnly:
		return "launcher_only"
	case DetectionSteamDirectory:
		return "steam_directory"
	default:
		return "staged"
	}
}

type ExitWatchMode int

const (
	ExitWatchDisabled ExitWatchMode = iota
	ExitWatchGameProcessPresence
)

func (m ExitWatchMode) String() string {
	switch m {
	case ExitWatchGameProcessPresence:
		return "game_process_presence"
	default:
		return "disabled"
	}
}

type ActiveTrack = timerutils.ActiveTrack

const (
	ActiveTrackDefault     = timerutils.ActiveTrackDefault
	ActiveTrackBundlePath  = timerutils.ActiveTrackBundlePath
	ActiveTrackProcessTree = timerutils.ActiveTrackProcessTree
	ActiveTrackWineRootPID = timerutils.ActiveTrackWineRootPID
	ActiveTrackLauncherPID = timerutils.ActiveTrackLauncherPID
)

type ExitWatch struct {
	Mode              ExitWatchMode
	DetectionDir      string
	IgnoreRootProcess bool
}

type MagpiePlan struct {
	Enabled bool
	File    string
	Args    []string
	Dir     string
}

type SteamPlan struct {
	Enabled       bool
	File          string
	Args          []string
	Dir           string
	LaunchID      string
	LaunchKind    string
	UserID        string
	LaunchOptions string
	URL           string
}

type LocaleEmulatorPlan struct {
	Enabled bool
	File    string
	Args    []string
	Dir     string
	Target  string
}

type LaunchPlan struct {
	Strategy             string
	Runner               string
	File                 string
	Args                 []string
	Dir                  string
	Env                  []string
	DetectionDir         string
	DetectionMode        DetectionMode
	DisplayName          string
	ActiveTrack          ActiveTrack
	ExitWatch            ExitWatch
	EnableProcessHandoff bool
	Magpie               bool
	MagpiePlan           *MagpiePlan
	SteamPlan            *SteamPlan
	LocaleEmulatorPlan   *LocaleEmulatorPlan
	RunAsAdmin           bool
}

// LaunchOptions defines optional game launch overrides.
type LaunchOptions struct {
	LaunchMode        *string
	UseLocaleEmulator *bool
	UseMagpie         *bool
	RunAsAdmin        *bool
	WineRunner        *string
	WineArgs          *string
	WinePrefix        *string
	UseSteam          *bool
	UseCompatibility  *bool
}

type LauncherStrategy interface {
	Plan(ctx context.Context, game *models.Game, opts LaunchOptions) (LaunchPlan, error)
}

type StrategyError struct {
	Kind        string
	ConfigKey   string
	UserMessage string
	Detail      string
}

func (e *StrategyError) Error() string {
	if e == nil {
		return ""
	}
	if strings.TrimSpace(e.Detail) != "" {
		return fmt.Sprintf("%s: %s", e.UserMessage, e.Detail)
	}
	return e.UserMessage
}

func newStrategyError(kind string, configKey string, userMessage string, detail string) *StrategyError {
	return &StrategyError{
		Kind:        strings.TrimSpace(kind),
		ConfigKey:   strings.TrimSpace(configKey),
		UserMessage: strings.TrimSpace(userMessage),
		Detail:      strings.TrimSpace(detail),
	}
}

func SelectLauncherStrategy(game *models.Game, opts LaunchOptions, cfg *appconf.AppConfig) (LauncherStrategy, error) {
	return SelectLauncherStrategyWithRunners(game, opts, cfg, nil)
}

func SelectLauncherStrategyWithRunners(game *models.Game, opts LaunchOptions, cfg *appconf.AppConfig, runners RunnerRegistry) (LauncherStrategy, error) {
	if game == nil {
		return nil, fmt.Errorf("game is nil")
	}
	if modeID := RequestedPluginLaunchMode(game, opts); modeID != "" {
		if mr, ok := runners.(LaunchModeRegistry); ok {
			if mode, found := mr.ResolveMode(runtime.GOOS, modeID); found {
				return mode.Strategy(modeID, cfg), nil
			}
		}
		return nil, newStrategyError("invalid-config", "launch_mode", "未知或不可用的插件启动方式", fmt.Sprintf("launch_mode=%s", modeID))
	}
	return selectPlatformLauncherStrategy(game, opts, cfg, runners)
}

func RequestedPluginLaunchMode(game *models.Game, opts LaunchOptions) string {
	if opts.LaunchMode != nil {
		mode := enums.NormalizeLaunchMode(enums.LaunchMode(*opts.LaunchMode))
		if enums.IsPluginLaunchMode(mode) {
			return string(mode)
		}
		return ""
	}
	if opts.UseSteam != nil && *opts.UseSteam {
		return ""
	}
	if opts.UseCompatibility != nil && *opts.UseCompatibility {
		return ""
	}
	if opts.RunAsAdmin != nil && *opts.RunAsAdmin {
		return ""
	}
	if game != nil {
		mode := enums.NormalizeLaunchMode(game.LaunchMode)
		if enums.IsPluginLaunchMode(mode) {
			return string(mode)
		}
	}
	return ""
}

func ShouldUseSteamLaunch(game *models.Game, opts LaunchOptions) bool {
	if game == nil {
		return false
	}
	if opts.UseSteam != nil {
		return *opts.UseSteam
	}
	if opts.LaunchMode != nil {
		return enums.NormalizeLaunchMode(enums.LaunchMode(*opts.LaunchMode)) == enums.LaunchModeSteam
	}
	return enums.NormalizeLaunchMode(game.LaunchMode) == enums.LaunchModeSteam
}

func ShouldRunAsAdmin(game *models.Game, opts LaunchOptions) bool {
	if opts.RunAsAdmin != nil {
		return *opts.RunAsAdmin
	}
	if opts.LaunchMode != nil {
		return enums.NormalizeLaunchMode(enums.LaunchMode(*opts.LaunchMode)) == enums.LaunchModeAdmin
	}
	return game != nil && enums.NormalizeLaunchMode(game.LaunchMode) == enums.LaunchModeAdmin
}

func ShouldUseCompatibility(game *models.Game, opts LaunchOptions) bool {
	if opts.UseCompatibility != nil {
		return *opts.UseCompatibility
	}
	if opts.LaunchMode != nil {
		return enums.NormalizeLaunchMode(enums.LaunchMode(*opts.LaunchMode)) == enums.LaunchModeCompatibility
	}
	if opts.WineRunner != nil {
		return strings.TrimSpace(*opts.WineRunner) != ""
	}
	return game != nil && enums.NormalizeLaunchMode(game.LaunchMode) == enums.LaunchModeCompatibility
}

func SupportsSteamLaunch(game *models.Game, opts LaunchOptions) bool {
	return ShouldUseSteamLaunch(game, opts) && supportsPlatformSteamLaunch(game)
}

func EffectiveBool(option *bool, fallback bool) bool {
	if option != nil {
		return *option
	}
	return fallback
}

func EffectiveString(option *string, fallback string) string {
	if option != nil {
		return strings.TrimSpace(*option)
	}
	return strings.TrimSpace(fallback)
}

func parseWineArgs(args string) []string {
	args = strings.TrimSpace(args)
	if args == "" {
		return nil
	}
	return strings.Fields(args)
}

func parseWineCommandOptions(args string) ([]string, []string) {
	fields := parseWineArgs(args)
	if len(fields) == 0 {
		return nil, nil
	}

	env := make([]string, 0)
	commandArgs := make([]string, 0, len(fields))
	allowEnvPrefix := true
	for _, field := range fields {
		if field == "%command%" {
			allowEnvPrefix = false
			continue
		}
		if allowEnvPrefix && isWineEnvAssignment(field) {
			env = append(env, field)
			continue
		}
		allowEnvPrefix = false
		commandArgs = append(commandArgs, field)
	}
	return env, commandArgs
}

func isWineEnvAssignment(value string) bool {
	equalsIndex := strings.IndexByte(value, '=')
	if equalsIndex <= 0 {
		return false
	}
	name := value[:equalsIndex]
	for index, char := range name {
		if char == '_' || ('A' <= char && char <= 'Z') || ('a' <= char && char <= 'z') {
			continue
		}
		if index > 0 && '0' <= char && char <= '9' {
			continue
		}
		return false
	}
	return true
}

// EffectiveProcessDetectionDir returns the configured game root when it is a
// valid parent of the launch directory. The launch directory remains the safe
// fallback for stale or unrelated game_directory values.
func EffectiveProcessDetectionDir(gameDirectory string, launchDirectory string) string {
	fallback := strings.TrimSpace(launchDirectory)
	configured := strings.TrimSpace(gameDirectory)
	if configured == "" {
		return fallback
	}

	configuredAbs, err := filepath.Abs(filepath.Clean(configured))
	if err != nil {
		return fallback
	}
	info, err := os.Stat(configuredAbs)
	if err != nil || !info.IsDir() {
		return fallback
	}

	if fallback == "" {
		return configuredAbs
	}
	fallbackAbs, err := filepath.Abs(filepath.Clean(fallback))
	if err != nil {
		return fallback
	}
	relative, err := filepath.Rel(configuredAbs, fallbackAbs)
	if err != nil || filepath.IsAbs(relative) || relative == ".." ||
		strings.HasPrefix(relative, ".."+string(os.PathSeparator)) {
		return fallback
	}

	return configuredAbs
}

func BuildMagpiePlan(enabled bool, cfg *appconf.AppConfig) *MagpiePlan {
	magpiePath := ""
	if cfg != nil {
		magpiePath = strings.TrimSpace(cfg.MagpiePath)
	}
	if magpiePath == "" {
		return &MagpiePlan{Enabled: enabled}
	}
	return &MagpiePlan{
		Enabled: enabled,
		File:    magpiePath,
		Args:    []string{"-t"},
		Dir:     filepath.Dir(magpiePath),
	}
}

func BuildLocaleEmulatorPlan(enabled bool, cfg *appconf.AppConfig, targetPath string, launchDir string) *LocaleEmulatorPlan {
	lePath := ""
	if cfg != nil {
		lePath = strings.TrimSpace(cfg.LocaleEmulatorPath)
	}
	target := strings.TrimSpace(targetPath)
	if lePath == "" {
		return &LocaleEmulatorPlan{Enabled: enabled, Target: target, Dir: launchDir}
	}
	var args []string
	if target != "" {
		args = []string{target}
	}
	return &LocaleEmulatorPlan{
		Enabled: enabled,
		File:    lePath,
		Args:    args,
		Dir:     launchDir,
		Target:  target,
	}
}

func buildStagedWindowsPlan(file string, args []string, dir string, displayName string, useMagpie bool, runAsAdmin bool) LaunchPlan {
	if strings.TrimSpace(displayName) == "" {
		displayName = filepath.Base(file)
	}
	return LaunchPlan{
		Strategy:      "native",
		File:          file,
		Args:          args,
		Dir:           dir,
		DetectionDir:  dir,
		DetectionMode: DetectionStaged,
		DisplayName:   displayName,
		Magpie:        useMagpie,
		RunAsAdmin:    runAsAdmin,
		ActiveTrack: ActiveTrack{
			Kind: ActiveTrackDefault,
		},
	}
}
