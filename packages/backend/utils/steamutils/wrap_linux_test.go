package steamutils

import (
	"os/exec"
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
