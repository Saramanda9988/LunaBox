package enums

import "strings"

type LaunchMode string

const (
	LaunchModeNormal        LaunchMode = "normal"
	LaunchModeAdmin         LaunchMode = "admin"
	LaunchModeSteam         LaunchMode = "steam"
	LaunchModeCompatibility LaunchMode = "compatibility"
)

var AllLaunchModes = []struct {
	Value  LaunchMode
	TSName string
}{
	{LaunchModeNormal, "NORMAL"},
	{LaunchModeAdmin, "ADMIN"},
	{LaunchModeSteam, "STEAM"},
	{LaunchModeCompatibility, "COMPATIBILITY"},
}

func IsPluginLaunchMode(mode LaunchMode) bool {
	s := strings.TrimSpace(string(mode))
	return strings.HasPrefix(s, "plugin:") && len(s) > len("plugin:")
}

func NormalizeLaunchMode(mode LaunchMode) LaunchMode {
	s := strings.TrimSpace(string(mode))
	switch LaunchMode(s) {
	case LaunchModeAdmin, LaunchModeSteam, LaunchModeCompatibility:
		return LaunchMode(s)
	default:
		if IsPluginLaunchMode(LaunchMode(s)) {
			return LaunchMode(s)
		}
		return LaunchModeNormal
	}
}
