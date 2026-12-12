package steamutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWrapOptionsPreserveSteamSubstitution(t *testing.T) {
	for _, options := range []string{`FLAG='a b' %command% --user 'c d'`, `--user 'c d'`} {
		line := WrapOptions("/a b/Luna'cli", "id with space", options)
		if got := WrapOptions("/a b/Luna'cli", "id with space", line); got != line {
			t.Fatal("double wrapping:", got)
		}
		// Let /bin/sh parse exactly as Steam's launch options do. Replace only
		// the wrapper executable with printf and the placeholder with Steam's argv.
		line = strings.Replace(line, `'/a b/Luna'\''cli'`, `printf '<%s>'`, 1)
		line = strings.Replace(line, "%command%", `'/Proton Path/proton' run '/Game A.exe'`, 1)
		out, err := exec.Command("sh", "-c", line).CombinedOutput()
		if err != nil || string(out) != "<wrap><--game><id with space><--></Proton Path/proton><run></Game A.exe><--user><c d>" {
			t.Fatalf("%q: %s (%v)", options, out, err)
		}
	}
}

func TestWrapOptionsChecksExecutableAndGameID(t *testing.T) {
	dir := t.TempDir()
	cli := filepath.Join(dir, "lunacli")
	alias := filepath.Join(dir, "linked-lunacli")
	if err := os.WriteFile(cli, nil, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(cli, alias); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	for _, exe := range []string{alias, "lunacli"} {
		old := exe + ` wrap --game "game id" -- %command% --other 'user options'`
		if got, err := EnsureWrapOptions(cli, "game id", old); err != nil || got != old {
			t.Fatalf("same executable: %q, %v", got, err)
		}
	}
	for _, old := range []string{`'/another/lunacli' wrap --game 'game id' -- %command%`, cli + ` wrap --game 'different id' -- %command%`, cli + ` wrap --game 'game id' %command%`, `sh -c 'lunacli wrap --game other -- %command%'`} {
		if got, err := EnsureWrapOptions(cli, "game id", old); err == nil || got != old {
			t.Fatalf("should preserve and report conflict: %q, %v", got, err)
		}
	}
	old := `env LABEL='sample wrap --game text' %command% --flag`
	if got, err := EnsureWrapOptions(cli, "game id", old); err != nil || got != strings.Replace(old, "%command%", "'"+cli+"' wrap --game 'game id' -- %command%", 1) {
		t.Fatalf("quoted user argument mistaken for wrapper: %q, %v", got, err)
	}
}
