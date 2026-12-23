package main

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"lunabox/backend/utils/steamutils"
)

func TestSteamIdentityFromEnvironment(t *testing.T) {
	for _, key := range []string{"SteamAppId", "SteamGameId", "STEAM_COMPAT_APP_ID", "STEAM_COMPAT_DATA_PATH"} {
		t.Setenv(key, "")
	}
	t.Setenv("SteamAppId", "1030300")
	t.Setenv("SteamGameId", "1030300")
	t.Setenv("STEAM_COMPAT_DATA_PATH", "/deck/steamapps/compatdata/1030300/")
	m, err := steamLaunchRequest("old", []string{"proton", "waitforexitandrun", "/games/Skong.exe"})
	if err != nil || m.AppID != "1030300" || m.Game != "old" || m.Executable != "/games/Skong.exe" {
		t.Fatalf("native: %+v %v", m, err)
	}
	t.Setenv("STEAM_COMPAT_APP_ID", "1604380")
	if _, err := steamLaunchRequest("", nil); err == nil {
		t.Fatal("conflicting IDs should disable tracking")
	}
	t.Setenv("STEAM_COMPAT_APP_ID", "0")
	t.Setenv("SteamAppId", "0")
	t.Setenv("SteamGameId", steamutils.ShortcutLongID(2147483660))
	t.Setenv("STEAM_COMPAT_DATA_PATH", "/deck/steamapps/compatdata/2147483660")
	m, err = steamLaunchRequest("", nil)
	if err != nil || m.AppID != "2147483660" {
		t.Fatalf("shortcut: %+v %v", m, err)
	}
	t.Setenv("SteamGameId", "")
	t.Setenv("STEAM_COMPAT_DATA_PATH", "")
	m, err = steamLaunchRequest("", []string{"reaper", "SteamLaunch", "AppId=1234", "--", "game"})
	if err != nil || m.AppID != "1234" {
		t.Fatalf("reaper: %+v %v", m, err)
	}
}

func TestSteamMissingGameDoesNotBlockLaunch(t *testing.T) {
	if os.Getenv("LUNABOX_MISSING_TEST") == "1" {
		args := []string{"wrap", "--", "/bin/echo", "WRAP_OK"}
		if os.Getenv("LEGACY") == "1" {
			args = append([]string{"wrap", "--game", "old"}, args[1:]...)
		}
		code, _ := steamCommand(args)
		os.Exit(code)
	}
	for _, tc := range []struct {
		name, legacy string
		reply        steamutils.SessionReply
		run          bool
	}{
		{"no match", "", steamutils.SessionReply{Skip: true, Error: "not found"}, true},
		{"legacy headless", "1", steamutils.SessionReply{Error: "game not found with id: old"}, true},
		{"restore failure", "", steamutils.SessionReply{Error: "restore failed"}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			t.Setenv("XDG_RUNTIME_DIR", dir)
			l, err := net.ListenUnix("unix", &net.UnixAddr{Name: steamutils.WrapSocket(), Net: "unix"})
			if err != nil {
				t.Fatal(err)
			}
			defer l.Close()
			l.SetDeadline(time.Now().Add(5 * time.Second))
			cmd := exec.Command(os.Args[0], "-test.run=^TestSteamMissingGameDoesNotBlockLaunch$")
			cmd.Env = append(os.Environ(), "LUNABOX_MISSING_TEST=1", "LEGACY="+tc.legacy, "SteamAppId=1030300", "SteamGameId=", "STEAM_COMPAT_APP_ID=", "STEAM_COMPAT_DATA_PATH=")
			var output strings.Builder
			cmd.Stdout = &output
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer cmd.Process.Kill()
			c, err := l.Accept()
			if err != nil {
				t.Fatal(err)
			}
			defer c.Close()
			c.SetDeadline(time.Now().Add(5 * time.Second))
			var m steamutils.SessionMessage
			if err := json.NewDecoder(c).Decode(&m); err != nil || m.Op != "prepare" || m.AppID != "1030300" {
				t.Fatalf("prepare: %+v %v", m, err)
			}
			if err := json.NewEncoder(c).Encode(tc.reply); err != nil {
				t.Fatal(err)
			}
			c.Close()
			err = cmd.Wait()
			if (err == nil) != tc.run || (output.String() == "WRAP_OK\n") != tc.run {
				t.Fatalf("output=%q exit=%v", output.String(), err)
			}
		})
	}
}

func TestWrapWaitsForReparentedGame(t *testing.T) {
	if os.Getenv("LUNABOX_WRAP_TEST_CHILD") == "1" {
		code, err := wrapGame("test", []string{"sh", "-c", `(sleep 0.1; printf '%s' "$2" > "$1") </dev/null >/dev/null 2>&1 & exit 23`, "launcher", os.Getenv("RESULT"), `a b;'$HOME`})
		if err != nil {
			t.Fatal(err)
		}
		os.Exit(code)
	}
	result := filepath.Join(t.TempDir(), "game result")
	cmd := exec.Command(os.Args[0], "-test.run=^TestWrapWaitsForReparentedGame$")
	cmd.Env = append(os.Environ(), "LUNABOX_WRAP_TEST_CHILD=1", "XDG_RUNTIME_DIR="+t.TempDir(), "RESULT="+result)
	if err := cmd.Run(); err == nil || cmd.ProcessState.ExitCode() != 23 {
		t.Fatalf("launcher status: %v", err)
	}
	data, err := os.ReadFile(result)
	if err != nil || string(data) != `a b;'$HOME` {
		t.Fatalf("adopted child did not finish with original argv: %q, %v", data, err)
	}
}

func TestWrapTimesGameAfterProtonSetup(t *testing.T) {
	if os.Getenv("LUNABOX_TEST_PROTON") == "1" {
		code, err := wrapGame("game", []string{"sh", "-c", `sleep 1; "$1" 2 & exit 7`, "launcher", os.Getenv("GAME_EXE")})
		if err != nil {
			t.Fatal(err)
		}
		os.Exit(code)
	}
	dir := t.TempDir()
	t.Setenv("XDG_RUNTIME_DIR", dir)
	game := filepath.Join(dir, "Demo Game.exe")
	sleep, err := exec.LookPath("sleep")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sleep, game); err != nil {
		t.Fatal(err)
	}
	l, err := net.ListenUnix("unix", &net.UnixAddr{Name: steamutils.WrapSocket(), Net: "unix"})
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	l.SetDeadline(time.Now().Add(10 * time.Second))
	cmd := exec.Command(os.Args[0], "-test.run=^TestWrapTimesGameAfterProtonSetup$")
	cmd.Env = append(os.Environ(), "LUNABOX_TEST_PROTON=1", "GAME_EXE="+game)
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	c, err := l.Accept()
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	c.SetDeadline(time.Now().Add(10 * time.Second))
	e, d := json.NewEncoder(c), json.NewDecoder(c)
	read := func(op string) steamutils.SessionMessage {
		t.Helper()
		var m steamutils.SessionMessage
		if err := d.Decode(&m); err != nil || m.Op != op {
			t.Fatalf("expected %s: %+v %v", op, m, err)
		}
		return m
	}
	ack := func(r steamutils.SessionReply) {
		if err := e.Encode(r); err != nil {
			t.Fatal(err)
		}
	}
	read("prepare")
	allowed := time.Now()
	ack(steamutils.SessionReply{Process: filepath.Base(game)})
	m := read("started")
	if m.At.Sub(allowed) < time.Second {
		t.Fatal("counted launcher setup before game appeared")
	}
	ack(steamutils.SessionReply{})
	m = read("finished")
	if m.Seconds < 1 || m.Seconds > 2 {
		t.Fatalf("counted %ds; setup is 1s and game runs 2s", m.Seconds)
	}
	ack(steamutils.SessionReply{})
	if err := cmd.Wait(); err == nil || cmd.ProcessState.ExitCode() != 7 {
		t.Fatalf("launcher status: %v", err)
	}
}
