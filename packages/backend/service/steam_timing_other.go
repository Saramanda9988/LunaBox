//go:build !linux

package service

import "errors"

func (*IntegrationService) EnableSteamTiming(bool) (SteamTimingResult, error) {
	return SteamTimingResult{}, errors.New("SteamOS timing requires Linux")
}
