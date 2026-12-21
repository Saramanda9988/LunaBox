package service

import (
	"context"
	"encoding/json"
	"testing"

	"lunabox/backend/common/hooks"
	"lunabox/backend/models"
	launcherpkg "lunabox/backend/service/launcher"
)

// fakeInterceptBus 只实现 Intercept：把 respond 的结果深合并进载荷，模拟插件拦截器。
type fakeInterceptBus struct {
	hooks.Bus
	respond func(event string, payload map[string]any) map[string]any
}

func (b fakeInterceptBus) Intercept(_ context.Context, event string, payload any) (json.RawMessage, error) {
	raw, _ := json.Marshal(payload)
	var cur map[string]any
	_ = json.Unmarshal(raw, &cur)
	for k, v := range b.respond(event, cur) {
		if pv, ok := v.(map[string]any); ok {
			if dv, ok := cur[k].(map[string]any); ok {
				for kk, vv := range pv {
					dv[kk] = vv
				}
				continue
			}
		}
		cur[k] = v
	}
	return json.Marshal(cur)
}

func TestInterceptLaunchPlanAppliesPatch(t *testing.T) {
	s := &StartService{ctx: context.Background()}
	plan := launcherpkg.LaunchPlan{
		File:         "C:/Steam/steam.exe",
		Args:         []string{"-silent", "steam://rungameid/1"},
		Dir:          "C:/Steam",
		DisplayName:  "steam.exe",
		DetectionDir: "D:/Games/X",
	}
	bus := fakeInterceptBus{respond: func(event string, payload map[string]any) map[string]any {
		if event != hooks.EventLaunchPlan {
			t.Fatalf("unexpected event %s", event)
		}
		return map[string]any{"plan": map[string]any{
			"file": "C:/Tools/switcher.exe",
			"args": []any{"--account", "alice"},
			"env":  map[string]any{"B": "2", "A": "1"},
		}}
	}}
	cancelled, _ := s.interceptLaunchPlan(bus, models.Game{ID: "g"}, &plan)
	if cancelled {
		t.Fatal("unexpected cancel")
	}
	if plan.File != "C:/Tools/switcher.exe" || plan.DisplayName != "" {
		t.Fatalf("file/display name: %+v", plan)
	}
	if len(plan.Args) != 2 || plan.Args[1] != "alice" || plan.Dir != "C:/Steam" {
		t.Fatalf("args/dir: %+v", plan)
	}
	if len(plan.Env) != 2 || plan.Env[0] != "A=1" || plan.Env[1] != "B=2" {
		t.Fatalf("env: %v", plan.Env)
	}
	if plan.DetectionDir != "D:/Games/X" {
		t.Fatalf("detection fields must stay untouched: %+v", plan)
	}
}

func TestInterceptLaunchCancelReasons(t *testing.T) {
	s := &StartService{ctx: context.Background()}
	plan := launcherpkg.LaunchPlan{File: "a.exe"}
	bus := fakeInterceptBus{respond: func(string, map[string]any) map[string]any {
		return map[string]any{"cancel": true}
	}}
	if cancelled, reason := s.interceptLaunchPlan(bus, models.Game{}, &plan); !cancelled || reason != defaultPluginCancelReason {
		t.Fatalf("cancel without reason: %v %q", cancelled, reason)
	}

	yes := true
	bus = fakeInterceptBus{respond: func(_ string, p map[string]any) map[string]any {
		return map[string]any{"options": map[string]any{"use_steam": false, "run_as_admin": nil}}
	}}
	opts, cancelled, _ := s.interceptLaunchPrepare(bus, models.Game{}, launcherpkg.LaunchOptions{UseSteam: &yes, RunAsAdmin: &yes})
	if cancelled || opts.UseSteam == nil || *opts.UseSteam || opts.RunAsAdmin != nil {
		t.Fatalf("prepare options not applied: %+v", opts)
	}
}

func TestToHookLaunchPlanExposesSteamMagpieLEAndAppliesMagpiePatch(t *testing.T) {
	s := &StartService{ctx: context.Background()}
	plan := launcherpkg.LaunchPlan{
		Strategy:             "locale_emulator",
		Runner:               "",
		File:                 `C:\Tools\LEProc.exe`,
		Args:                 []string{`D:\Games\Demo\game.exe`},
		Dir:                  `D:\Games\Demo`,
		DisplayName:          "LEProc.exe",
		DetectionDir:         `D:\Games\Demo`,
		DetectionMode:        launcherpkg.DetectionStaged,
		EnableProcessHandoff: true,
		Magpie:               true,
		MagpiePlan: &launcherpkg.MagpiePlan{
			Enabled: true,
			File:    `C:\Tools\Magpie\Magpie.exe`,
			Args:    []string{"-t"},
			Dir:     `C:\Tools\Magpie`,
		},
		SteamPlan: &launcherpkg.SteamPlan{
			Enabled:       true,
			File:          `C:\Steam\steam.exe`,
			Args:          []string{"-silent", "steam://rungameid/42"},
			Dir:           `C:\Steam`,
			LaunchID:      "42",
			LaunchKind:    "shortcut",
			UserID:        "10001",
			LaunchOptions: "--fullscreen",
			URL:           "steam://rungameid/42",
		},
		LocaleEmulatorPlan: &launcherpkg.LocaleEmulatorPlan{
			Enabled: true,
			File:    `C:\Tools\LEProc.exe`,
			Args:    []string{`D:\Games\Demo\game.exe`},
			Dir:     `D:\Games\Demo`,
			Target:  `D:\Games\Demo\game.exe`,
		},
		ActiveTrack: launcherpkg.ActiveTrack{
			Kind:           launcherpkg.ActiveTrackWineRootPID,
			ExecutablePath: `D:\Games\Demo\game.exe`,
			WinePrefix:     "/pfx",
		},
		ExitWatch: launcherpkg.ExitWatch{
			Mode:              launcherpkg.ExitWatchGameProcessPresence,
			DetectionDir:      `D:\Games\Demo`,
			IgnoreRootProcess: true,
		},
	}

	var seen hooks.LaunchPlan
	bus := fakeInterceptBus{respond: func(_ string, payload map[string]any) map[string]any {
		raw, _ := json.Marshal(payload["plan"])
		_ = json.Unmarshal(raw, &seen)
		return map[string]any{
			"plan": map[string]any{
				"detection_dir": `Z:\Hijacked`,
				"magpie": map[string]any{
					"enabled": false,
					"args":    []any{"-t", "--custom"},
				},
			},
		}
	}}

	cancelled, _ := s.interceptLaunchPlan(bus, models.Game{ID: "g1"}, &plan)
	if cancelled {
		t.Fatal("unexpected cancel")
	}
	if seen.Strategy != "locale_emulator" || seen.DisplayName != "LEProc.exe" || seen.DetectionMode != "staged" {
		t.Fatalf("unexpected seen plan metadata: %+v", seen)
	}
	if !seen.UseMagpie || seen.Magpie == nil || !seen.Magpie.Enabled || seen.Magpie.File != `C:\Tools\Magpie\Magpie.exe` {
		t.Fatalf("expected full magpie plan, got %+v", seen.Magpie)
	}
	if seen.Steam == nil || !seen.Steam.Enabled || seen.Steam.LaunchID != "42" || seen.Steam.URL != "steam://rungameid/42" {
		t.Fatalf("expected full steam plan, got %+v", seen.Steam)
	}
	if seen.LocaleEmulator == nil || !seen.LocaleEmulator.Enabled || seen.LocaleEmulator.Target != `D:\Games\Demo\game.exe` {
		t.Fatalf("expected full LE plan, got %+v", seen.LocaleEmulator)
	}
	if seen.ActiveTrack.Kind != string(launcherpkg.ActiveTrackWineRootPID) || seen.ExitWatch.Mode != "game_process_presence" || !seen.EnableProcessHandoff {
		t.Fatalf("expected full tracking fields, got active=%+v exit=%+v handoff=%v", seen.ActiveTrack, seen.ExitWatch, seen.EnableProcessHandoff)
	}
	// 验证插件可以改写 magpie 启动计划，但不能篡改 detection_dir
	if plan.Magpie || plan.MagpiePlan == nil || plan.MagpiePlan.Enabled || len(plan.MagpiePlan.Args) != 2 || plan.MagpiePlan.Args[1] != "--custom" {
		t.Fatalf("magpie patch not applied cleanly: magpie=%v plan=%+v", plan.Magpie, plan.MagpiePlan)
	}
	if plan.DetectionDir != `D:\Games\Demo` {
		t.Fatalf("detection_dir must remain read-only, got %q", plan.DetectionDir)
	}
}
