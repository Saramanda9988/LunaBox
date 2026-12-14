package main

import (
	"encoding/json"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"

	"lunabox/backend/utils/steamutils"
)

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
