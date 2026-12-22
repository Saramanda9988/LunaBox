package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/natefinch/atomic"
	"lunabox/backend/utils/apputils"
	"lunabox/backend/utils/steamutils"
)

// The units and wrapper live in the user's home, never on SteamOS's read-only root.
// Copy the small CLI out of the transient AppImage mount; the service starts the
// original GUI binary in headless mode so it uses exactly the GUI's cloud credentials.
func enableSteamOS() error {
	cli, err := os.Executable()
	if err != nil {
		return err
	}
	gui := filepath.Join(filepath.Dir(cli), "LunaBox")
	if apputils.IsAppImageMode() {
		// AppRun exports the outer path explicitly. A copied wrapper started
		// from another AppImage can inherit that application's APPIMAGE instead.
		if strings.TrimSpace(os.Getenv("LUNABOX_APPIMAGE_PATH")) == "" {
			return errors.New("请从 LunaBox AppImage 的本地集成设置启用计时，或运行 AppImage cli steamos enable")
		}
		gui, err = apputils.GetAppImagePath()
		if err != nil {
			return err
		}
	}
	if apputils.IsPortableMode() {
		return errors.New("请从 LunaBox AppImage 或 Linux 安装版启用 SteamOS 集成")
	}
	if info, err := os.Stat(gui); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return fmt.Errorf("找不到 LunaBox: %s", gui)
	}
	target, err := steamutils.TimingCLIPath()
	if err != nil {
		return err
	}
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	bin := filepath.Dir(target)
	units := filepath.Join(config, "systemd/user")
	for _, dir := range []string{bin, units} {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	in, err := os.Open(cli)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := atomic.WriteFile(target, in); err != nil {
		return err
	}
	if err := os.Chmod(target, 0755); err != nil {
		return err
	}
	tmp, err := os.MkdirTemp(bin, ".install-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	link := filepath.Join(tmp, "LunaBox")
	if err := os.Symlink(gui, link); err != nil {
		return err
	}
	if err := os.Rename(link, filepath.Join(bin, "LunaBox")); err != nil {
		return err
	}
	for name, body := range steamUnits {
		if err := atomic.WriteFile(filepath.Join(units, name), strings.NewReader(body)); err != nil {
			return err
		}
	}
	for _, args := range [][]string{{"--user", "daemon-reload"}, {"--user", "enable", "--now", "lunabox-game.socket", "lunabox-game-retry.timer"}} {
		cmd := exec.Command("systemctl", args...)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		if err := cmd.Run(); err != nil {
			return err
		}
	}
	return nil
}

var steamUnits = map[string]string{
	"lunabox-game.socket": `[Unit]
Description=LunaBox Steam game sessions
[Socket]
ListenStream=%t/lunabox-game.sock
SocketMode=0600
RemoveOnStop=true
[Install]
WantedBy=sockets.target
`,
	"lunabox-game.service": `[Unit]
Description=LunaBox headless Steam session host
[Service]
ExecStart="%h/.local/share/lunabox-steamos/LunaBox" --headless
StandardInput=socket
StandardOutput=journal
`,
	"lunabox-game-retry.service": `[Unit]
Description=Retry pending LunaBox play records and saves
ConditionDirectoryNotEmpty=%E/LunaBox/backups/.steamos-pending
[Service]
Type=oneshot
ExecStart="%h/.local/share/lunabox-steamos/lunacli" steamos retry
`,
	"lunabox-game-retry.timer": `[Unit]
Description=Retry offline LunaBox sessions
[Timer]
OnCalendar=*:0/5
Persistent=true
[Install]
WantedBy=timers.target
`,
}
