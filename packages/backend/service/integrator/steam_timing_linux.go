package integrator

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/natefinch/atomic"
	"lunabox/backend/models"
	"lunabox/backend/utils/steamutils"
)

type timingTarget struct {
	game            models.Game
	appID           string
	shortcutID      uint32
	rebuild, remove bool
}

func (r *SteamTimingResult) fail(g models.Game, reason string) {
	r.Failures = append(r.Failures, g.Name+": "+reason)
}

func (t timingTarget) options(cli, old string, result *SteamTimingResult) (string, bool) {
	var next string
	var err error
	if t.rebuild {
		next, err = steamutils.ReimportWrapOptions(cli, old, t.remove)
	} else {
		next, err = steamutils.EnsureWrapOptions(cli, t.game.ID, old)
	}
	if err != nil {
		result.fail(t.game, err.Error())
		return old, false
	}
	if next == old {
		if !t.remove {
			result.Skipped++
		}
		return old, false
	}
	if t.remove {
		result.Removed++
	} else {
		result.Enabled++
	}
	return next, true
}

// Prefer the stable Steam identity. Never restore a save into an ambiguous
// game, or into a record whose Steam binding contradicts the launch.
func ResolveTimingGame(games []models.Game, legacy, appID, executable string) (string, error) {
	if appID != "" && steamCompatibilityNativeAppID(appID) != appID {
		return "", fmt.Errorf("invalid Steam AppID %q", appID)
	}
	var user string
	if root, err := findSteamRoot(); err == nil {
		user, _ = activeSteamUserID(root)
	}
	var match, byPath, byLegacy string
	var pathAmbiguous bool
	for _, g := range games {
		if g.SteamUserID != "" && g.SteamUserID != user {
			continue
		}
		id := steamCompatibilityStoredAppID(g)
		if appID != "" && id != "" {
			if id != appID {
				continue
			}
			if match != "" && match != g.ID {
				return "", fmt.Errorf("multiple games match Steam AppID %s", appID)
			}
			match = g.ID
		}
		if legacy != "" && g.ID == legacy {
			byLegacy = g.ID
		}
		if filepath.IsAbs(executable) && (filepath.Clean(g.Path) == filepath.Clean(executable) || (filepath.IsAbs(g.GameDirectory) && steamDirectoryContains(g.GameDirectory, executable))) {
			if byPath != "" && byPath != g.ID {
				pathAmbiguous = true
			}
			byPath = g.ID
		}
	}
	if match != "" {
		return match, nil
	}
	if pathAmbiguous {
		return "", fmt.Errorf("multiple games match Steam executable")
	}
	if byPath != "" {
		return byPath, nil
	}
	if appID != "" {
		return "", nil
	}
	return byLegacy, nil
}

// Match only installed Steam apps or shortcuts already present in this user's
// file. Never create a shortcut, change its AppID or redirect a different user.
func timingTargets(games []models.Game, user string, installed []steamNativeGame, shortcuts *steamutils.ShortcutFile, result *SteamTimingResult, protected map[string]bool) []timingTarget {
	known := make(map[string]bool, len(installed))
	for _, g := range installed {
		known[g.AppID] = true
	}
	var matches []timingTarget
	counts := map[string]int{}
	for _, g := range games {
		id := steamCompatibilityStoredAppID(g)
		protected[id] = true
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
		case known[id]:
			t.appID = id
		case id != "":
			continue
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
		protected[t.appID] = true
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
}

func planTimingFiles(root, user, cli string, games []models.Game, result *SteamTimingResult, rebuild bool) ([]timingFile, error) {
	var installed []steamNativeGame
	if len(games) > 0 {
		var err error
		installed, err = listNativeSteamGames(root)
		if err != nil {
			return nil, err
		}
	}
	shortPath := steamShortcutsPath(root, user)
	shortcuts, original, _, err := readSteamShortcutFile(shortPath)
	if err != nil {
		return nil, err
	}
	var files []timingFile
	var native []timingTarget
	var changed bool
	protected := map[string]bool{}
	targets := timingTargets(games, user, installed, shortcuts, result, protected)
	if rebuild {
		for _, appID := range shortcuts.ShortcutIDs() {
			id := strconv.FormatUint(uint64(appID), 10)
			if !protected[id] {
				targets = append(targets, timingTarget{game: models.Game{Name: id}, shortcutID: appID, remove: true})
			}
		}
	}
	for _, t := range targets {
		t.rebuild = rebuild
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
			changed = true
		}
	}
	if changed {
		data, err := shortcuts.MarshalBinary()
		if err != nil {
			return nil, err
		}
		files = append(files, timingFile{shortPath, original, data})
	}
	if len(native) > 0 || rebuild {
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
		if !rebuild {
			protected = nil
		}
		updated, names, err := editNativeTiming(text, cli, native, result, protected)
		if err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		if len(names) > 0 {
			files = append(files, timingFile{path, data, []byte(updated)})
		}
	}
	return files, nil
}

func (f timingFile) check() error {
	current, err := os.ReadFile(f.path)
	if errors.Is(err, os.ErrNotExist) && f.original == nil {
		return nil
	}
	if err != nil {
		return err
	}
	if f.original == nil || !bytes.Equal(current, f.original) {
		return fmt.Errorf("Steam config changed; retry: %s", f.path)
	}
	return nil
}

func applyTimingFiles(files []timingFile, running func() bool) error {
	// Back up both originals before replacing either file. If a later write
	// fails, roll back our earlier writes unless Steam has changed them again.
	for _, f := range files {
		if err := f.check(); err != nil {
			return err
		}
		if f.original != nil {
			if err := atomic.WriteFile(f.path+".lunabox.bak", bytes.NewReader(f.original)); err != nil {
				return err
			}
		}
	}
	for i, f := range files {
		err := f.check()
		if running() {
			err = fmt.Errorf("Steam restarted before saving %s; retry", f.path)
		}
		if err == nil {
			err = atomic.WriteFile(f.path, bytes.NewReader(f.updated))
		}
		if err != nil {
			for _, prev := range files[:i] {
				current, e := os.ReadFile(prev.path)
				if e == nil && !bytes.Equal(current, prev.updated) {
					e = fmt.Errorf("Steam changed %s; original saved in .lunabox.bak", prev.path)
				}
				if e == nil {
					if prev.original == nil {
						e = os.Remove(prev.path)
					} else {
						e = atomic.WriteFile(prev.path, bytes.NewReader(prev.original))
					}
				}
				err = errors.Join(err, e)
			}
			return err
		}
	}
	return nil
}

type timingSteamClient struct {
	rebuild       bool
	removeHelpers func(context.Context) error
	running       func() bool
	stop, start   func(context.Context, string) error
}

func ConfigureSteamTiming(ctx context.Context, games []models.Game, rebuild, allowRestart bool, enable func() error) (SteamTimingResult, error) {
	client := timingSteamClient{rebuild: rebuild, running: isSteamRunning, stop: stopSteamClient, start: startSteamClient}
	return client.configure(ctx, games, allowRestart, enable)
}

// An empty target set makes every managed entry an orphan, including records
// no longer present in the database. Only edit the active Steam account.
func RemoveSteamTiming(ctx context.Context, allowRestart bool) (SteamTimingResult, error) {
	client := timingSteamClient{rebuild: true, removeHelpers: steamutils.RemoveTimingHelpers, running: isSteamRunning, stop: stopSteamClient, start: startSteamClient}
	return client.configure(ctx, nil, allowRestart, nil)
}

// The helper directory and units are shared by all Steam accounts. Check the
// actual files, including entries our parser skipped, before uninstalling them.
func timingReferencesRemain(root string) (bool, error) {
	users, err := os.ReadDir(filepath.Join(root, "userdata"))
	if err != nil {
		return true, err
	}
	for _, user := range users {
		if _, err := strconv.ParseUint(user.Name(), 10, 32); err != nil {
			continue
		}
		for _, name := range []string{"localconfig.vdf", "shortcuts.vdf"} {
			data, err := os.ReadFile(filepath.Join(root, "userdata", user.Name(), "config", name))
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			if err != nil {
				return true, err
			}
			if bytes.Contains(data, []byte("lunabox-steamos")) || bytes.Contains(data, []byte("lunacli")) {
				return true, nil
			}
		}
	}
	return false, nil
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
	files, err := planTimingFiles(root, user, cli, games, &result, client.rebuild)
	if err != nil {
		return SteamTimingResult{}, err
	}
	if len(files) > 0 && client.running() {
		if !allowRestart {
			return SteamTimingResult{NeedsRestart: true}, nil
		}
		if err := client.stop(ctx, root); err != nil {
			return SteamTimingResult{}, err
		}
		defer func() { err = errors.Join(err, client.start(ctx, root)) }()
		if current, e := activeSteamUserID(root); e != nil || current != user {
			return SteamTimingResult{}, fmt.Errorf("active Steam account changed; retry")
		}
		result = SteamTimingResult{}
		files, err = planTimingFiles(root, user, cli, games, &result, client.rebuild)
		if err != nil {
			return SteamTimingResult{}, err
		}
	}
	if client.removeHelpers == nil {
		if err := enable(); err != nil {
			return SteamTimingResult{}, err
		}
	}
	if err := applyTimingFiles(files, client.running); err != nil {
		return SteamTimingResult{}, err
	}
	if client.removeHelpers != nil {
		result.HelpersRetained, err = timingReferencesRemain(root)
		if err != nil {
			return result, err
		}
		if len(result.Failures) > 0 {
			result.HelpersRetained = true
		}
		if !result.HelpersRetained {
			if err = client.removeHelpers(ctx); err != nil {
				result.HelpersRetained = true
				return result, err
			}
		}
	}
	return result, nil
}
