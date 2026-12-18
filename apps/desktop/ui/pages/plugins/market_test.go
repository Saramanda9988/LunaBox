package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

type marketStub struct {
	stubPluginService
	query    plugin.MarketQuery
	offline  bool
	installs int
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
	err := json.Unmarshal([]byte(`{"id":"demo","name":{"en-US":"Demo"},"description":{"en-US":"Full description"},"author":"LunaBox","license":"MIT","homepage":"https://example.org","versions":[{"version":"1.0.1","changelog":"Other platform","platforms":["linux-amd64"]},{"version":"1.0.0","changelog":"First release","size":2048,"published_at":"2026-12-01T12:00:00Z"}]}`), &detail)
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
	e := &env.Env{Theme: theme.New(false, 1), MainWidth: 960, Router: ui.NewRouter(env.PathPlugins), Svc: &api.Services{Plugin: stub}}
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

func TestMarketDefaultSearchAndConfirmation(t *testing.T) {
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
		t.Fatalf("default tab: %v", tt.Texts())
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
	for _, label := range []string{"Full description", "First release", "Other platform", locales.NativePluginsMarketCompatible()} {
		if !tt.HasText(label) {
			t.Fatalf("missing detail %q, texts: %v", label, tt.Texts())
		}
	}
	if stub.installs != 0 || tt.HasText(locales.NativePluginsTrustWarning()) {
		t.Fatal("browsing triggered installation")
	}
	click(locales.NativePluginsMarketInstall())
	if !tt.HasText(locales.NativePluginsTrustWarning()) || !tt.HasText("Initial release") || !tt.HasText(locales.NativePluginsMarketPrivacy()) || stub.installs != 0 {
		t.Fatalf("confirmation: %v", tt.Texts())
	}
	click(locales.CommonCancel())
	if stub.installs != 0 || page.installPreview != nil {
		t.Fatal("cancelled install should be discarded")
	}
	click(locales.NativePluginsMarketInstall())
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
	if page.env.Router.Path() != env.PathPlugins || page.market.search != "demo" || page.market.result == nil {
		t.Fatal("market state lost")
	}
}
