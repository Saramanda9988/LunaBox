package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
	"lunabox/backend/utils/processutils"
	"lunabox/backend/utils/steamutils"
)

func steamCommand(args []string) (int, bool) {
	if len(args) == 0 {
		return 0, false
	}
	var err error
	var code int
	switch args[0] {
	case "wrap":
		switch {
		case len(args) >= 3 && args[1] == "--":
			code, err = wrapGame("", args[2:])
		case len(args) >= 5 && args[1] == "--game" && args[2] != "" && args[3] == "--":
			code, err = wrapGame(args[2], args[4:])
		default:
			err = errors.New("usage: lunacli wrap [--game ID] -- COMMAND [ARG...]")
		}
	case "steamos":
		switch {
		case len(args) == 2 && args[1] == "enable":
			err = enableSteamOS()
		case len(args) == 2 && args[1] == "retry":
			err = retrySteamOS()
		case (len(args) == 3 || len(args) == 4) && args[1] == "options":
			options := ""
			if len(args) == 4 {
				options = args[3]
			}
			var line string
			line, err = steamutils.TimingLaunchOptions(args[2], options)
			if err == nil {
				fmt.Println(line)
			}
		default:
			err = errors.New("usage: lunacli steamos enable | retry | options ID [LAUNCH_OPTIONS]")
		}
	default:
		return 0, false
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "LunaBox:", err)
		if code == 0 {
			code = 1
		}
	}
	return code, true
}

type steamConn struct {
	net.Conn
	enc     *json.Encoder
	dec     *json.Decoder
	process string
	skip    bool
}

func dialSteam() (*steamConn, error) {
	path := steamutils.WrapSocket()
	if path == "" {
		return nil, errors.New("XDG_RUNTIME_DIR is unavailable")
	}
	c, err := net.DialTimeout("unix", path+".gui", time.Second)
	if err != nil {
		c, err = net.DialTimeout("unix", path, 5*time.Second)
	}
	if err != nil {
		return nil, err
	}
	return &steamConn{Conn: c, enc: json.NewEncoder(c), dec: json.NewDecoder(c)}, nil
}

func (c *steamConn) request(m steamutils.SessionMessage) error {
	// Bound a failed activation (e.g. a moved AppImage). The deadline is per
	// exchange; playing the game itself has no time limit.
	if err := c.SetDeadline(time.Now().Add(5 * time.Minute)); err != nil {
		return err
	}
	defer c.SetDeadline(time.Time{})
	if err := c.enc.Encode(m); err != nil {
		return err
	}
	var reply steamutils.SessionReply
	if err := c.dec.Decode(&reply); err != nil {
		return err
	}
	// Old headless builds report a missing game as a plain error. Only accept
	// the exact lookup error, never a failed or interrupted save restore.
	if m.Op == "prepare" && (reply.Skip || reply.Error == "game not found with id: "+m.Game || (m.Game == "" && reply.Error == "invalid game ID")) {
		c.skip = true
		if reply.Error != "" {
			fmt.Fprintln(os.Stderr, "LunaBox: skipping tracking:", reply.Error)
		}
		return nil
	}
	if reply.Error != "" {
		return errors.New(reply.Error)
	}
	if m.Op == "prepare" {
		c.process = reply.Process
	}
	return nil
}

func retrySteamOS() error {
	c, err := dialSteam()
	if err != nil {
		return err
	}
	defer c.Close()
	return c.request(steamutils.SessionMessage{Op: "retry"})
}

// Steam sets these in the game's environment, not in the systemd user service.
// Non-Steam GameIDs encode the shortcut AppID in their high 32 bits.
func steamLaunchRequest(legacy string, args []string) (steamutils.SessionMessage, error) {
	m := steamutils.SessionMessage{Op: "prepare", Game: legacy}
	ids := []string{os.Getenv("SteamAppId"), os.Getenv("STEAM_COMPAT_APP_ID"), os.Getenv("SteamGameId")}
	if dir := filepath.Clean(os.Getenv("STEAM_COMPAT_DATA_PATH")); filepath.Base(filepath.Dir(dir)) == "compatdata" {
		ids = append(ids, filepath.Base(dir))
	}
	// Steam can put the launch context on reaper's command line before it has
	// exported the game's variables. Only trust its explicit SteamLaunch marker.
	for i, arg := range args {
		if i > 0 && filepath.Base(args[i-1]) == "reaper" && arg == "SteamLaunch" && i+1 < len(args) && strings.HasPrefix(args[i+1], "AppId=") {
			ids = append(ids, strings.TrimPrefix(args[i+1], "AppId="))
			break
		}
	}
	for _, raw := range ids {
		if raw == "" || raw == "0" {
			continue
		}
		v, e := strconv.ParseUint(raw, 10, 64)
		if e != nil || v == 0 {
			return m, fmt.Errorf("invalid Steam identity %q", raw)
		}
		if v > 1<<32-1 {
			short, ok := steamutils.ShortcutAppIDFromLongID(raw)
			if !ok || steamutils.ShortcutLongID(short) != raw {
				return m, fmt.Errorf("unknown Steam GameID %q", raw)
			}
			v = uint64(short)
		}
		normalized := strconv.FormatUint(v, 10)
		if m.AppID != "" && normalized != m.AppID {
			return m, errors.New("conflicting Steam game identifiers")
		}
		m.AppID = normalized
	}
	if len(args) > 0 && filepath.IsAbs(args[0]) {
		m.Executable = args[0]
	}
	for i, arg := range args {
		if i > 0 && (args[i-1] == "waitforexitandrun" || args[i-1] == "run") && filepath.IsAbs(arg) && strings.EqualFold(filepath.Ext(arg), ".exe") {
			m.Executable = arg
			break
		}
	}
	return m, nil
}

func wrapGame(id string, args []string) (int, error) {
	var c *steamConn
	// Steam launched on behalf of the desktop already has a session owner. A
	// disabled integration also leaves old shortcut commands playable.
	if _, err := os.Stat(steamutils.WrapSocket()); err == nil && (id == "" || !steamutils.DesktopOwnsLaunch(id)) {
		request, err := steamLaunchRequest(id, args)
		if err == nil {
			c, err = dialSteam()
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "LunaBox: skipping tracking:", err)
		} else {
			defer c.Close()
			if err := c.request(request); err != nil {
				return 1, err
			}
			if c.skip {
				c = nil
			}
		}
	}
	if err := unix.Prctl(unix.PR_SET_CHILD_SUBREAPER, 1, 0, 0, 0); err != nil {
		return 1, err
	}
	cmd := exec.Command(args[0], args[1:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	sigs := make(chan os.Signal, 4)
	signal.Notify(sigs, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigs)
	if err := cmd.Start(); err != nil {
		return 1, err
	}
	start := time.Now()
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for {
			select {
			case sig := <-sigs:
				_ = syscall.Kill(-cmd.Process.Pid, sig.(syscall.Signal))
			case <-stop:
				return
			}
		}
	}()
	// The command may finish during the start acknowledgement; timestamp its
	// actual lifetime in the waiter, not after the database responds.
	var code int
	var waitErr error
	var end time.Time
	done := make(chan struct{})
	go func() { code, waitErr = waitTree(cmd); end = time.Now(); close(done) }()
	var startErr error
	if c != nil {
		if c.process != "" {
			if observed, ok := waitForProtonGame(c.process, done); ok {
				start = observed
			} else {
				<-done
				start = end
				fmt.Fprintln(os.Stderr, "LunaBox: 未观测到游戏进程，跳过计时:", c.process)
			}
		}
		startErr = c.request(steamutils.SessionMessage{Op: "started", At: start})
	}
	<-done
	if c != nil && startErr == nil && waitErr == nil {
		waitErr = c.request(steamutils.SessionMessage{Op: "finished", Seconds: max(0, int(end.Sub(start)/time.Second))})
	}
	return code, errors.Join(startErr, waitErr)
}

// Do not count shader preparation, prefix setup or an unsuccessful Proton
// launch. Match descendants of the subreaper, never another Wine prefix.
func waitForProtonGame(target string, done <-chan struct{}) (time.Time, bool) {
	tick := time.NewTicker(250 * time.Millisecond)
	defer tick.Stop()
	comm := target
	if len(comm) > 15 {
		comm = comm[:15]
	} // Linux TASK_COMM_LEN
	for {
		procs, _ := processutils.GetDescendantProcessDetails(uint32(os.Getpid()))
		for _, p := range procs {
			if strings.EqualFold(p.Name, comm) || (len(p.CommandLine) > 0 && strings.EqualFold(filepath.Base(strings.ReplaceAll(p.CommandLine[0], `\`, "/")), target)) {
				return time.Now(), true
			}
		}
		select {
		case <-done:
			return time.Time{}, false
		case <-tick.C:
		}
	}
}

func waitTree(cmd *exec.Cmd) (int, error) {
	err := cmd.Wait()
	code := 0
	if err != nil {
		var exit *exec.ExitError
		if !errors.As(err, &exit) {
			return 1, err
		}
		st := exit.Sys().(syscall.WaitStatus)
		code = st.ExitStatus()
		if st.Signaled() {
			code = 128 + int(st.Signal())
		}
	}
	// Double-forked and setsid() descendants are reparented to the subreaper.
	// ECHILD means the launcher and all adopted descendants have exited.
	for {
		_, err := unix.Wait4(-1, nil, 0, nil)
		if errors.Is(err, unix.ECHILD) {
			return code, nil
		}
		if err != nil && !errors.Is(err, unix.EINTR) {
			return code, err
		}
	}
}
