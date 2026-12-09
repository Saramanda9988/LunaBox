package steamutils

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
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
	line, _ := TimingLaunchOptions(gameID, options)
	return line
}

// TimingLaunchOptions also returns the original line when the integration is
// unavailable or the existing wrapper conflicts, so import never nests it.
func TimingLaunchOptions(gameID, options string) (string, error) {
	if !wrapEnabled() {
		return options, errors.New("请先启用 SteamOS 集成")
	}
	cli, err := TimingCLIPath()
	if err != nil {
		return options, err
	}
	if info, err := os.Stat(cli); err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 == 0 {
		return options, fmt.Errorf("SteamOS 计时程序不可用: %s", cli)
	}
	return EnsureWrapOptions(cli, gameID, options)
}

func TimingCLIPath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".local/share/lunabox-steamos/lunacli"), nil
}

func WrapOptions(cli, id, options string) string {
	line, _ := EnsureWrapOptions(cli, id, options)
	return line
}

// EnsureWrapOptions compares the invocation, not its spelling. Never rebuild
// an existing command line from tokens: its environment and escaping are the user's.
func EnsureWrapOptions(cli, id, options string) (string, error) {
	words := launchOptionWords(options)
	for i, word := range words {
		if word == "%command%" {
			break
		}
		// A nested shell script is opaque. Do not insert a second wrapper
		// into its quoted command string or try to evaluate it.
		if strings.Contains(word, "%command%") && strings.Contains(word, " wrap --game ") {
			return options, errors.New("cannot verify embedded wrapper in LaunchOptions; leaving it unchanged")
		}
		if i == 0 || i+1 >= len(words) || word != "wrap" || words[i+1] != "--game" {
			continue
		}
		if !sameTimingCLI(cli, words[i-1]) {
			return options, fmt.Errorf("LaunchOptions wrapper uses %q; expected %q", words[i-1], cli)
		}
		if i+4 >= len(words) || words[i+3] != "--" || words[i+4] != "%command%" {
			return options, errors.New("unrecognized lunacli wrapper in LaunchOptions; leaving it unchanged")
		}
		if words[i+2] != id {
			return options, fmt.Errorf("LaunchOptions wrapper is linked to game %q; expected %q", words[i+2], id)
		}
		return options, nil
	}
	quote := func(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
	prefix := quote(cli) + " wrap --game " + quote(id) + " -- "
	if strings.Contains(options, "%command%") {
		return strings.Replace(options, "%command%", prefix+"%command%", 1), nil
	}
	if options == "" {
		return prefix + "%command%", nil
	}
	return prefix + "%command% " + options, nil
}

func sameTimingCLI(expected, actual string) bool {
	if actual == expected {
		return true
	}
	if actual == "lunacli" {
		actual, _ = exec.LookPath(actual)
	}
	if !filepath.IsAbs(actual) {
		return false
	}
	a, err := os.Stat(actual)
	if err != nil {
		return false
	}
	b, err := os.Stat(expected)
	return err == nil && os.SameFile(a, b)
}

// Decode literal shell words for comparison only. Do not evaluate variables,
// substitutions or commands. Treat unquoted shell operators as word boundaries.
func launchOptionWords(line string) []string {
	var words []string
	for i := 0; i < len(line); {
		if strings.ContainsRune(" \t\r\n", rune(line[i])) {
			i++
			continue
		}
		if strings.ContainsRune(";&|()<>", rune(line[i])) {
			words = append(words, line[i:i+1])
			i++
			continue
		}
		var word strings.Builder
		var quote byte
		for i < len(line) {
			ch := line[i]
			if quote == 0 && strings.ContainsRune(" \t\r\n;&|()<>", rune(ch)) {
				break
			}
			i++
			switch {
			case quote == 0 && (ch == '\'' || ch == '"'):
				quote = ch
			case quote != 0 && ch == quote:
				quote = 0
			case ch == '\\' && quote != '\'' && i < len(line) && (quote == 0 || strings.ContainsRune("\\\"$`\n", rune(line[i]))):
				if line[i] != '\n' {
					word.WriteByte(line[i])
				}
				i++
			default:
				word.WriteByte(ch)
			}
		}
		words = append(words, word.String())
	}
	return words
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
