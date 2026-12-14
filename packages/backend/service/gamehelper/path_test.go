package gamehelper

import (
	"os"
	"path/filepath"
	goruntime "runtime"
	"testing"
)

func TestStripOuterQuotes(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{`"D:\Games\Sakura\game chs.exe"`, `D:\Games\Sakura\game chs.exe`},
		{`  "D:\Games\Sakura\game.exe"  `, `D:\Games\Sakura\game.exe`},
		{`'/games/White Album/game'`, `/games/White Album/game`},
		{`""`, ``},
		{`/games/White Album/game `, `/games/White Album/game `},
		{`"mismatched'`, `"mismatched'`},
	}
	for _, tc := range cases {
		if got := StripOuterQuotes(tc.in); got != tc.want {
			t.Errorf("StripOuterQuotes(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestValidateExecutablePath(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "game.exe")
	if err := os.WriteFile(exe, nil, 0600); err != nil {
		t.Fatal(err)
	}

	cleanWant := filepath.Clean(exe)
	validInputs := []string{
		exe,
		"  " + exe + "\r\n",
		`"` + exe + `"`,
		`'` + exe + `'`,
		filepath.ToSlash(exe),
	}
	for _, in := range validInputs {
		got, ok := ValidateExecutablePath(in)
		if !ok || got != cleanWant {
			t.Errorf("ValidateExecutablePath(%q) = (%q, %t), want (%q, true)", in, got, ok, cleanWant)
		}
	}

	invalidInputs := []string{
		"",
		"   ",
		"game.exe",
		dir,
		filepath.Join(dir, "missing.exe"),
	}
	for _, in := range invalidInputs {
		if got, ok := ValidateExecutablePath(in); ok || got != "" {
			t.Errorf("ValidateExecutablePath(%q) = (%q, %t), want (\"\", false)", in, got, ok)
		}
	}

	appDir := filepath.Join(dir, "Foo.app")
	if err := os.Mkdir(appDir, 0700); err != nil {
		t.Fatal(err)
	}
	got, ok := ValidateExecutablePath(appDir + string(filepath.Separator))
	wantOK := goruntime.GOOS == "darwin"
	if ok != wantOK || (wantOK && got != filepath.Clean(appDir)) {
		t.Errorf("ValidateExecutablePath(%q) = (%q, %t), want ok=%t", appDir+"/", got, ok, wantOK)
	}
}
