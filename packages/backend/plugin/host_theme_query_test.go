package plugin

import (
	"context"
	"database/sql"
	"encoding/json"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"lunabox/backend/appconf"
	"lunabox/backend/appruntime"
	"lunabox/backend/migrations"
	"lunabox/backend/service"

	_ "lunabox/backend/utils/dbutils/duckdbdriver"
)

type testThemeModeBridge struct {
	mu   sync.Mutex
	mode string
	mgr  *Manager
}

func (b *testThemeModeBridge) GetMode() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.mode
}

func (b *testThemeModeBridge) SetMode(mode string) error {
	b.mu.Lock()
	b.mode = mode
	mgr := b.mgr
	b.mu.Unlock()
	if mgr != nil {
		switch mode {
		case "dark":
			mgr.UpdateHostTheme(true)
		case "light":
			mgr.UpdateHostTheme(false)
		default:
			mgr.UpdateHostTheme(mgr.IsDarkTheme())
		}
	}
	return nil
}

func TestThemeModeGetSetFallbackAndBridge(t *testing.T) {
	t.Run("backend config fallback", func(t *testing.T) {
		tmp := t.TempDir()
		pluginsDir := filepath.Join(tmp, "plugins")
		writeTestPlugin(t, pluginsDir, "theme-fallback", "1.0.0", `export async function apply(ctx) {
  const initial = ctx.theme.getMode();
  const events = [];
  const off = ctx.theme.onChange(ev => events.push(ev));
  await ctx.theme.setMode('dark');
  const afterDark = ctx.theme.getMode();
  const darkNow = ctx.theme.isDark();
  await ctx.theme.setMode('light');
  const afterLight = ctx.theme.getMode();
  await ctx.theme.setMode('system');
  const afterSystem = ctx.theme.getMode();
  const invalidRejected = await ctx.theme.setMode('neon').then(() => false, () => true);
  const missingRejected = await ctx.theme.setMode().then(() => false, () => true);
  off();
  ctx.storage.set('result', {
    initial, afterDark, darkNow, afterLight, afterSystem,
    invalidRejected, missingRejected,
  });
  ctx.storage.set('events', events);
}`)
		cfg := &appconf.AppConfig{
			Language: "zh-CN",
			Theme:    "",
			Plugins:  []appconf.PluginEntry{{ID: "theme-fallback", Enabled: true}},
		}
		var savedThemes []string
		cfgSvc := service.NewConfigService()
		cfgSvc.Init(context.Background(), nil, cfg)
		cfgSvc.SetConfigSaverForTest(func(c *appconf.AppConfig) error {
			savedThemes = append(savedThemes, c.Theme)
			return nil
		})

		mgr := NewManager()
		mgr.Init(context.Background(), Dependencies{
			Config:        cfg,
			ConfigService: cfgSvc,
			DataDir:       tmp,
			HostVersion:   "2.1.0",
		})
		t.Cleanup(mgr.Shutdown)
		mgr.Discover()
		enableTestPlugin(t, mgr, "theme-fallback")

		var got struct {
			Initial         string `json:"initial"`
			AfterDark       string `json:"afterDark"`
			DarkNow         bool   `json:"darkNow"`
			AfterLight      string `json:"afterLight"`
			AfterSystem     string `json:"afterSystem"`
			InvalidRejected bool   `json:"invalidRejected"`
			MissingRejected bool   `json:"missingRejected"`
		}
		if err := json.Unmarshal(waitStorage(t, mgr, "theme-fallback", "result"), &got); err != nil {
			t.Fatal(err)
		}
		if got.Initial != "system" || got.AfterDark != "dark" || !got.DarkNow ||
			got.AfterLight != "light" || got.AfterSystem != "system" ||
			!got.InvalidRejected || !got.MissingRejected {
			t.Fatalf("unexpected theme fallback result: %+v", got)
		}
		if want := []string{"dark", "light", "system"}; !reflect.DeepEqual(savedThemes, want) {
			t.Fatalf("saved themes = %v, want %v", savedThemes, want)
		}
	})

	t.Run("custom ThemeModeBridge and onChange payload", func(t *testing.T) {
		mgr := startTestManager(t, map[string]string{
			"theme-bridge": `export async function apply(ctx) {
  const seen = [];
  const off = ctx.theme.onChange(ev => {
    seen.push(ev);
    if (seen.length === 2) {
      off();
      ctx.storage.set('seen', seen);
    }
  });
  const initMode = ctx.theme.getMode();
  await ctx.theme.setMode('dark');
  await ctx.theme.setMode('system');
  ctx.storage.set('summary', [initMode, ctx.theme.getMode(), ctx.theme.isDark()]);
}`,
		}, []string{"theme-bridge"})
		bridge := &testThemeModeBridge{mode: "light", mgr: mgr}
		mgr.SetThemeModeBridge(bridge)
		enableTestPlugin(t, mgr, "theme-bridge")

		if got := string(waitStorage(t, mgr, "theme-bridge", "summary")); got != `["light","system",true]` {
			t.Fatalf("bridge summary = %s", got)
		}
		var seen []ThemeModeEvent
		if err := json.Unmarshal(waitStorage(t, mgr, "theme-bridge", "seen"), &seen); err != nil {
			t.Fatal(err)
		}
		want := []ThemeModeEvent{
			{Dark: true, Mode: "dark"},
			{Dark: true, Mode: "system"},
		}
		if !reflect.DeepEqual(seen, want) {
			t.Fatalf("onChange events = %+v, want %+v", seen, want)
		}
	})
}

func TestConfigDefineNewFieldTypesAndDialogs(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"rich-config": `export function apply(ctx) {
  ctx.config.define({
    title: 'Rich Settings',
    fields: [
      { key: 'bin', type: 'file', label: 'Executable', filters: [{ name: 'Binaries', extensions: ['exe', '.sh'] }] },
      { key: 'dir', type: 'directory', label: 'Workspace' },
      { key: 'prompt', type: 'textarea', label: 'Prompt', rows: 5, default: 'Hello' },
      { key: 'accent', type: 'color', label: 'Accent', presets: ['#ff0000', '#00ff00'], default: '#ff0000' },
      { key: 'sources', type: 'multi-enum', label: 'Sources', options: [{ value: 'bangumi', label: 'Bangumi' }, { value: 'vndb', label: 'VNDB' }], default: ['vndb'] },
    ],
  });
  ctx.storage.set('defaults', ctx.config.get());
}`,
	}, []string{"rich-config"})
	rt := &dialogRuntime{Runtime: appruntime.Unavailable(), visible: true}
	mgr.SetRuntime(rt)
	enableTestPlugin(t, mgr, "rich-config")

	defaultsRaw := waitStorage(t, mgr, "rich-config", "defaults")
	var defaults map[string]any
	if err := json.Unmarshal(defaultsRaw, &defaults); err != nil {
		t.Fatal(err)
	}
	if defaults["prompt"] != "Hello" || defaults["accent"] != "#ff0000" {
		t.Fatalf("unexpected defaults: %#v", defaults)
	}

	slots := mgr.UI().Slots(SlotSettingsSection)
	if len(slots) != 1 || slots[0].ConfigSchema == nil {
		t.Fatalf("expected 1 settings.section slot with ConfigSchema, got %+v", slots)
	}
	fields := slots[0].ConfigSchema.Fields
	if len(fields) != 5 {
		t.Fatalf("expected 5 fields, got %d", len(fields))
	}
	if fields[0].Type != "file" || len(fields[0].Filters) != 1 || fields[0].Filters[0].Name != "Binaries" {
		t.Fatalf("file field schema mismatch: %+v", fields[0])
	}
	if fields[2].Type != "textarea" || fields[2].Rows != 5 {
		t.Fatalf("textarea field schema mismatch: %+v", fields[2])
	}
	if fields[3].Type != "color" || !reflect.DeepEqual(fields[3].Presets, []string{"#ff0000", "#00ff00"}) {
		t.Fatalf("color field schema mismatch: %+v", fields[3])
	}
	if fields[4].Type != "multi-enum" || len(fields[4].Options) != 2 {
		t.Fatalf("multi-enum field schema mismatch: %+v", fields[4])
	}

	pickedFile, err := mgr.OpenConfigFileDialog("Executable", "/tmp/a.exe", fields[0].Filters)
	if err != nil || pickedFile != "/image.png" {
		t.Fatalf("OpenConfigFileDialog = (%q, %v)", pickedFile, err)
	}
	wantFilters := []appruntime.FileFilter{{DisplayName: "Binaries", Pattern: "*.exe;*.sh"}}
	if !reflect.DeepEqual(rt.file.Filters, wantFilters) {
		t.Fatalf("dialog filters = %+v, want %+v", rt.file.Filters, wantFilters)
	}
	pickedDir, err := mgr.OpenConfigDirectoryDialog("Workspace", "/tmp")
	if err != nil || pickedDir != "/folder" {
		t.Fatalf("OpenConfigDirectoryDialog = (%q, %v)", pickedDir, err)
	}
}

func TestPluginGamesListExpandedFilters(t *testing.T) {
	db, err := sql.Open("duckdb", "")
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}
	db.SetMaxOpenConns(1)
	t.Cleanup(func() { _ = db.Close() })
	if err := migrations.InitSchema(db); err != nil {
		t.Fatalf("init schema: %v", err)
	}

	if _, err := db.Exec(`
		INSERT INTO games (
			id, name, company, summary, rating, release_date,
			path, save_path, cover_url, launch_mode, status,
			source_type, source_id, is_nsfw, cached_at, created_at, updated_at
		) VALUES
			('g1', 'White Album 2', 'Leaf', 'Winter music romance.', 9.6, '2011-12-22',
			 '/games/wa2.exe', '/saves/wa2', '/covers/wa2.jpg', 'normal', 'completed',
			 'hikarinagi', 'HK-100', TRUE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('g2', 'Steins;Gate', '5pb. / Nitroplus', 'Time travel thriller.', 9.4, '2009-10-15',
			 '/games/sg.exe', '', '/covers/sg.jpg', 'steam', 'playing',
			 'vndb', 'v2002', FALSE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP),
			('g3', 'Summer Pockets', 'Key', 'Island summer story.', 8.5, '2018-06-29',
			 '', '/saves/sp', '', 'compatibility', 'want_to_play',
			 'plugin:custom/kungal', 'KG-42', FALSE, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, CURRENT_TIMESTAMP);

		INSERT INTO game_metadata_sources (game_id, source_type, source_id) VALUES
			('g1', 'hikarinagi', 'HK-100'),
			('g2', 'vndb', 'v2002'),
			('g3', 'plugin:custom/kungal', 'KG-42');

		INSERT INTO categories (id, name, emoji, is_system) VALUES ('c1', 'Fav', '⭐', FALSE);
		INSERT INTO game_categories (game_id, category_id) VALUES ('g1', 'c1'), ('g2', 'c1');
		INSERT INTO play_sessions (id, game_id, start_time, end_time, duration) VALUES ('s1', 'g1', CURRENT_TIMESTAMP, CURRENT_TIMESTAMP, 1200);
		INSERT INTO game_tags (id, game_id, name, source) VALUES
			('t1', 'g1', 'Romance', 'user'),
			('t2', 'g2', 'Sci-Fi', 'user');
	`); err != nil {
		t.Fatalf("seed db: %v", err)
	}

	tmp := t.TempDir()
	pluginsDir := filepath.Join(tmp, "plugins")
	writeTestPlugin(t, pluginsDir, "query-test", "1.0.0", `export async function apply(ctx) {
  const ids = async (q) => (await ctx.games.list(q)).games.map(g => g.id).sort();
  const byCustomSource = await ids({ metadata_source: 'plugin:custom/kungal' });
  const byMultiSource = await ids({ metadata_sources: ['hikarinagi', 'vndb'] });
  const bySourceId = await ids({ metadata_source: 'hikarinagi', source_id: 'hk-100' });
  const byRich = await ids({
    company: 'leaf',
    category_id: 'c1',
    min_rating: 9.0,
    release_year: 2011,
    is_nsfw: true,
    has_path: true,
    has_save_path: true,
    has_cover: true,
    played: true,
    statuses: ['completed', 'playing'],
  });
  const bySummary = await ids({ query: 'thriller', search_summary: true });
  const byTagAny = await ids({ tags: ['romance', 'sci-fi'], tag_match: 'any' });
  const byLaunch = await ids({ launch_mode: 'compatibility', played: false });
  const found = await ctx.games.findBySource('plugin:custom/kungal', 'kg-42');
  ctx.storage.set('queries', {
    byCustomSource, byMultiSource, bySourceId, byRich, bySummary, byTagAny, byLaunch,
    foundId: found ? found.id : null,
  });
}`)

	cfg := &appconf.AppConfig{
		Language: "zh-CN",
		Plugins:  []appconf.PluginEntry{{ID: "query-test", Enabled: true}},
	}
	gameSvc := service.NewGameService()
	gameSvc.Init(context.Background(), db, cfg)

	mgr := NewManager()
	mgr.Init(context.Background(), Dependencies{
		Config:      cfg,
		Game:        gameSvc,
		DataDir:     tmp,
		HostVersion: "2.1.0",
	})
	t.Cleanup(mgr.Shutdown)
	mgr.Discover()
	enableTestPlugin(t, mgr, "query-test")

	var got struct {
		ByCustomSource []string `json:"byCustomSource"`
		ByMultiSource  []string `json:"byMultiSource"`
		BySourceID     []string `json:"bySourceId"`
		ByRich         []string `json:"byRich"`
		BySummary      []string `json:"bySummary"`
		ByTagAny       []string `json:"byTagAny"`
		ByLaunch       []string `json:"byLaunch"`
		FoundID        string   `json:"foundId"`
	}
	if err := json.Unmarshal(waitStorage(t, mgr, "query-test", "queries"), &got); err != nil {
		t.Fatal(err)
	}
	checks := []struct {
		name string
		got  []string
		want []string
	}{
		{"byCustomSource", got.ByCustomSource, []string{"g3"}},
		{"byMultiSource", got.ByMultiSource, []string{"g1", "g2"}},
		{"bySourceId", got.BySourceID, []string{"g1"}},
		{"byRich", got.ByRich, []string{"g1"}},
		{"bySummary", got.BySummary, []string{"g2"}},
		{"byTagAny", got.ByTagAny, []string{"g1", "g2"}},
		{"byLaunch", got.ByLaunch, []string{"g3"}},
	}
	for _, c := range checks {
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s = %v, want %v", c.name, c.got, c.want)
		}
	}
	if got.FoundID != "g3" {
		t.Errorf("findBySource custom = %q, want g3", got.FoundID)
	}
}
