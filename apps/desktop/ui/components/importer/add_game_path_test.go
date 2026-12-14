package importer

import (
	"os"
	"path/filepath"
	"testing"

	"lunabox/desktop/ui/env"
)

func TestEditExecutable(t *testing.T) {
	var a AddGame
	a.editExecutable(`"D:\Galgame\前奏诗\game chs.exe"`)
	if a.exe != `D:\Galgame\前奏诗\game chs.exe` || a.name != "前奏诗" {
		t.Fatalf("path %q name %q", a.exe, a.name)
	}
	a.editExecutable("/games/White Album/game")
	if a.name != "White Album" {
		t.Fatalf("name %q", a.name)
	}
	a.name = "WA"
	a.editExecutable("/games/White Album/game ")
	if a.name != "WA" || a.exe != "/games/White Album/game " {
		t.Fatalf("path %q name %q", a.exe, a.name)
	}
}

func TestWithExecutable(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "game.exe")
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a := AddGame{env: &env.Env{}, step: "local"}
	for _, path := range []string{dir, exe, filepath.Join(dir, "missing.exe"), "game.exe"} {
		a.exe = path
		called := false
		a.withExecutable(func() { called = true })
		if called != (path == exe) {
			t.Errorf("path %q continued %t", path, called)
		}
	}
}
