package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

type marketStub struct {
	stubPluginService
	query     plugin.MarketQuery
	offline   bool
	installs  int
	downloads int
}

func (s *marketStub) ListMarket(_ context.Context, q plugin.MarketQuery) (*plugin.MarketPage, error) {
	s.query = q
	if s.offline {
		return nil, errors.New("offline")
	}
	var page plugin.MarketPage
	err := json.Unmarshal([]byte(`{"page_size":12,"total":13,"items":[{"id":"demo","name":{"en-US":"Demo"},"author":"LunaBox","description":{"en-US":"A small plugin for the library, with support for multiple themes."},"latest_version":"1.0.1","platforms":["darwin-arm64"],"installs":1000}]}`), &page)
	return &page, err
}

func (s *marketStub) GetMarketPlugin(_ context.Context, id string) (*plugin.MarketDetail, error) {
	if s.offline {
		return nil, errors.New("offline")
	}
	var detail plugin.MarketDetail
	err := json.Unmarshal([]byte(`{
		"id":"demo","name":{"en-US":"Demo"},"description":{"en-US":"Full description"},"author":"LunaBox",
		"license":"MIT","homepage":"https://example.org","latest_version":"1.0.1","categories":["theme"],"keywords":["demo-key","demo-key"],
		"versions":[
			{"version":"1.0.0","changelog":"First release","size":2048,"published_at":"2026-12-01T12:00:00Z"},
			{"version":"1.0.1","api_version":1,"changelog":"Other platform","platforms":["darwin-arm64"],"size":177723,
			 "sha256":"a9cb00b86fbe0e2001426bb2a90f31d9e40f543f43b90af4e321116eb337e441","published_at":"2026-12-17T12:00:00Z"}
		]}`), &detail)
	detail.Compatible = "1.0.0"
	return &detail, err
}

func (s *marketStub) GetMarketCollection(_ context.Context, id string) (*plugin.MarketCollection, error) {
	var pack plugin.MarketCollection
	err := json.Unmarshal([]byte(`{"id":"pack","name":"Bundle","plugins":[{"plugin_key":"demo","name":{"en-US":"Demo"},"available":true},{"plugin_key":"hidden","name":{"en-US":"Hidden"},"available":false}]}`), &pack)
	return &pack, err
}

func (s *marketStub) MarketCategories(context.Context) ([]plugin.MarketCategory, error) {
	return []plugin.MarketCategory{{Key: "theme", Label: "Themes", Enabled: true}}, nil
}

func (s *marketStub) PreviewMarketCollection(_ context.Context, pack plugin.MarketCollection) ([]plugin.ZipInstallPreview, error) {
	s.downloads++
	if pack.ID != "pack" || s.offline {
		return nil, errors.New("collection download failed")
	}
	return []plugin.ZipInstallPreview{
		{DisplayName: "Demo", Manifest: plugin.Manifest{ID: "demo", Version: "1.0.0", Author: "LunaBox"}, Market: &plugin.MarketRelease{Warning: "Check release notes"}},
		{DisplayName: "Theme", Manifest: plugin.Manifest{ID: "theme", Version: "1.0.1", Author: "LunaBox"}, Market: &plugin.MarketRelease{}, IsUpgrade: true, ExistingVersion: "1.0.0"},
		{DisplayName: "Hidden", Manifest: plugin.Manifest{ID: "hidden"}},
	}, nil
}

func (s *marketStub) PreviewMarket(_ context.Context, id string) (plugin.ZipInstallPreview, error) {
	return plugin.ZipInstallPreview{DisplayName: "Demo", Manifest: plugin.Manifest{ID: id, Version: "1.0.0", Author: "LunaBox", License: "MIT"}, Market: &plugin.MarketRelease{Warning: "Check release notes", Changelog: "Initial release"}}, nil
}

func (s *marketStub) InstallMarket(plugin.MarketRelease) (plugin.PluginInfo, error) {
	s.installs++
	info := plugin.PluginInfo{ID: "demo", Name: "Demo", Version: "1.0.0", Enabled: true}
	s.list = []plugin.PluginInfo{info}
	return info, nil
}

func newMarketPage(t *testing.T, stub *marketStub) (*Page, *ui.Tester) {
	t.Helper()
	e := &env.Env{Theme: theme.New(false, 1), MainWidth: 960, Router: ui.NewRouter(marketPath), Svc: &api.Services{Plugin: stub}}
	page := New(e)
	page.Open()
	t.Cleanup(page.Leave)
	tt := ui.NewTester(func(c *ui.Context) {
		if page.marketDetail != nil {
			page.ViewMarketDetail(c)
		} else {
			page.View(c)
		}
	}, 960, 720)
	tt.Frame()
	return page, tt
}

func TestMarketSkeletons(t *testing.T) {
	page, tt := newMarketPage(t, &marketStub{})
	check := func(loading bool, visible string) {
		t.Helper()
		tt.Frame()
		status, ok := tt.AccessByRole(ui.RoleStatus, locales.CommonLoading())
		if ok != loading || !tt.HasText(visible) {
			t.Fatalf("loading=%v, expected %v with %q, texts=%v", ok, loading, visible, tt.Texts())
		}
		if loading && (status.Bounds.W != page.pageWidth() || status.Bounds.H < marketCardHeight) {
			t.Fatalf("unexpected skeleton bounds: %+v", status.Bounds)
		}
	}
	for _, width := range []int{496, 960, 1400} {
		page.env.MainWidth = float32(width)
		tt.SetSize(width, 960)
		page.market.loading = true
		check(true, locales.CommonSearch())
		if tt.HasText("Demo") {
			t.Fatal("previous results visible during search")
		}
		page.loadMarket(1)
		check(false, "Demo")
		for _, collection := range []bool{false, true} {
			page.marketDetail = &marketDetailState{collection: collection}
			check(true, locales.CommonBack())
			if collection {
				page.OpenMarketDetail("pack", true)
				check(false, "Bundle")
			} else {
				page.marketDetail.err = errors.New("offline")
				check(false, locales.HomeRetry())
				page.OpenMarketDetail("demo", false)
				check(false, "Full description")
			}
			page.Open()
		}
	}
}

func TestLocalDetailWaitsForList(t *testing.T) {
	page, _ := newMarketPage(t, &marketStub{})
	tt := ui.NewTester(func(c *ui.Context) { page.ViewDetail(c, "missing") }, 960, 720)
	page.listLoading = true
	tt.Frame()
	if _, ok := tt.AccessByRole(ui.RoleStatus, locales.CommonLoading()); !ok || tt.HasText(locales.NativePluginsDetailNotFound()) {
		t.Fatal("expected a skeleton while reading the plugin list")
	}
	page.Refresh()
	tt.Frame()
	if !tt.HasText(locales.NativePluginsDetailNotFound()) {
		t.Fatal("expected missing plugin after loading")
	}
}

func TestMarketSearchAndConfirmation(t *testing.T) {
	stub := &marketStub{}
	page, tt := newMarketPage(t, stub)
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v; texts=%v", label, err, tt.Texts())
		}
		tt.Frame()
	}
	if !tt.HasText(locales.NativePluginsMarket()) || !tt.HasText("Demo") || tt.HasText(locales.NativePluginsInstallZip()) {
		t.Fatalf("market tab: %v", tt.Texts())
	}
	page.market.search = "  demo "
	click(locales.CommonSearch())
	if stub.query.Query != "demo" || stub.query.Page != 1 {
		t.Fatalf("query: %+v", stub.query)
	}
	click(locales.NativePluginsMarketNext())
	if stub.query.Page != 2 {
		t.Fatalf("page: %+v", stub.query)
	}
	click(locales.NativePluginsMarketAll())
	click("Themes")
	if stub.query.Category != "theme" || stub.query.Page != 1 {
		t.Fatalf("category: %+v", stub.query)
	}
	click("Demo")
	if page.env.Router.Path() != env.MarketPluginPath("demo") {
		t.Fatal(page.env.Router.Path())
	}
	page.OpenMarketDetail("demo", false)
	tt.Frame()
	for _, label := range []string{"Full description", "v1.0.1", "174 KB", "Themes", "demo-key", locales.NativePluginsMarketPlatforms("macOS · Apple Silicon"), locales.NativePluginsMarketOverview(), locales.NativeViewDetails()} {
		if !tt.HasText(label) {
			t.Fatalf("missing detail %q, texts: %v", label, tt.Texts())
		}
	}
	if tt.HasText("First release") || tt.HasText("Other platform") || tt.HasText(locales.NativePluginsMarketDownload("1.0.1")) {
		t.Fatal("unexpected version history or incompatible download")
	}
	if stub.installs != 0 || tt.HasText(locales.NativePluginsTrustWarning()) {
		t.Fatal("browsing triggered installation")
	}
	click(locales.NativePluginsMarketDownload("1.0.0"))
	if !tt.HasText(locales.NativePluginsTrustWarning()) || !tt.HasText("Initial release") || !tt.HasText(locales.NativePluginsMarketPrivacy()) || stub.installs != 0 {
		t.Fatalf("confirmation: %v", tt.Texts())
	}
	click(locales.CommonCancel())
	if stub.installs != 0 || page.installPreview != nil {
		t.Fatal("cancelled install should be discarded")
	}
	click(locales.NativePluginsMarketDownload("1.0.0"))
	click(locales.NativePluginsConfirmInstall())
	if stub.installs != 1 || !tt.HasText(locales.NativePluginsMarketManage()) {
		t.Fatalf("installed: %v", tt.Texts())
	}
}

func TestOfflineMarketAndSettings(t *testing.T) {
	stub := &marketStub{offline: true}
	stub.list = []plugin.PluginInfo{{ID: "local", Name: "Local", Enabled: true}}
	stub.slots = []plugin.SlotRegistration{{SlotName: plugin.SlotSettingsSection, PluginID: "local", ID: "__config__", ConfigSchema: &plugin.ConfigSchema{Fields: []plugin.ConfigFieldSchema{{Key: "focusMinutes", Type: "number", Label: "Minutes"}}}}}
	page, tt := newMarketPage(t, stub)
	if !tt.HasText(locales.NativePluginsMarketFailed()) || !tt.HasText(locales.HomeRetry()) {
		t.Fatalf("offline: %v", tt.Texts())
	}
	for _, tc := range []struct{ tab, want string }{
		{locales.NativePluginsMine(), "Local"},

		{locales.NativePluginsMarket(), locales.NativePluginsMarketFailed()},
	} {
		if err := tt.Click(tc.tab); err != nil {
			t.Fatal(err)
		}
		page.Open()
		tt.Frame()
		if tt.HasText(locales.NativePluginsDetailSettings()) || tt.HasText("Minutes") {
			t.Fatal("settings should be in local plugin details")
		}
		if !tt.HasText(tc.want) {
			t.Fatalf("tab %s: %v", tc.tab, tt.Texts())
		}
	}
	stub.offline = false
	if err := tt.Click(locales.HomeRetry()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Demo") {
		t.Fatalf("retry: %v", tt.Texts())
	}
}

func TestMarketCollectionConfirmation(t *testing.T) {
	stub := &marketStub{}
	page, tt := newMarketPage(t, stub)
	page.OpenMarketDetail("pack", true)
	tt.Frame()
	click := func(label string) {
		t.Helper()
		if err := tt.Click(label); err != nil {
			t.Fatalf("%s: %v, texts=%v", label, err, tt.Texts())
		}
		tt.Frame()
	}
	download := locales.NativePluginsMarketDownloadCollection()
	if stub.downloads != 0 || !tt.HasText(download) {
		t.Fatal("opening a collection should offer the download without starting it")
	}
	stub.offline = true
	click(download)
	if page.installPreview != nil || page.market.resolving != "" {
		t.Fatal("failed download should allow retry without showing confirmation")
	}
	stub.offline = false
	click(download)
	for _, label := range []string{"Demo  v1.0.0", "Theme  v1.0.1", "Check release notes", locales.NativePluginsCollectionSkip(), locales.NativePluginsUpgradeFrom("1.0.0", "1.0.1"), locales.NativePluginsTrustWarning(), locales.NativePluginsMarketPrivacy()} {
		if !tt.HasText(label) {
			t.Fatalf("missing %q: %v", label, tt.Texts())
		}
	}
	click(locales.CommonCancel())
	if stub.installs != 0 || page.installPreview != nil {
		t.Fatal("cancel should discard all members")
	}
	click(download)
	click(locales.NativePluginsConfirmInstall())
	if stub.installs != 2 || stub.downloads != 3 || page.installPreview != nil || page.installing {
		t.Fatalf("installs=%d downloads=%d", stub.installs, stub.downloads)
	}
}

func TestMarketCollectionAndGrid(t *testing.T) {
	page, tt := newMarketPage(t, &marketStub{})
	page.market.cards = append(page.market.cards, marketCard{id: "pack", collection: true, count: 2, packName: "Bundle"}, marketCard{id: "third", manifest: plugin.Manifest{ID: "Third"}})
	for _, tc := range []struct {
		width float32
		cols  int
	}{{1150, 3}, {900, 2}, {540, 1}} {
		page.env.MainWidth = tc.width
		tt.Frame()
		first, _ := tt.Find("Demo")
		cols := 1
		for _, name := range []string{"Bundle", "Third"} {
			rect, ok := tt.Find(name)
			if !ok {
				t.Fatal(name)
			}
			if rect.Y == first.Y {
				cols++
			}
		}
		if cols != tc.cols {
			t.Fatalf("width %.0f: expected %d columns, got %d", tc.width, tc.cols, cols)
		}
	}
	if err := tt.Click("Bundle"); err != nil {
		t.Fatal(err)
	}
	if page.env.Router.Path() != env.MarketCollectionPath("pack") {
		t.Fatal(page.env.Router.Path())
	}
	page.OpenMarketDetail("pack", true)
	tt.Frame()
	if !tt.HasText(locales.NativePluginsMarketMembers()) || !tt.HasText(locales.NativePluginsMarketUnavailable()) {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click("Demo"); err != nil {
		t.Fatal(err)
	}
	if page.env.Router.Path() != env.MarketPluginPath("demo") {
		t.Fatal(page.env.Router.Path())
	}
}

func TestMarketDetailMatchesListWidth(t *testing.T) {
	for _, width := range []int{960, 1400} {
		page, tt := newMarketPage(t, &marketStub{})
		page.env.MainWidth = float32(width)
		tt.SetSize(width, 900)
		tt.Frame()
		title, ok := tt.Find(locales.NativeSideBarPlugins())
		if !ok {
			t.Fatal("missing plugin list title")
		}
		page.OpenMarketDetail("demo", false)
		tt.Frame()
		overview, ok := tt.Find(locales.NativePluginsMarketOverview())
		if !ok || overview.X != title.X {
			t.Fatalf("width %d: overview x=%v, want list title x=%v", width, overview.X, title.X)
		}
	}
}

func TestMarketDetailRetryAndBack(t *testing.T) {
	stub := &marketStub{}
	page, tt := newMarketPage(t, stub)
	page.market.search = "demo"
	if err := tt.Click("Demo"); err != nil {
		t.Fatal(err)
	}
	stub.offline = true
	page.OpenMarketDetail("demo", false)
	tt.Frame()
	if !tt.HasText(locales.NativePluginsMarketDetailsFailed()) {
		t.Fatal(tt.Texts())
	}
	stub.offline = false
	if err := tt.Click(locales.HomeRetry()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText("Full description") {
		t.Fatal(tt.Texts())
	}
	if err := tt.Click(locales.CommonBack()); err != nil {
		t.Fatal(err)
	}
	page.Open()
	if page.env.Router.Location() != marketPath || page.market.search != "demo" || page.market.result == nil {
		t.Fatal("market state lost")
	}
}

func TestMarketDetailCopiesAndFilters(t *testing.T) {
	for _, tc := range []struct{ label, category, search string }{{"Themes", "theme", ""}, {"demo-key", "", "demo-key"}} {
		stub := &marketStub{}
		page, tt := newMarketPage(t, stub)
		tt.SetSize(960, 940)
		page.env.Router.Push(env.MarketPluginPath("demo"))
		page.OpenMarketDetail("demo", false)
		tt.Frame()
		for label, expected := range map[string]string{
			locales.NativePluginsMarketCopyId():   "demo",
			locales.NativePluginsMarketCopyHash(): "a9cb00b86fbe0e2001426bb2a90f31d9e40f543f43b90af4e321116eb337e441",
		} {
			if err := tt.Click(label); err != nil || tt.Clipboard() != expected {
				t.Fatalf("copy %s: %q %v", label, tt.Clipboard(), err)
			}
		}
		if err := tt.Click(tc.label); err != nil {
			t.Fatal(err)
		}
		if page.env.Router.Location() != marketPath {
			t.Fatal("expected tag to open market")
		}
		page.Open()
		if stub.query.Category != tc.category || stub.query.Query != tc.search || stub.query.Page != 1 {
			t.Fatalf("filter: %+v", stub.query)
		}
	}
}

func TestMarketDetailResponsiveLayout(t *testing.T) {
	page, tt := newMarketPage(t, &marketStub{})
	page.OpenMarketDetail("demo", false)
	// 这里的宽度为主内容区。960 宽的桌面窗口减去默认和最宽侧边栏后分别剩 704 和 600。
	for _, width := range []int{1168, 820, 704, 600, 496} {
		page.env.MainWidth = float32(width)
		tt.SetSize(width, 1280)
		tt.Frame()
		find := func(label string) ui.Rect {
			t.Helper()
			rect, ok := tt.Find(label)
			if !ok || rect.X < 0 || rect.X+rect.W > float32(width)+1 {
				t.Fatalf("%d: %q at %+v", width, label, rect)
			}
			return rect
		}
		find(locales.NativePluginsMarketDownload("1.0.0"))
		find(locales.NativePluginsMarketCopyHash())
		first := find(locales.NativePluginsMarketVersion())
		size := find(locales.InstallModalSize())
		author := find(locales.NativePluginsDetailAuthor())
		api := find(locales.NativePluginsMarketApi())
		switch width {
		case 1168:
			if size.Y != first.Y || author.X != first.X {
				t.Fatal("expected four columns")
			}
		case 820, 704:
			if size.Y != first.Y || api.X != size.X {
				t.Fatalf("expected three columns: first=%+v size=%+v author=%+v api=%+v", first, size, author, api)
			}
		case 600, 496:
			if size.Y <= first.Y || size.X != first.X {
				t.Fatal("expected two columns")
			}
		}
	}
}

type platformMarketStub struct {
	marketStub
	detailCompatible string
	detailPlatUnsup  bool
}

func (s *platformMarketStub) GetMarketPlugin(_ context.Context, id string) (*plugin.MarketDetail, error) {
	var detail plugin.MarketDetail
	err := json.Unmarshal([]byte(`{
		"id":"demo","name":{"en-US":"Demo"},"description":{"en-US":"Full description"},"author":"LunaBox",
		"latest_version":"1.0.1","platforms":["darwin-arm64"],
		"versions":[
			{"version":"1.0.0","api_version":1,"size":2048,"published_at":"2026-12-01T12:00:00Z"},
			{"version":"1.0.1","api_version":1,"platforms":["darwin-arm64"],"size":177723,"published_at":"2026-12-17T12:00:00Z"}
		]}`), &detail)
	detail.Compatible = s.detailCompatible
	detail.PlatformUnsupported = s.detailPlatUnsup
	return &detail, err
}

func (s *platformMarketStub) GetMarketCollection(_ context.Context, _ string) (*plugin.MarketCollection, error) {
	var pack plugin.MarketCollection
	err := json.Unmarshal([]byte(`{"id":"pack","name":"Bundle","plugins":[{"plugin_key":"demo","name":{"en-US":"Demo"},"platforms":["darwin-arm64"],"available":true},{"plugin_key":"universal","name":{"en-US":"Universal"},"available":true}]}`), &pack)
	return &pack, err
}

func (s *platformMarketStub) PreviewMarketCollection(_ context.Context, _ plugin.MarketCollection) ([]plugin.ZipInstallPreview, error) {
	return []plugin.ZipInstallPreview{
		{DisplayName: "Demo", Manifest: plugin.Manifest{ID: "demo", Version: "1.0.1"}, PlatformUnsupported: true},
		{DisplayName: "Universal", Manifest: plugin.Manifest{ID: "universal", Version: "1.0.0"}, Market: &plugin.MarketRelease{}},
	}, nil
}

func TestMarketPlatformCompatibility(t *testing.T) {
	stub := &platformMarketStub{detailCompatible: "", detailPlatUnsup: true}
	e := &env.Env{Theme: theme.New(false, 1), MainWidth: 960, Router: ui.NewRouter(marketPath), Svc: &api.Services{Plugin: stub}}
	page := New(e)
	current := plugin.MarketPlatform("windows-amd64")
	page.marketPlatform = func() plugin.MarketPlatform { return current }
	page.Open()
	t.Cleanup(page.Leave)
	tt := ui.NewTester(func(c *ui.Context) {
		if page.marketDetail != nil {
			page.ViewMarketDetail(c)
		} else {
			page.View(c)
		}
	}, 960, 720)
	tt.Frame()

	// 列表页：windows-amd64 下仅支持 darwin-arm64 的插件展示警告图标与悬浮提示，且仍可点击查看详情。
	tip := locales.NativePluginsMarketPlatformUnsupportedWithList("macOS · Apple Silicon")
	iconRect, ok := tt.Find(tip)
	if !ok || iconRect.W != 20 || iconRect.H != 20 {
		t.Fatalf("expected 20x20 unsupported platform warning icon, ok=%v rect=%+v texts=%v", ok, iconRect, tt.Texts())
	}
	if slices.Contains(tt.Texts(), locales.NativePluginsMarketPlatformUnsupportedBadge()) {
		t.Fatalf("list card should use icon+tooltip rather than text badge, texts=%v", tt.Texts())
	}
	tt.Move(iconRect.X+iconRect.W/2, iconRect.Y+iconRect.H/2)
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if err := tt.Click("Demo"); err != nil || page.env.Router.Path() != env.MarketPluginPath("demo") {
		t.Fatalf("unsupported card should remain clickable: err=%v path=%s", err, page.env.Router.Path())
	}

	// 详情页：无兼容版本时在原下载按钮位置展示禁用态的“平台不适配”按钮与支持平台说明，不展示额外横幅。
	page.OpenMarketDetail("demo", false)
	tt.Frame()
	if !tt.HasText(locales.NativePluginsMarketPlatformUnsupportedBadge()) || !tt.HasText(locales.NativePluginsMarketPlatforms("macOS · Apple Silicon")) {
		t.Fatalf("expected disabled platform unsupported button on detail page, texts=%v", tt.Texts())
	}
	if tt.HasText(tip) ||
		tt.HasText(locales.NativePluginsMarketIncompatible()) ||
		tt.HasText(locales.NativePluginsMarketDownload("1.0.1")) ||
		tt.HasText(locales.NativePluginsMarketDownload("1.0.0")) {
		t.Fatalf("unexpected banner or download button: %v", tt.Texts())
	}
	if err := tt.Click(locales.NativePluginsMarketPlatformUnsupportedBadge()); err == nil && page.installPreview != nil {
		t.Fatal("disabled platform unsupported button should not start install preview")
	}

	// 详情页：最新版不适配但旧版兼容时，展示旧版下载按钮与最新版支持平台说明。
	stub.detailCompatible = "1.0.0"
	stub.detailPlatUnsup = false
	page.OpenMarketDetail("demo", false)
	tt.Frame()
	if !tt.HasText(locales.NativePluginsMarketDownload("1.0.0")) || !tt.HasText(locales.NativePluginsMarketPlatforms("macOS · Apple Silicon")) ||
		tt.HasText(locales.NativePluginsMarketPlatformUnsupportedBadge()) {
		t.Fatalf("expected fallback download without disabled button, texts=%v", tt.Texts())
	}

	// 合集详情与确认框：不适配成员展示警告图标与跳过原因。
	page.OpenMarketDetail("pack", true)
	tt.Frame()
	if _, ok := tt.Find(tip); !ok {
		t.Fatalf("expected unsupported platform warning icon on collection member, texts=%v", tt.Texts())
	}
	if err := tt.Click(locales.NativePluginsMarketDownloadCollection()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !tt.HasText(locales.NativePluginsCollectionSkipPlatform()) {
		t.Fatalf("expected platform skip reason in collection confirm modal, texts=%v", tt.Texts())
	}

	// 切换到适配平台（darwin-arm64）：列表和详情均不再提示不适配。
	current = "darwin-arm64"
	stub.detailCompatible = "1.0.1"
	page.installPreview = nil
	page.marketDetail = nil
	page.loadMarket(1)
	tt.Frame()
	if _, ok := tt.Find(tip); ok {
		t.Fatalf("unexpected unsupported icon on matching platform, texts=%v", tt.Texts())
	}
	page.OpenMarketDetail("demo", false)
	tt.Frame()
	if tt.HasText(locales.NativePluginsMarketPlatformUnsupportedBadge()) {
		t.Fatalf("unexpected unsupported button on matching platform, texts=%v", tt.Texts())
	}
}

type combinedPaginationStub struct {
	marketStub
	pluginTotal     int64
	collectionTotal int64
}

func (s *combinedPaginationStub) ListMarket(_ context.Context, q plugin.MarketQuery) (*plugin.MarketPage, error) {
	s.query = q
	var page plugin.MarketPage
	err := json.Unmarshal([]byte(`{"page_size":12,"items":[{"id":"demo","name":{"en-US":"Demo"},"author":"LunaBox"}]}`), &page)
	page.Page = q.Page
	page.Total = s.pluginTotal
	page.CollectionTotal = s.collectionTotal
	return &page, err
}

func TestMarketPaginationUsesCombinedTotal(t *testing.T) {
	// 10 个插件 + 5 个合集 = 15 条 > 12，必须显示分页且第 1 页“下一页”可点击，第 2 页禁用。
	stub := &combinedPaginationStub{pluginTotal: 10, collectionTotal: 5}
	page, tt := newMarketPage(t, &marketStub{})
	page.env.Svc.Plugin = stub
	page.loadMarket(1)
	tt.Frame()
	if !tt.HasText(locales.NativePluginsMarketNext()) {
		t.Fatalf("expected pagination for combined total 15: %v", tt.Texts())
	}
	if err := tt.Click(locales.NativePluginsMarketNext()); err != nil {
		t.Fatalf("next page should be enabled: %v", err)
	}
	tt.Frame()
	if stub.query.Page != 2 {
		t.Fatalf("expected page 2, got %d", stub.query.Page)
	}
	_ = tt.Click(locales.NativePluginsMarketNext())
	tt.Frame()
	if stub.query.Page != 2 {
		t.Fatalf("next page should be disabled on last page, got page=%d", stub.query.Page)
	}

	// 10 个插件 + 2 个合集 = 12 条 <= 12，不显示分页。
	stub.collectionTotal = 2
	page.loadMarket(1)
	tt.Frame()
	if tt.HasText(locales.NativePluginsMarketNext()) {
		t.Fatalf("unexpected pagination when combined total fits on one page: %v", tt.Texts())
	}
}
