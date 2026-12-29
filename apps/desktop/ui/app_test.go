package ui

import (
	"bytes"
	"context"
	"image"
	"image/color"
	"image/png"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/appconf"
	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/host/hosttest"
	"lunabox/desktop/ui/components/bar"
	"lunabox/desktop/ui/covers"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/env/envtest"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/pluginui"
	"lunabox/desktop/ui/theme"
)

// delayedMaximisation 模拟 GTK 的 window-state-event 先发出、IsMaximized 属性随后才更新。
type delayedMaximisation struct {
	maximised                         bool
	onMaximise, onUnmaximise, restore func()
}

func (w *delayedMaximisation) IsMaximized() bool { return w.maximised }
func (w *delayedMaximisation) OnMaximize(fn func()) func() {
	w.onMaximise = fn
	return func() { w.onMaximise = nil }
}
func (w *delayedMaximisation) OnUnmaximize(fn func()) func() {
	w.onUnmaximise = fn
	return func() { w.onUnmaximise = nil }
}
func (w *delayedMaximisation) OnRestore(fn func()) func() {
	w.restore = fn
	return func() { w.restore = nil }
}

func TestMaximisationEventsUpdateTopBarBeforeProperty(t *testing.T) {
	a := &App{}
	w := &delayedMaximisation{}
	tt := ui.NewTester(func(c *ui.Context) {
		bar.TopBar(c, theme.New(false, 1), bar.TopBarProps{Maximised: a.maximised})
	}, 400, env.TopbarHeight)
	var refreshed []bool
	a.trackMaximisation(w, func() {
		refreshed = append(refreshed, a.maximised)
		tt.Frame()
	})
	tt.Frame()
	normalIcon := append([]byte(nil), tt.Image().Pix...)

	// 最大化已发生，但 GTK 查询仍返回 false；刷新时必须已使用新状态。
	w.onMaximise()
	if !a.maximised || len(refreshed) != 1 || !refreshed[0] {
		t.Fatalf("maximize event used stale state: maximised=%v refresh=%v", a.maximised, refreshed)
	}
	maximisedIcon := append([]byte(nil), tt.Image().Pix...)
	if bytes.Equal(normalIcon, maximisedIcon) {
		t.Fatal("maximize event did not update the title bar icon")
	}
	w.maximised = true

	// 从最小化恢复并不等于取消最大化，应继续显示还原图标。
	w.restore()
	if !a.maximised || !bytes.Equal(maximisedIcon, tt.Image().Pix) {
		t.Fatal("restoring a minimized maximized window changed its icon")
	}

	// 取消最大化后，查询暂时仍为 true；包括拖动还原等由窗口管理器发起的状态变化。
	w.onUnmaximise()
	if a.maximised || len(refreshed) != 3 || refreshed[2] {
		t.Fatalf("unmaximize event used stale state: maximised=%v refresh=%v", a.maximised, refreshed)
	}
	if !bytes.Equal(normalIcon, tt.Image().Pix) {
		t.Fatal("unmaximize event did not restore the normal title bar icon")
	}
	w.maximised = false
	w.restore()
	if a.maximised || !bytes.Equal(normalIcon, tt.Image().Pix) {
		t.Fatal("restoring a minimized normal window changed its icon")
	}
}

func TestTrackMaximisationReadsInitialState(t *testing.T) {
	a := &App{}
	w := &delayedMaximisation{maximised: true}
	a.trackMaximisation(w, func() {})
	if !a.maximised {
		t.Fatal("an initially maximized window must start with the restore icon state")
	}
}

// newTestApp 从游戏库开始（这些用例测的是游戏库与从它出发的导航）；默认的首页见 TestDefaultRouteIsHome。
func newTestApp(t *testing.T, n int) (*App, *ui.Tester) {
	t.Helper()
	return newTestAppWith(t, n, Options{Route: env.PathLibrary})
}

func newTestAppWith(t *testing.T, n int, opts Options) (*App, *ui.Tester) {
	t.Helper()
	b := envtest.NewBackend(n)
	svc := newServices(t)
	for _, g := range b.Games {
		hosttest.AddGame(t, svc, g)
	}
	a := New(b, svc.API(), opts)
	a.SetScale(1.5)
	a.library.Reload()
	tt := ui.NewTester(a.View, 1280, 800)
	tt.SetScale(1.5)
	tt.SetDark(true)
	for range 3 {
		tt.Frame()
	}
	return a, tt
}

func TestDefaultRouteIsHome(t *testing.T) {
	a, tt := newTestAppWith(t, 3, Options{})
	if got := a.router.Path(); got != env.PathHome {
		t.Fatalf("default route = %q", got)
	}
	// 测试数据没有游玩记录。
	if !tt.HasText(locales.HomeWelcome()) || !tt.HasText(locales.HomeNoPlayRecord()) {
		t.Errorf("home page not shown: %q", tt.Texts())
	}
	if err := tt.Click(locales.HomeBrowseLibrary()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.router.Path() != env.PathLibrary || !tt.HasText("共 3 个游戏") {
		t.Errorf("browse library: path %q, texts %q", a.router.Path(), tt.Texts())
	}
}

func TestSidebarToggle(t *testing.T) {
	a, tt := newTestApp(t, 3)
	if err := tt.Click("切换侧边栏"); err != nil {
		t.Fatal(err)
	}
	if a.sidebar.Open {
		t.Fatal("sidebar still open after toggle")
	}
}

func TestSidebarNavigates(t *testing.T) {
	a, tt := newTestApp(t, 3)
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if got := a.router.Path(); got != env.PathSettings {
		t.Fatalf("path after clicking 设置 = %q", got)
	}
	if !tt.HasText(locales.SettingsSectionsBasic()) {
		t.Errorf("settings page not shown: %q", tt.Texts())
	}
	a.router.Push(env.PathStats)
	tt.Frame()
	if !tt.HasText(locales.StatsTitle()) || !tt.HasText(locales.StatsSummaryTotalPlayCount()) {
		t.Errorf("stats page not shown: %q", tt.Texts())
	}
	a.router.Back()
	tt.Frame()
	a.router.Back()
	tt.Frame()
	if !tt.HasText("游戏库") || a.router.Path() != env.PathLibrary {
		t.Errorf("back did not return to the library: %q", a.router.Path())
	}
}

func TestDownloadsRoute(t *testing.T) {
	a, tt := newTestApp(t, 3)
	a.router.Push(env.PathDownloads)
	tt.Frame()
	if !tt.HasText(locales.DownloadsTitle()) || !tt.HasText(locales.DownloadsEmpty()) {
		t.Errorf("downloads page not shown: %q", tt.Texts())
	}
}

func TestGameDetailNavigation(t *testing.T) {
	a, tt := newTestApp(t, 3)
	a.router.Push(env.GamePath("1"))
	tt.Frame()
	tt.Frame()
	if !tt.HasText("Summer Pockets") || !tt.HasText("游戏统计") {
		t.Fatalf("detail page not shown: %q", tt.Texts())
	}
	if err := tt.Click("返回"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.router.Path() != env.PathLibrary {
		t.Fatalf("back went to %q", a.router.Path())
	}

	// 再次进入时重新加载；点击开发商回到游戏库并按它搜索。
	a.router.Push(env.GamePath("2"))
	tt.Frame()
	tt.Frame()
	if !tt.HasText("星空鉄道とシロの旅") {
		t.Fatalf("second detail page not shown: %q", tt.Texts())
	}
	if err := tt.Click("ゆずソフト"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.router.Path() != env.PathLibrary || !tt.HasText("共 0 个游戏") {
		t.Errorf("company link: path %q, texts %q", a.router.Path(), tt.Texts())
	}
}

// DESKTOP_MYGO_LAYOUT=1 时打印关键文字的位置（DIP），用于与 dump-styles.js 导出的原版坐标对照；
// DESKTOP_MYGO_PNG=<目录> 时另存一张 Tester 渲染的截图。
func TestLayoutDump(t *testing.T) {
	if os.Getenv("DESKTOP_MYGO_LAYOUT") == "" {
		t.Skip("DESKTOP_MYGO_LAYOUT not set")
	}
	_, tt := newTestApp(t, 12)
	for _, s := range []string{"游戏库", "共 12 个游戏", "首页", "筛选", "添加游戏", "橘光柠水随想曲", "ゆずソフト", "2026/09/11"} {
		r, ok := tt.Find(s)
		t.Logf("%-16s found=%v x=%.1f y=%.1f w=%.1f h=%.1f", s, ok, r.X, r.Y, r.W, r.H)
	}
	if dir := os.Getenv("DESKTOP_MYGO_PNG"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "tester.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		_ = png.Encode(f, tt.Image())
	}
}

func TestCategoriesNavigation(t *testing.T) {
	a, tt := newTestApp(t, 3)
	if err := tt.Click("收藏"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.router.Path() != env.PathCategories || !tt.HasText("最喜欢的游戏") || !tt.HasText("新建收藏夹") {
		t.Fatalf("categories page not shown at %q: %q", a.router.Path(), tt.Texts())
	}
	if err := tt.Click("最喜欢的游戏"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if !tt.HasText("系统") || !tt.HasText("这个收藏夹还没有游戏") {
		t.Fatalf("category detail not shown at %q: %q", a.router.Path(), tt.Texts())
	}
	if err := tt.Click("返回"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if a.router.Path() != env.PathCategories {
		t.Fatalf("back went to %q", a.router.Path())
	}
}

func TestCategoryScrollRestoresAfterGameDetail(t *testing.T) {
	b := envtest.NewBackend(48)
	// 给每个游戏唯一名称，确保点击和定位的是滚动后实际处于视口内的卡片。
	for i := range b.Games {
		b.Games[i].Name = "CategoryGame-" + b.Games[i].ID
	}
	svc := newServices(t)
	for _, g := range b.Games {
		hosttest.AddGame(t, svc, g)
	}
	if err := svc.Category.AddCategory("长收藏夹", ""); err != nil {
		t.Fatal(err)
	}
	cats, err := svc.Category.GetCategories()
	if err != nil {
		t.Fatal(err)
	}
	var catID string
	for _, c := range cats {
		if c.Name == "长收藏夹" {
			catID = c.ID
		}
	}
	for _, g := range b.Games {
		if err := svc.Category.AddGameToCategory(g.ID, catID); err != nil {
			t.Fatal(err)
		}
	}

	a := New(b, svc.API(), Options{Route: env.CategoryPath(catID)})
	a.SetScale(1.5)
	tt := ui.NewTester(a.View, 1280, 800)
	tt.SetScale(1.5)
	tt.SetDark(true)
	for range 3 {
		tt.Frame()
	}

	// 向下滚动列表，直到“回到顶部”按钮可见（说明滚动偏移已超过 scrollTopMin）。
	for range 6 {
		tt.Scroll(640, 400, 0, 120)
		tt.Frame()
	}
	tt.Advance(300 * time.Millisecond)
	scrollTopRect, ok := tt.Find(locales.CommonBackToTop())
	if !ok || scrollTopRect.W == 0 {
		t.Fatalf("expected scroll-to-top button after scrolling category list")
	}
	// 找到一张完整落在视口中间区域的卡片，记录它的纵坐标。
	var cardName string
	var cardBefore ui.Rect
	for _, g := range b.Games {
		if r, found := tt.Find(g.Name); found && r.Y >= 200 && r.Y <= 600 {
			cardName, cardBefore = g.Name, r
			break
		}
	}
	if cardName == "" {
		t.Fatalf("no scrolled game card found inside viewport: %q", tt.Texts())
	}

	// 悬停卡片并点击“查看详情”进入游戏详情页。
	tt.Move(cardBefore.X+cardBefore.W/2, cardBefore.Y-40)
	tt.Advance(250 * time.Millisecond)
	if err := tt.Click(locales.NativeViewDetails()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.router.Path() == env.CategoryPath(catID) {
		t.Fatalf("did not navigate to game detail, still at %q", a.router.Path())
	}

	// 从游戏详情返回收藏夹，滚动位置与卡片位置应保持不变（不回退到顶部）。
	if err := tt.Click("返回"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	if a.router.Path() != env.CategoryPath(catID) {
		t.Fatalf("back went to %q, want %q", a.router.Path(), env.CategoryPath(catID))
	}
	cardAfter, ok := tt.Find(cardName)
	if !ok {
		t.Fatalf("card %q not visible after returning from game detail (scrolled to top?): %q", cardName, tt.Texts())
	}
	if diff := cardAfter.Y - cardBefore.Y; diff < -1 || diff > 1 {
		t.Fatalf("card Y shifted after returning from game detail: before=%.1f after=%.1f", cardBefore.Y, cardAfter.Y)
	}
}

func TestHideTopBarLayoutShift(t *testing.T) {
	a, tt := newTestApp(t, 2)
	titleBefore, ok := tt.Find(locales.LibraryTitle())
	if !ok {
		t.Fatal("library title not found")
	}

	if err := a.env.PatchConfig(func(cfg *appconf.AppConfig) { cfg.HideTopBar = true }); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	titleAfter, ok := tt.Find(locales.LibraryTitle())
	if !ok {
		t.Fatal("library title not found after hiding topbar")
	}
	if diff := titleBefore.Y - titleAfter.Y; diff != float32(env.TopbarHeight) {
		t.Fatalf("library title shifted up by %.1f, want %d (before=%.1f after=%.1f)", diff, env.TopbarHeight, titleBefore.Y, titleAfter.Y)
	}

	// 恢复顶栏后位置回到原处。
	if err := a.env.PatchConfig(func(cfg *appconf.AppConfig) { cfg.HideTopBar = false }); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
	titleRestored, _ := tt.Find(locales.LibraryTitle())
	if titleRestored.Y != titleBefore.Y {
		t.Fatalf("restored title Y=%.1f, want %.1f", titleRestored.Y, titleBefore.Y)
	}
}

type pagePluginService struct {
	api.PluginService
	started   bool
	mounts    int
	pageProps map[string]any
	unmounted []string
	themes    []bool
	routes    []string
}

func (s *pagePluginService) UpdateHostTheme(dark bool) {
	s.themes = append(s.themes, dark)
}

func (s *pagePluginService) UpdateHostRoute(route string) {
	s.routes = append(s.routes, route)
}

func (s *pagePluginService) ListMarket(context.Context, plugin.MarketQuery) (*plugin.MarketPage, error) {
	return &plugin.MarketPage{}, nil
}

func (s *pagePluginService) GetMarketPlugin(_ context.Context, id string) (*plugin.MarketDetail, error) {
	d := &plugin.MarketDetail{}
	d.ID, d.Name = id, map[string]string{"en-US": "Market " + id}
	return d, nil
}

func (s *pagePluginService) GetMarketCollection(_ context.Context, id string) (*plugin.MarketCollection, error) {
	d := &plugin.MarketCollection{}
	d.ID, d.Name = id, "Bundle " + id
	return d, nil
}

func (s *pagePluginService) CheckMarketUpdates(context.Context) error { return nil }

func (s *pagePluginService) MarketCategories(context.Context) ([]plugin.MarketCategory, error) {
	return nil, nil
}

func (s *pagePluginService) Started() bool { return s.started }
func (s *pagePluginService) MountSlot(_, _, slot, _ string, props any) {
	if values, ok := props.(map[string]any); ok {
		s.pageProps = values
	}
	if slot == plugin.SlotGameDetailHero {
		s.mounts++
	}
}

func (s *pagePluginService) UnmountSlot(id, _ string) {
	s.unmounted = append(s.unmounted, id)
}

func newPagePluginApp(t *testing.T, hidden bool) (*App, *ui.Tester, *pagePluginService, *plugin.UIRegistry) {
	t.Helper()
	b := envtest.NewBackend(1)
	svc := newServices(t)
	hosttest.AddGame(t, svc, b.Games[0])
	svc.Config.HideTopBar = hidden
	svc.Config.Plugins = []appconf.PluginEntry{{ID: "demo", Enabled: true}}
	services := svc.API()
	plugins := &pagePluginService{PluginService: services.Plugin}
	services.Plugin = plugins
	a := New(b, services, Options{Route: env.PathLibrary})
	cache := t.TempDir()
	t.Setenv("HOME", cache)
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LocalAppData", cache)
	a.plugins.Attach(nil)
	t.Cleanup(a.plugins.Close)
	tt := ui.NewTester(a.View, 1280, 800)
	tt.SetDark(true)
	return a, tt, plugins, svc.Plugin.UI()
}

func TestPluginThemeAndRouteReports(t *testing.T) {
	// newPagePluginApp 首帧使用浅色，随后切换到深色。
	a, tt, plugins, _ := newPagePluginApp(t, false)
	tt.Frame()
	tt.SetDark(true)
	tt.Frame()
	a.router.Push(env.GamePath("0"))
	tt.Frame()
	tt.Frame()
	if !slices.Equal(plugins.themes, []bool{false, true}) {
		t.Errorf("theme reports = %v", plugins.themes)
	}
	if !slices.Equal(plugins.routes, []string{env.PathLibrary, env.GamePath("0")}) {
		t.Errorf("route reports = %v", plugins.routes)
	}
}

func TestGameDetailWaitsForPluginHeroBeforeFirstPaint(t *testing.T) {
	a, tt, plugins, registry := newPagePluginApp(t, true)
	tt.Frame()

	checkWaiting := func() {
		t.Helper()
		tt.Frame()
		if !a.env.FullBleedTop || tt.HasText(locales.CommonBack()) || tt.HasText(locales.GameTabsStats()) {
			t.Errorf("painted detail before hero was ready: fullBleed=%v texts=%q", a.env.FullBleedTop, tt.Texts())
		}
	}
	a.router.Push(env.GamePath("0"))
	checkWaiting()
	registry.RegisterSlot(plugin.SlotRegistration{SlotName: plugin.SlotGameDetailHero, PluginID: "demo", ID: "hero", HasRender: true})
	registry.RegisterSlot(plugin.SlotRegistration{SlotName: plugin.SlotGameDetailTab, PluginID: "demo", ID: "intro", Title: "Intro", Order: -1, HasRender: true})
	plugins.started = true
	checkWaiting()
	if plugins.mounts != 1 {
		t.Fatalf("hero mounted %d times, want 1", plugins.mounts)
	}

	update := plugin.UITreeUpdate{
		InstanceID: pluginui.InstanceID(plugin.SlotGameDetailHero, "demo", "hero", "0"),
		PluginID:   "demo", Version: 1,
		Tree: &plugin.UINode{Type: "Box", Props: map[string]any{"width": "full", "height": 100, "background": "#ffffff"}},
	}
	registry.EmitTreeUpdate(update)
	tt.Frame()
	if !a.env.FullBleedTop || tt.HasText(locales.CommonBack()) || !tt.HasText(locales.GameTabsStats()) || a.detail.Tab() != "plugin:demo/intro" {
		t.Errorf("unexpected plugin layout: fullBleed=%v tab=%q texts=%q", a.env.FullBleedTop, a.detail.Tab(), tt.Texts())
	}
	// 从游戏库切换后，头图首帧的白色背景应没有上一页的顶部渐隐。
	if px := tt.Image().RGBAAt(600, 14); px.R != 255 || px.G != 255 || px.B != 255 {
		t.Errorf("first hero frame still tinted by the library top bar: %v", px)
	}

	// 插件明确返回空内容时，仍显示原生页头。
	update.Version, update.Tree = 2, nil
	registry.EmitTreeUpdate(update)
	tt.Frame()
	if a.env.FullBleedTop || !tt.HasText(locales.CommonBack()) {
		t.Errorf("missing native header after empty hero: %q", tt.Texts())
	}

	// 首次执行 render 抛出异常时版本也可能为零，此时应显示插件错误提示。
	a.router.Back()
	tt.Frame()
	a.router.Push(env.GamePath("0"))
	checkWaiting()
	tt.Advance(350 * time.Millisecond)
	checkWaiting()
	update.Version, update.Error = 0, "render failed"
	registry.EmitTreeUpdate(update)
	tt.Frame()
	if !tt.HasText(locales.NativePluginsUiError("demo")) || a.detail.Loading() {
		t.Errorf("missing error boundary after failed first render: %q", tt.Texts())
	}
}

func TestPageHookBeforeLayoutAndOnNavigation(t *testing.T) {
	a, tt, plugins, registry := newPagePluginApp(t, false)
	tt.Frame()
	if a.route.native || !a.env.Theme.TopbarHidden {
		t.Fatal("native layout shown while waiting for plugin registration")
	}
	plugins.started = true
	for _, page := range []struct {
		location, slot string
		hide           bool
	}{
		{env.PathLibrary, plugin.SlotPageLibrary, true},
		{env.PathHome, plugin.SlotPageHome, false},
		{env.PathCategories, plugin.SlotPageCategories, true},
		{env.CategoryPath("abc"), plugin.SlotPageCategory, false},
		{env.PathDownloads, plugin.SlotPageDownloads, false},
		{env.PathSettings, plugin.SlotPageSettings, true},
		{env.PathStats, plugin.SlotPageStats, false},
		{env.GamePath("a/b") + "?tag=a&tag=b", plugin.SlotPageGame, true},
	} {
		registry.RegisterSlot(plugin.SlotRegistration{
			SlotName: page.slot, PluginID: "demo", ID: "test", HasRender: true, HideTopBar: page.hide,
		})
		a.router.Push(page.location)
		tt.Frame()
		inst := a.route.instance
		if inst == nil || inst.SlotName != page.slot || a.route.native || !a.route.wait.Loading() {
			t.Fatalf("%s rendered before the first plugin tree", page.slot)
		}
		if a.env.Theme.TopbarHidden != page.hide || a.env.Config().HideTopBar || (plugins.pageProps["safeTop"] == env.TopbarHeight) != page.hide {
			t.Fatalf("%s topbar mismatch: %v", page.slot, plugins.pageProps)
		}
		registry.EmitTreeUpdate(plugin.UITreeUpdate{InstanceID: inst.ID, PluginID: "demo", Version: 1,
			Tree: &plugin.UINode{Type: "Text", Props: map[string]any{"text": page.slot}}})
		tt.Frame()
		rect, ok := tt.Find(page.slot)
		if !ok || (rect.Y < env.TopbarHeight) != page.hide || a.route.native {
			t.Fatalf("%s content at %+v with hideTopBar=%v, texts=%q", page.slot, rect, page.hide, tt.Texts())
		}
	}
	if plugins.pageProps["params"].(map[string]string)["id"] != "a/b" ||
		!slices.Equal(plugins.pageProps["query"].(url.Values)["tag"], []string{"a", "b"}) {
		t.Fatalf("incorrect page parameters: %v", plugins.pageProps)
	}
	old := a.route.instance.ID
	a.router.Push(env.PathPlugins)
	tt.Frame()
	if !a.route.native || a.env.Theme.TopbarHidden || !slices.Contains(plugins.unmounted, old) {
		t.Fatal("plugin management must restore the native layout")
	}
	a.router.Back()
	tt.Frame()
	registry.EmitTreeUpdate(plugin.UITreeUpdate{InstanceID: old, PluginID: "demo", Version: 2, Tree: &plugin.UINode{Type: "Box"}})
	tt.Frame()
	if a.route.instance == nil || a.route.instance.ID == old || !a.route.wait.Loading() {
		t.Fatal("stale update reached the new page instance")
	}
}

func TestMarketDetailRoutes(t *testing.T) {
	a, tt, plugins, _ := newPagePluginApp(t, false)
	plugins.started = true
	a.router.Push(env.PathPlugins)
	tt.Frame()
	a.router.Push(env.MarketCollectionPath("themes"))
	tt.Frame()
	if !tt.HasText("Bundle themes") || !tt.HasText(locales.NativePluginsMarketMembers()) {
		t.Fatalf("collection route: %v", tt.Texts())
	}
	a.router.Push(env.MarketPluginPath("demo"))
	tt.Frame()
	if !tt.HasText("Market demo") || !tt.HasText(locales.NativePluginsMarketIncompatible()) || tt.HasText(locales.NativePluginsMarketDownload("")) {
		t.Fatalf("plugin route: %v", tt.Texts())
	}
	a.router.Back()
	tt.Frame()
	if !tt.HasText("Bundle themes") {
		t.Fatalf("expected return to collection: %v", tt.Texts())
	}
}

func TestPageHookFallbackAndReload(t *testing.T) {
	a, tt, plugins, registry := newPagePluginApp(t, false)
	plugins.started = true
	a.router.Push(env.GamePath("0"))
	reg := plugin.SlotRegistration{SlotName: plugin.SlotPageGame, PluginID: "demo", ID: "detail", HasRender: true, HideTopBar: true}
	for _, message := range []string{"", "render failed"} {
		registry.RegisterSlot(reg)
		tt.Frame()
		inst := a.route.instance
		if inst == nil || tt.HasText(locales.CommonBack()) {
			t.Fatal("expected page override")
		}
		registry.EmitTreeUpdate(plugin.UITreeUpdate{InstanceID: inst.ID, PluginID: "demo", Version: 1, Error: message})
		tt.Frame()
		tt.Frame()
		if a.route.instance != nil || a.env.Theme.TopbarHidden || !tt.HasText(locales.CommonBack()) {
			t.Fatalf("native detail did not open after fallback: %q", tt.Texts())
		}
	}
	reg.HideTopBar = false
	a.env.Config().HideTopBar = true
	remove := registry.RegisterSlot(reg)
	tt.Frame()
	if !a.env.Theme.TopbarHidden || a.route.instance == nil {
		t.Fatal("global hidden setting should take precedence")
	}
	remove()
	tt.Frame()
	if !tt.HasText(locales.CommonBack()) || !a.env.Theme.TopbarHidden {
		t.Fatal("unregistering an active override did not restore the native detail")
	}
}

func TestPreloadedBackgroundRendersOnFirstFrame(t *testing.T) {
	b := envtest.NewBackend(1)
	dataDir := t.TempDir()
	bgDir := filepath.Join(dataDir, "backgrounds")
	if err := os.MkdirAll(bgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	// 用高饱和红色背景图验证首帧确实绘制了自定义背景，而非纯深色底 #121416。
	img := image.NewRGBA(image.Rect(0, 0, 320, 200))
	for y := range 200 {
		for x := range 320 {
			img.SetRGBA(x, y, color.RGBA{240, 20, 20, 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bgDir, "red.png"), buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}

	svc := newServices(t)
	svc.Config.TimeZone = "UTC"
	svc.Config.BackgroundEnabled = true
	svc.Config.BackgroundImage = "/local/backgrounds/red.png"
	svc.Config.BackgroundBlur = 0
	svc.Config.BackgroundOpacity = 0.3

	req := covers.BackgroundRequest{Src: svc.Config.BackgroundImage, Blur: 0, W: 1280, H: 800, Scale: 1}
	preloaded := covers.PreloadBackground(dataDir, req)
	if preloaded == nil {
		t.Fatal("PreloadBackground returned nil")
	}

	a := New(b, svc.API(), Options{Route: env.PathLibrary, PreloadedBackground: preloaded})
	a.SetScale(1)
	tt := ui.NewTester(a.View, 1280, 800)
	tt.SetScale(1)
	tt.SetDark(true)
	tt.Frame() // 仅第一帧

	// 玻璃模式下主区域底色透明度为 0.3（#121416），右下角空白处透出下方红色背景，R 分量显著高于 B/G。
	px := tt.Image().RGBAAt(1200, 750)
	if int(px.R)-int(px.B) < 100 {
		t.Fatalf("first frame pixel (1200,750) = %+v, expected red custom background to be visible on frame 1", px)
	}
}
