package importer

import (
	"os"
	"path/filepath"
	"testing"

	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
)

type executablePicker struct {
	api.GameService
	during func()
}

func (p executablePicker) SelectGameExecutable(string) (string, error) {
	p.during()
	return "old.exe", nil
}

func TestLateExecutableSelection(t *testing.T) {
	exe := filepath.Join(t.TempDir(), "new.exe")
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a := AddGame{env: &env.Env{Svc: &api.Services{}}, step: "local"}
	a.env.Svc.Game = executablePicker{during: func() {
		a.editExecutable(exe)
		a.withExecutable(a.toManual)
	}}
	a.selectExecutable(nil)
	if a.step != "manual" || a.exe != exe {
		t.Fatalf("late picker result changed validated selection: step=%q exe=%q", a.step, a.exe)
	}
}

func TestEditExecutable(t *testing.T) {
	var a AddGame
	a.editExecutable(`"D:\Galgame\前奏诗\game chs.exe"`)
	if a.exe != `D:\Galgame\前奏诗\game chs.exe` || a.name != "前奏诗" {
		t.Fatalf("path %q name %q", a.exe, a.name)
	}
	a.editExecutable(`'/games/White Album/game'`)
	if a.exe != "/games/White Album/game" || a.name != "White Album" {
		t.Fatalf("path %q name %q", a.exe, a.name)
	}
	a.name = "WA"
	a.editExecutable("/games/White Album/game ")
	if a.name != "WA" || a.exe != "/games/White Album/game " {
		t.Fatalf("path %q name %q", a.exe, a.name)
	}
}

func TestPasteExecutable(t *testing.T) {
	var a AddGame
	if !a.pasteExecutable("a.exe\nb.exe") || a.hasPastedExe {
		t.Fatalf("multiline paste should be rejected without queueing text")
	}
	if !a.pasteExecutable("  /games/Sakura/game.exe\r\n") || !a.hasPastedExe || a.pastedExe != "/games/Sakura/game.exe" {
		t.Fatalf("unquoted trailing newline: has=%t pasted=%q", a.hasPastedExe, a.pastedExe)
	}
	a.pastedExe, a.hasPastedExe = "", false
	if !a.pasteExecutable(`"D:\Games\Sakura\game.exe"`+"\r\n") || !a.hasPastedExe || a.pastedExe != `D:\Games\Sakura\game.exe` {
		t.Fatalf("quoted trailing newline: has=%t pasted=%q", a.hasPastedExe, a.pastedExe)
	}
	a.pastedExe, a.hasPastedExe = "", false
	if a.pasteExecutable(`D:\Games\Sakura\game.exe`) || a.hasPastedExe {
		t.Fatalf("clean path should fall through to default paste")
	}
	a.checkingExe = true
	if !a.pasteExecutable(`D:\Games\Sakura\game.exe`) || a.hasPastedExe {
		t.Fatalf("paste while checking should be blocked")
	}
}

func TestWithExecutable(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "game.exe")
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}
	a := AddGame{env: &env.Env{}, step: "local"}
	for _, path := range []string{"", "   ", dir, exe, filepath.Join(dir, "missing.exe"), "game.exe"} {
		a.exe = path
		called := false
		a.withExecutable(func() { called = true })
		if called != (path == exe) {
			t.Errorf("path %q continued %t", path, called)
		}
		if a.checkingExe {
			t.Errorf("path %q left checkingExe=true", path)
		}
	}

	// Normalizes outer whitespace and slashes back into a.exe before continuing.
	a.exe = "  " + filepath.ToSlash(exe) + "  "
	called := false
	a.withExecutable(func() { called = true })
	if !called || a.exe != filepath.Clean(exe) {
		t.Fatalf("normalized called=%t exe=%q want %q", called, a.exe, filepath.Clean(exe))
	}

	// Guard against duplicate/overlapping checks while checkingExe is active.
	a.exe = exe
	a.checkingExe = true
	called = false
	a.withExecutable(func() { called = true })
	if called {
		t.Fatal("withExecutable should ignore calls while checkingExe is true")
	}
	a.back("type")
	if a.checkingExe {
		t.Fatal("back should cancel in-flight exe check")
	}
}
