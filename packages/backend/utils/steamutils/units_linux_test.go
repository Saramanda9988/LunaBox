package steamutils

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRemoveTimingHelpersPreservesAppImageAndUserFiles(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("PATH", home)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	check(os.WriteFile(filepath.Join(home, "systemctl"), []byte("#!/bin/sh\necho \"$*\" >> \"$HOME/calls\"\n"), 0700))
	check(InstallTimingUnits())
	cli, err := TimingCLIPath()
	check(err)
	bin := filepath.Dir(cli)
	check(os.MkdirAll(bin, 0700))
	image := filepath.Join(home, "LunaBox.AppImage")
	link := filepath.Join(bin, "LunaBox")
	notes := filepath.Join(bin, "notes.txt")
	check(os.WriteFile(image, []byte("app"), 0700))
	check(os.Symlink(image, link))
	check(os.WriteFile(notes, []byte("notes"), 0600))
	check(RemoveTimingHelpers(context.Background()))
	check(RemoveTimingHelpers(context.Background()))
	for _, path := range []string{notes, image} {
		if _, err := os.Stat(path); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Fatalf("remaining link: %v", err)
	}
	for name := range steamUnits {
		if _, err := os.Stat(filepath.Join(home, "config/systemd/user", name)); !os.IsNotExist(err) {
			t.Fatalf("unit %q was not removed: %v", name, err)
		}
	}
	log, err := os.ReadFile(filepath.Join(home, "calls"))
	check(err)
	want := "--user disable --now lunabox-game-retry.timer lunabox-game.socket\n--user stop lunabox-game-retry.service lunabox-game.service\n--user daemon-reload\n"
	if !strings.HasSuffix(string(log), want) || strings.Count(string(log), "disable") != 1 {
		t.Fatalf("unexpected service operations: %s", log)
	}
}

func TestRemoveTimingHelpersRejectsModifiedUnits(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home)
	t.Setenv("PATH", home)
	path := filepath.Join(home, "systemd/user/lunabox-game.service")
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("user edited"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := RemoveTimingHelpers(context.Background()); err == nil {
		t.Fatal("expected refusal to remove modified unit")
	}
	if data, err := os.ReadFile(path); err != nil || string(data) != "user edited" {
		t.Fatalf("lost user configuration: %v", err)
	}
}
