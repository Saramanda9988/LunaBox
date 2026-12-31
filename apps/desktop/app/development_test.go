package app

import (
	"bytes"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"lunabox/backend/appconf"
	"lunabox/backend/bootstrap"
)

func TestPluginDevelopmentGate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	d := &pluginDevelopment{}
	mux := http.NewServeMux()
	d.bind(mux, 56789)
	check := func(token, origin string, want int) {
		t.Helper()
		r := httptest.NewRequest(http.MethodPost, "/plugin-dev", bytes.NewBufferString("{}"))
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("got %d, want %d", w.Code, want)
		}
	}
	check("", "", 404)
	if err := d.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	ep := d.access.Load()
	if ep == nil || ep.Port != 56789 || ep.Token == "" || ep.file != filepath.Join(home, ".lunabox", "plugin-dev.json") {
		t.Fatal("missing private endpoint")
	}
	if info, err := os.Stat(ep.file); err != nil || runtime.GOOS != "windows" && info.Mode().Perm() != 0600 {
		t.Fatal("wrong endpoint permissions")
	}
	check("wrong", "", 404)
	check(ep.Token, "https://example.com", 404)
	check(ep.Token, "", 400) // Authenticated, but no session in the request.
	if err := d.SetEnabled(false); err != nil {
		t.Fatal(err)
	}
	check(ep.Token, "", 404)
	if _, err := os.Stat(ep.file); !os.IsNotExist(err) {
		t.Fatal("endpoint survived disable")
	}
	if err := d.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	defer d.revoke()
	check(ep.Token, "", 404)
}

func TestPluginDevelopmentPersistenceAndRestore(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)

	saved := false
	persistCalls := 0
	d := &pluginDevelopment{
		persist: func(on bool) error {
			persistCalls++
			saved = on
			return nil
		},
	}
	d.bind(http.NewServeMux(), 56790)

	if err := d.SetEnabled(true); err != nil {
		t.Fatal(err)
	}
	if !saved || persistCalls != 1 || !d.Enabled() {
		t.Fatalf("after enable: saved=%v calls=%d enabled=%v", saved, persistCalls, d.Enabled())
	}
	epFile := filepath.Join(home, ".lunabox", "plugin-dev.json")
	if _, err := os.Stat(epFile); err != nil {
		t.Fatalf("expected endpoint file: %v", err)
	}

	// 退出时只清理临时 endpoint，不得把持久化开关改为 false。
	d.close()
	if !saved || persistCalls != 1 {
		t.Fatalf("close should not alter persisted setting: saved=%v calls=%d", saved, persistCalls)
	}
	if d.Enabled() {
		t.Fatal("expected runtime disabled after close")
	}
	if _, err := os.Stat(epFile); !os.IsNotExist(err) {
		t.Fatal("endpoint file should be removed on close")
	}

	// 下次启动根据配置自动恢复开启。
	restarted := &pluginDevelopment{
		app: &app{core: &bootstrap.App{Config: &appconf.AppConfig{PluginDeveloperMode: saved}}},
	}
	restarted.bind(http.NewServeMux(), 56791)
	if err := restarted.restoreFromConfig(); err != nil {
		t.Fatal(err)
	}
	defer restarted.close()
	if !restarted.Enabled() {
		t.Fatal("expected developer mode restored on startup")
	}
	if ep := restarted.access.Load(); ep == nil || ep.Port != 56791 {
		t.Fatalf("restored endpoint = %+v, want port 56791", ep)
	}

	// 配置关闭时启动保持关闭。
	disabledStart := &pluginDevelopment{
		app: &app{core: &bootstrap.App{Config: &appconf.AppConfig{PluginDeveloperMode: false}}},
	}
	disabledStart.bind(http.NewServeMux(), 56792)
	if err := disabledStart.restoreFromConfig(); err != nil {
		t.Fatal(err)
	}
	if disabledStart.Enabled() {
		t.Fatal("expected developer mode to stay off when config is false")
	}

	// 持久化失败时应回滚运行态。
	failing := &pluginDevelopment{
		persist: func(bool) error { return errors.New("disk full") },
	}
	failing.bind(http.NewServeMux(), 56793)
	if err := failing.SetEnabled(true); err == nil {
		t.Fatal("expected error when persist fails")
	}
	if failing.Enabled() {
		t.Fatal("expected runtime rolled back to disabled after persist error")
	}
}
