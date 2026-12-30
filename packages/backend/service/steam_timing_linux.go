package service

import (
	"fmt"
	"os/exec"
	"strings"

	"lunabox/backend/models"
	"lunabox/backend/service/integrator"
	"lunabox/backend/utils/apputils"
)

func (s *IntegrationService) EnableSteamTiming(allowRestart bool) (SteamTimingResult, error) {
	return s.configureTiming(false, allowRestart)
}

func (s *IntegrationService) ReimportSteamTiming(allowRestart bool) (SteamTimingResult, error) {
	return s.configureTiming(true, allowRestart)
}

func (s *IntegrationService) RemoveSteamTiming(allowRestart bool) (SteamTimingResult, error) {
	if !s.timingMu.TryLock() {
		return SteamTimingResult{}, fmt.Errorf("Steam timing setup already in progress")
	}
	defer s.timingMu.Unlock()
	return integrator.RemoveSteamTiming(s.ctx, allowRestart)
}

func (s *IntegrationService) configureTiming(rebuild, allowRestart bool) (SteamTimingResult, error) {
	var result SteamTimingResult
	if !apputils.IsAppImageMode() {
		return result, fmt.Errorf("Steam timing setup requires an AppImage")
	}
	if !s.timingMu.TryLock() {
		return result, fmt.Errorf("Steam timing setup already in progress")
	}
	defer s.timingMu.Unlock()
	games, err := s.steamTimingGames()
	if err != nil {
		return result, err
	}
	return integrator.ConfigureSteamTiming(s.ctx, games, rebuild, allowRestart, func() error {
		path, err := apputils.GetCLIPath()
		if err != nil {
			return err
		}
		out, err := exec.CommandContext(s.ctx, path, "steamos", "enable").CombinedOutput()
		if err != nil {
			return fmt.Errorf("enable SteamOS timing: %w: %s", err, strings.TrimSpace(string(out)))
		}
		return nil
	})
}

// The desktop owns local Steam associations. A restored library can have
// only its synced Steam metadata (including a non-primary source).
func (s *IntegrationService) steamTimingGames() ([]models.Game, error) {
	rows, err := s.db.QueryContext(s.ctx, `SELECT g.id, COALESCE(g.name,''), COALESCE(g.path,''), COALESCE(g.game_directory,''),
		COALESCE(g.steam_launch_kind,''), COALESCE(g.steam_launch_id,''), COALESCE(g.steam_user_id,''),
		CASE WHEN m.source_id IS NOT NULL THEN 'steam' ELSE g.source_type END,
		COALESCE(m.source_id,g.source_id,'')
		FROM games g LEFT JOIN game_metadata_sources m ON m.game_id=g.id AND m.source_type='steam' ORDER BY g.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var games []models.Game
	for rows.Next() {
		var g models.Game
		if err := rows.Scan(&g.ID, &g.Name, &g.Path, &g.GameDirectory, &g.SteamLaunchKind, &g.SteamLaunchID, &g.SteamUserID, &g.SourceType, &g.SourceID); err != nil {
			return nil, err
		}
		games = append(games, g)
	}
	return games, rows.Err()
}

func (s *IntegrationService) ResolveSteamSession(legacy, appID, executable string) (string, error) {
	games, err := s.steamTimingGames()
	if err != nil {
		return "", err
	}
	return integrator.ResolveTimingGame(games, legacy, appID, executable)
}
