package gamehelper

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"lunabox/backend/common/enums"
	"lunabox/backend/models"
)

func TestCheckGamePaths(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "game.exe")
	if err := os.WriteFile(exe, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	games := []models.Game{
		{ID: "ok", Path: exe},
		{ID: "dir", Path: dir},
		{ID: "missing", Path: filepath.Join(dir, "renamed", "game.exe")},
		{ID: "empty", Path: "  "},
		{ID: "url", Path: "steam://rungameid/1"},
	}

	got := CheckGamePaths(context.Background(), games)
	if got.Checked != 3 {
		t.Errorf("checked %d, want 3", got.Checked)
	}
	if len(got.Missing) != 1 || got.Missing[0].GameID != "missing" {
		t.Errorf("missing %+v", got.Missing)
	}
	if len(got.Unavailable) != 0 {
		t.Errorf("unavailable %+v", got.Unavailable)
	}
}

func TestCheckGamePathsSkipsUnavailableVolume(t *testing.T) {
	var path string
	if runtime.GOOS == "windows" {
		// 找一个没有分配的盘符。
		for l := 'Z'; l >= 'D'; l-- {
			if _, err := os.Stat(string(l) + `:\`); err != nil {
				path = string(l) + `:\Games\game.exe`
				break
			}
		}
		if path == "" {
			t.Skip("no unused drive letter")
		}
	} else {
		path = "/Volumes/lunabox-test-missing-volume/game.app"
	}

	got := CheckGamePaths(context.Background(), []models.Game{{ID: "offline", Path: path}})
	if len(got.Missing) != 0 || len(got.Unavailable) != 1 || got.Unavailable[0].GameID != "offline" {
		t.Errorf("missing %+v, unavailable %+v", got.Missing, got.Unavailable)
	}
}

func TestVolumeRoot(t *testing.T) {
	tests := map[string]string{
		"/Volumes/Disk/Games/a.app": "/Volumes/Disk",
		"/media/user/Disk/a":        "/media/user/Disk",
		"/run/media/user/Disk/a":    "/run/media/user/Disk",
		"/mnt/games/a":              "/mnt/games",
		"/home/user/a":              "",
		"/mnt":                      "",
	}
	if runtime.GOOS == "windows" {
		tests = map[string]string{
			`D:\Games\a.exe`:          `D:\`,
			`\\nas\share\Games\a.exe`: `\\nas\share\`,
			`relative\a.exe`:          "",
		}
	}
	for in, want := range tests {
		if got := volumeRoot(in); got != want {
			t.Errorf("volumeRoot(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestCheckGamePathsDetailedAndSingle(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "game.exe")
	if err := os.WriteFile(exe, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	games := []models.Game{
		{ID: "ok", Path: exe},
		{ID: "missing", Path: filepath.Join(dir, "deleted.exe")},
		{ID: "empty", Path: ""},
		{ID: "steam", LaunchMode: enums.LaunchModeSteam, SteamLaunchID: "12345"},
		{ID: "url", Path: "steam://rungameid/1"},
	}

	res, exists := CheckGamePathsDetailed(context.Background(), games)
	if res.Checked != 2 || len(res.Missing) != 1 || res.Missing[0].GameID != "missing" {
		t.Fatalf("unexpected scan result: %+v", res)
	}
	want := map[string]bool{
		"ok":      true,
		"missing": false,
		"empty":   false,
		"steam":   true,
		"url":     true,
	}
	for id, wantExists := range want {
		got, ok := exists[id]
		if !ok || got != wantExists {
			t.Errorf("exists[%q] = (%v, %v), want (%v, true)", id, got, ok, wantExists)
		}
	}

	if got := CheckGamePath(games[0]); got != LocalPathExists {
		t.Errorf("CheckGamePath(ok) = %v, want LocalPathExists", got)
	}
	if got := CheckGamePath(games[1]); got != LocalPathMissing {
		t.Errorf("CheckGamePath(missing) = %v, want LocalPathMissing", got)
	}
	if got := CheckGamePath(games[2]); got != LocalPathUnconfigured {
		t.Errorf("CheckGamePath(empty) = %v, want LocalPathUnconfigured", got)
	}
	if got := CheckGamePath(games[3]); got != LocalPathExists {
		t.Errorf("CheckGamePath(steam) = %v, want LocalPathExists", got)
	}
}
