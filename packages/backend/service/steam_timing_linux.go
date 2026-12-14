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
	var result SteamTimingResult
	if !apputils.IsAppImageMode() {
		return result, fmt.Errorf("Steam timing setup requires an AppImage")
	}
	if !s.timingMu.TryLock() {
		return result, fmt.Errorf("Steam timing setup already in progress")
	}
	defer s.timingMu.Unlock()
	rows, err := s.db.QueryContext(s.ctx, `SELECT id, COALESCE(name,''), COALESCE(path,''), COALESCE(game_directory,''),
		COALESCE(steam_launch_kind,''), COALESCE(steam_launch_id,''), COALESCE(steam_user_id,''), source_type, COALESCE(source_id,'')
		FROM games ORDER BY id`)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	var games []models.Game
	for rows.Next() {
		var g models.Game
		if err := rows.Scan(&g.ID, &g.Name, &g.Path, &g.GameDirectory, &g.SteamLaunchKind, &g.SteamLaunchID, &g.SteamUserID, &g.SourceType, &g.SourceID); err != nil {
			return result, err
		}
		games = append(games, g)
	}
	if err := rows.Err(); err != nil {
		return result, err
	}
	return integrator.ConfigureSteamTiming(s.ctx, games, allowRestart, func() error {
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
