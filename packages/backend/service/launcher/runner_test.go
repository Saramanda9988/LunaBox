package launcher

import (
	"context"
	"errors"
	"runtime"
	"testing"

	"lunabox/backend/appconf"
	"lunabox/backend/models"
)

type testRunner struct{ RunnerMeta }

func (r *testRunner) Meta() RunnerMeta                                         { return r.RunnerMeta }
func (r *testRunner) Match(id string) bool                                     { return r.ID == id }
func (r *testRunner) Strategy(_ string, _ *appconf.AppConfig) LauncherStrategy { return r }
func (r *testRunner) Plan(_ context.Context, game *models.Game, _ LaunchOptions) (LaunchPlan, error) {
	return LaunchPlan{File: r.ID, Args: []string{game.Path}}, nil
}

type testRunnerRegistry struct{ runner *testRunner }

func (reg testRunnerRegistry) Resolve(_ string, id string) (CompatibilityRunner, bool) {
	if reg.runner.Match(id) {
		return reg.runner, true
	}
	return nil, false
}
func (reg testRunnerRegistry) List(_ string) []RunnerMeta { return []RunnerMeta{reg.runner.Meta()} }

func TestRunnerExtensionMatching(t *testing.T) {
	for _, tc := range []struct {
		extensions []string
		ext        string
		want       bool
	}{
		{nil, ".EXE", true}, {nil, ".bat", true}, {nil, "", false}, {nil, ".rom", false},
		{[]string{".rom"}, ".ROM", true}, {[]string{".ROM"}, ".rom", true}, {[]string{".rom"}, ".exe", false},
	} {
		if got := (RunnerMeta{Extensions: tc.extensions}).SupportsExtension(tc.ext); got != tc.want {
			t.Errorf("extensions %v, input %q: got %v", tc.extensions, tc.ext, got)
		}
	}
}

func TestResolveCompatibilityRunner(t *testing.T) {
	r := &testRunner{RunnerMeta{ID: "custom-game-runner"}}
	reg := testRunnerRegistry{r}
	for _, platform := range []string{"darwin", "linux"} {
		if got, ok := ResolveCompatibilityRunner(platform, r.ID, reg); !ok || got != r {
			t.Errorf("%s: custom runner was not resolved", platform)
		}
	}
	for _, platform := range []string{"windows", "freebsd"} {
		if got, ok := ResolveCompatibilityRunner(platform, r.ID, reg); ok || got != nil {
			t.Errorf("%s resolved an external runner", platform)
		}
	}
	builtins := map[string][]string{"darwin": {"system", "crossover"}, "linux": {"system", "custom", "proton", "proton:ge"}}
	for _, id := range builtins[runtime.GOOS] {
		r.ID = id
		got, ok := ResolveCompatibilityRunner(runtime.GOOS, id, reg)
		if !ok || got == r || !got.Match(id) || got.Meta().PluginID != "" {
			t.Errorf("expected built-in runner for %q, got %T", id, got)
		}
	}
}

func TestSelectCustomCompatibilityStrategy(t *testing.T) {
	if runtime.GOOS != "darwin" && runtime.GOOS != "linux" {
		t.Skip("requires a compatibility launcher")
	}
	r := &testRunner{RunnerMeta{ID: "custom-game-runner", Extensions: []string{".rom"}}}
	game := &models.Game{Path: "game.ROM", WineRunner: r.ID, LaunchMode: "compatibility"}
	reg := testRunnerRegistry{r}
	strategy, err := SelectLauncherStrategyWithRunners(game, LaunchOptions{}, nil, reg)
	if err != nil {
		t.Fatal(err)
	}
	plan, err := strategy.Plan(t.Context(), game, LaunchOptions{})
	if err != nil || plan.File != r.ID || len(plan.Args) != 1 || plan.Args[0] != game.Path {
		t.Fatalf("custom plan = %+v, error = %v", plan, err)
	}
	game.Path = "game.exe"
	_, err = SelectLauncherStrategyWithRunners(game, LaunchOptions{}, nil, reg)
	key := "wine_runner"
	if runtime.GOOS == "darwin" {
		key = "launch_mode"
	}
	var invalid *StrategyError
	if !errors.As(err, &invalid) || invalid.Kind != "invalid-config" || invalid.ConfigKey != key {
		t.Fatalf("unsupported extension = %v", err)
	}
	_, err = SelectLauncherStrategyWithRunners(game, LaunchOptions{}, nil, nil)
	if !errors.As(err, &invalid) || invalid.Kind != "invalid-config" || invalid.ConfigKey != "wine_runner" {
		t.Fatalf("unregistered runner = %v", err)
	}
}

func TestRequestedPluginLaunchModeAndSteamOverride(t *testing.T) {
	pluginMode := "plugin:demo/cloud"
	normalMode := "normal"
	yes := true

	gamePlugin := &models.Game{LaunchMode: "plugin:demo/cloud"}
	if got := RequestedPluginLaunchMode(gamePlugin, LaunchOptions{}); got != pluginMode {
		t.Fatalf("persisted plugin mode = %q", got)
	}
	if got := RequestedPluginLaunchMode(gamePlugin, LaunchOptions{LaunchMode: &normalMode}); got != "" {
		t.Fatalf("overridden to normal still got %q", got)
	}
	if got := RequestedPluginLaunchMode(gamePlugin, LaunchOptions{UseSteam: &yes}); got != "" {
		t.Fatalf("overridden to steam still got %q", got)
	}

	gameSteam := &models.Game{LaunchMode: "steam"}
	if got := RequestedPluginLaunchMode(gameSteam, LaunchOptions{LaunchMode: &pluginMode}); got != pluginMode {
		t.Fatalf("temporary plugin mode = %q", got)
	}
	if ShouldUseSteamLaunch(gameSteam, LaunchOptions{LaunchMode: &pluginMode}) {
		t.Fatal("ShouldUseSteamLaunch should be false when overridden by plugin launch mode")
	}
}
