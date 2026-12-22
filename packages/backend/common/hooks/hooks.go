// Package hooks 定义插件事件与钩子总线接口。
// 后端业务 service 只依赖本包，不依赖 plugin 包；未加载插件时注入 Nop。
package hooks

import (
	"context"
	"encoding/json"

	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/utils/metadata"
)

// 事件名常量（apiVersion 1）。
const (
	EventAppReady             = "app/ready"
	EventGameAdded            = "game/added"
	EventGameUpdated          = "game/updated"
	EventGameDeleted          = "game/deleted"
	EventGameBeforeLaunch     = "game/before-launch"
	EventGameLaunched         = "game/launched"
	EventGameRunning          = "game/running"
	EventSessionEnded         = "session/ended"
	EventMetadataBeforeSearch = "metadata/before-search"
	EventMetadataAfterFetch   = "metadata/after-fetch"

	// 启动拦截器（Intercept）：可以修改启动选项或启动计划，也可以取消启动。
	EventLaunchPrepare = "launch/prepare"
	EventLaunchPlan    = "launch/plan"
)

// GameDeletedPayload 是 game/deleted 事件的负载。
type GameDeletedPayload struct {
	ID string `json:"id"`
}

// LaunchOptions 是 launch/prepare 拦截器看到的启动选项；nil 表示沿用游戏自身的配置。
type LaunchOptions struct {
	LaunchMode        *string `json:"launch_mode"`
	UseLocaleEmulator *bool   `json:"use_locale_emulator"`
	UseMagpie         *bool   `json:"use_magpie"`
	RunAsAdmin        *bool   `json:"run_as_admin"`
	WineRunner        *string `json:"wine_runner"`
	WineArgs          *string `json:"wine_args"`
	WinePrefix        *string `json:"wine_prefix"`
	UseSteam          *bool   `json:"use_steam"`
	UseCompatibility  *bool   `json:"use_compatibility"`
}

// LaunchActiveTrack 描述游戏活跃时长追踪策略（只读）。
type LaunchActiveTrack struct {
	Kind           string `json:"kind"`
	BundlePath     string `json:"bundle_path,omitempty"`
	ExecutablePath string `json:"executable_path,omitempty"`
	WinePrefix     string `json:"wine_prefix,omitempty"`
	Bottle         string `json:"bottle,omitempty"`
}

// LaunchExitWatch 描述进程退出监控策略（只读）。
type LaunchExitWatch struct {
	Mode              string `json:"mode"`
	DetectionDir      string `json:"detection_dir,omitempty"`
	IgnoreRootProcess bool   `json:"ignore_root_process,omitempty"`
}

// LaunchMagpiePlan 描述 Magpie 伴随启动计划。
type LaunchMagpiePlan struct {
	Enabled bool     `json:"enabled"`
	File    string   `json:"file,omitempty"`
	Args    []string `json:"args,omitempty"`
	Dir     string   `json:"dir,omitempty"`
}

// LaunchSteamPlan 描述 Steam 启动计划的完整元数据（只读，实际进程命令在顶层 file/args/dir）。
type LaunchSteamPlan struct {
	Enabled       bool     `json:"enabled"`
	File          string   `json:"file,omitempty"`
	Args          []string `json:"args,omitempty"`
	Dir           string   `json:"dir,omitempty"`
	LaunchID      string   `json:"launch_id,omitempty"`
	LaunchKind    string   `json:"launch_kind,omitempty"`
	UserID        string   `json:"user_id,omitempty"`
	LaunchOptions string   `json:"launch_options,omitempty"`
	URL           string   `json:"url,omitempty"`
}

// LaunchLocaleEmulatorPlan 描述 Locale Emulator 启动计划（只读，启用时顶层 file/args/dir 指向 LEProc）。
type LaunchLocaleEmulatorPlan struct {
	Enabled bool     `json:"enabled"`
	File    string   `json:"file,omitempty"`
	Args    []string `json:"args,omitempty"`
	Dir     string   `json:"dir,omitempty"`
	Target  string   `json:"target,omitempty"`
}

// LaunchPlan 是暴露给插件（launch/plan、game/before-launch、ctx.games.getLaunchPlan）的完整启动计划。
// 其中 file / args / dir / env / run_as_admin / display_name / use_magpie / magpie 可在 launch/plan 拦截器中修改，
// 进程检测与追踪相关字段仅供插件读取。
type LaunchPlan struct {
	Strategy             string                    `json:"strategy,omitempty"`
	Runner               string                    `json:"runner,omitempty"`
	File                 string                    `json:"file"`
	Args                 []string                  `json:"args"`
	Dir                  string                    `json:"dir"`
	Env                  map[string]string         `json:"env"` // 追加的环境变量；Windows 经 ShellExecuteEx 启动，不生效
	RunAsAdmin           bool                      `json:"run_as_admin"`
	DisplayName          string                    `json:"display_name,omitempty"`
	DetectionDir         string                    `json:"detection_dir,omitempty"`
	DetectionMode        string                    `json:"detection_mode,omitempty"`
	ActiveTrack          LaunchActiveTrack         `json:"active_track"`
	ExitWatch            LaunchExitWatch           `json:"exit_watch"`
	EnableProcessHandoff bool                      `json:"enable_process_handoff,omitempty"`
	UseMagpie            bool                      `json:"use_magpie"`
	Magpie               *LaunchMagpiePlan         `json:"magpie,omitempty"`
	Steam                *LaunchSteamPlan          `json:"steam,omitempty"`
	LocaleEmulator       *LaunchLocaleEmulatorPlan `json:"locale_emulator,omitempty"`
}

// InterceptOutcome 是拦截器合并结果里的取消标记。
type InterceptOutcome struct {
	Cancel bool   `json:"cancel,omitempty"`
	Reason string `json:"reason,omitempty"`
}

// LaunchPreparePayload 是 launch/prepare 拦截器的载荷（game 只读）。
type LaunchPreparePayload struct {
	Game    models.Game   `json:"game"`
	Options LaunchOptions `json:"options"`
	InterceptOutcome
}

// LaunchPlanPayload 是 launch/plan 拦截器的载荷（game 只读）。
type LaunchPlanPayload struct {
	Game models.Game `json:"game"`
	Plan LaunchPlan  `json:"plan"`
	InterceptOutcome
}

// GameBeforeLaunchPayload 是 game/before-launch 事件的负载：拦截器都已执行，进程即将启动。
type GameBeforeLaunchPayload struct {
	Game models.Game `json:"game"`
	Plan LaunchPlan  `json:"plan"`
}

// GameLaunchedPayload 是 game/launched 事件的负载。
type GameLaunchedPayload struct {
	Game      models.Game `json:"game"`
	SessionID string      `json:"sessionId"`
}

// GameRunningPayload 是 game/running 事件的负载：识别到实际运行的游戏进程（或进程交接到新进程）。
type GameRunningPayload struct {
	Game        models.Game `json:"game"`
	SessionID   string      `json:"sessionId"`
	PID         uint32      `json:"pid"`
	ProcessName string      `json:"processName"`
	Reason      string      `json:"reason"`
}

// SessionEndedPayload 是 session/ended 事件的负载。
type SessionEndedPayload struct {
	GameID    string `json:"gameId"`
	SessionID string `json:"sessionId"`
	Duration  int    `json:"duration"`
}

// MetadataBeforeSearchPayload 是 metadata/before-search waterfall 钩子的入参和出参。
type MetadataBeforeSearchPayload struct {
	Name   string           `json:"name"`
	Source enums.SourceType `json:"source"`
}

// MetadataAfterFetchPayload 是 metadata/after-fetch waterfall 钩子的入参。
type MetadataAfterFetchPayload struct {
	Source enums.SourceType        `json:"source"`
	Result metadata.MetadataResult `json:"result"`
}

// Bus 是插件事件与钩子派发总线。
// 实现必须满足：无监听者时 HasListeners 返回 false，避免热路径上做 JSON 序列化。
type Bus interface {
	// HasListeners 报告指定事件当前是否有至少一个监听者。
	HasListeners(event string) bool
	// Emit 异步依次投递给监听者，不等返回值，不阻塞调用方。
	Emit(event string, payload any)
	// Waterfall 按顺序调用监听者，每个监听者收到上一个的 JSON 返回值（返回 undefined 表示不改）。
	// 出错或超时跳过该监听者，沿用上一个值。返回最终的 JSON 字节。
	Waterfall(ctx context.Context, event string, initial any) (json.RawMessage, error)
	// Bail 按顺序调用监听者，第一个返回非 undefined 的结果生效；出错或超时视为 undefined。
	// matched 为 false 表示没有监听者给出有效返回值。
	Bail(ctx context.Context, event string, payload any) (result json.RawMessage, matched bool, err error)
	// Intercept 按顺序调用拦截器：返回 undefined 表示不改，返回对象则深合并进当前载荷（数组整体替换）；
	// 合并后 cancel 为 true 时立即停止。每个拦截器按注册时声明的 timeout 单独计时（默认 3 秒），
	// 出错或超时跳过该拦截器。返回最终载荷的 JSON；没有拦截器时返回 nil。
	Intercept(ctx context.Context, event string, payload any) (json.RawMessage, error)
}

// Nop 是无插件时使用的空实现，全部调用零开销返回。
var Nop Bus = nopBus{}

type nopBus struct{}

func (nopBus) HasListeners(string) bool                                        { return false }
func (nopBus) Emit(string, any)                                                {}
func (nopBus) Waterfall(context.Context, string, any) (json.RawMessage, error) { return nil, nil }
func (nopBus) Bail(context.Context, string, any) (json.RawMessage, bool, error) {
	return nil, false, nil
}
func (nopBus) Intercept(context.Context, string, any) (json.RawMessage, error) { return nil, nil }

// SafeBus 把 nil Bus 规范为 Nop，方便 service 直接使用。
func SafeBus(b Bus) Bus {
	if b == nil {
		return Nop
	}
	return b
}
