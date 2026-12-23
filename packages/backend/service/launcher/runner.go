package launcher

import (
	"slices"
	"strings"

	"lunabox/backend/appconf"
)

type RunnerTracking string

const (
	RunnerTrackingLauncher    RunnerTracking = "launcher"
	RunnerTrackingProcessTree RunnerTracking = "process-tree"
	RunnerTrackingWine        RunnerTracking = "wine"
)

type RunnerMeta struct {
	ID             string         `json:"id"`
	PluginID       string         `json:"plugin_id,omitempty"`
	Name           string         `json:"name"`
	Description    string         `json:"description,omitempty"`
	Platforms      []string       `json:"platforms,omitempty"`
	Extensions     []string       `json:"extensions,omitempty"`
	SupportsArgs   bool           `json:"supports_args"`
	SupportsPrefix bool           `json:"supports_prefix"`
	PrefixLabel    string         `json:"prefix_label,omitempty"`
	PrefixHint     string         `json:"prefix_hint,omitempty"`
	Tracking       RunnerTracking `json:"tracking,omitempty"`
}

func (m RunnerMeta) SupportsExtension(ext string) bool {
	if len(m.Extensions) == 0 {
		return strings.EqualFold(ext, ".exe") || strings.EqualFold(ext, ".bat")
	}
	return slices.ContainsFunc(m.Extensions, func(e string) bool { return strings.EqualFold(e, ext) })
}

type CompatibilityRunner interface {
	Meta() RunnerMeta
	Match(runnerID string) bool
	Strategy(runnerID string, cfg *appconf.AppConfig) LauncherStrategy
}

type RunnerRegistry interface {
	Resolve(goos string, runnerID string) (CompatibilityRunner, bool)
	List(goos string) []RunnerMeta
}

type LaunchModeMeta struct {
	Generation   uint64         `json:"-"`
	ID           string         `json:"id"`
	PluginID     string         `json:"plugin_id,omitempty"`
	Name         string         `json:"name"`
	Description  string         `json:"description,omitempty"`
	Icon         string         `json:"icon,omitempty"`
	Platforms    []string       `json:"platforms,omitempty"`
	RequiresPath bool           `json:"requires_path"`
	Tracking     RunnerTracking `json:"tracking,omitempty"`
	HasWhen      bool           `json:"has_when,omitempty"`
}

type CustomLaunchMode interface {
	Meta() LaunchModeMeta
	Match(modeID string) bool
	Strategy(modeID string, cfg *appconf.AppConfig) LauncherStrategy
}

type LaunchModeRegistry interface {
	ResolveMode(goos string, modeID string) (CustomLaunchMode, bool)
	ListModes(goos string) []LaunchModeMeta
}

func builtinWineMeta(id, name, platform string) RunnerMeta {
	return RunnerMeta{ID: id, Name: name, Platforms: []string{platform},
		SupportsArgs: true, SupportsPrefix: true, Tracking: RunnerTrackingWine}
}

func ResolveCompatibilityRunner(goos string, runnerID string, extra RunnerRegistry) (CompatibilityRunner, bool) {
	if goos != "darwin" && goos != "linux" {
		return nil, false
	}
	for _, runner := range builtinCompatibilityRunners() {
		if runner.Match(runnerID) && slices.Contains(runner.Meta().Platforms, goos) {
			return runner, true
		}
	}
	if extra != nil {
		return extra.Resolve(goos, runnerID)
	}
	return nil, false
}
