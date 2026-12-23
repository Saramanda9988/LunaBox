package plugin

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"lunabox/backend/appconf"
)

// writeExclusivePlugin 写一个声明了 exclusive 的测试插件。
func writeExclusivePlugin(t *testing.T, rootDir, id string, exclusive []string, code string) {
	t.Helper()
	dir := writeTestPlugin(t, rootDir, id, "1.0.0", code)
	path := filepath.Join(dir, "plugin.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(raw, &m); err != nil {
		t.Fatal(err)
	}
	if exclusive != nil {
		m["exclusive"] = exclusive
	}
	out, _ := json.MarshalIndent(m, "", "  ")
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
}

func newExclusiveManager(t *testing.T, tmp string, enabled ...string) *Manager {
	t.Helper()
	var entries []appconf.PluginEntry
	for _, id := range enabled {
		entries = append(entries, appconf.PluginEntry{ID: id, Enabled: true})
	}
	mgr := NewManager()
	mgr.Init(context.Background(), Dependencies{
		Config:      &appconf.AppConfig{Language: "zh-CN", Plugins: entries},
		DataDir:     tmp,
		HostVersion: "2.1.0",
	})
	t.Cleanup(mgr.Shutdown)
	mgr.Discover()
	return mgr
}

func pluginInfo(t *testing.T, mgr *Manager, id string) PluginInfo {
	t.Helper()
	for _, info := range mgr.List() {
		if info.ID == id {
			return info
		}
	}
	t.Fatalf("plugin %s not listed", id)
	return PluginInfo{}
}

const themeCode = `export function apply(ctx) { ctx.theme.extend({ id: 'main', light: { accent: '#ff0000' } }); }`

func TestManifestRejectsUnknownExclusive(t *testing.T) {
	m := Manifest{ID: "demo", Version: "1.0.0", APIVersion: 1, Main: "main.js", Name: map[string]string{"en-US": "Demo"}}
	m.Exclusive = []ExclusiveCategory{"sidebar"}
	if err := m.Validate("2.1.0"); err == nil || !strings.Contains(err.Error(), "exclusive") {
		t.Fatalf("expected invalid exclusive error, got %v", err)
	}
	m.Exclusive = []ExclusiveCategory{ExclusiveGame, ExclusiveGame}
	if err := m.Validate("2.1.0"); err == nil {
		t.Fatal("expected duplicate exclusive error")
	}
	m.Exclusive = []ExclusiveCategory{ExclusiveTheme, ExclusiveGame}
	if err := m.Validate("2.1.0"); err != nil {
		t.Fatalf("valid exclusive rejected: %v", err)
	}
}

func TestEnableDisplacesSameExclusiveCategory(t *testing.T) {
	tmp := t.TempDir()
	plugins := filepath.Join(tmp, "plugins")
	writeExclusivePlugin(t, plugins, "theme-a", []string{"theme"}, themeCode)
	writeExclusivePlugin(t, plugins, "theme-b", []string{"theme"}, themeCode)
	writeExclusivePlugin(t, plugins, "tweak", nil, themeCode)
	mgr := newExclusiveManager(t, tmp, "theme-a", "tweak")
	mgr.loadEnabledPlugins()

	displaced, err := mgr.Enable("theme-b")
	if err != nil {
		t.Fatalf("enable theme-b: %v", err)
	}
	if len(displaced) != 1 || displaced[0] != "测试插件 theme-a" {
		t.Fatalf("displaced = %v, want [测试插件 theme-a]", displaced)
	}
	if a := pluginInfo(t, mgr, "theme-a"); a.Enabled || a.Status != StatusDisabled {
		t.Fatalf("theme-a should be disabled, got enabled=%v status=%s", a.Enabled, a.Status)
	}
	// 没声明独占类别的插件不受影响
	if tw := pluginInfo(t, mgr, "tweak"); !tw.Enabled || tw.Status != StatusActive {
		t.Fatalf("tweak should stay active, got enabled=%v status=%s", tw.Enabled, tw.Status)
	}
	if b := pluginInfo(t, mgr, "theme-b"); !b.Enabled || b.Status != StatusActive {
		t.Fatalf("theme-b should be active, got enabled=%v status=%s", b.Enabled, b.Status)
	}
}

func TestDiscoverKeepsFirstOfSameExclusiveCategory(t *testing.T) {
	tmp := t.TempDir()
	plugins := filepath.Join(tmp, "plugins")
	writeExclusivePlugin(t, plugins, "detail-a", []string{"game"}, `export function apply() {}`)
	writeExclusivePlugin(t, plugins, "detail-b", []string{"game", "theme"}, `export function apply() {}`)
	// 旧配置里两个同类插件都启用：保留执行顺序靠前的那个
	mgr := newExclusiveManager(t, tmp, "detail-a", "detail-b")
	if a := pluginInfo(t, mgr, "detail-a"); !a.Enabled {
		t.Fatal("detail-a should stay enabled")
	}
	if b := pluginInfo(t, mgr, "detail-b"); b.Enabled || b.Status != StatusDisabled {
		t.Fatalf("detail-b should be disabled, got enabled=%v status=%s", b.Enabled, b.Status)
	}
	if got := pluginInfo(t, mgr, "detail-b").Exclusive; !slices.Equal(got, []ExclusiveCategory{ExclusiveGame, ExclusiveTheme}) {
		t.Fatalf("PluginInfo.Exclusive = %v", got)
	}
}

func TestHeroSlotRequiresGameExclusive(t *testing.T) {
	tmp := t.TempDir()
	plugins := filepath.Join(tmp, "plugins")
	hero := `export function apply(ctx) { ctx.ui.slot('game.detail.hero', { id: 'hero', render: () => null }); }`
	writeExclusivePlugin(t, plugins, "no-decl", nil, hero)
	writeExclusivePlugin(t, plugins, "with-decl", []string{"game"}, hero)
	mgr := newExclusiveManager(t, tmp)

	if _, err := mgr.Enable("no-decl"); err == nil || !strings.Contains(err.Error(), `"game"`) {
		t.Fatalf("expected hero slot to require exclusive game, got %v", err)
	}
	if _, err := mgr.Enable("with-decl"); err != nil {
		t.Fatalf("enable with-decl: %v", err)
	}
	if slots := mgr.UI().Slots(SlotGameDetailHero); len(slots) != 1 || slots[0].PluginID != "with-decl" {
		t.Fatalf("hero slots = %+v", slots)
	}
}

func TestPageSlotsRequireExclusiveAndRender(t *testing.T) {
	tmp := t.TempDir()
	plugins := filepath.Join(tmp, "plugins")
	writeExclusivePlugin(t, plugins, "pages", []string{"categories"}, `export function apply(ctx) {
		ctx.ui.slot("page.categories", {id:"list", render: () => null});
		ctx.ui.slot("page.category", {id:"detail", hideTopBar:true, render: () => null});
	}`)
	invalid := map[string]string{
		"wrong-category": `ctx.ui.slot("page.game", {id:"a", render: () => null})`,
		"no-render":      `ctx.ui.slot("page.category", {id:"a"})`,
		"protected":      `ctx.ui.slot("page.plugins", {id:"a", render: () => null})`,
		"duplicate":      `for (const id of ["a","b"]) ctx.ui.slot("page.categories", {id, render: () => null})`,
	}
	for id, code := range invalid {
		writeExclusivePlugin(t, plugins, id, []string{"categories"}, "export function apply(ctx) {"+code+"}")
	}
	mgr := newExclusiveManager(t, tmp)
	for id := range invalid {
		if _, err := mgr.Enable(id); err == nil {
			t.Errorf("accepted invalid page registration %s", id)
		}
	}
	var registered SlotRegistration
	defer mgr.UI().SubscribeChanges(func() {
		if regs := mgr.UI().Slots(SlotPageCategory); len(regs) > 0 {
			registered = regs[0]
			if registered.Ready() {
				t.Error("page accepted mounts during apply")
			}
		}
	})()
	if _, err := mgr.Enable("pages"); err != nil {
		t.Fatal(err)
	}
	if registered.PluginID != "pages" || !registered.Ready() {
		t.Fatal("page did not become available after activation")
	}
	for slot, hidden := range map[string]bool{SlotPageCategories: false, SlotPageCategory: true} {
		regs := mgr.UI().Slots(slot)
		if len(regs) != 1 || !regs[0].HasRender || regs[0].HideTopBar != hidden {
			t.Errorf("unexpected %s registrations: %+v", slot, regs)
		}
	}
}

func TestThemeOverridesPutFullThemesFirst(t *testing.T) {
	r := newUIRegistry()
	r.RegisterTheme(ThemeOverride{PluginID: "tweak", ID: "t"})
	r.RegisterTheme(ThemeOverride{PluginID: "full", ID: "f", FullTheme: true})
	r.RegisterTheme(ThemeOverride{PluginID: "tweak2", ID: "t2"})
	var got []string
	for _, ov := range r.ThemeOverrides() {
		got = append(got, ov.PluginID)
	}
	if want := []string{"full", "tweak", "tweak2"}; !slices.Equal(got, want) {
		t.Fatalf("order = %v, want %v", got, want)
	}
}

func TestDecorationReloadKeepsLatestRegistration(t *testing.T) {
	reg := newUIRegistry()
	d := DecorationRegistration{PluginID: "demo", ID: "badge", HasRender: true}
	old := reg.RegisterDecoration(d)
	before := reg.Decorations()[0]
	reg.RegisterDecoration(d)
	old()
	if got := reg.Decorations(); len(got) != 1 || got[0].Generation == before.Generation {
		t.Fatalf("expected a fresh registration, got %v", got)
	}
}
