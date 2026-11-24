package bootstrap

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"golang.org/x/net/webdav"
	"lunabox/backend/utils/archiveutils"
	"lunabox/backend/utils/steamutils"
)

// Exercise the same handler in the GUI and socket-activated host, using a
// real temporary DuckDB and a WebDAV endpoint that can go offline mid-game.
func TestSteamSessionOfflineRoundTrip(t *testing.T) {
	if os.Getenv("LUNABOX_TEST_STEAM_HOST") == "" {
		cmd := exec.Command(os.Args[0], "-test.run=^TestSteamSessionOfflineRoundTrip$")
		cmd.Env = append(os.Environ(), "LUNABOX_TEST_STEAM_HOST=1", "LUNABOX_PORTABLE_ROOT="+t.TempDir(), "XDG_RUNTIME_DIR="+t.TempDir())
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("%v\n%s", err, out)
		}
		return
	}
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	logger, err := NewLogger()
	check(err)
	a := New(Options{Isolated: true, Logger: logger})
	defer a.Shutdown()
	check(a.Open(context.Background()))
	if release, err := lockDataDir(os.Getenv("LUNABOX_PORTABLE_ROOT")); err == nil {
		release()
		t.Fatal("two writers acquired the same data directory")
	}
	remote := t.TempDir()
	dav := &webdav.Handler{FileSystem: webdav.Dir(remote), LockSystem: webdav.NewMemLS()}
	var offline atomic.Bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if offline.Load() {
			w.WriteHeader(503)
			return
		}
		dav.ServeHTTP(w, r)
	}))
	defer srv.Close()
	cfg := a.Config
	cfg.CloudBackupEnabled = true
	cfg.CloudBackupProvider = "webdav"
	cfg.BackupUserID = "decktest"
	cfg.WebDAVURL = srv.URL
	cfg.NetworkProxyMode = "direct"
	cfg.AutoBackupGameSave = true
	cfg.AutoUploadSaveToCloud = true
	cfg.AutoRestoreCloudSave = true
	cfg.LocalBackupRetention = 1
	cfg.CloudSyncEnabled = true
	cfg.AutoCloudSyncEnabled = true
	save := t.TempDir()
	slot := filepath.Join(save, "slot.dat")
	_, err = a.DB.Exec(`INSERT INTO games (id,name,source_type,save_path,created_at,cached_at) VALUES ('g','Game','local',?,CURRENT_TIMESTAMP,CURRENT_TIMESTAMP)`, save)
	check(err)
	remoteSave := filepath.Join(remote, "LunaBox", "v1", "decktest", "saves", "g")
	check(os.MkdirAll(remoteSave, 0755))
	seed := t.TempDir()
	check(os.WriteFile(filepath.Join(seed, "slot.dat"), []byte("remote"), 0600))
	stamp := time.Now().Add(-time.Hour).Format("2006-01-02T15-04-05") // older than the newly selected, empty directory
	_, err = archiveutils.ZipDirectory(seed, filepath.Join(remoteSave, stamp+"__source_"+stamp+".zip"))
	check(err)
	h := &steamHost{app: a}
	play := func(seconds int, contents string, first bool) {
		server, c := net.Pipe()
		done := make(chan struct{})
		go func() { defer close(done); h.handle(server) }()
		defer c.Close()
		check(c.SetDeadline(time.Now().Add(10 * time.Second)))
		e, d := json.NewEncoder(c), json.NewDecoder(c)
		rpc := func(m steamutils.SessionMessage) {
			check(e.Encode(m))
			var r steamutils.SessionReply
			check(d.Decode(&r))
			if r.Error != "" {
				t.Fatal(r.Error)
			}
		}
		rpc(steamutils.SessionMessage{Op: "prepare", Game: "g"})
		if first {
			data, err := os.ReadFile(slot)
			check(err)
			if string(data) != "remote" {
				t.Fatal("game could not read restored slot before launch:", string(data))
			}
		}
		if unlock, err := steamutils.ReserveWrappedLaunch("g"); err == nil {
			unlock()
			t.Fatal("duplicate session accepted")
		}
		offline.Store(true)
		rpc(steamutils.SessionMessage{Op: "started", At: time.Now().Add(-time.Duration(seconds) * time.Second)})
		check(os.WriteFile(slot, []byte(contents), 0600))
		rpc(steamutils.SessionMessage{Op: "finished", Seconds: seconds})
		<-done
	}
	play(75, "long game", true)
	play(3, "short game", false)
	var count, seconds int
	check(a.DB.QueryRow(`SELECT count(*), sum(duration) FROM play_sessions WHERE game_id='g' AND end_time IS NOT NULL`).Scan(&count, &seconds))
	if count != 1 || seconds != 75 {
		t.Fatalf("sessions=%d duration=%d", count, seconds)
	}
	pending := filepath.Join(os.Getenv("LUNABOX_PORTABLE_ROOT"), "backups", ".steamos-pending")
	archives, err := filepath.Glob(filepath.Join(pending, "*.zip"))
	check(err)
	if len(archives) != 2 {
		t.Fatalf("offline pinned saves: %v", archives)
	}
	offline.Store(false)
	check(h.flush())
	items, err := os.ReadDir(pending)
	check(err)
	if len(items) != 0 {
		t.Fatalf("retry did not acknowledge all work: %v", items)
	}
	r, err := zip.OpenReader(filepath.Join(remoteSave, "latest.zip"))
	check(err)
	defer r.Close()
	if len(r.File) != 1 {
		t.Fatalf("unexpected remote archive: %v", r.File)
	}
	f, err := r.File[0].Open()
	check(err)
	defer f.Close()
	data, err := io.ReadAll(f)
	check(err)
	if string(data) != "short game" {
		t.Fatalf("latest save = %q", data)
	}
	// Another device advances while this Deck is offline. Retry the old slot
	// as history without replacing the other device's latest pointer.
	offline.Store(true)
	play(3, "older offline branch", false)
	newer := time.Now().Add(time.Hour).Format("2006-01-02T15-04-05")
	check(os.WriteFile(filepath.Join(seed, "slot.dat"), []byte("newer device"), 0600))
	latest := filepath.Join(remoteSave, "latest.zip")
	_, err = archiveutils.ZipDirectory(seed, filepath.Join(remoteSave, newer+"__source_"+newer+".zip"))
	check(err)
	_, err = archiveutils.ZipDirectory(seed, latest)
	check(err)
	before, err := os.ReadFile(latest)
	check(err)
	offline.Store(false)
	check(h.flush())
	after, err := os.ReadFile(latest)
	check(err)
	if !bytes.Equal(before, after) {
		t.Fatal("older offline backup replaced newer remote latest.zip")
	}
}
