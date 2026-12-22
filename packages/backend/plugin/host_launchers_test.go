package plugin

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"lunabox/backend/models"
	"lunabox/backend/service/launcher"
)

func TestLauncherRegistrationAndDisposal(t *testing.T) {
	m := startTestManager(t, map[string]string{
		"first": `export function apply(ctx) {
			ctx.launchers.register({ id: 'a', name: 'First', plan() {} });
		}`,
		"second": `export function apply(ctx) {
			const def = {id: 'b', name: {'en-US': 'Second', 'zh-CN': '第二'},
				description: {'en-US': 'Description', 'zh-CN': '描述'},
				prefixLabel: {'en-US': 'Prefix', 'zh-CN': '前缀'},
				prefixHint: {'en-US': 'Directory', 'zh-CN': '目录'},
				platforms: ['linux'], extensions: ['ROM', '.EXE'],
				supportsArgs: false, supportsPrefix: true, plan() {}};
			const old = ctx.launchers.register(def);
			ctx.launchers.register(def);
			old();
			const dispose = ctx.launchers.register({...def, id: 'temp'});
			dispose(); dispose();
		}`,
	}, []string{"first", "second"})
	var changes atomic.Int32
	unsubscribe := m.UI().SubscribeChanges(func() { changes.Add(1) })
	defer unsubscribe()
	enableTestPlugin(t, m, "second")
	enableTestPlugin(t, m, "first")

	list := m.LaunchRunners("linux")
	if len(list) != 2 || list[0].ID != "plugin:first/a" || list[1].ID != "plugin:second/b" {
		t.Fatalf("ordered runners = %+v", list)
	}
	a, b := list[0], list[1]
	if !a.SupportsArgs || a.SupportsPrefix || a.Tracking != launcher.RunnerTrackingLauncher ||
		!slices.Equal(a.Platforms, []string{"darwin", "linux"}) || !slices.Equal(a.Extensions, []string{".exe", ".bat"}) {
		t.Fatalf("default metadata = %+v", a)
	}
	if b.PluginID != "second" || b.Name != "第二" || b.Description != "描述" || b.PrefixLabel != "前缀" || b.PrefixHint != "目录" ||
		b.SupportsArgs || !b.SupportsPrefix || !slices.Equal(b.Extensions, []string{".rom", ".exe"}) {
		t.Fatalf("registered metadata = %+v", b)
	}
	m.deps.Config.Language = "en-US"
	b = m.LaunchRunners("linux")[1]
	if b.Name != "Second" || b.Description != "Description" || b.PrefixLabel != "Prefix" || b.PrefixHint != "Directory" {
		t.Fatalf("English metadata = %+v", b)
	}
	if _, ok := m.LaunchRunnersRegistry().Resolve("darwin", b.ID); ok || len(m.LaunchRunners("darwin")) != 1 || len(m.LaunchRunners("windows")) != 0 {
		t.Fatal("platform filter ignored")
	}
	if err := m.Reorder([]string{"second", "first"}); err != nil {
		t.Fatal(err)
	}
	if m.LaunchRunners("linux")[0].ID != b.ID {
		t.Fatal("runner order did not follow plugin order")
	}
	before := changes.Load()
	if err := m.Disable("second"); err != nil {
		t.Fatal(err)
	}
	if _, ok := m.LaunchRunnersRegistry().Resolve("linux", b.ID); ok || len(m.LaunchRunners("linux")) != 1 || changes.Load() <= before || before < 5 {
		t.Fatal("expected registration and disposal notifications and removal on unload")
	}
}

func TestLauncherRejectsInvalidDefinitions(t *testing.T) {
	const script = `export function apply(ctx) {
		const def = {id: 'test', name: 'Test', plan() {}};
		const invalid = [
			['id', ''], ['id', 'a/b'], ['id', ' a'], ['id', 'a\tb'], ['id', 1],
			['name', {}], ['name', 3], ['description', ['text']], ['prefixLabel', {en: null}], ['prefixHint', false],
			['platforms', []], ['platforms', [null]], ['platforms', ['linux', 'windows']], ['platforms', ['freebsd']], ['platforms', 'linux'],
			['extensions', 'exe'], ['extensions', [1]], ['supportsArgs', 'yes'], ['supportsPrefix', 1],
			['tracking', 'unknown'], ['plan', {}], ['timeout', '10'], ['timeout', NaN]
		];
		for (const [key, value] of invalid) {
			try { ctx.launchers.register({...def, [key]: value}); }
			catch (err) {
				if (!String(err).includes(key === 'platforms' ? 'platform' : key)) throw err;
				continue;
			}
			throw new Error('accepted invalid ' + key + ': ' + JSON.stringify(value));
		}
	}`
	m := startTestManager(t, map[string]string{"invalid": script}, []string{"invalid"})
	enableTestPlugin(t, m, "invalid")
	if got := m.LaunchRunners("linux"); len(got) != 0 {
		t.Fatalf("registered invalid runners: %v", got)
	}
}

func TestPluginRunnerPlan(t *testing.T) {
	const script = `export function apply(ctx) {
		ctx.launchers.register({
			id: 'wine', name: 'Test', extensions: ['ROM'], tracking: 'wine',
			async plan({game, options}) {
				await new Promise(resolve => setTimeout(resolve, 5));
				return {file: '/runner', args: [game.path, options.wine_args], env: {Z: 'last', A: 'first'},
					dir: game.game_directory, displayName: 'Plugin game'};
			}
		});
		ctx.launchers.register({id: 'tree', name: 'Tree', tracking: 'process-tree', timeout: 1e15,
			plan() { return {file: 'run', display_name: 'Tree game'}; }});
		ctx.launchers.register({id: 'default', name: 'Default', extensions: [],
			plan() { return {file: 'run'}; }});
	}`
	m := startTestManager(t, map[string]string{"plans": script}, []string{"plans"})
	enableTestPlugin(t, m, "plans")
	dir := t.TempDir()
	game := &models.Game{Path: filepath.Join(dir, "bin", "game.ROM"), GameDirectory: dir, WinePrefix: "saved",
		LaunchMode: "compatibility", WineRunner: "plugin:plans/wine"}
	args, prefix := "--verbose", "override"
	opts := launcher.LaunchOptions{WineArgs: &args, WinePrefix: &prefix}
	r, ok := m.LaunchRunnersRegistry().Resolve("linux", game.WineRunner)
	if !ok {
		t.Fatal("missing registered runner")
	}
	strategy := r.Strategy(game.WineRunner, nil)
	if runtime.GOOS == "darwin" || runtime.GOOS == "linux" {
		var err error
		strategy, err = launcher.SelectLauncherStrategyWithRunners(game, opts, nil, m.LaunchRunnersRegistry())
		if err != nil {
			t.Fatal(err)
		}
	}
	plan, err := strategy.Plan(t.Context(), game, opts)
	if err != nil {
		t.Fatal(err)
	}
	if plan.File != "/runner" || !slices.Equal(plan.Args, []string{game.Path, args}) || !slices.Equal(plan.Env, []string{"A=first", "Z=last"}) ||
		plan.Dir != dir || plan.DisplayName != "Plugin game" || plan.DetectionDir != dir || plan.DetectionMode != launcher.DetectionLauncherOnly ||
		plan.ActiveTrack.Kind != launcher.ActiveTrackWineRootPID || plan.ActiveTrack.ExecutablePath != game.Path || plan.ActiveTrack.WinePrefix != prefix {
		t.Fatalf("async plan = %+v", plan)
	}

	for _, tc := range []struct {
		id, name string
		track    string
		timeout  time.Duration
	}{
		{"tree", "Tree game", string(launcher.ActiveTrackProcessTree), maxInterceptTimeout},
		{"default", "game.ROM", string(launcher.ActiveTrackLauncherPID), 10 * time.Second},
	} {
		r, ok := m.LaunchRunnersRegistry().Resolve("darwin", "plugin:plans/"+tc.id)
		if !ok {
			t.Fatalf("missing runner %s", tc.id)
		}
		plan, err := r.Strategy(r.Meta().ID, nil).Plan(t.Context(), game, opts)
		if err != nil || plan.Dir != filepath.Dir(game.Path) || plan.DetectionDir != dir || plan.DisplayName != tc.name ||
			string(plan.ActiveTrack.Kind) != tc.track || r.(*pluginCompatibilityRunner).timeout != tc.timeout {
			t.Errorf("%s plan = %+v, error = %v", tc.id, plan, err)
		}
	}
}

func TestPluginRunnerPlanErrors(t *testing.T) {
	for _, tc := range []struct{ name, body, message string }{
		{"reason", "return {cancel:true, reason:'cancelled'}", "cancelled"},
		{"cancel", "return {cancel:true}", "启动被插件取消"},
		{"empty", "return {file:'  '}", "可执行文件路径为空"},
		{"rejected", "throw new Error('plan failed')", "plan failed"},
		{"timeout", "return new Promise(() => {})", "context deadline exceeded"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			script := fmt.Sprintf("export function apply(ctx) {ctx.launchers.register({id:'r', name:'R', timeout:100, async plan(){%s}})}", tc.body)
			m := startTestManager(t, map[string]string{"plans": script}, []string{"plans"})
			enableTestPlugin(t, m, "plans")
			r, ok := m.LaunchRunnersRegistry().Resolve("linux", "plugin:plans/r")
			if !ok {
				t.Fatal("missing runner")
			}
			_, err := r.Strategy(r.Meta().ID, nil).Plan(t.Context(), &models.Game{}, launcher.LaunchOptions{})
			if err == nil || !strings.Contains(err.Error(), tc.message) {
				t.Fatalf("plan error = %v, want %q", err, tc.message)
			}
		})
	}
}

func TestUnloadCancelsPendingRunnerPlan(t *testing.T) {
	const script = `export function apply(ctx) {
		ctx.launchers.register({id: 'pending', name: 'Pending', async plan() {
			ctx.storage.set('started', true);
			await new Promise(() => {});
		}});
	}`
	m := startTestManager(t, map[string]string{"plans": script}, []string{"plans"})
	enableTestPlugin(t, m, "plans")
	r, ok := m.LaunchRunnersRegistry().Resolve("linux", "plugin:plans/pending")
	if !ok {
		t.Fatal("missing runner")
	}
	done := make(chan error, 1)
	go func() {
		_, err := r.Strategy(r.Meta().ID, nil).Plan(t.Context(), &models.Game{}, launcher.LaunchOptions{})
		done <- err
	}()
	waitStorage(t, m, "plans", "started")
	if err := m.Disable("plans"); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("plan error = %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("pending plan survived unload")
	}
}

func TestLaunchModeRegistrationAndDisposal(t *testing.T) {
	m := startTestManager(t, map[string]string{
		"first": `export function apply(ctx) {
			ctx.launchers.registerMode({ id: 'a', name: 'First Mode', plan() { return { file: '/bin/a' }; } });
		}`,
		"second": `export function apply(ctx) {
			const def = {
				id: 'cloud',
				name: {'en-US': 'Cloud Stream', 'zh-CN': '云游戏启动'},
				description: {'en-US': 'Stream in cloud', 'zh-CN': '通过云端串流启动'},
				icon: 'cloud-outline',
				platforms: ['windows', 'darwin'],
				requiresPath: false,
				tracking: 'process-tree',
				when(game) { return game.source_id === '123'; },
				plan() { return { file: '/bin/cloud' }; },
			};
			const old = ctx.launchers.registerMode(def);
			ctx.launchers.registerMode(def);
			old();
			const dispose = ctx.launchers.registerMode({...def, id: 'temp'});
			dispose(); dispose();
		}`,
	}, []string{"first", "second"})
	var changes atomic.Int32
	unsubscribe := m.UI().SubscribeChanges(func() { changes.Add(1) })
	defer unsubscribe()
	enableTestPlugin(t, m, "second")
	enableTestPlugin(t, m, "first")

	list := m.LaunchModes("darwin")
	if len(list) != 2 || list[0].ID != "plugin:first/a" || list[1].ID != "plugin:second/cloud" {
		t.Fatalf("ordered modes = %+v", list)
	}
	a, b := list[0], list[1]
	if !a.RequiresPath || a.HasWhen || a.Tracking != launcher.RunnerTrackingLauncher ||
		!slices.Equal(a.Platforms, []string{"windows", "darwin", "linux"}) {
		t.Fatalf("default mode metadata = %+v", a)
	}
	if b.PluginID != "second" || b.Name != "云游戏启动" || b.Description != "通过云端串流启动" ||
		b.Icon != "cloud-outline" || b.RequiresPath || !b.HasWhen || b.Tracking != launcher.RunnerTrackingProcessTree {
		t.Fatalf("registered mode metadata = %+v", b)
	}
	m.deps.Config.Language = "en-US"
	b = m.LaunchModes("windows")[1]
	if b.Name != "Cloud Stream" || b.Description != "Stream in cloud" {
		t.Fatalf("English mode metadata = %+v", b)
	}
	if len(m.LaunchModes("linux")) != 1 {
		t.Fatalf("platform filter ignored: %+v", m.LaunchModes("linux"))
	}
	if !m.CheckLaunchModeWhen(b.ID, models.Game{SourceID: "123"}) {
		t.Fatal("expected when(game) to return true")
	}
	if m.CheckLaunchModeWhen(b.ID, models.Game{SourceID: "999"}) {
		t.Fatal("expected when(game) to return false")
	}
	if !m.CheckLaunchModeWhen(a.ID, models.Game{}) {
		t.Fatal("expected mode without when to return true")
	}
	if err := m.Reorder([]string{"second", "first"}); err != nil {
		t.Fatal(err)
	}
	if m.LaunchModes("darwin")[0].ID != b.ID {
		t.Fatal("launch mode order did not follow plugin order")
	}
	before := changes.Load()
	if err := m.Disable("second"); err != nil {
		t.Fatal(err)
	}
	if len(m.LaunchModes("darwin")) != 1 || changes.Load() <= before {
		t.Fatal("expected disposal and removal on disable")
	}
}

func TestLaunchModeRejectsInvalidDefinitions(t *testing.T) {
	const script = `export function apply(ctx) {
		const def = {id: 'test', name: 'Test', plan() {}};
		const invalid = [
			['id', ''], ['id', 'a/b'], ['id', ' a'], ['id', 1],
			['name', {}], ['name', 3], ['description', ['text']], ['icon', 123],
			['platforms', []], ['platforms', ['freebsd']], ['platforms', 'windows'],
			['requiresPath', 'no'], ['tracking', 'unknown'], ['when', 'yes'],
			['plan', {}], ['timeout', '10'], ['timeout', NaN]
		];
		for (const [key, value] of invalid) {
			try { ctx.launchers.registerMode({...def, [key]: value}); }
			catch (err) {
				if (!String(err).includes(key === 'platforms' ? 'platform' : key)) throw err;
				continue;
			}
			throw new Error('accepted invalid ' + key + ': ' + JSON.stringify(value));
		}
	}`
	m := startTestManager(t, map[string]string{"invalid": script}, []string{"invalid"})
	enableTestPlugin(t, m, "invalid")
	if got := m.LaunchModes("darwin"); len(got) != 0 {
		t.Fatalf("registered invalid launch modes: %v", got)
	}
}

func TestPluginLaunchModeStrategyAndPlan(t *testing.T) {
	const script = `export function apply(ctx) {
		ctx.launchers.registerMode({
			id: 'cloud',
			name: 'Cloud',
			requiresPath: false,
			tracking: 'process-tree',
			async plan({game, options}) {
				return {
					file: '/usr/bin/cloud-client',
					args: ['--game', game.id, options.launch_mode || 'saved'],
					env: {TOKEN: 'abc'},
					displayName: 'Cloud ' + game.name,
					runAsAdmin: true,
					useMagpie: true,
				};
			}
		});
	}`
	m := startTestManager(t, map[string]string{"modes": script}, []string{"modes"})
	enableTestPlugin(t, m, "modes")

	game := &models.Game{ID: "g1", Name: "Sky", LaunchMode: "plugin:modes/cloud"}
	strategy, err := launcher.SelectLauncherStrategyWithRunners(game, launcher.LaunchOptions{}, nil, m.LaunchRunnersRegistry())
	if err != nil {
		t.Fatalf("select persisted plugin mode: %v", err)
	}
	plan, err := strategy.Plan(t.Context(), game, launcher.LaunchOptions{})
	if err != nil {
		t.Fatalf("plan persisted plugin mode: %v", err)
	}
	if plan.Strategy != "plugin" || plan.Runner != "plugin:modes/cloud" ||
		plan.File != "/usr/bin/cloud-client" || !slices.Equal(plan.Args, []string{"--game", "g1", "saved"}) ||
		!slices.Equal(plan.Env, []string{"TOKEN=abc"}) || plan.DisplayName != "Cloud Sky" ||
		!plan.RunAsAdmin || !plan.Magpie || plan.ActiveTrack.Kind != launcher.ActiveTrackProcessTree {
		t.Fatalf("unexpected launch plan: %+v", plan)
	}

	// Temporary override from normal game to plugin mode
	overrideMode := "plugin:modes/cloud"
	normalGame := &models.Game{ID: "g2", Name: "Moon", LaunchMode: "steam"}
	strategy, err = launcher.SelectLauncherStrategyWithRunners(normalGame, launcher.LaunchOptions{LaunchMode: &overrideMode}, nil, m.LaunchRunnersRegistry())
	if err != nil {
		t.Fatalf("select temporary plugin mode: %v", err)
	}
	plan, err = strategy.Plan(t.Context(), normalGame, launcher.LaunchOptions{LaunchMode: &overrideMode})
	if err != nil || !slices.Equal(plan.Args, []string{"--game", "g2", overrideMode}) {
		t.Fatalf("temporary plugin plan = %+v, err = %v", plan, err)
	}

	// Missing plugin launch mode returns an explicit StrategyError
	missing := &models.Game{ID: "g3", LaunchMode: "plugin:missing/cloud"}
	_, err = launcher.SelectLauncherStrategyWithRunners(missing, launcher.LaunchOptions{}, nil, m.LaunchRunnersRegistry())
	if err == nil || !strings.Contains(err.Error(), "插件启动方式") {
		t.Fatalf("expected missing plugin mode error, got %v", err)
	}
}
