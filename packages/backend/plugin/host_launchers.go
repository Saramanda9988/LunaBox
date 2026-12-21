package plugin

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"

	"lunabox/backend/appconf"
	"lunabox/backend/common/hooks"
	"lunabox/backend/models"
	"lunabox/backend/service/launcher"
)

// RunnerStore keeps registration order within each plugin.
type RunnerStore struct {
	manager *Manager
	mu      sync.RWMutex
	runners []*pluginCompatibilityRunner
}

func (s *RunnerStore) register(r *pluginCompatibilityRunner) func() {
	s.mu.Lock()
	i := slices.IndexFunc(s.runners, func(old *pluginCompatibilityRunner) bool { return old.Match(r.id) })
	if i < 0 {
		s.runners = append(s.runners, r)
	} else {
		s.runners[i] = r
	}
	s.mu.Unlock()
	s.manager.ui.notifyChange()

	return func() {
		s.mu.Lock()
		i := slices.Index(s.runners, r)
		if i >= 0 {
			s.runners = slices.Delete(s.runners, i, i+1)
		}
		s.mu.Unlock()
		if i >= 0 {
			s.manager.ui.notifyChange()
		}
	}
}

func (s *RunnerStore) Resolve(goos, runnerID string) (launcher.CompatibilityRunner, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, r := range s.runners {
		if r.Match(runnerID) && slices.Contains(r.platforms, goos) {
			return r, true
		}
	}
	return nil, false
}

func (s *RunnerStore) List(goos string) []launcher.RunnerMeta {
	s.mu.RLock()
	list := make([]launcher.RunnerMeta, 0, len(s.runners))
	for _, r := range s.runners {
		if slices.Contains(r.platforms, goos) {
			list = append(list, r.Meta())
		}
	}
	s.mu.RUnlock()

	order := s.manager.pluginOrderMap()
	slices.SortStableFunc(list, func(a, b launcher.RunnerMeta) int {
		return cmp.Compare(order[a.PluginID], order[b.PluginID])
	})
	return list
}

type localizedString map[string]string

func (s *localizedString) UnmarshalJSON(data []byte) error {
	if len(data) > 0 && data[0] == '"' {
		var text string
		if err := json.Unmarshal(data, &text); err != nil {
			return err
		}
		*s = localizedString{"en-US": text}
		return nil
	}
	var values map[string]*string
	if err := json.Unmarshal(data, &values); err != nil {
		return err
	}
	translations := make(localizedString, len(values))
	for lang, value := range values {
		if value == nil {
			return fmt.Errorf("%s translation must be a string", lang)
		}
		translations[lang] = *value
	}
	*s = translations
	return nil
}

type pluginCompatibilityRunner struct {
	p              *Plugin
	id             string
	name           localizedString
	description    localizedString
	prefixLabel    localizedString
	prefixHint     localizedString
	platforms      []string
	extensions     []string
	supportsArgs   bool
	supportsPrefix bool
	tracking       launcher.RunnerTracking
	timeout        time.Duration
	planFn         moejs.Value
}

func (r *pluginCompatibilityRunner) Meta() launcher.RunnerMeta {
	lang := r.p.manager.currentLanguage()
	return launcher.RunnerMeta{
		ID:             r.id,
		PluginID:       r.p.ID,
		Name:           pickLocalized(r.name, lang),
		Description:    pickLocalized(r.description, lang),
		PrefixLabel:    pickLocalized(r.prefixLabel, lang),
		PrefixHint:     pickLocalized(r.prefixHint, lang),
		Platforms:      slices.Clone(r.platforms),
		Extensions:     slices.Clone(r.extensions),
		SupportsArgs:   r.supportsArgs,
		SupportsPrefix: r.supportsPrefix,
		Tracking:       r.tracking,
	}
}

func (r *pluginCompatibilityRunner) Match(runnerID string) bool { return runnerID == r.id }

func (r *pluginCompatibilityRunner) Strategy(_ string, _ *appconf.AppConfig) launcher.LauncherStrategy {
	return pluginRunnerStrategy{runner: r}
}

func (p *Plugin) parseRunner(def moejs.Value) (*pluginCompatibilityRunner, error) {
	if !def.IsObject() {
		return nil, errors.New("launchers.register requires a runner definition")
	}
	fn, err := p.rt.Get(def, "plan")
	if err != nil {
		return nil, err
	}
	if !engine.IsCallable(fn) {
		return nil, errors.New("plan must be a function")
	}
	r := &pluginCompatibilityRunner{
		p:            p,
		planFn:       fn,
		supportsArgs: true,
		tracking:     launcher.RunnerTrackingLauncher,
		timeout:      10 * time.Second,
	}
	for _, field := range []struct {
		name string
		dest any
	}{
		{"id", &r.id}, {"name", &r.name}, {"description", &r.description},
		{"prefixLabel", &r.prefixLabel}, {"prefixHint", &r.prefixHint},
		{"supportsArgs", &r.supportsArgs}, {"supportsPrefix", &r.supportsPrefix},
		{"platforms", &r.platforms}, {"extensions", &r.extensions}, {"tracking", &r.tracking},
	} {
		v, err := p.rt.Get(def, field.name)
		if err != nil {
			return nil, err
		}
		if v.IsUndefined() {
			continue
		}
		if v.IsNull() || engine.IsCallable(v) {
			return nil, fmt.Errorf("invalid %s", field.name)
		}
		if err := p.rt.Unmarshal(v, field.dest); err != nil {
			return nil, fmt.Errorf("invalid %s: %w", field.name, err)
		}
	}
	if r.id == "" || strings.Contains(r.id, "/") || strings.IndexFunc(r.id, unicode.IsSpace) >= 0 {
		return nil, errors.New("id must be a non-empty string without whitespace or '/'")
	}
	r.id = "plugin:" + p.ID + "/" + r.id
	if pickLocalized(r.name, "") == "" {
		return nil, errors.New("name requires a non-empty localized string")
	}
	if r.platforms == nil {
		r.platforms = []string{"darwin", "linux"}
	} else if len(r.platforms) == 0 {
		return nil, errors.New("platforms must include darwin or linux")
	}
	for _, platform := range r.platforms {
		if platform != "darwin" && platform != "linux" {
			return nil, fmt.Errorf("invalid platform %q: expected darwin or linux", platform)
		}
	}
	for i, ext := range r.extensions {
		ext = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(ext)), ".")
		if ext == "" {
			return nil, errors.New("extensions must contain non-empty extensions")
		}
		r.extensions[i] = "." + ext
	}
	if len(r.extensions) == 0 {
		r.extensions = []string{".exe", ".bat"}
	}
	switch r.tracking {
	case launcher.RunnerTrackingLauncher, launcher.RunnerTrackingProcessTree, launcher.RunnerTrackingWine:
	default:
		return nil, fmt.Errorf("unknown tracking mode %q", r.tracking)
	}
	timeout, err := p.rt.Get(def, "timeout")
	if err != nil {
		return nil, err
	}
	if !timeout.IsUndefined() {
		if !timeout.IsNumber() || !(timeout.AsNumber() > 0) {
			return nil, errors.New("timeout must be a positive number of milliseconds")
		}
		ms := min(timeout.AsNumber(), float64(maxInterceptTimeout.Milliseconds()))
		r.timeout = time.Duration(ms * float64(time.Millisecond))
	}
	return r, nil
}

func (p *Plugin) buildLaunchersAPI() map[string]any {
	return map[string]any{
		"register": p.safeNative("launchers.register", func(realm *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			runner, err := p.parseRunner(moejs.Arg(args, 0))
			if err != nil {
				return moejs.Undefined(), throwJSError(realm, err.Error())
			}
			dispose := p.scope.Effect(p.manager.runners.register(runner))
			return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				dispose()
				return moejs.Undefined(), nil
			}), nil
		}),
	}
}

type pluginRunnerStrategy struct{ runner *pluginCompatibilityRunner }

func (s pluginRunnerStrategy) Plan(ctx context.Context, game *models.Game, opts launcher.LaunchOptions) (launcher.LaunchPlan, error) {
	r := s.runner
	callCtx, cancel := context.WithTimeout(ctx, r.timeout)
	defer cancel()
	stop := context.AfterFunc(r.p.scope.Context(), cancel)
	defer stop()
	payload := hooks.LaunchPreparePayload{Game: *game, Options: hooks.LaunchOptions(opts)}
	raw, err := r.p.Call(callCtx, r.planFn, payload)
	if err != nil {
		return launcher.LaunchPlan{}, fmt.Errorf("插件启动器 %s 调用失败: %w", r.id, err)
	}
	var result struct {
		hooks.InterceptOutcome
		File             string            `json:"file"`
		Args             []string          `json:"args"`
		Dir              string            `json:"dir"`
		Env              map[string]string `json:"env"`
		DisplayName      string            `json:"display_name"`
		DisplayNameCamel string            `json:"displayName"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return launcher.LaunchPlan{}, fmt.Errorf("插件启动器 %s 返回的启动计划格式错误: %w", r.id, err)
	}
	if result.Cancel {
		return launcher.LaunchPlan{}, errors.New(cmp.Or(strings.TrimSpace(result.Reason), "启动被插件取消"))
	}
	if strings.TrimSpace(result.File) == "" {
		return launcher.LaunchPlan{}, fmt.Errorf("插件启动器 %s 返回的可执行文件路径为空", r.id)
	}

	dir := cmp.Or(result.Dir, filepath.Dir(game.Path))
	plan := launcher.LaunchPlan{
		Strategy:      "plugin",
		Runner:        r.id,
		File:          result.File,
		Args:          result.Args,
		Dir:           dir,
		DisplayName:   cmp.Or(result.DisplayName, result.DisplayNameCamel, filepath.Base(game.Path)),
		DetectionDir:  launcher.EffectiveProcessDetectionDir(game.GameDirectory, dir),
		DetectionMode: launcher.DetectionLauncherOnly,
	}
	for _, k := range slices.Sorted(maps.Keys(result.Env)) {
		plan.Env = append(plan.Env, k+"="+result.Env[k])
	}
	switch r.tracking {
	case launcher.RunnerTrackingProcessTree:
		plan.ActiveTrack.Kind = launcher.ActiveTrackProcessTree
	case launcher.RunnerTrackingWine:
		plan.ActiveTrack = launcher.ActiveTrack{
			Kind:           launcher.ActiveTrackWineRootPID,
			ExecutablePath: game.Path,
			WinePrefix:     launcher.EffectiveString(opts.WinePrefix, game.WinePrefix),
		}
	default:
		plan.ActiveTrack.Kind = launcher.ActiveTrackLauncherPID
	}
	return plan, nil
}
