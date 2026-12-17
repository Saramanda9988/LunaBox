package plugin

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"lunabox/backend/appconf"
)

func TestDevelopmentSession(t *testing.T) {
	cfg := &appconf.AppConfig{Language: "zh-CN"}
	mgr := NewManager()
	mgr.Init(context.Background(), Dependencies{Config: cfg, HostVersion: "2.1.2", DataDir: t.TempDir()})
	defer mgr.Shutdown()
	mgr.started.Store(true)
	dir := writeTestPlugin(t, t.TempDir(), "example", "1.0.0", "export function apply(ctx) {}")
	id, err := mgr.AttachDevelopment(dir, "en-US")
	if err != nil {
		t.Fatal(err)
	}
	if id != "example" || !slices.Equal(mgr.DevPaths(), []string{dir}) || mgr.activePlugin(id).language() != "en-US" || cfg.Language != "zh-CN" || len(cfg.PluginDevPaths) != 0 || len(cfg.Plugins) != 0 {
		t.Fatal("temporary registration or locale leaked into the profile")
	}
	other := writeTestPlugin(t, t.TempDir(), "example", "1.0.0", "export function apply(ctx) {}")
	if _, err := mgr.AttachDevelopment(other, ""); err == nil {
		t.Fatal("replaced an existing registration")
	}
	if err := mgr.SetDevelopmentLanguage(id, "ja-JP"); err != nil || mgr.activePlugin(id).language() != "ja-JP" {
		t.Fatalf("locale override failed: %v", err)
	}
	mgr.DetachDevelopment(id)
	if len(mgr.DevPaths()) != 0 || len(mgr.List()) != 0 || mgr.activePlugin(id) != nil {
		t.Fatal("temporary registration still active")
	}
	if err := mgr.AddDevPath(dir); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.AttachDevelopment(dir, "en-US"); err != nil {
		t.Fatal(err)
	}
	mgr.DetachDevelopment(id)
	if !slices.Equal(mgr.DevPaths(), []string{dir}) || mgr.activePlugin(id) == nil || mgr.activePlugin(id).language() != "zh-CN" {
		t.Fatal("lost manually added directory or failed to restore locale")
	}
	broken := writeTestPlugin(t, t.TempDir(), "broken", "1.0.0", "export function apply(ctx) {throw new Error('test');}")
	if _, err := mgr.AttachDevelopment(broken, ""); err == nil || len(mgr.List()) != 1 {
		t.Fatal("failed attachment left a plugin behind")
	}
}

func TestDevelopmentExclusiveConflict(t *testing.T) {
	mgr := NewManager()
	mgr.Init(context.Background(), Dependencies{Config: &appconf.AppConfig{}, HostVersion: "2.1.2", DataDir: t.TempDir()})
	defer mgr.Shutdown()
	mgr.started.Store(true)
	for _, id := range []string{"installed", "preview"} {
		dir := writeTestPlugin(t, t.TempDir(), id, "1.0.0", "export function apply(ctx) {}")
		if err := os.WriteFile(filepath.Join(dir, "plugin.json"), []byte(`{"id":"`+id+`","name":{"en-US":"Demo"},"main":"main.js","version":"1.0.0","apiVersion":1,"exclusive":["theme"]}`), 0600); err != nil {
			t.Fatal(err)
		}
		if id == "installed" {
			if err := mgr.AddDevPath(dir); err != nil {
				t.Fatal(err)
			}
		} else if _, err := mgr.AttachDevelopment(dir, ""); err == nil || mgr.activePlugin("installed") == nil || len(mgr.List()) != 1 {
			t.Fatal("preview displaced a live plugin")
		}
	}
}
