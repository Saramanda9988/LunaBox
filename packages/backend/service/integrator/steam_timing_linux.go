package integrator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/natefinch/atomic"
	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/utils/steamutils"
)

type timingTarget struct {
	game       models.Game
	appID      string
	shortcutID uint32
}

func (r *SteamTimingResult) fail(g models.Game, reason string) {
	r.Failures = append(r.Failures, g.Name+": "+reason)
}

func (t timingTarget) options(cli, old string, result *SteamTimingResult) (string, bool) {
	next := steamutils.WrapOptions(cli, t.game.ID, old)
	if next == old {
		result.Skipped++
		return old, false
	}
	if strings.Contains(old, " wrap --game ") {
		result.fail(t.game, "LaunchOptions already contains another game wrapper")
		return old, false
	}
	return next, true
}

// Match only installed Steam apps or shortcuts already present in this user's
// file. Never create a shortcut, change its AppID or redirect a different user.
func timingTargets(games []models.Game, user string, installed []steamNativeGame, shortcuts *steamutils.ShortcutFile, result *SteamTimingResult) []timingTarget {
	known := make(map[string]bool, len(installed))
	for _, g := range installed {
		known[g.AppID] = true
	}
	var matches []timingTarget
	counts := map[string]int{}
	for _, g := range games {
		if g.SteamUserID != "" && g.SteamUserID != user {
			continue
		}
		t := timingTarget{game: g}
		switch {
		case g.SteamLaunchKind == "shortcut":
			id, valid := steamutils.ShortcutAppIDFromLongID(g.SteamLaunchID)
			if !valid {
				result.fail(g, "invalid Steam shortcut ID")
				continue
			}
			if _, ok := shortcuts.LaunchOptionsByID(id); !ok {
				result.Skipped++
				continue
			}
			t.appID = strconv.FormatUint(uint64(id), 10)
			t.shortcutID = id
		case g.SteamLaunchKind == "native" && known[g.SteamLaunchID]:
			t.appID = g.SteamLaunchID
		case g.SourceType == enums.Steam && known[g.SourceID]:
			t.appID = g.SourceID
		default:
			if native, ok := findNativeSteamGameInList(installed, g); ok {
				t.appID = native.AppID
			} else if id, ok := shortcuts.Find(g.Path, ""); ok {
				t.appID = strconv.FormatUint(uint64(id), 10)
				t.shortcutID = id
			} else {
				continue
			}
		}
		if steamCompatibilityNativeAppID(t.appID) != t.appID {
			result.fail(g, "invalid Steam AppID")
			continue
		}
		counts[t.appID]++
		matches = append(matches, t)
	}
	targets := matches[:0]
	for _, t := range matches {
		if counts[t.appID] > 1 {
			result.fail(t.game, "multiple LunaBox records for Steam AppID "+t.appID)
			continue
		}
		targets = append(targets, t)
	}
	return targets
}

type timingFile struct {
	path              string
	original, updated []byte
	names             []string
}

func planTimingFiles(root, user, cli string, games []models.Game, result *SteamTimingResult) ([]timingFile, error) {
	installed, err := listNativeSteamGames(root)
	if err != nil {
		return nil, err
	}
	shortPath := steamShortcutsPath(root, user)
	shortcuts, original, _, err := readSteamShortcutFile(shortPath)
	if err != nil {
		return nil, err
	}
	var files []timingFile
	var native []timingTarget
	var changed []string
	for _, t := range timingTargets(games, user, installed, shortcuts, result) {
		if t.shortcutID == 0 {
			native = append(native, t)
			continue
		}
		old, ok := shortcuts.LaunchOptionsByID(t.shortcutID)
		if !ok {
			result.fail(t.game, "missing shortcut LaunchOptions")
			continue
		}
		if next, change := t.options(cli, old, result); change {
			shortcuts.SetLaunchOptionsByID(t.shortcutID, next)
			changed = append(changed, t.game.Name)
		}
	}
	if len(changed) > 0 {
		data, err := shortcuts.MarshalBinary()
		if err != nil {
			return nil, err
		}
		files = append(files, timingFile{shortPath, original, data, changed})
	}
	if len(native) > 0 {
		path := filepath.Join(filepath.Dir(shortPath), "localconfig.vdf")
		data, err := os.ReadFile(path)
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		text := string(data)
		if errors.Is(err, os.ErrNotExist) {
			text = "\"UserLocalConfigStore\"\n{\n}\n"
			data = nil
		}
		updated, names, err := editNativeTiming(text, cli, native, result)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if len(names) > 0 {
			files = append(files, timingFile{path, data, []byte(updated), names})
		}
	}
	return files, nil
}

func (f timingFile) save() error {
	current, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) && f.original == nil {
		return atomic.WriteFile(f.path, bytes.NewReader(f.updated))
	}
	if err != nil {
		return err
	}
	if f.original == nil || !bytes.Equal(current, f.original) {
		return fmt.Errorf("Steam config changed; retry: %s", f.path)
	}
	if err := atomic.WriteFile(f.path+".lunabox.bak", bytes.NewReader(current)); err != nil {
		return err
	}
	return atomic.WriteFile(f.path, bytes.NewReader(f.updated))
}

type timingSteamClient struct {
	running     func() bool
	stop, start func(context.Context, string) error
}

func ConfigureSteamTiming(ctx context.Context, games []models.Game, allowRestart bool, enable func() error) (SteamTimingResult, error) {
	client := timingSteamClient{running: isSteamRunning, stop: stopSteamClient, start: startSteamClient}
	return client.configure(ctx, games, allowRestart, enable)
}

// The first call is non-disruptive. When Steam is running, ask once and
// always re-read its files after shutdown (the client flushes them on exit).
func (client timingSteamClient) configure(ctx context.Context, games []models.Game, allowRestart bool, enable func() error) (result SteamTimingResult, err error) {
	root, err := findSteamRoot()
	if err != nil {
		return result, err
	}
	user, err := activeSteamUserID(root)
	if err != nil {
		return result, err
	}
	cli, err := steamutils.TimingCLIPath()
	if err != nil {
		return result, err
	}
	files, err := planTimingFiles(root, user, cli, games, &result)
	if err != nil {
		return result, err
	}
	if len(files) > 0 && client.running() {
		if !allowRestart {
			result.NeedsRestart = true
			return result, nil
		}
		if err := client.stop(ctx, root); err != nil {
			return result, err
		}
		defer func() { err = errors.Join(err, client.start(ctx, root)) }()
		if current, e := activeSteamUserID(root); e != nil || current != user {
			return result, fmt.Errorf("active Steam account changed; retry")
		}
		result = SteamTimingResult{}
		files, err = planTimingFiles(root, user, cli, games, &result)
		if err != nil {
			return result, err
		}
	}
	if err := enable(); err != nil {
		return result, err
	}
	for _, f := range files {
		if client.running() {
			return result, fmt.Errorf("Steam restarted before saving %s; retry", f.path)
		}
		if e := f.save(); e != nil {
			for _, name := range f.names {
				result.Failures = append(result.Failures, name+": "+e.Error())
			}
			continue
		}
		result.Enabled += len(f.names)
	}
	return result, nil
}
