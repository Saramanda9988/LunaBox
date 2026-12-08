package steamutils

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/sys/unix"
)

// The user socket is present only after explicitly enabling the SteamOS integration.
func WrapSocket() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Join(dir, "lunabox-game.sock")
}

func wrapEnabled() bool {
	info, err := os.Lstat(WrapSocket())
	return err == nil && info.Mode()&os.ModeSocket != 0
}

// ShortcutLaunchOptions adds the wrapper only to the VDF copy. Keep the executable
// (and therefore shortcut identity / Proton prefix) and the stored user options intact.
func ShortcutLaunchOptions(gameID, options string) string {
	if !wrapEnabled() {
		return options
	}
	cli, err := TimingCLIPath()
	if err != nil {
		return options
	}
	if info, err := os.Stat(cli); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return options
	}
	return WrapOptions(cli, gameID, options)
}

func TimingCLIPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local/share/lunabox-steamos/lunacli"), nil
}

func WrapOptions(cli, id, options string) string {
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	prefix := quote(cli) + " wrap --game " + quote(id) + " -- "
	if strings.Contains(options, prefix) {
		return options
	}
	if strings.Contains(options, "%command%") {
		return strings.Replace(options, "%command%", prefix+"%command%", 1)
	}
	if options == "" {
		return prefix + "%command%"
	}
	return prefix + "%command% " + options
}

func desktopLaunchMarker(id string) string {
	return filepath.Join(filepath.Dir(WrapSocket()), fmt.Sprintf("lunabox-launch-%x.lock", sha256.Sum256([]byte(id))))
}

// Steam is already running, so the environment of a GUI that issued steam:// cannot
// carry a token to the wrapper. An advisory lock marks that particular game instead.
func MarkDesktopLaunch(id string) (func(), error) {
	if !wrapEnabled() {
		return nil, nil
	}
	f, err := os.OpenFile(desktopLaunchMarker(id), os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	return func() { f.Close() }, nil
}

func DesktopOwnsLaunch(id string) bool {
	if WrapSocket() == "" {
		return false
	}
	f, err := os.Open(desktopLaunchMarker(id))
	if err != nil {
		return false
	}
	defer f.Close()
	return errors.Is(unix.Flock(int(f.Fd()), unix.LOCK_SH|unix.LOCK_NB), unix.EWOULDBLOCK)
}

// Reserve a game before the pre-launch restore. Desktop launches use the
// exclusive side of the first lock; two independent wrappers also conflict.
func ReserveWrappedLaunch(id string) (func(), error) {
	marker := desktopLaunchMarker(id)
	f, err := os.OpenFile(marker, os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		return nil, err
	}
	if err := unix.Flock(int(f.Fd()), unix.LOCK_SH|unix.LOCK_NB); err != nil {
		f.Close()
		return nil, err
	}
	g, err := os.OpenFile(marker+".wrap", os.O_CREATE|os.O_RDWR, 0600)
	if err != nil {
		f.Close()
		return nil, err
	}
	if err := unix.Flock(int(g.Fd()), unix.LOCK_EX|unix.LOCK_NB); err != nil {
		f.Close()
		g.Close()
		return nil, fmt.Errorf("Steam 会话正在运行: %w", err)
	}
	return func() { g.Close(); f.Close() }, nil
}
