package service

import (
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/utils/apputils"
)

// PrepareSteamSession must finish before Steam is allowed to exec %command%.
func (s *StartService) PrepareSteamSession(id string) (string, error) {
	if !isValidCloudPathSegment(id) {
		return "", fmt.Errorf("invalid game ID")
	}
	g, err := s.gameService.GetGameByID(id)
	if err != nil {
		return "", err
	}
	if s.config.AutoRestoreCloudSave && g.SavePath != "" && cloudprovider.IsConfigured(s.config) {
		_, err = s.backupService.restoreLatestCloudGameBackup(id, true)
	}
	var target string
	if strings.EqualFold(filepath.Ext(g.Path), ".exe") {
		target = filepath.Base(g.Path)
		if strings.EqualFold(filepath.Ext(g.ProcessName), ".exe") {
			target = filepath.Base(g.ProcessName)
		}
	}
	return target, err
}

func (s *SessionService) SteamHeartbeat(session string, seconds int) error {
	return s.saveSessionHeartbeat(session, seconds, time.Now())
}

// Finish locally first. The hard link pins the exact ZIP even after local retention
// rotates the visible backup. Each work item is removed only after its own success.
func (s *StartService) FinishSteamSession(game, session string, seconds int) error {
	err := s.sessionService.completeUnfinishedSessionWithDuration(session, time.Now(), seconds)
	defer s.requestHomeRefresh()
	dir, dirErr := steamOutbox()
	if dirErr != nil {
		return errors.Join(err, dirErr)
	}
	if s.config.CloudSyncEnabled && s.config.AutoCloudSyncEnabled {
		err = errors.Join(err, os.WriteFile(filepath.Join(dir, session+".sync"), nil, 0600))
	}
	if !s.config.AutoBackupGameSave {
		return err
	}
	g, lookupErr := s.gameService.GetGameByID(game)
	if lookupErr != nil || g.SavePath == "" {
		return errors.Join(err, lookupErr)
	}
	b, backupErr := s.backupService.CreateBackup(game)
	if backupErr != nil {
		return errors.Join(err, backupErr)
	}
	if s.config.AutoUploadSaveToCloud && s.config.CloudBackupEnabled {
		name := fmt.Sprintf("%019d.%s.%s.zip", time.Now().UnixNano(), base64.RawURLEncoding.EncodeToString([]byte(game)), session)
		err = errors.Join(err, os.Link(b.Path, filepath.Join(dir, name)))
	}
	return err
}

func steamOutbox() (string, error) { return apputils.GetSubDir("backups/.steamos-pending") }

func (s *StartService) RetrySteamUploads(syncDB *CloudSyncService) error {
	if !cloudprovider.IsConfigured(s.config) {
		return nil
	}
	dir, err := steamOutbox()
	if err != nil {
		return err
	}
	items, err := os.ReadDir(dir) // Snapshot before syncing; later sessions keep their own markers.
	if err != nil {
		return err
	}
	var records []string
	blocked := make(map[string]bool)
	for _, item := range items {
		path := filepath.Join(dir, item.Name())
		if !item.Type().IsRegular() {
			continue
		}
		if filepath.Ext(path) == ".zip" && s.config.AutoUploadSaveToCloud {
			parts := strings.Split(item.Name(), ".")
			if len(parts) != 4 {
				continue
			}
			id, decodeErr := base64.RawURLEncoding.DecodeString(parts[1])
			if decodeErr != nil || blocked[string(id)] {
				continue
			}
			e := s.backupService.uploadGameBackup(string(id), path, true)
			if e == nil {
				e = os.Remove(path)
			}
			if e != nil {
				err = errors.Join(err, e)
				blocked[string(id)] = true
			}
		} else if filepath.Ext(item.Name()) == ".sync" {
			records = append(records, path)
		}
	}
	if len(records) > 0 && s.config.CloudSyncEnabled && s.config.AutoCloudSyncEnabled {
		status, e := syncDB.SyncNow()
		err = errors.Join(err, e)
		if e == nil && !status.Syncing && status.LastSyncStatus == cloudSyncStateSuccess {
			for _, path := range records {
				err = errors.Join(err, os.Remove(path))
			}
		}
	}
	return err
}
