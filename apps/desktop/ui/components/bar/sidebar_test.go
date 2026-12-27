package bar

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

func newSidebarTester(s *Sidebar, w int) *ui.Tester {
	tt := ui.NewTester(func(c *ui.Context) {
		// 与根布局一样，侧边栏在一行里撑满高度。
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			SideBar(c, theme.New(false, 1), SideBarProps{State: s, Router: ui.NewRouter(env.PathHome)})
		})
	}, w, 800)
	tt.Frame()
	return tt
}

// toggle 点击标题栏的展开/收起按钮，等动画结束。
func toggle(t *testing.T, tt *ui.Tester) {
	t.Helper()
	if err := tt.Click(locales.SideBarToggle()); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second)
	tt.Frame()
}

// dragEdge 从侧边栏右边缘按下，水平拖动 dx 后松开。
func dragEdge(tt *ui.Tester, s *Sidebar, dx float32) {
	x := s.Width() - 2
	tt.Press(x, 400)
	tt.Move(x+dx/2, 400)
	tt.Move(x+dx, 400)
	tt.Frame()
	tt.Release(x+dx, 400)
	tt.Frame()
}

func TestSidebarResize(t *testing.T) {
	s := NewSidebar(true, 0)
	tt := newSidebarTester(&s, 1280)
	if s.Width() != sidebarOpenWidth {
		t.Fatalf("default width %v", s.Width())
	}

	dragEdge(tt, &s, 50)
	if s.Width() != sidebarOpenWidth+50 || s.OpenWidth() != sidebarOpenWidth+50 {
		t.Fatalf("width %v (open %d) after dragging 50 to the right", s.Width(), s.OpenWidth())
	}
	dragEdge(tt, &s, 500)
	if s.Width() != sidebarMaxWidth {
		t.Fatalf("width %v not clamped to the maximum", s.Width())
	}
	dragEdge(tt, &s, -500)
	if s.Width() != sidebarOpenWidth {
		t.Fatalf("width %v not clamped to the minimum", s.Width())
	}

	// 收起后再展开，回到调整过的宽度。
	dragEdge(tt, &s, 40)
	toggle(t, tt)
	if s.Width() != sidebarClosedWidth {
		t.Fatalf("collapsed width %v", s.Width())
	}
	dragEdge(tt, &s, 100) // 收起时没有拖动条
	toggle(t, tt)
	if s.Width() != sidebarOpenWidth+40 {
		t.Fatalf("reopened at %v, want %v", s.Width(), sidebarOpenWidth+40)
	}
}

func TestSidebarSavedWidth(t *testing.T) {
	// 配置里的宽度超出范围时限制在范围内。
	if s := NewSidebar(true, 1000); s.Width() != sidebarMaxWidth {
		t.Fatalf("saved 1000 opened at %v", s.Width())
	}
	if s := NewSidebar(true, 100); s.Width() != sidebarOpenWidth {
		t.Fatalf("saved 100 opened at %v", s.Width())
	}

	// 窗口太窄时让出主内容区，但不小于最小宽度；保存的宽度保留到窗口变宽。
	s := NewSidebar(true, 340)
	tt := newSidebarTester(&s, 900)
	tt.Advance(time.Second)
	tt.Frame()
	if want := float32(900 - sidebarMainMin); s.Width() != want {
		t.Fatalf("width %v in a 900 window, want %v", s.Width(), want)
	}
	if s.OpenWidth() != 340 {
		t.Fatalf("saved width changed to %d", s.OpenWidth())
	}
}

func TestSidebarPluginsNavBelowCategories(t *testing.T) {
	catIdx, plugIdx := -1, -1
	for i, it := range navItems {
		if it.path == env.PathCategories {
			catIdx = i
		}
		if it.path == env.PathPlugins {
			plugIdx = i
		}
	}
	if catIdx < 0 || plugIdx != catIdx+1 {
		t.Fatalf("expected PathPlugins directly after PathCategories, got cat=%d plug=%d", catIdx, plugIdx)
	}
	s := NewSidebar(true, 0)
	router := ui.NewRouter(env.PathHome)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			SideBar(c, theme.New(false, 1), SideBarProps{State: &s, Router: router})
		})
	}, 1280, 800)
	tt.Frame()
	if err := tt.Click(locales.NativeSideBarPlugins()); err != nil {
		t.Fatalf("click plugins nav item: %v", err)
	}
	tt.Frame()
	if router.Path() != env.PathPlugins {
		t.Fatalf("expected route %s, got %s", env.PathPlugins, router.Path())
	}
}

func TestSidebarTopbarHiddenTrafficLightInset(t *testing.T) {
	s := NewSidebar(true, 0)
	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(false, 1)
		th.TopbarHidden = true
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			SideBar(c, th, SideBarProps{State: &s, Router: ui.NewRouter(env.PathHome)})
		})
	}, 1280, 800)
	tt.Frame()
	noBar, ok := tt.Find(locales.SideBarToggle())
	if !ok {
		t.Fatal("toggle button not found")
	}

	// macOS 非全屏时 c.TitleBar() 返回红绿灯区域：侧边栏顶部让出红绿灯行，折叠按钮仍留在品牌行右侧原位。
	tb := ui.TitleBar{Height: 38, Left: 72, Bottom: 26}
	tt.SetTitleBar(tb)
	tt.Frame()
	openToggle, ok := tt.Find(locales.SideBarToggle())
	if !ok {
		t.Fatal("toggle button not found with traffic lights")
	}
	if openToggle.Y < tb.Height {
		t.Fatalf("open toggle Y=%.1f, want >= %.1f (below traffic lights)", openToggle.Y, tb.Height)
	}
	openHome, ok := tt.Find(locales.SideBarHome())
	if !ok {
		t.Fatal("home nav item not found")
	}

	// 收起态：侧边栏宽度按红绿灯左右对称撑开（72 + (38-26) = 84），折叠按钮与导航项在同 Y 居中不跳动。
	if err := tt.Click(locales.SideBarToggle()); err != nil {
		t.Fatalf("click open toggle: %v", err)
	}
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	wantClosedW := tb.Left + (tb.Height - tb.Bottom)
	if s.Width() != wantClosedW {
		t.Fatalf("collapsed width = %.1f, want %.1f", s.Width(), wantClosedW)
	}
	closedToggle, ok := tt.Find(locales.SideBarToggle())
	if !ok {
		t.Fatal("collapsed toggle button not found")
	}
	if diff := closedToggle.Y - openToggle.Y; diff < -1 || diff > 1 {
		t.Fatalf("toggle Y shifted on collapse: open=%.1f closed=%.1f", openToggle.Y, closedToggle.Y)
	}
	if diff := (closedToggle.X + closedToggle.W/2) - wantClosedW/2; diff < -1 || diff > 1 {
		t.Fatalf("collapsed toggle center=%.1f, want %.1f", closedToggle.X+closedToggle.W/2, wantClosedW/2)
	}
	closedHome, ok := tt.Find(locales.SideBarHome())
	if !ok {
		t.Fatal("closed home nav item not found")
	}
	if diff := (closedHome.X + closedHome.W/2) - wantClosedW/2; diff < -1 || diff > 1 {
		t.Fatalf("collapsed home center=%.1f, want %.1f", closedHome.X+closedHome.W/2, wantClosedW/2)
	}
	if diff := closedHome.Y - openHome.Y; diff < -1 || diff > 1 {
		t.Fatalf("home Y jumped on collapse: open=%.1f closed=%.1f", openHome.Y, closedHome.Y)
	}

	// 点击收起态折叠按钮应能重新展开。
	if err := tt.Click(locales.SideBarToggle()); err != nil {
		t.Fatalf("click collapsed toggle: %v", err)
	}
	tt.Frame()
	if !s.Open {
		t.Fatal("clicking collapsed toggle did not reopen sidebar")
	}

	// 全屏时 c.TitleBar() 归零，恢复标准头部与 64px 收起宽度。
	tt.SetTitleBar(ui.TitleBar{})
	tt.Frame()
	fullscreen, _ := tt.Find(locales.SideBarToggle())
	if fullscreen.Y != noBar.Y {
		t.Fatalf("fullscreen toggle Y=%.1f, want %.1f", fullscreen.Y, noBar.Y)
	}
	s.SetOpen(false)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	if s.Width() != sidebarClosedWidth {
		t.Fatalf("fullscreen collapsed width = %.1f, want %d", s.Width(), sidebarClosedWidth)
	}
}

// 主题插件替换字标并隐藏图标时，侧边栏标题区直接从左侧绘制插件字标。
func TestSidebarBrandOverride(t *testing.T) {
	mark := filepath.Join(t.TempDir(), "mark.svg")
	if err := os.WriteFile(mark, []byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 80 20"><rect width="80" height="20" fill="#39C5BB"/></svg>`), 0o644); err != nil {
		t.Fatal(err)
	}
	s := NewSidebar(true, 0)
	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(false, 1)
		th.TopbarHidden = true
		th.BrandWordmark = mark
		th.HideBrandIcon = true
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			SideBar(c, th, SideBarProps{State: &s, Router: ui.NewRouter(env.PathHome)})
		})
	}, 1280, 800)
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	// 标题区高 64、左内边距 12+4，字标高 24、宽 96：没有图标时字标从 x=16 开始。
	px := tt.Image().RGBAAt(30, 32)
	if px.R != 0x39 || px.G != 0xC5 || px.B != 0xBB {
		t.Fatalf("header pixel = %+v, want the plugin wordmark color #39C5BB", px)
	}
	if _, ok := tt.Find(locales.SideBarToggle()); !ok {
		t.Fatal("toggle button missing")
	}
}

type stubSidebarPluginService struct {
	api.PluginService
	slots []plugin.SlotRegistration
}

func (s *stubSidebarPluginService) Slots(slotName string) []plugin.SlotRegistration {
	var out []plugin.SlotRegistration
	for _, sl := range s.slots {
		if slotName == "" || sl.SlotName == slotName {
			out = append(out, sl)
		}
	}
	return out
}

func makeSidebarPluginSlots(n int) []plugin.SlotRegistration {
	slots := make([]plugin.SlotRegistration, 0, n)
	for i := range n {
		slots = append(slots, plugin.SlotRegistration{
			SlotName: plugin.SlotSidebarPage,
			PluginID: fmt.Sprintf("plug-%02d", i),
			ID:       "main",
			Title:    fmt.Sprintf("Plugin %02d", i),
			Icon:     "puzzle",
		})
	}
	return slots
}

func TestSidebarPluginScrollAndFooterPinned(t *testing.T) {
	const winH = 720
	s := NewSidebar(true, 0)
	router := ui.NewRouter(env.PathHome)
	e := &env.Env{
		Svc: &api.Services{Plugin: &stubSidebarPluginService{slots: makeSidebarPluginSlots(12)}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			SideBar(c, theme.New(false, 1), SideBarProps{State: &s, Router: router, Env: e})
		})
	}, 1280, winH)
	tt.Frame()
	tt.Frame() // 第二帧应用首帧布局后的溢出状态

	if s.pluginScroll.MaxY <= 0 {
		t.Fatalf("expected plugin sidebar to overflow, got MaxY=%v", s.pluginScroll.MaxY)
	}
	settings, ok := tt.Find(locales.SettingsTitle())
	if !ok {
		t.Fatal("settings button not found")
	}
	if settings.Y+settings.H > winH {
		t.Fatalf("footer pushed outside window: bottom=%.1f > %d", settings.Y+settings.H, winH)
	}

	homeBefore, ok := tt.Find(locales.SideBarHome())
	if !ok {
		t.Fatal("home nav item not found")
	}
	pluginsNav, ok := tt.Find(locales.NativeSideBarPlugins())
	if !ok {
		t.Fatal("plugins nav item not found")
	}
	p0Before, ok := tt.Find("Plugin 00")
	if !ok {
		t.Fatal("Plugin 00 not found")
	}
	if diff := p0Before.W - pluginsNav.W; diff < -1 || diff > 1 {
		t.Fatalf("plugin nav width=%.1f, want same as built-in %.1f", p0Before.W, pluginsNav.W)
	}

	// 内置导航和插件区之间有一条 1px 分隔线。
	divY := int(pluginsNav.Y + pluginsNav.H + 10)
	divPx := tt.Image().RGBAAt(int(s.Width()/2), divY)
	wantBorder := theme.New(false, 1).SidebarBorder
	if divPx.R != wantBorder.R || divPx.G != wantBorder.G || divPx.B != wantBorder.B {
		t.Fatalf("divider pixel at y=%d = %+v, want sidebar border %+v", divY, divPx, wantBorder)
	}

	// 向下滚动插件区：内置导航与底部保持不动，仍可见的插件项整体向上移动 120px。
	p3Before, ok := tt.Find("Plugin 03")
	if !ok {
		t.Fatal("Plugin 03 not found")
	}
	s.pluginScroll.Y = 120
	tt.Frame()
	tt.Frame()
	homeAfter, _ := tt.Find(locales.SideBarHome())
	if homeAfter.Y != homeBefore.Y {
		t.Fatalf("built-in nav shifted on plugin scroll: before=%.1f after=%.1f", homeBefore.Y, homeAfter.Y)
	}
	p3After, _ := tt.Find("Plugin 03")
	if diff := (p3Before.Y - p3After.Y) - 120; diff < -1 || diff > 1 {
		t.Fatalf("Plugin 03 scroll delta=%.1f (before=%.1f after=%.1f), want 120", p3Before.Y-p3After.Y, p3Before.Y, p3After.Y)
	}

	// 收起侧边栏后插件项仍与内置项保持相同宽度与水平居中。
	s.pluginScroll.Y = 0
	tt.Frame()
	toggle(t, tt)
	closedPlugins, _ := tt.Find(locales.NativeSideBarPlugins())
	closedP0, _ := tt.Find("Plugin 00")
	if diff := closedP0.W - closedPlugins.W; diff < -1 || diff > 1 {
		t.Fatalf("collapsed plugin width=%.1f, want %.1f", closedP0.W, closedPlugins.W)
	}
	if diff := closedP0.X - closedPlugins.X; diff < -1 || diff > 1 {
		t.Fatalf("collapsed plugin X=%.1f, want %.1f", closedP0.X, closedPlugins.X)
	}
}

func TestSidebarPluginScrollFadeAndReveal(t *testing.T) {
	const winH = 720
	s := NewSidebar(true, 0)
	slots := makeSidebarPluginSlots(12)
	// 让一个跨过底边渐隐区的插件项处于选中态（浅灰底），方便直接观测边缘渐隐像素。
	router := ui.NewRouter(env.PluginPagePath("plug-04", "main"))
	e := &env.Env{
		Svc: &api.Services{Plugin: &stubSidebarPluginService{slots: slots}},
	}
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			SideBar(c, th, SideBarProps{State: &s, Router: router, Env: e})
		})
	}, 1280, winH)
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()

	// 找到落在底边渐隐区里的选中项（或按实际高度选对应的那一项）。
	p0, _ := tt.Find("Plugin 00")
	settings, _ := tt.Find(locales.SettingsTitle())
	// 滚动区域底边大约在 footer 上边距之上（settings.Y - 16）。
	scrollBottom := settings.Y - 16
	scrollTop := p0.Y - 10

	// 顶部未滚动（Y==0）：Plugin 00 顶部不应被渐隐。
	router.Push(env.PluginPagePath("plug-00", "main"))
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	img := tt.Image()
	topPx := img.RGBAAt(200, int(p0.Y+4))
	midPx := img.RGBAAt(200, int(p0.Y+p0.H/2))
	if topPx != midPx {
		t.Fatalf("at Y=0 top edge should not fade: top=%+v mid=%+v", topPx, midPx)
	}

	// 向下滚 14px，让选中的 Plugin 00 跨过顶部渐隐区（范围 [scrollTop-4, scrollTop+44]）：
	// 靠近视口顶部的像素应向白底渐隐，而渐隐区之下的部分保持完整选中底色。
	s.pluginScroll.Y = 14
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	img = tt.Image()
	fadedTop := img.RGBAAt(200, int(scrollTop+4))
	solidMid := img.RGBAAt(200, int(scrollTop+pluginNavFadeH+6))
	if fadedTop.R <= solidMid.R || solidMid.R != th.NavActiveBg.R {
		t.Fatalf("expected top edge to fade toward white when scrolled: fadedTop=%+v solidMid=%+v wantActive=%+v", fadedTop, solidMid, th.NavActiveBg)
	}

	// 滚到最底部（canDown == false）：最后一个选中项底部不应被渐隐。
	lastIdx := len(slots) - 1
	router.Push(env.PluginPagePath(slots[lastIdx].PluginID, slots[lastIdx].ID))
	s.pluginScroll.Y = s.pluginScroll.MaxY
	tt.Frame()
	tt.Frame()
	tt.Advance(time.Second)
	tt.Frame()
	pLast, ok := tt.Find(slots[lastIdx].Title)
	if !ok {
		t.Fatal("last plugin not found at bottom")
	}
	img = tt.Image()
	botPx := img.RGBAAt(200, int(pLast.Y+pLast.H-4))
	botMidPx := img.RGBAAt(200, int(pLast.Y+pLast.H/2))
	if botPx != botMidPx || botPx.R != th.NavActiveBg.R {
		t.Fatalf("at Y=MaxY bottom edge should not fade: bot=%+v mid=%+v wantActive=%+v", botPx, botMidPx, th.NavActiveBg)
	}

	// 点一个底边被渐隐遮住的项：路由切换并且滚动条自动把它滚出底边渐隐区。
	s.pluginScroll.Y = 0
	tt.Frame()
	tt.Frame()
	var edgeLabel, edgePath string
	var edgeRect ui.Rect
	for _, sl := range slots {
		r, ok := tt.Find(sl.Title)
		if !ok {
			continue
		}
		if r.Y < scrollBottom-4 && r.Y+r.H > scrollBottom-pluginNavFadeH {
			edgeLabel = sl.Title
			edgePath = env.PluginPagePath(sl.PluginID, sl.ID)
			edgeRect = r
			break
		}
	}
	if edgeLabel == "" {
		t.Fatalf("could not find a plugin item overlapping bottom fade (scrollBottom=%.1f)", scrollBottom)
	}
	clickY := min(edgeRect.Y+edgeRect.H/2, scrollBottom-4)
	tt.ClickAt(edgeRect.X+edgeRect.W/2, clickY)
	tt.Advance(time.Second)
	tt.Frame()
	if router.Path() != edgePath {
		t.Fatalf("clicked %s: route=%s, want %s", edgeLabel, router.Path(), edgePath)
	}
	if s.pluginScroll.Y <= 0 {
		t.Fatalf("clicking bottom-faded item %s did not scroll it into view (Y=%v)", edgeLabel, s.pluginScroll.Y)
	}

	// 再点一个顶边被渐隐遮住的项：滚动条应向上把它滚出顶边渐隐区。
	s.pluginScroll.Y = 20
	tt.Frame()
	tt.Frame()
	p0Top, ok := tt.Find("Plugin 00")
	if !ok {
		t.Fatal("Plugin 00 not found when scrolled 20px")
	}
	tt.ClickAt(p0Top.X+p0Top.W/2, scrollTop+12)
	tt.Advance(time.Second)
	tt.Frame()
	if s.pluginScroll.Y >= 20 {
		t.Fatalf("clicking top-faded item did not scroll back up (Y=%v)", s.pluginScroll.Y)
	}
}

func TestSidebarNoDividerWithoutMainPlugins(t *testing.T) {
	s := NewSidebar(true, 0)
	// 只有 bottom 组的插件时，主导航下方也不应画分隔线。
	e := &env.Env{
		Svc: &api.Services{Plugin: &stubSidebarPluginService{slots: []plugin.SlotRegistration{
			{SlotName: plugin.SlotSidebarPage, PluginID: "bottom-plug", ID: "b", Title: "Bottom", Group: "bottom"},
		}}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			SideBar(c, theme.New(false, 1), SideBarProps{State: &s, Router: ui.NewRouter(env.PathHome), Env: e})
		})
	}, 1280, 720)
	tt.Frame()
	pluginsNav, _ := tt.Find(locales.NativeSideBarPlugins())
	px := tt.Image().RGBAAt(int(s.Width()/2), int(pluginsNav.Y+pluginsNav.H+10))
	if px.R != 0xff || px.G != 0xff || px.B != 0xff {
		t.Fatalf("unexpected pixel below plugins nav without main plugins: %+v", px)
	}
}

func TestSidebarCollapsedHoverTooltips(t *testing.T) {
	s := NewSidebar(false, 0)
	e := &env.Env{
		Svc: &api.Services{Plugin: &stubSidebarPluginService{slots: makeSidebarPluginSlots(4)}},
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Fill().AlignItems(ui.Stretch).Children(func() {
			SideBar(c, theme.New(false, 1), SideBarProps{State: &s, Router: ui.NewRouter(env.PathHome), Env: e})
		})
	}, 1280, 720)
	tt.Frame()

	// 收起态：悬停插件图标 300ms 后在侧边栏右侧弹出 Tooltip。
	p0, ok := tt.Find("Plugin 00")
	if !ok {
		t.Fatal("Plugin 00 not found")
	}
	tt.Move(p0.X+p0.W/2, p0.Y+p0.H/2)
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if !tt.HasText("Plugin 00") {
		t.Fatalf("expected hover tooltip for Plugin 00 when collapsed, texts=%q", tt.Texts())
	}
	// 检查右侧 Tooltip 的底色像素出现在侧边栏右边缘之外。
	tipBg := theme.New(false, 1).TooltipBg
	img := tt.Image()
	foundTipPx := false
	for x := int(s.Width()) + 8; x < int(s.Width())+60; x++ {
		px := img.RGBAAt(x, int(p0.Y+p0.H/2))
		if px.R == tipBg.R && px.G == tipBg.G && px.B == tipBg.B {
			foundTipPx = true
			break
		}
	}
	if !foundTipPx {
		t.Fatalf("expected tooltip background %+v to the right of collapsed sidebar (width=%.0f)", tipBg, s.Width())
	}

	// 收起态：悬停底部设置图标也在右侧显示 Tooltip。
	st, ok := tt.Find(locales.SettingsTitle())
	if !ok {
		t.Fatal("settings button not found")
	}
	tt.Move(st.X+st.W/2, st.Y+st.H/2)
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	if !tt.HasText(locales.SettingsTitle()) {
		t.Fatalf("expected hover tooltip for settings when collapsed, texts=%q", tt.Texts())
	}

	// 展开态：导航项已显示文字，悬停插件项不再额外弹出 Tooltip（不出现 TooltipBg）。
	s.SetOpen(true)
	tt.Move(0, 0)
	tt.Frame()
	p0Open, _ := tt.Find("Plugin 00")
	tt.Move(p0Open.X+p0Open.W/2, p0Open.Y+p0Open.H/2)
	tt.Frame()
	tt.Advance(350 * time.Millisecond)
	tt.Frame()
	img = tt.Image()
	for x := int(s.Width()) + 8; x < int(s.Width())+60; x++ {
		px := img.RGBAAt(x, int(p0Open.Y+p0Open.H/2))
		if px.R == tipBg.R && px.G == tipBg.G && px.B == tipBg.B {
			t.Fatalf("unexpected tooltip shown for expanded nav item at x=%d", x)
		}
	}
}
