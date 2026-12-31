package steamutils

import (
	"context"
	"debug/buildinfo"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/natefinch/atomic"
)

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

func userSystemctl(ctx context.Context, args ...string) error {
	output, err := exec.CommandContext(ctx, "systemctl", append([]string{"--user"}, args...)...).CombinedOutput()
	if err != nil {
		return fmt.Errorf("systemctl --user %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return nil
}

func InstallTimingUnits() error {
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	units := filepath.Join(config, "systemd/user")
	if err := os.MkdirAll(units, 0700); err != nil {
		return err
	}
	for name, body := range steamUnits {
		if err := atomic.WriteFile(filepath.Join(units, name), strings.NewReader(body)); err != nil {
			return err
		}
	}
	ctx := context.Background()
	if err := userSystemctl(ctx, "daemon-reload"); err != nil {
		return err
	}
	return userSystemctl(ctx, "enable", "--now", "lunabox-game.socket", "lunabox-game-retry.timer")
}

// RemoveTimingHelpers is called only after committing Steam's config and
// checking all accounts for remaining references. Never follow the AppImage
// symlink for deletion, or delete a user's replacement files or pending saves.
func RemoveTimingHelpers(ctx context.Context) error {
	config, err := os.UserConfigDir()
	if err != nil {
		return err
	}
	cli, err := TimingCLIPath()
	if err != nil {
		return err
	}
	units := filepath.Join(config, "systemd/user")
	var files, enableable, services []string
	for _, name := range []string{"lunabox-game-retry.timer", "lunabox-game.socket", "lunabox-game-retry.service", "lunabox-game.service"} {
		path := filepath.Join(units, name)
		body, err := os.ReadFile(path)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if string(body) != steamUnits[name] {
			return fmt.Errorf("modified systemd unit left in place: %s", path)
		}
		files = append(files, path)
		if strings.HasSuffix(name, ".service") {
			services = append(services, name)
		} else {
			enableable = append(enableable, name)
		}
	}
	if len(enableable) > 0 {
		if err := userSystemctl(ctx, append([]string{"disable", "--now"}, enableable...)...); err != nil {
			return err
		}
	}
	if len(services) > 0 {
		if err := userSystemctl(ctx, append([]string{"stop"}, services...)...); err != nil {
			return err
		}
	}
	for _, path := range files {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	if len(files) > 0 {
		if err := userSystemctl(ctx, "daemon-reload"); err != nil {
			return err
		}
	}
	bin := filepath.Dir(cli)
	if info, err := os.Lstat(bin); errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	} else if !info.IsDir() {
		return fmt.Errorf("unexpected Steam helper directory: %s", bin)
	}
	link := filepath.Join(bin, "LunaBox")
	if _, err := os.Readlink(link); err == nil {
		if err := os.Remove(link); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if info, err := os.Lstat(cli); err == nil {
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unexpected Steam helper: %s", cli)
		}
		build, err := buildinfo.ReadFile(cli)
		if err != nil || build.Path != "lunabox/desktop/cmd/lunacli" {
			return fmt.Errorf("unrecognized executable left in place: %s", cli)
		}
		if err := os.Remove(cli); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	_ = os.Remove(bin) // succeeds only if empty
	return nil
}
