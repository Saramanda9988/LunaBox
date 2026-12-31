package plugins

import (
	"context"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/launcher"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

type stubPluginService struct {
	api.PluginService
	list     []plugin.PluginInfo
	devPaths []string
	slots    []plugin.SlotRegistration
}

func (s *stubPluginService) LaunchRunners(string) []launcher.RunnerMeta             { return nil }
func (s *stubPluginService) LaunchModes(string) []launcher.LaunchModeMeta           { return nil }
func (s *stubPluginService) CheckLaunchModeWhen(string, any) bool                   { return true }
func (s *stubPluginService) CloudProviders() []cloudprovider.ExternalProviderMeta   { return nil }

func (s *stubPluginService) List() []plugin.PluginInfo                  { return s.list }
func (s *stubPluginService) DevPaths() []string                         { return s.devPaths }
func (s *stubPluginService) Decorations() []plugin.DecorationRegistration { return nil }
func (s *stubPluginService) GetConfigValues(string) map[string]any        { return map[string]any{"focusMinutes": 25} }
func (s *stubPluginService) SetConfigValues(string, map[string]any) error { return nil }
func (s *stubPluginService) Slots(slotName string) []plugin.SlotRegistration {
	if slotName == "" {
		return s.slots
	}
	var out []plugin.SlotRegistration
	for _, sl := range s.slots {
		if sl.SlotName == slotName {
			out = append(out, sl)
		}
	}
	return out
}

func (s *stubPluginService) CheckMarketUpdates(context.Context) error { return nil }

func TestPluginsPageDefaultsToMine(t *testing.T) {
	e := &env.Env{
		Router:    ui.NewRouter(env.PathPlugins),
		Svc:       &api.Services{Plugin: &stubPluginService{}},
		Theme:     theme.New(false, 1),
		MainWidth: 960,
	}
	page := New(e)
	page.Open()

	tt := ui.NewTester(func(c *ui.Context) {
		page.View(c)
	}, 960, 720)
	tt.Frame()
	if _, ok := tt.Find(locales.NativeSideBarPlugins()); !ok {
		t.Fatalf("expected plugins page title %q", locales.NativeSideBarPlugins())
	}
	if _, ok := tt.Find(locales.NativePluginsEmpty()); !ok {
		t.Fatalf("expected empty state text %q", locales.NativePluginsEmpty())
	}
}

func TestPluginsListShowsLocalBadgeAndOmitsDevDirsSection(t *testing.T) {
	stub := &stubPluginService{
		list: []plugin.PluginInfo{
			{
				ID:          "pomodoro-overlay",
				Name:        "番茄钟悬浮窗",
				Description: "实时显示游戏游玩时长",
				Version:     "1.0.0",
				Icon:        "timer-outline",
				IsDev:       true,
				Enabled:     true,
				Status:      plugin.StatusActive,
			},
		},
		devPaths: []string{`D:\dev\pomodoro-overlay`},
	}
	e := &env.Env{
		Theme:     theme.New(false, 1),
		MainWidth: 960,
		Router:    ui.NewRouter(minePath),
		Svc:       &api.Services{Plugin: stub},
	}
	page := New(e)
	page.Open()

	tt := ui.NewTester(func(c *ui.Context) {
		page.View(c)
	}, 960, 720)
	tt.Frame()
	if _, ok := tt.Find("番茄钟悬浮窗"); !ok {
		t.Fatalf("expected plugin name in list")
	}
	if _, ok := tt.Find(locales.NativePluginsStatusActive()); ok {
		t.Fatalf("did not expect status pill %q in list row", locales.NativePluginsStatusActive())
	}
	if _, ok := tt.Find(locales.NativePluginsLocalBadge()); !ok {
		t.Fatalf("expected local pill %q in list row for dev plugin", locales.NativePluginsLocalBadge())
	}
	if _, ok := tt.Find(`D:\dev\pomodoro-overlay`); ok {
		t.Fatalf("did not expect dev directory list on plugins page")
	}
}

func TestPluginsListInstalledOmitsLocalBadge(t *testing.T) {
	stub := &stubPluginService{
		list: []plugin.PluginInfo{
			{
				ID:      "installed-plugin",
				Name:    "已安装插件",
				Version: "1.0.0",
				IsDev:   false,
				Enabled: true,
				Status:  plugin.StatusActive,
			},
		},
	}
	e := &env.Env{
		Theme:     theme.New(false, 1),
		MainWidth: 960,
		Router:    ui.NewRouter(minePath),
		Svc:       &api.Services{Plugin: stub},
	}
	page := New(e)
	page.Open()

	tt := ui.NewTester(func(c *ui.Context) {
		page.View(c)
	}, 960, 720)
	tt.Frame()
	if _, ok := tt.Find(locales.NativePluginsLocalBadge()); ok {
		t.Fatalf("did not expect local pill %q for installed plugin", locales.NativePluginsLocalBadge())
	}
}

func TestPluginDetailShowsSettingsAndSourceInfo(t *testing.T) {
	stub := &stubPluginService{
		list: []plugin.PluginInfo{
			{
				ID:          "pomodoro-overlay",
				Name:        "番茄钟悬浮窗",
				Description: "实时显示游戏游玩时长",
				Version:     "1.0.0",
				Author:      "LunaBox",
				Icon:        "timer-outline",
				IsDev:       true,
				Enabled:     true,
				Status:      plugin.StatusActive,
			},
		},
		slots: []plugin.SlotRegistration{
			{
				SlotName: plugin.SlotSettingsSection,
				PluginID: "pomodoro-overlay",
				ID:       "__config__",
				Title:    "番茄钟悬浮窗设置",
				ConfigSchema: &plugin.ConfigSchema{
					Fields: []plugin.ConfigFieldSchema{
						{Key: "focusMinutes", Type: "number", Label: "专注时长（分钟）", Default: 25},
					},
				},
			},
		},
	}
	e := &env.Env{
		Theme:     theme.New(false, 1),
		MainWidth: 960,
		Router:    ui.NewRouter(env.PluginDetailPath("pomodoro-overlay")),
		Svc:       &api.Services{Plugin: stub},
	}
	page := New(e)
	page.OpenDetail("pomodoro-overlay")

	tt := ui.NewTester(func(c *ui.Context) {
		page.ViewDetail(c, "pomodoro-overlay")
	}, 960, 720)
	tt.Frame()
	if _, ok := tt.Find(locales.CommonBack()); !ok {
		t.Fatalf("expected back button %q matching game detail", locales.CommonBack())
	}
	if _, ok := tt.Find("v1.0.0"); ok {
		t.Fatalf("did not expect redundant version pill in detail header")
	}
	if _, ok := tt.Find(locales.NativePluginsLocalBadge()); !ok {
		t.Fatalf("expected local pill %q in detail header for dev plugin", locales.NativePluginsLocalBadge())
	}
	if _, ok := tt.Find(locales.NativePluginsDetailSettings()); !ok {
		t.Fatalf("expected plugin settings heading %q", locales.NativePluginsDetailSettings())
	}
	if _, ok := tt.Find("专注时长（分钟）"); !ok {
		t.Fatalf("expected config field label in plugin detail page")
	}
	if _, ok := tt.Find(locales.NativePluginsDetailSourceInfo()); !ok {
		t.Fatalf("expected source info heading %q", locales.NativePluginsDetailSourceInfo())
	}
	if _, ok := tt.Find("LunaBox"); !ok {
		t.Fatalf("expected author in plugin detail page")
	}
}

type testDevelopment struct{ enabled bool }

func (d *testDevelopment) Enabled() bool    { return d.enabled }
func (d *testDevelopment) PluginID() string { return "" }
func (d *testDevelopment) SetEnabled(v bool) error {
	d.enabled = v
	return nil
}

func TestPluginsToolbarPlacedBelowTitleAlignedWithBody(t *testing.T) {
	stub := &stubPluginService{
		list: []plugin.PluginInfo{
			{
				ID:          "pomodoro-overlay",
				Name:        "番茄钟悬浮窗",
				Description: "实时显示游戏游玩时长",
				Version:     "1.0.0",
				Enabled:     true,
				Status:      plugin.StatusActive,
			},
		},
	}
	dev := &testDevelopment{}
	const mainW = 1400
	e := &env.Env{
		Theme:     theme.New(false, 1),
		MainWidth: mainW,
		Router:    ui.NewRouter(minePath),
		Svc:       &api.Services{Plugin: stub, PluginDev: dev},
	}
	page := New(e)
	page.Open()

	tt := ui.NewTester(func(c *ui.Context) {
		page.View(c)
	}, mainW, 720)
	tt.Frame()

	titleRect, ok := tt.Find(locales.NativeSideBarPlugins())
	if !ok {
		t.Fatalf("expected title %q", locales.NativeSideBarPlugins())
	}
	installRect, ok := tt.Find(locales.NativePluginsInstallZip())
	if !ok {
		t.Fatalf("expected install button %q", locales.NativePluginsInstallZip())
	}
	developRect, ok := tt.Find(locales.NativePluginsDevelop())
	if !ok {
		t.Fatalf("expected develop button %q", locales.NativePluginsDevelop())
	}
	checkRect, ok := tt.Find(locales.NativePluginsMarketCheck())
	if !ok {
		t.Fatal("missing update action")
	}
	moreRect, ok := tt.Find(locales.NativePluginsMore())
	if !ok {
		t.Fatal("missing more menu")
	}
	if tt.HasText(locales.NativePluginsOpenDir()) || tt.HasText(locales.NativePluginsAddDevDir()) {
		t.Fatal("secondary actions should be in the menu")
	}
	cardRect, ok := tt.Find("番茄钟悬浮窗")
	if !ok {
		t.Fatalf("expected plugin row in list")
	}

	// Toolbar buttons sit below the page title and above the plugin list.
	for name, r := range map[string]ui.Rect{
		"install": installRect,
		"develop": developRect,
		"check":   checkRect,
		"more":    moreRect,
	} {
		if r.Y < titleRect.Y+titleRect.H {
			t.Fatalf("%s button (y=%.1f) should be below title (bottom=%.1f)", name, r.Y, titleRect.Y+titleRect.H)
		}
		if r.Y+r.H > cardRect.Y {
			t.Fatalf("%s button (bottom=%.1f) should be above plugin list (y=%.1f)", name, r.Y+r.H, cardRect.Y)
		}
	}

	// On wide viewports where page is centered (pageMaxW < contentW), title and toolbar both align with the centered 1200px container.
	contentW := float32(mainW - 2*pagePadding)
	bodyLeft := pagePadding + (contentW-pageMaxW)/2
	bodyRight := bodyLeft + pageMaxW
	if diff := titleRect.X - bodyLeft; diff < -1 || diff > 1 {
		t.Fatalf("title (x=%.1f) should align with centered container left (%.1f)", titleRect.X, bodyLeft)
	}
	if installRect.X < bodyLeft-1 {
		t.Fatalf("install button (x=%.1f) should align inside centered body left (%.1f)", installRect.X, bodyLeft)
	}
	if moreRect.X+moreRect.W > bodyRight+1 {
		t.Fatalf("menu button (right=%.1f) should align inside centered body right (%.1f)", moreRect.X+moreRect.W, bodyRight)
	}

	if err := tt.Click(locales.NativePluginsMore()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	for _, name := range []string{locales.NativePluginsOpenDir(), locales.NativePluginsAddDevDir(), locales.NativePluginsMarketAuthor(), locales.NativePluginsDeveloperMode()} {
		if !tt.HasText(name) {
			t.Fatalf("missing %s: %v", name, tt.Texts())
		}
	}
	if err := tt.Click(locales.NativePluginsDeveloperMode()); err != nil || !dev.enabled {
		t.Fatalf("developer mode switch: enabled=%v err=%v", dev.enabled, err)
	}
}

func TestDevelopPluginGuideModal(t *testing.T) {
	stub := &marketStub{}
	dev := &testDevelopment{}
	e := &env.Env{
		Theme:     theme.New(false, 1),
		MainWidth: 1280,
		Router:    ui.NewRouter(minePath),
		Svc:       &api.Services{Plugin: stub, PluginDev: dev},
	}
	page := New(e)
	page.Open()

	tt := ui.NewTester(func(c *ui.Context) {
		page.View(c)
	}, 1280, 800)
	tt.Frame()

	if err := tt.Click(locales.NativePluginsDevelop()); err != nil {
		t.Fatalf("open develop guide: %v", err)
	}
	tt.Frame()

	for _, want := range []string{
		locales.NativePluginsDevelopTitle(),
		locales.NativePluginsDevelopStep1Title(),
		locales.NativePluginsDevelopStep2Title(),
		locales.NativePluginsDevelopStep3Title(),
		locales.NativePluginsDevelopCopyPrompt(),
		locales.NativePluginsDevelopOpenGuide(),
	} {
		if !tt.HasText(want) {
			t.Fatalf("missing %q in guide modal: %v", want, tt.Texts())
		}
	}

	if err := tt.Click(locales.NativePluginsDeveloperMode()); err != nil || !dev.enabled {
		t.Fatalf("toggle developer mode in guide modal: enabled=%v err=%v", dev.enabled, err)
	}
	tt.Frame()

	if err := tt.Click(locales.NativePluginsDevelopCopyPrompt()); err != nil {
		t.Fatalf("copy prompt: %v", err)
	}
	if got, want := tt.Clipboard(), locales.NativePluginsDevelopPrompt(); got != want {
		t.Fatalf("clipboard = %q, want %q", got, want)
	}

	if err := tt.Click(locales.CommonClose()); err != nil {
		t.Fatalf("close guide modal: %v", err)
	}
	tt.Frame()
	if tt.HasText(locales.NativePluginsDevelopTitle()) {
		t.Fatal("guide modal should close after clicking close")
	}

	// 插件市场页同样显示「开发插件」按钮并可打开指引弹窗。
	e.Router.Push(marketPath)
	page.Open()
	tt.Frame()
	if !tt.HasText(locales.NativePluginsDevelop()) {
		t.Fatalf("expected develop button on market tab: %v", tt.Texts())
	}
	if err := tt.Click(locales.NativePluginsDevelop()); err != nil {
		t.Fatalf("open develop guide from market tab: %v", err)
	}
	tt.Frame()
	if !tt.HasText(locales.NativePluginsDevelopTitle()) {
		t.Fatalf("expected develop guide modal on market tab: %v", tt.Texts())
	}
}

func TestEmptyPluginsFillsRemainingHeightAndCentersContent(t *testing.T) {
	stub := &stubPluginService{}
	const (
		winW = 1280
		winH = 900
	)
	e := &env.Env{
		Theme:     theme.New(true, 1.5),
		MainWidth: winW,
		Router:    ui.NewRouter(minePath),
		Svc:       &api.Services{Plugin: stub},
	}
	page := New(e)
	page.Open()

	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			ui.Box(c).Height(env.TopbarHeight).Shrink(0)
			ui.Box(c).Grow(1).Basis(0).Clip().Children(func() {
				page.View(c)
			})
		})
	}, winW, winH)
	tt.SetScale(1.5)
	tt.Frame()
	tt.Frame()

	toolbarRect, ok := tt.Find(locales.NativePluginsInstallZip())
	if !ok {
		t.Fatalf("expected toolbar button %q", locales.NativePluginsInstallZip())
	}
	emptyTitleRect, ok := tt.Find(locales.NativePluginsEmpty())
	if !ok {
		t.Fatalf("expected empty title %q", locales.NativePluginsEmpty())
	}
	emptyHintRect, ok := tt.Find(locales.NativePluginsEmptyHint())
	if !ok {
		t.Fatalf("expected empty hint %q", locales.NativePluginsEmptyHint())
	}

	// Empty area stretches from below toolbar (+16 gap) down to window bottom minus pagePadding.
	pageBottom := float32(winH) - pagePadding
	emptyTop := toolbarRect.Y + toolbarRect.H + 16
	expectedCenterY := (emptyTop + pageBottom) / 2
	// Content block spans icon (48) + gap (10) + title + gap (10) + hint.
	contentCenterY := (emptyTitleRect.Y - 58 + emptyHintRect.Y + emptyHintRect.H) / 2
	if diff := contentCenterY - expectedCenterY; diff < -12 || diff > 12 {
		t.Fatalf("empty state content center y=%.1f (title y=%.1f, hint bottom=%.1f), want near %.1f (emptyTop=%.1f, pageBottom=%.1f)",
			contentCenterY, emptyTitleRect.Y, emptyHintRect.Y+emptyHintRect.H, expectedCenterY, emptyTop, pageBottom)
	}
	if page.scroll.Overflowing() {
		t.Fatalf("empty plugins page should not overflow vertically at height %d (maxY=%.2f)", winH, page.scroll.State.MaxY)
	}
}
