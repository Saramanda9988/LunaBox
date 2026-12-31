package integrator

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"lunabox/backend/models"
	"lunabox/backend/utils/steamutils"
)

func TestSteamTimingUpdatesOnlyCurrentAccountAndInstalledGames(t *testing.T) {
	root := t.TempDir()
	t.Setenv("STEAM_DIR", root)
	t.Setenv("HOME", t.TempDir())
	write := func(path string, b []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) []byte {
		t.Helper()
		b, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	write(filepath.Join(root, "config/loginusers.vdf"), []byte(`"users" { "76561197960265729" { "MostRecent" "1" } }`))
	for _, id := range []string{"10", "20", "30"} {
		write(filepath.Join(root, "steamapps/appmanifest_"+id+".acf"), []byte(fmt.Sprintf(`"AppState" { "appid" "%s" "installdir" "Game%s" }`, id, id)))
	}
	local := filepath.Join(root, "userdata/1/config/localconfig.vdf")
	const original = `"UserLocalConfigStore" { "other" { "apps" { "10" { "LaunchOptions" "leave me alone" } } }
	"SOFTWARE" { "Valve" { "Steam" { "apps" {
	// "20" { } comments must not be treated as config
	"10" { "LastPlayed" "123" "LaunchOptions" "LANG=C %command% -flag \"a b\"" }
	"30" { "LaunchOptions" "unrelated" }
	} } } } }`
	write(local, []byte(original))
	other := filepath.Join(root, "userdata/2/config/localconfig.vdf")
	write(other, []byte(original))
	short := steamutils.NewShortcutFile()
	appID, err := short.Add("Test shortcut", "/games/a.exe", "--slot 3")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := short.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	sp := steamShortcutsPath(root, "1")
	write(sp, raw)
	games := []models.Game{
		{ID: "g1", Name: "Scanned", SteamLaunchKind: "native", SteamLaunchID: "10"},
		{ID: "g2", SourceType: "steam", SourceID: "20"},
		{ID: "g3", SteamLaunchKind: "shortcut", SteamLaunchID: steamutils.ShortcutLongID(appID), SteamUserID: "1"},
		{ID: "g4", SteamLaunchKind: "native", SteamLaunchID: "30", SteamUserID: "2"},
		{ID: "g5", Name: "Not in Steam"},
	}
	cli, err := steamutils.TimingCLIPath()
	if err != nil {
		t.Fatal(err)
	}
	// A failed service installation must leave both profiles untouched.
	running := false
	var stops, starts int
	client := timingSteamClient{running: func() bool { return running }, stop: func(context.Context, string) error {
		stops++
		running = false
		// Steam flushes in-memory user edits on exit. Never overwrite them with the preview.
		write(local, []byte(strings.Replace(original, "-flag", "-fresh", 1)))
		return nil
	}, start: func(context.Context, string) error { starts++; running = true; return nil }}
	_, err = client.configure(context.Background(), games, false, func() error { return fmt.Errorf("service unavailable") })
	if err == nil {
		t.Fatal("expected installer error")
	}
	if !bytes.Equal(read(sp), raw) || string(read(local)) != original {
		t.Fatal("wrote options before the helper was ready")
	}
	running = true
	apply := func(approve bool) SteamTimingResult {
		t.Helper()
		r, err := client.configure(context.Background(), games, approve, func() error { return nil })
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := apply(false); !r.NeedsRestart || r.Enabled != 0 || stops != 0 || string(read(local)) != original {
		t.Fatalf("preview changed Steam: %+v", r)
	}
	r := apply(true)
	if r.Enabled != 3 || r.Skipped != 0 || len(r.Failures) != 0 {
		t.Fatalf("first application: %+v", r)
	}
	first := read(local)
	for _, piece := range []string{`"LaunchOptions" "leave me alone"`, `"LaunchOptions" "unrelated"`, `"LastPlayed" "123"`, escapeSteamVDFString(steamutils.WrapOptions(cli, "g1", `LANG=C %command% -fresh "a b"`)), escapeSteamVDFString(steamutils.WrapOptions(cli, "g2", ""))} {
		if !bytes.Contains(first, []byte(piece)) {
			t.Fatalf("missing %q in %s", piece, first)
		}
	}
	flushed := strings.Replace(original, "-flag", "-fresh", 1)
	if string(read(other)) != original || string(read(local+".lunabox.bak")) != flushed || !bytes.Equal(read(sp+".lunabox.bak"), raw) {
		t.Fatal("original config or other profile changed")
	}
	parsed, err := steamutils.ParseShortcutFile(read(sp))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := parsed.LaunchOptionsByID(appID); !ok || got != steamutils.WrapOptions(cli, "g3", "--slot 3") {
		t.Fatalf("shortcut options: %q", got)
	}
	r = apply(false)
	if r.NeedsRestart || starts != 1 || stops != 1 || r.Enabled != 0 || r.Skipped != 3 || len(r.Failures) != 0 || !bytes.Equal(read(local), first) || string(read(local+".lunabox.bak")) != flushed {
		t.Fatalf("repeat application: %+v", r)
	}
}

func TestSteamTimingRejectsDamagedConfigAndBuildsMissingBlocks(t *testing.T) {
	targets := []timingTarget{{game: models.Game{ID: "test"}, appID: "10"}}
	for _, broken := range []string{`"UserLocalConfigStore" {`, `"UserLocalConfigStore" { } "UserLocalConfigStore" { }`, `"UserLocalConfigStore" { "software" "bad" }`} {
		if _, _, err := editNativeTiming(broken, "/cli", targets, &SteamTimingResult{}, nil); err == nil {
			t.Fatalf("accepted %q", broken)
		}
	}
	updated, names, err := editNativeTiming(`"UserLocalConfigStore" { "unrelated" "\\path" }`, "/cli", targets, &SteamTimingResult{}, nil)
	if err != nil || len(names) != 1 {
		t.Fatal(updated, names, err)
	}
	again, names, err := editNativeTiming(updated, "/cli", targets, &SteamTimingResult{}, nil)
	if err != nil || len(names) != 0 || again != updated {
		t.Fatalf("missing nodes not stable: %v %v", names, err)
	}
	r := SteamTimingResult{}
	games := []models.Game{{ID: "A", SteamLaunchKind: "native", SteamLaunchID: "10"}, {ID: "B", SteamLaunchKind: "native", SteamLaunchID: "10"}}
	if got := timingTargets(games, "1", []steamNativeGame{{AppID: "10", InstallDir: "/games/A"}}, steamutils.NewShortcutFile(), &r, map[string]bool{}); len(got) != 0 || len(r.Failures) != 2 {
		t.Fatalf("ambiguous association: %v %+v", got, r)
	}
	targets[0].game.ID = "other"
	r = SteamTimingResult{}
	legacy := strings.Replace(updated, escapeSteamVDFString(steamutils.WrapOptions("/cli", "test", "")), "'/cli' wrap --game 'test' -- %command%", 1)
	_, _, err = editNativeTiming(legacy, "/cli", targets, &r, nil)
	if err != nil || len(r.Failures) != 1 || !strings.Contains(r.Failures[0], "wrapper") {
		t.Fatalf("mismatched wrapper: %+v, %v", r, err)
	}
}

func TestRepeatTimingRecognizesExistingWrapper(t *testing.T) {
	const cli = "/home/deck/.local/share/lunabox-steamos/lunacli"
	var targets []timingTarget
	var config strings.Builder
	config.WriteString(`"UserLocalConfigStore" { "Software" { "Valve" { "Steam" { "Apps" {`)
	for i := range 79 {
		id := fmt.Sprintf("dc65d11b-1eab-4702-ad32-%012x", 0x122087e2f638+int64(i))
		appID := fmt.Sprint(1604380 + i)
		targets = append(targets, timingTarget{game: models.Game{ID: id}, appID: appID})
		options := []string{
			"'" + cli + "' wrap --game '" + id + "' -- %command%",
			`MANGOHUD=1 "` + cli + `" wrap --game ` + id + ` -- %command% -fullscreen`,
			cli + "\twrap   --game \"" + id + "\"  --  %command%",
		}
		fmt.Fprintf(&config, ` "%s" { "LaunchOptions" "%s" }`, appID, escapeSteamVDFString(options[i%len(options)]))
	}
	config.WriteString(" } } } } }")
	var report SteamTimingResult
	got, changed, err := editNativeTiming(config.String(), cli, targets, &report, nil)
	if err != nil || got != config.String() || len(changed) != 0 || report.Skipped != len(targets) || len(report.Failures) != 0 {
		t.Fatalf("repeat batch: changed=%d report=%+v error=%v", len(changed), report, err)
	}
	// Rebuild after restoring a library with entirely different game UUIDs.
	protected := map[string]bool{}
	for i := range targets {
		targets[i].game.ID = fmt.Sprint("new-", i)
		targets[i].rebuild = true
		protected[targets[i].appID] = true
	}
	report = SteamTimingResult{}
	got, changed, err = editNativeTiming(config.String(), cli, targets, &report, protected)
	if err != nil || report.Enabled != 79 || len(changed) != 79 || len(report.Failures) > 0 || strings.Contains(got, "--game") || strings.Count(got, "lunabox-steamos-v1 %command%") != 79 || strings.Count(got, "MANGOHUD=1") != 26 || strings.Count(got, "-fullscreen") != 26 {
		t.Fatalf("migration: %+v %v", report, err)
	}
	report = SteamTimingResult{}
	repeated, changed, err := editNativeTiming(got, cli, targets, &report, protected)
	if err != nil || repeated != got || len(changed) > 0 || report.Skipped != 79 {
		t.Fatalf("second migration: %+v %v", report, err)
	}
}

func TestReimportSteamTimingPreservesPlayerOptionsAndCleansOrphans(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("STEAM_DIR", root)
	cli, err := steamutils.TimingCLIPath()
	if err != nil {
		t.Fatal(err)
	}
	write := func(path string, b []byte) {
		t.Helper()
		if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(path, b, 0600); e != nil {
			t.Fatal(e)
		}
	}
	write(filepath.Join(root, "steamapps/appmanifest_1030300.acf"), []byte(`"AppState" { "appid" "1030300" "installdir" "Silksong" }`))
	local := filepath.Join(root, "userdata/1/config/localconfig.vdf")
	old := "'" + cli + "' wrap --game '288e35b5-33ae-41a6-b01b-e10f114035cd' -- "
	newPrefix := "'" + cli + "' wrap -- "
	before := `"UserLocalConfigStore" { "Software" { "Valve" { "Steam" { "Apps" {
	"1030300" { "LaunchOptions" "A=1 gamemoderun ` + old + old + `%command% --user \"a b\" --path C:\games\data" }
	"20" { "LaunchOptions" "mangohud ` + old + `%command% --keep" }
	"21" { "LaunchOptions" "-novid" }
	} } } } }`
	write(local, []byte(before))
	sp := steamShortcutsPath(root, "1")
	short := steamutils.NewShortcutFile()
	active, err := short.Add("A", "/games/a.exe", old+"%command% --slot 3")
	if err != nil {
		t.Fatal(err)
	}
	deleted, err := short.Add("B", "/games/b.exe", "ENV=1 "+newPrefix+"%command% --foo")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := short.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	write(sp, raw)
	games := []models.Game{{ID: "new-cloud", SourceType: "steam", SourceID: "1030300"}, {ID: "new-shortcut", SteamUserID: "1", SteamLaunchKind: "shortcut", SteamLaunchID: steamutils.ShortcutLongID(active)}}
	running := true
	stops, starts := 0, 0
	client := timingSteamClient{rebuild: true, running: func() bool { return running }, stop: func(context.Context, string) error { stops++; running = false; return nil }, start: func(context.Context, string) error { starts++; running = true; return nil }}
	apply := func(approve bool) SteamTimingResult {
		t.Helper()
		r, e := client.configure(context.Background(), games, approve, func() error { return nil })
		if e != nil {
			t.Fatal(e)
		}
		return r
	}
	if r := apply(false); !r.NeedsRestart || stops != 0 {
		t.Fatal(r)
	}
	if r := apply(true); r.Enabled != 2 || r.Removed != 2 || len(r.Failures) > 0 || stops != 1 || starts != 1 {
		t.Fatalf("reimport: %+v", r)
	}
	got, err := os.ReadFile(local)
	if err != nil {
		t.Fatal(err)
	}
	guarded := steamutils.WrapOptions(cli, "new-cloud", "%command%")
	want := strings.Replace(strings.Replace(before, old+old+"%command%", escapeSteamVDFString(guarded), 1), old, "", 1)
	if string(got) != want {
		t.Fatalf("localconfig: %s", got)
	}
	data, err := os.ReadFile(sp)
	if err != nil {
		t.Fatal(err)
	}
	s, err := steamutils.ParseShortcutFile(data)
	if err != nil {
		t.Fatal(err)
	}
	if line, _ := s.LaunchOptionsByID(active); line != guarded+" --slot 3" {
		t.Fatal(line)
	}
	if line, _ := s.LaunchOptionsByID(deleted); line != "ENV=1 %command% --foo" {
		t.Fatal(line)
	}
	if r := apply(false); r.NeedsRestart || r.Skipped != 2 || r.Enabled+r.Removed != 0 || starts != 1 {
		t.Fatalf("repeat: %+v", r)
	}
	for path, want := range map[string][]byte{local: []byte(before), sp: raw} {
		if b, e := os.ReadFile(path + ".lunabox.bak"); e != nil || !bytes.Equal(b, want) {
			t.Fatal("missing or damaged backup", path, e)
		}
	}
}

func TestRemoveTimingWithoutLibrary(t *testing.T) {
	root := t.TempDir()
	t.Setenv("HOME", t.TempDir())
	t.Setenv("STEAM_DIR", root)
	cli, err := steamutils.TimingCLIPath()
	if err != nil {
		t.Fatal(err)
	}
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	if err := os.MkdirAll(filepath.Join(root, "steamapps"), 0700); err != nil {
		t.Fatal(err)
	}
	write(filepath.Join(root, "config/loginusers.vdf"), []byte(`"users" { "76561197960265729" { "MostRecent" "1" } }`))
	const profile = `"UserLocalConfigStore" { "Software" { "Valve" { "Steam" { "apps" {
		"10" { "LaunchOptions" "MANGOHUD=1 gamemoderun %command% --keep" }
		"20" { "LaunchOptions" "ENV=1 %command% -arg \"a b\"" }
		"30" { "LaunchOptions" "--other" }
	} } } } }`
	legacy := "'" + cli + "' wrap --game 'deleted' -- "
	before := strings.Replace(profile, "gamemoderun ", "gamemoderun "+legacy, 1)
	before = strings.Replace(before, "ENV=1 %command%", escapeSteamVDFString(steamutils.WrapOptions(cli, "", "ENV=1 %command%")), 1)
	local := filepath.Join(root, "userdata/1/config/localconfig.vdf")
	write(local, []byte(before))
	other := filepath.Join(root, "userdata/2/config/localconfig.vdf")
	write(other, []byte(before))
	short := steamutils.NewShortcutFile()
	sid, err := short.Add("Test", "/games/a.exe", "'"+cli+"' wrap -- %command% --slot 3")
	if err != nil {
		t.Fatal(err)
	}
	raw, err := short.MarshalBinary()
	if err != nil {
		t.Fatal(err)
	}
	sp := steamShortcutsPath(root, "1")
	write(sp, raw)
	running := true
	stops, starts, removals := 0, 0, 0
	client := timingSteamClient{rebuild: true, running: func() bool { return running }, stop: func(context.Context, string) error { stops++; running = false; return nil }, start: func(context.Context, string) error { starts++; running = true; return nil }, removeHelpers: func(context.Context) error { removals++; return nil }}
	run := func(approved bool) SteamTimingResult {
		t.Helper()
		r, err := client.configure(context.Background(), nil, approved, nil)
		if err != nil {
			t.Fatal(err)
		}
		return r
	}
	if r := run(false); !r.NeedsRestart || removals != 0 || stops != 0 || string(read(local)) != before {
		t.Fatalf("preview wrote data: %+v", r)
	}
	if r := run(true); !r.HelpersRetained || r.Removed != 3 || len(r.Failures) != 0 || removals != 0 || stops != 1 || starts != 1 {
		t.Fatalf("unsafe cleanup: %+v", r)
	}
	if string(read(local)) != profile || string(read(other)) != before || string(read(local+".lunabox.bak")) != before || !bytes.Equal(read(sp+".lunabox.bak"), raw) {
		t.Fatal("profile or backup changed unexpectedly")
	}
	cleaned, err := steamutils.ParseShortcutFile(read(sp))
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := cleaned.LaunchOptionsByID(sid); !ok || got != "%command% --slot 3" {
		t.Fatal(got)
	}
	write(other, []byte(profile))
	if r := run(false); r.NeedsRestart || r.HelpersRetained || r.Removed != 0 || removals != 1 || stops != 1 {
		t.Fatalf("expected only helper cleanup: %+v", r)
	}
}

func TestTimingFilesRollBackIfSteamReturns(t *testing.T) {
	var files []timingFile
	for _, name := range []string{"shortcuts.vdf", "localconfig.vdf"} {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte("user"), 0600); err != nil {
			t.Fatal(err)
		}
		files = append(files, timingFile{path: path, original: []byte("user"), updated: []byte("changed")})
	}
	checks := 0
	err := applyTimingFiles(files, func() bool { checks++; return checks == 2 })
	if err == nil {
		t.Fatal("expected interrupted batch")
	}
	for _, f := range files {
		b, e := os.ReadFile(f.path)
		if e != nil || !bytes.Equal(b, f.original) {
			t.Fatalf("rollback %s: %s %v", f.path, b, e)
		}
	}
}
