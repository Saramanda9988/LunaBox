package steamutils

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestWrapOptionsPreserveSteamSubstitution(t *testing.T) {
	home := filepath.Join(t.TempDir(), "Deck's games")
	t.Setenv("HOME", home)
	cli, err := TimingCLIPath()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(cli), 0700); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"lunacli", "LunaBox"} {
		if err := os.WriteFile(filepath.Join(filepath.Dir(cli), name), []byte("#!/bin/sh\nprintf '<%s>' \"$@\"\n"), 0700); err != nil {
			t.Fatal(err)
		}
	}
	for _, options := range []string{`FLAG='a b' %command% --user 'c d'`, `--user 'c d'`} {
		line := WrapOptions(cli, "id with space", options)
		if got := WrapOptions(cli, "id with space", line); got != line {
			t.Fatal("double wrapping:", got)
		}
		// Substitute only Steam's command, exercising the real guard script.
		line = strings.Replace(line, "%command%", `'/Proton Path/proton' run '/Game A.exe'`, 1)
		out, err := exec.Command("sh", "-c", line).CombinedOutput()
		if err != nil || string(out) != "<wrap><--></Proton Path/proton><run></Game A.exe><--user><c d>" {
			t.Fatalf("%q: %s (%v)", options, out, err)
		}
	}
}

func TestSteamGuardFallbackAndSingleExecution(t *testing.T) {
	for _, scenario := range []string{"present", "nonzero wrapper", "removed directory", "missing CLI", "non-executable CLI", "missing AppImage", "non-executable AppImage"} {
		t.Run(scenario, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			cli, err := TimingCLIPath()
			if err != nil {
				t.Fatal(err)
			}
			bin := filepath.Dir(cli)
			image := filepath.Join(home, "LunaBox Test.AppImage")
			write := func(path, body string, executable bool) {
				t.Helper()
				mode := os.FileMode(0600)
				if executable {
					mode = 0700
				}
				if err := os.WriteFile(path, []byte(body), mode); err != nil {
					t.Fatal(err)
				}
			}
			if scenario != "removed directory" {
				if err := os.MkdirAll(bin, 0700); err != nil {
					t.Fatal(err)
				}
				if scenario != "missing CLI" {
					script := `#!/bin/sh
printf 'tracked:'
shift 2
exec "$@"
`
					if scenario == "nonzero wrapper" {
						script = "#!/bin/sh\nprintf 'rejected'\nexit 19\n"
					}
					write(cli, script, scenario != "non-executable CLI")
				}
				if err := os.Symlink(image, filepath.Join(bin, "LunaBox")); err != nil {
					t.Fatal(err)
				}
				if scenario != "missing AppImage" {
					write(image, "#!/bin/sh\nexit 0\n", scenario != "non-executable AppImage")
				}
			}
			game := filepath.Join(home, "game with spaces")
			write(game, `#!/bin/sh
printf '<%s>' "$FLAG" "$@"
exit 17
`, true)
			options := WrapOptions(cli, "id", `FLAG='custom env' %command% --flag 'extra arg'`)
			cmd := exec.Command("/bin/sh", "-c", strings.Replace(options, "%command%", `"$1" 'one arg' '$HOME;*' ''`, 1), "steam", game)
			out, err := cmd.CombinedOutput()
			want, code := "<custom env><one arg><$HOME;*><><--flag><extra arg>", 17
			if scenario == "present" {
				want = "tracked:" + want
			}
			if scenario == "nonzero wrapper" {
				want, code = "rejected", 19
			}
			if err == nil || cmd.ProcessState.ExitCode() != code || string(out) != want {
				t.Fatalf("output=%q, err=%v; want %q, exit %d", out, err, want, code)
			}
		})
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
	if got, err := EnsureWrapOptions(cli, "game id", old); err != nil || got != strings.Replace(old, "%command%", timingGuard+" %command%", 1) {
		t.Fatalf("quoted user argument mistaken for wrapper: %q, %v", got, err)
	}
}

func TestReimportOnlyTouchesManagedPrefix(t *testing.T) {
	const cli = "/home/deck/.local/share/lunabox-steamos/lunacli"
	const old = "'" + cli + "' wrap --game 'old-id' -- "
	const current = "'" + cli + "' wrap -- "
	for _, user := range []string{`LANG=zh_CN.UTF-8  gamemoderun mangohud %command%  --arg "x y"`, `LABEL='literal wrap --game foo' %command% -v`, `gamescope -f -- %command% --flag='ab;cd'`, "X=1\t%command%\t--one"} {
		line := strings.Replace(user, "%command%", old+current+old+"%command%", 1)
		got, err := ReimportWrapOptions(cli, line, false)
		if err != nil || got != strings.Replace(user, "%command%", timingGuard+" %command%", 1) {
			t.Errorf("reimport: %q %v", got, err)
		}
		clean, err := ReimportWrapOptions(cli, got, true)
		if err != nil || clean != user {
			t.Errorf("removed user content: %q %v", clean, err)
		}
	}
	for _, original := range []string{"", "%command%", `-windowed --arg "a b"`, "  --test\t\"\"", "MANGOHUD=1 gamescope -- %command% -f"} {
		guarded := WrapOptions(cli, "", original)
		reimported, err := ReimportWrapOptions(cli, guarded, false)
		if err != nil || guarded != reimported {
			t.Fatalf("repeated guard: %q %v", reimported, err)
		}
		clean, err := ReimportWrapOptions(cli, reimported, true)
		if err != nil || clean != original {
			t.Fatalf("lost original %q: %q %v", original, clean, err)
		}
	}
	modified := strings.Replace(timingGuard, "if [", "echo custom; if [", 1) + " %command%"
	for _, remove := range []bool{false, true} {
		if got, err := ReimportWrapOptions(cli, modified, remove); err == nil || got != modified {
			t.Fatalf("modified shell guard must not be changed: %q %v", got, err)
		}
	}
	for _, line := range []string{`'/opt/other/lunacli' wrap --game 'old' -- %command%`, `sh -c 'foo %command%'`, `cmd; ` + old + `%command%`, old + `%command% %command%`, old + `%command% "open`, old + `third-party %command%`} {
		for _, remove := range []bool{false, true} {
			got, err := ReimportWrapOptions(cli, line, remove)
			if got != line || (!remove && err == nil) {
				t.Errorf("unsafe edit of %q: %q %v", line, got, err)
			}
		}
	}
}
