package components

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/desktop/ui/theme"
)

// TestScrollAreaFirstFrame：区域刚出现时还不知道是否超出，那一帧不绘制内容；画出来的每一帧都已经按滚动条
// 让出了宽度，不会先按没有滚动条排一次版、下一帧再变窄。
func TestScrollAreaFirstFrame(t *testing.T) {
	th := theme.New(false, 1)
	var sb ScrollBar
	show := false
	var painted []float32 // 每次绘制内容时用的右内边距
	tt := ui.NewTester(func(c *ui.Context) {
		if !show {
			return
		}
		gutter := float32(0)
		if sb.Overflowing() {
			gutter = th.Gutter()
		}
		ScrollArea(c, th, "area", &sb, func(w ui.Element) { w.Size(200, 100) }, func(sc ui.Element) {
			sc.Padding(0, gutter, 0, 0).Children(func() {
				ui.Box(c).Height(300).Draw(func(*ui.Painter, ui.Rect) { painted = append(painted, gutter) })
			})
		})
	}, 400, 300)
	tt.Frame()

	show = true
	tt.Frame()
	if !sb.Overflowing() {
		t.Fatal("overflow not measured")
	}
	if len(painted) == 0 {
		t.Fatal("content never painted")
	}
	for i, g := range painted {
		if g != th.Gutter() {
			t.Fatalf("paint %d used gutter %v, want %v (all: %v)", i, g, th.Gutter(), painted)
		}
	}
}

// TestPageScrollOverlayHover：PageScroll 使用 MyGo 原生悬浮滚动条，不占主体布局宽度，
// 指针离开容器时隐藏，悬停在容器上时浮现。
func TestPageScrollOverlayHover(t *testing.T) {
	th := theme.New(false, 1)
	var sb ScrollBar
	var childRect ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		mt := *c.Theme()
		mt.ScrollbarStyle = th.ScrollbarStyle()
		mt.Scrollbar = mt.ScrollbarStyle.Thumb
		mt.ScrollbarWidth = mt.ScrollbarStyle.ThumbWidth
		c.SetTheme(&mt)
		ui.Box(c).Size(200, 100).Background(theme.White).Children(func() {
			PageScroll(c, th, "page", &sb).Children(func() {
				ui.Box(c).FillWidth().Height(300).Background(theme.White).Draw(func(_ *ui.Painter, r ui.Rect) {
					childRect = r
				})
			})
		})
	}, 300, 200)
	tt.Frame()
	if !sb.Overflowing() {
		t.Fatal("expected PageScroll to overflow")
	}
	if childRect.W != 200 {
		t.Fatalf("child width = %v, want full 200 without scrollbar gutter", childRect.W)
	}
	// 指针在容器外：滚动条不绘制，最右侧像素仍是白底。
	tt.Move(250, 50)
	tt.Frame()
	if px := tt.Image().RGBAAt(197, 20); px.R != 255 || px.G != 255 || px.B != 255 {
		t.Fatalf("scrollbar painted while pointer away: got %+v, want white", px)
	}
	// 指针悬停到容器上：悬浮滚动条出现，且子内容宽度不变。
	tt.Move(100, 50)
	tt.Frame()
	if childRect.W != 200 {
		t.Fatalf("child width changed on hover: got %v, want 200", childRect.W)
	}
	if px := tt.Image().RGBAAt(197, 20); px.R == 255 && px.G == 255 && px.B == 255 {
		t.Fatalf("scrollbar did not appear on hover: got white at right edge")
	}
}
