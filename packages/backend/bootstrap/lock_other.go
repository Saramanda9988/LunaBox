//go:build !linux

package bootstrap

func lockDataDir(string) (func(), error) { return nil, nil }

func (a *App) serveDesktopSteamSessions() {}
