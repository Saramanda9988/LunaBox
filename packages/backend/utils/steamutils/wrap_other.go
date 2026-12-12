//go:build !linux

package steamutils

func MarkDesktopLaunch(string) (func(), error) { return nil, nil }
