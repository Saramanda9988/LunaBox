//go:build !windows && !darwin && !linux

package launcher

import (
	"fmt"
	"lunabox/backend/appconf"
	"lunabox/backend/models"
)

func supportsPlatformSteamLaunch(_ *models.Game) bool {
	return false
}

func builtinCompatibilityRunners() []CompatibilityRunner { return nil }

func selectPlatformLauncherStrategy(game *models.Game, opts LaunchOptions, cfg *appconf.AppConfig, _ RunnerRegistry) (LauncherStrategy, error) {
	return nil, fmt.Errorf("launcher strategies are only supported on Windows, macOS and Linux")
}
