package service

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"

	"lunabox/backend/applog"
	"lunabox/backend/common/hooks"
	"lunabox/backend/models"
	launcherpkg "lunabox/backend/service/launcher"
)

// 启动流程的插件拦截器（launch/prepare、launch/plan）与运行通知（game/running）。
// 拦截器的超时由各插件注册时声明，这里不再套总超时：需要等用户选择的拦截器（如 Steam 账号选择）可能要等很久，
// 界面侧 StartGame 本来就在后台执行，并显示“启动中”。

const defaultPluginCancelReason = "启动被插件取消"

func interceptCancelReason(outcome hooks.InterceptOutcome) string {
	if reason := strings.TrimSpace(outcome.Reason); reason != "" {
		return reason
	}
	return defaultPluginCancelReason
}

// interceptLaunchPrepare 在解析启动方式之前调用 launch/prepare，返回插件改写后的启动选项。
func (s *StartService) interceptLaunchPrepare(bus hooks.Bus, game models.Game, options launcherpkg.LaunchOptions) (launcherpkg.LaunchOptions, bool, string) {
	raw, err := bus.Intercept(s.ctx, hooks.EventLaunchPrepare, hooks.LaunchPreparePayload{
		Game:    game,
		Options: toHookLaunchOptions(options),
	})
	if err != nil || len(raw) == 0 {
		if err != nil {
			applog.LogWarningf(s.ctx, "launch/prepare interceptors failed: %v", err)
		}
		return options, false, ""
	}
	var res hooks.LaunchPreparePayload
	if err := json.Unmarshal(raw, &res); err != nil {
		applog.LogWarningf(s.ctx, "launch/prepare returned an invalid payload: %v", err)
		return options, false, ""
	}
	if res.Cancel {
		return options, true, interceptCancelReason(res.InterceptOutcome)
	}
	return fromHookLaunchOptions(res.Options), false, ""
}

// interceptLaunchPlan 在启动计划生成之后、启动进程之前调用 launch/plan，把插件改写的字段写回 plan。
func (s *StartService) interceptLaunchPlan(bus hooks.Bus, game models.Game, plan *launcherpkg.LaunchPlan) (bool, string) {
	raw, err := bus.Intercept(s.ctx, hooks.EventLaunchPlan, hooks.LaunchPlanPayload{
		Game: game,
		Plan: toHookLaunchPlan(*plan),
	})
	if err != nil || len(raw) == 0 {
		if err != nil {
			applog.LogWarningf(s.ctx, "launch/plan interceptors failed: %v", err)
		}
		return false, ""
	}
	var res hooks.LaunchPlanPayload
	if err := json.Unmarshal(raw, &res); err != nil {
		applog.LogWarningf(s.ctx, "launch/plan returned an invalid payload: %v", err)
		return false, ""
	}
	if res.Cancel {
		return true, interceptCancelReason(res.InterceptOutcome)
	}
	applyHookLaunchPlan(plan, res.Plan)
	return false, ""
}

func (s *StartService) emitGameRunning(session *activePlaySession, pid uint32, processName, reason string) {
	bus := hooks.SafeBus(s.hookBus)
	if !bus.HasListeners(hooks.EventGameRunning) {
		return
	}
	bus.Emit(hooks.EventGameRunning, hooks.GameRunningPayload{
		Game:        session.game,
		SessionID:   session.sessionID,
		PID:         pid,
		ProcessName: processName,
		Reason:      reason,
	})
}

func toHookLaunchOptions(o launcherpkg.LaunchOptions) hooks.LaunchOptions {
	return hooks.LaunchOptions{
		LaunchMode:        o.LaunchMode,
		UseLocaleEmulator: o.UseLocaleEmulator,
		UseMagpie:         o.UseMagpie,
		RunAsAdmin:        o.RunAsAdmin,
		WineRunner:        o.WineRunner,
		WineArgs:          o.WineArgs,
		WinePrefix:        o.WinePrefix,
		UseSteam:          o.UseSteam,
		UseCompatibility:  o.UseCompatibility,
	}
}

func fromHookLaunchOptions(o hooks.LaunchOptions) launcherpkg.LaunchOptions {
	return launcherpkg.LaunchOptions{
		LaunchMode:        o.LaunchMode,
		UseLocaleEmulator: o.UseLocaleEmulator,
		UseMagpie:         o.UseMagpie,
		RunAsAdmin:        o.RunAsAdmin,
		WineRunner:        o.WineRunner,
		WineArgs:          o.WineArgs,
		WinePrefix:        o.WinePrefix,
		UseSteam:          o.UseSteam,
		UseCompatibility:  o.UseCompatibility,
	}
}

func toHookLaunchPlan(p launcherpkg.LaunchPlan) hooks.LaunchPlan {
	env := make(map[string]string, len(p.Env))
	for _, kv := range p.Env {
		k, v, _ := strings.Cut(kv, "=")
		if k != "" {
			env[k] = v
		}
	}
	args := p.Args
	if args == nil {
		args = []string{}
	}
	hp := hooks.LaunchPlan{
		Strategy:             p.Strategy,
		Runner:               p.Runner,
		File:                 p.File,
		Args:                 slices.Clone(args),
		Dir:                  p.Dir,
		Env:                  env,
		RunAsAdmin:           p.RunAsAdmin,
		DisplayName:          p.DisplayName,
		DetectionDir:         p.DetectionDir,
		DetectionMode:        p.DetectionMode.String(),
		EnableProcessHandoff: p.EnableProcessHandoff,
		UseMagpie:            p.Magpie,
		ActiveTrack: hooks.LaunchActiveTrack{
			Kind:           string(p.ActiveTrack.Kind),
			BundlePath:     p.ActiveTrack.BundlePath,
			ExecutablePath: p.ActiveTrack.ExecutablePath,
			WinePrefix:     p.ActiveTrack.WinePrefix,
			Bottle:         p.ActiveTrack.Bottle,
		},
		ExitWatch: hooks.LaunchExitWatch{
			Mode:              p.ExitWatch.Mode.String(),
			DetectionDir:      p.ExitWatch.DetectionDir,
			IgnoreRootProcess: p.ExitWatch.IgnoreRootProcess,
		},
	}
	if p.MagpiePlan != nil {
		hp.Magpie = &hooks.LaunchMagpiePlan{
			Enabled: p.MagpiePlan.Enabled,
			File:    p.MagpiePlan.File,
			Args:    slices.Clone(p.MagpiePlan.Args),
			Dir:     p.MagpiePlan.Dir,
		}
	} else if p.Magpie {
		hp.Magpie = &hooks.LaunchMagpiePlan{Enabled: true}
	}
	if p.SteamPlan != nil {
		hp.Steam = &hooks.LaunchSteamPlan{
			Enabled:       p.SteamPlan.Enabled,
			File:          p.SteamPlan.File,
			Args:          slices.Clone(p.SteamPlan.Args),
			Dir:           p.SteamPlan.Dir,
			LaunchID:      p.SteamPlan.LaunchID,
			LaunchKind:    p.SteamPlan.LaunchKind,
			UserID:        p.SteamPlan.UserID,
			LaunchOptions: p.SteamPlan.LaunchOptions,
			URL:           p.SteamPlan.URL,
		}
	}
	if p.LocaleEmulatorPlan != nil {
		hp.LocaleEmulator = &hooks.LaunchLocaleEmulatorPlan{
			Enabled: p.LocaleEmulatorPlan.Enabled,
			File:    p.LocaleEmulatorPlan.File,
			Args:    slices.Clone(p.LocaleEmulatorPlan.Args),
			Dir:     p.LocaleEmulatorPlan.Dir,
			Target:  p.LocaleEmulatorPlan.Target,
		}
	}
	return hp
}

// applyHookLaunchPlan 写回插件可改的字段；file 改成空值时保留原值，避免把计划改坏。
// 进程检测与追踪相关字段不写回，避免插件误伤活跃计时与进程退出判定。
func applyHookLaunchPlan(dst *launcherpkg.LaunchPlan, src hooks.LaunchPlan) {
	origFile := dst.File
	origDisplayName := dst.DisplayName
	if file := strings.TrimSpace(src.File); file != "" && file != dst.File {
		dst.File = file
		// 显示名未显式修改时跟随新的启动文件，后面的默认值逻辑会补上
		if strings.TrimSpace(src.DisplayName) == "" || src.DisplayName == origDisplayName {
			dst.DisplayName = ""
		} else {
			dst.DisplayName = strings.TrimSpace(src.DisplayName)
		}
	} else if dn := strings.TrimSpace(src.DisplayName); dn != "" && dn != origDisplayName && origFile == dst.File {
		dst.DisplayName = dn
	}
	dst.Args = slices.Clone(src.Args)
	dst.Dir = src.Dir
	dst.RunAsAdmin = src.RunAsAdmin

	// 兼容通过 use_magpie 或 magpie.enabled 开关 Magpie，以及修改 Magpie 启动命令
	origMagpie := dst.Magpie
	nextMagpie := origMagpie
	if src.Magpie != nil && src.Magpie.Enabled != origMagpie {
		nextMagpie = src.Magpie.Enabled
	} else if src.UseMagpie != origMagpie {
		nextMagpie = src.UseMagpie
	}
	dst.Magpie = nextMagpie
	if src.Magpie != nil {
		if dst.MagpiePlan == nil {
			dst.MagpiePlan = &launcherpkg.MagpiePlan{}
		}
		dst.MagpiePlan.Enabled = nextMagpie
		if f := strings.TrimSpace(src.Magpie.File); f != "" {
			dst.MagpiePlan.File = f
		}
		if src.Magpie.Args != nil {
			dst.MagpiePlan.Args = slices.Clone(src.Magpie.Args)
		}
		if d := strings.TrimSpace(src.Magpie.Dir); d != "" {
			dst.MagpiePlan.Dir = d
		}
	} else if dst.MagpiePlan != nil {
		dst.MagpiePlan.Enabled = nextMagpie
	}

	keys := make([]string, 0, len(src.Env))
	for k := range src.Env {
		if strings.TrimSpace(k) != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	env := make([]string, 0, len(keys))
	for _, k := range keys {
		env = append(env, k+"="+src.Env[k])
	}
	dst.Env = env
}
