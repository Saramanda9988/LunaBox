package bar

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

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
