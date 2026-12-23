package service

import (
	"reflect"
	"testing"

	"lunabox/backend/utils/processutils"
)

func TestBuildExternalLaunchCandidates(t *testing.T) {
	dirs := map[string]bool{"/steam/common/Aokana": true}
	isDir := func(path string) bool { return dirs[path] }

	got := buildExternalLaunchCandidates([]externalLaunchGame{
		{ID: "vn", Path: "/games/subahibi/BGI.exe"},
		{ID: "saved-name", Path: "/games/sakutoki/sakuranotoki.exe", ProcessName: "sakuranotoki.ex"},
		{ID: "same-name", Path: "/games/wa2/WA2.exe", ProcessName: "wa2.exe"},
		{ID: "game-dir", Path: "/games/ch/cmd.exe", GameDirectory: "/games/ch/game", ProcessName: "CHAOSHEAD.exe"},
		{ID: "same-dir", Path: "/games/sg/sg.exe", GameDirectory: "/games/sg/"},
		{ID: "steam-folder", Path: "/steam/common/Aokana", ProcessName: "Aokana.exe"},
		{ID: "folder-without-name", Path: "/steam/common/Aokana"},
		{ID: "no-path", Path: "   "},
	}, isDir)

	want := []externalLaunchCandidate{
		{GameID: "vn", Names: []string{"bgi.exe"}, Dirs: []string{"/games/subahibi"}},
		{GameID: "saved-name", Names: []string{"sakuranotoki.exe", "sakuranotoki.ex"}, Dirs: []string{"/games/sakutoki"}},
		{GameID: "same-name", Names: []string{"wa2.exe"}, Dirs: []string{"/games/wa2"}},
		{GameID: "game-dir", Names: []string{"cmd.exe", "chaoshead.exe"}, Dirs: []string{"/games/ch", "/games/ch/game"}},
		{GameID: "same-dir", Names: []string{"sg.exe"}, Dirs: []string{"/games/sg"}},
		{GameID: "steam-folder", Names: []string{"aokana.exe"}, Dirs: []string{"/steam/common/Aokana"}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("candidates:\n got %+v\nwant %+v", got, want)
	}
}

func TestProcessNameMatches(t *testing.T) {
	for _, tc := range []struct {
		process, name string
		want          bool
	}{
		{"BGI.exe", "bgi.exe", true},
		{"sakuranotoki.ex", "sakuranotoki.exe", true}, // truncated Linux comm name
		{"sakuranotoki", "sakuranotoki.exe", false},   // shorter than the limit: not truncated
		{"bgi.exe", "bgi.exe.bak", false},
		{"", "bgi.exe", false},
		{"bgi.exe", "", false},
	} {
		if got := processNameMatches(tc.process, tc.name); got != tc.want {
			t.Errorf("processNameMatches(%q, %q) = %v, want %v", tc.process, tc.name, got, tc.want)
		}
	}
}

func TestExternalLaunchProcessSelection(t *testing.T) {
	// Two BGI games running: the directory listing decides which one belongs to this game.
	inDir := []processutils.ProcessInfo{
		{Name: "steam.exe", PID: 11},
		{Name: "BGI.exe", PID: 12},
	}
	matched := processesMatchingNames(inDir, []string{"bgi.exe"})
	if want := []processutils.ProcessInfo{{Name: "BGI.exe", PID: 12}}; !reflect.DeepEqual(matched, want) {
		t.Fatalf("matched %v, want %v", matched, want)
	}
	if got := processesMatchingNames(inDir[:1], []string{"bgi.exe"}); len(got) != 0 {
		t.Fatalf("matched %v outside the game directory", got)
	}
}
