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

// Keep Steam's command outside the script: sh receives it as positional
// arguments and execs exactly once, even if the game returns a non-zero code.
// A distinct $0 records whether we added the placeholder to an argument-only
// launch option, so removal can restore the original input without a sidecar.
const (
	timingMarker    = "lunabox-steamos-v1"
	timingGuard     = `/bin/sh -c 'd="$HOME/.local/share/lunabox-steamos"; if [ -f "$d/lunacli" ] && [ -x "$d/lunacli" ] && [ -f "$d/LunaBox" ] && [ -x "$d/LunaBox" ]; then exec "$d/lunacli" wrap -- "$@"; fi; exec "$@"' ` + timingMarker
	timingGuardArgs = timingGuard + "-args"
)

// Incremental setup keeps a working legacy binding. Newly installed wrappers
// resolve the Steam identity at launch, never embedding a database ID.
func EnsureWrapOptions(cli, id, options string) (string, error) {
	return editWrapOptions(cli, id, options, false, false)
}

// ReimportWrapOptions replaces only the verified LunaBox prefix immediately
// preceding %command%. The rest of the string is never split and re-quoted.
func ReimportWrapOptions(cli, options string, remove bool) (string, error) {
	return editWrapOptions(cli, "", options, true, remove)
}

func editWrapOptions(cli, id, options string, rebuild, remove bool) (string, error) {
	if remove && !strings.Contains(options, "lunacli") && !strings.Contains(options, timingMarker) {
		return options, nil
	}
	words, err := launchOptionWords(options)
	if err != nil {
		return options, err
	}
	unsafe := errors.New("cannot safely edit LaunchOptions; leaving it unchanged")
	command := -1
	for i, w := range words {
		if strings.Contains(w.text, "%command%") {
			if options[w.start:w.end] != "%command%" || command >= 0 {
				return options, unsafe
			}
			command = i
		}
	}
	start := command
	implicit := false
	for start >= 3 {
		// The marker alone is not ownership: an edited script may contain
		// user commands, so require the exact, versioned template as well.
		if strings.HasPrefix(words[start-1].text, timingMarker) {
			if start < 4 {
				return options, unsafe
			}
			guard := options[words[start-4].start:words[start-1].end]
			if guard != timingGuard && guard != timingGuardArgs {
				return options, unsafe
			}
			implicit = implicit || guard == timingGuardArgs
			start -= 4
			continue
		}
		if words[start-1].text != "--" {
			break
		}
		index := start - 3
		legacy := ""
		if start >= 5 && words[start-4].text == "wrap" && words[start-3].text == "--game" {
			index = start - 5
			legacy = words[start-2].text
			if legacy == "" {
				return options, unsafe
			}
		}
		if words[index+1].text != "wrap" {
			break
		}
		if !sameTimingCLI(cli, words[index].text) {
			return options, errors.New("unknown wrapper in LaunchOptions; leaving it unchanged")
		}
		if !rebuild && legacy != "" && legacy != id {
			return options, fmt.Errorf("LaunchOptions wrapper is linked to game %q; expected %q", legacy, id)
		}
		start = index
	}
	// An interrupted wrapper, shell script or a different tool using the same
	// syntax is not a safe target. In particular, never wrap it a second time.
	for i, w := range words {
		if start >= 0 && i >= start {
			break
		}
		if strings.Contains(w.text, timingMarker) || w.text == "wrap" && i > 0 && (sameTimingCLI(cli, words[i-1].text) || i+1 < len(words) && words[i+1].text == "--game") {
			return options, unsafe
		}
	}
	prefix := timingGuard + " "
	if start != command {
		if !rebuild {
			return options, nil
		}
		before, after := options[:words[start].start], options[words[command].end:]
		if remove {
			if implicit && before == "" {
				return strings.TrimPrefix(after, " "), nil
			}
			if !implicit && before == "" && after == "" && !strings.Contains(options, timingMarker) {
				return "", nil
			}
			return before + "%command%" + after, nil
		}
		if implicit {
			prefix = timingGuardArgs + " "
		}
		return before + prefix + "%command%" + after, nil
	}
	if remove {
		return options, nil
	}
	if command >= 0 {
		pos := words[command].start
		return options[:pos] + prefix + options[pos:], nil
	}
	if options == "" {
		return timingGuardArgs + " %command%", nil
	}
	return timingGuardArgs + " %command% " + options, nil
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

type launchWord struct {
	text       string
	start, end int
}

// Only decode literal words for comparison. Refuse shell control flow, command
// substitutions and unbalanced quoting rather than guessing what to remove.
func launchOptionWords(line string) ([]launchWord, error) {
	var words []launchWord
	unsafe := errors.New("complex Shell LaunchOptions; leaving them unchanged")
	for i := 0; i < len(line); {
		if strings.ContainsRune(" \t", rune(line[i])) {
			i++
			continue
		}
		start := i
		if line[i] == '#' {
			return nil, unsafe
		}
		var word strings.Builder
		var quote byte
		for i < len(line) {
			ch := line[i]
			if quote == 0 && strings.ContainsRune(" \t", rune(ch)) {
				break
			}
			if quote == 0 && strings.ContainsRune(";&|()<>", rune(ch)) || ch == '\r' || ch == '\n' || (quote != '\'' && (ch == '`' || strings.HasPrefix(line[i:], "$("))) {
				return nil, unsafe
			}
			i++
			switch {
			case quote == 0 && (ch == '\'' || ch == '"'):
				quote = ch
			case quote != 0 && ch == quote:
				quote = 0
			case ch == '\\' && quote != '\'' && (i == len(line) || line[i] == '\n'):
				return nil, unsafe
			case ch == '\\' && quote != '\'' && (quote == 0 || strings.ContainsRune("\\\"$`", rune(line[i]))):
				word.WriteByte(line[i])
				i++
			default:
				word.WriteByte(ch)
			}
		}
		if quote != 0 {
			return nil, unsafe
		}
		words = append(words, launchWord{word.String(), start, i})
	}
	return words, nil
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
