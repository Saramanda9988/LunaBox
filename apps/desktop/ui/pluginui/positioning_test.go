package pluginui

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/theme"
)

func positioningTester(root *plugin.UINode) (*ui.Tester, *Instance, *Manager) {
	mgr := New(&env.Env{MainWidth: 200}, HostCallbacks{})
	inst := newInstance("positioning", "demo", plugin.SlotSidebarPage, "layout", "")
	inst.Tree = root
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(200, 160).Background(theme.White).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 200, 160)
	return tt, inst, mgr
}

func checkPixel(t *testing.T, tt *ui.Tester, x, y int, want color.RGBA) {
	t.Helper()
	if got := tt.Image().RGBAAt(x, y); got != want {
		t.Errorf("pixel (%d,%d) = %v, want %v", x, y, got, want)
	}
}

func TestPluginStickyHeader(t *testing.T) {
	tt, inst, _ := positioningTester(&plugin.UINode{
		Type: "ScrollArea", Key: "view", Props: map[string]any{"height": 100},
		Children: []*plugin.UINode{
			{Type: "Box", Props: map[string]any{"height": 30}},
			{Type: "Box", Props: map[string]any{
				"position": "sticky", "top": 0, "width": "full", "height": 20, "background": "#000000",
			}},
			{Type: "Box", Props: map[string]any{"width": "full", "height": 400, "background": "#ffffff"}},
		},
	})
	tt.Frame()
	checkPixel(t, tt, 20, 35, color.RGBA{A: 255})
	tt.Scroll(20, 60, 0, 90)
	if y := inst.Scrolls["view"].State.Y; y != 90 {
		t.Fatalf("scroll offset = %v, want 90", y)
	}
	checkPixel(t, tt, 20, 5, color.RGBA{A: 255})
	checkPixel(t, tt, 20, 25, color.RGBA{255, 255, 255, 255})
}

func TestPluginPercentPositionAndTranslation(t *testing.T) {
	root := &plugin.UINode{Type: "Box", Props: map[string]any{
		"position": "absolute", "top": "50%", "left": "25%", "width": 40, "height": 20,
		"translateX": "-50%", "translateY": "-50%", "background": "#000000",
	}}
	tt, _, _ := positioningTester(root)
	tt.Frame()
	black, white := color.RGBA{A: 255}, color.RGBA{255, 255, 255, 255}
	checkPixel(t, tt, 30, 70, black)
	checkPixel(t, tt, 69, 89, black)
	checkPixel(t, tt, 29, 70, white)
	checkPixel(t, tt, 69, 90, white)

	root.Props = map[string]any{
		"position": "absolute", "inset": "10%", "left": 0, "right": "25%", "bottom": "50%", "background": "#000000",
	}
	tt.Frame()
	checkPixel(t, tt, 0, 16, black)
	checkPixel(t, tt, 149, 79, black)
	checkPixel(t, tt, 150, 79, white)
	checkPixel(t, tt, 149, 80, white)

	root.Props = map[string]any{"position": "relative", "top": "-10%", "width": 40, "height": 20, "background": "#000000"}
	tt.Frame()
	checkPixel(t, tt, 10, 3, black)
	checkPixel(t, tt, 10, 4, white)
	if _, ok := propPercent(root.Props, "top"); ok {
		t.Error("negative percentages must remain invalid for sizes")
	}
}

func TestPluginStaticTransformAndHover(t *testing.T) {
	mgr := New(&env.Env{MainWidth: 200}, HostCallbacks{})
	inst := newInstance("transform", "demo", plugin.SlotSidebarPage, "layout", "")
	root := &plugin.UINode{Type: "Box", Props: map[string]any{
		"position": "absolute", "top": 20, "left": 50, "width": 40, "height": 20,
		"transformOrigin": []any{0, 0}, "scale": map[string]any{"x": 1.5, "y": 2},
		"translateX": "-50%", "translateY": 10,
		"hover": map[string]any{"scale": map[string]any{"x": 2.5}, "translateX": 5, "duration": 200},
	}}
	var bounds ui.Rect
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Children(func() {
			bounds = mgr.renderNode(c, theme.New(false, 1), inst, root, "box", nil).Bounds()
		})
	}, 200, 160)
	tt.Frame()
	tt.Frame()
	base := ui.Rect{X: 30, Y: 30, W: 60, H: 40}
	if bounds != base {
		t.Fatalf("static bounds = %v, want %v", bounds, base)
	}
	tt.Move(65, 40)
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
	if bounds.X <= 30 || bounds.X >= 55 || bounds.W <= 60 || bounds.W >= 100 || bounds.Y != 30 {
		t.Errorf("expected intermediate scale and translation, got %v", bounds)
	}
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if want := (ui.Rect{X: 55, Y: 30, W: 100, H: 40}); bounds != want {
		t.Errorf("hover bounds = %v, want %v", bounds, want)
	}
	tt.Move(190, 140)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if bounds != base {
		t.Errorf("after hover = %v, want %v", bounds, base)
	}
}

func TestPluginVisibilityPreservesState(t *testing.T) {
	panel := &plugin.UINode{
		Type: "Column", Props: map[string]any{"width": "full", "height": 100},
		Children: []*plugin.UINode{
			{Type: "Input", Key: "edit"},
			{Type: "ScrollArea", Key: "view", Props: map[string]any{"height": 50}, Children: []*plugin.UINode{
				{Type: "Box", Props: map[string]any{"width": "full", "height": 300, "background": "#ff0000"}},
			}},
		},
	}
	tt, inst, _ := positioningTester(&plugin.UINode{
		Type: "Column", Props: map[string]any{"width": "full", "gap": 5},
		Children: []*plugin.UINode{panel, {Type: "Box", Props: map[string]any{"width": "full", "height": 20, "background": "#000000"}}},
	})
	tt.Frame()
	tt.ClickAt(20, 14)
	tt.Type("draft")
	tt.Scroll(20, 65, 0, 60)
	scroll := &inst.Scrolls["view"].State
	if scroll.Y != 60 || inst.Inputs["edit"].Value != "draft" {
		t.Fatalf("initial scroll = %v, input = %q", scroll.Y, inst.Inputs["edit"].Value)
	}
	black, white := color.RGBA{A: 255}, color.RGBA{255, 255, 255, 255}
	checkPixel(t, tt, 20, 65, color.RGBA{R: 255, A: 255})
	checkPixel(t, tt, 20, 110, black)
	panel.Props["hidden"] = true
	tt.Frame()
	checkPixel(t, tt, 20, 1, black)
	checkPixel(t, tt, 20, 110, white)
	panel.Props["hidden"] = false
	panel.Props["invisible"] = true
	tt.Frame()
	checkPixel(t, tt, 20, 65, white)
	checkPixel(t, tt, 20, 110, black)
	tt.Scroll(20, 65, 0, 25)
	tt.ClickAt(20, 14)
	tt.Type("ignored")
	panel.Props["invisible"] = false
	tt.Frame()
	checkPixel(t, tt, 20, 65, color.RGBA{R: 255, A: 255})
	if scroll.Y != 60 || inst.Inputs["edit"].Value != "draft" {
		t.Errorf("restored scroll = %v, input = %q", scroll.Y, inst.Inputs["edit"].Value)
	}
}

func TestPluginScrollSnapAndAppearance(t *testing.T) {
	root := &plugin.UINode{Type: "ScrollArea", Key: "view", Props: map[string]any{
		"height": 108, "scrollSnap": "mandatory", "showScrollbars": false,
		"background": "#ff0000", "radius": 16, "border": 4, "borderColor": "#000000",
	}}
	for range 5 {
		root.Children = append(root.Children, &plugin.UINode{Type: "Box", Props: map[string]any{
			"width": 100, "height": 80, "snapAlign": "start",
		}})
	}
	tt, inst, _ := positioningTester(root)
	tt.Frame()
	checkPixel(t, tt, 0, 0, color.RGBA{255, 255, 255, 255})
	checkPixel(t, tt, 50, 1, color.RGBA{A: 255})
	checkPixel(t, tt, 50, 30, color.RGBA{R: 255, A: 255})
	tt.Scroll(50, 50, 0, 57)
	tt.Advance(2 * time.Second)
	if y := inst.Scrolls["view"].State.Y; y != 80 {
		t.Fatalf("snapAlign start = %v, want 80", y)
	}
	root.Children[2].Props["snapAlignY"] = "center"
	tt.Frame()
	tt.Scroll(50, 50, 0, 53)
	tt.Advance(2 * time.Second)
	if y := inst.Scrolls["view"].State.Y; y != 150 {
		t.Errorf("snapAlignY center = %v, want 150", y)
	}
}

func TestPluginHorizontalSnapAndBorder(t *testing.T) {
	root := &plugin.UINode{Type: "ScrollArea", Key: "strip", Props: map[string]any{
		"direction": "horizontal", "height": 100, "justify": "center", "border": 4, "scrollSnap": "proximity",
	}}
	card := &plugin.UINode{Type: "Box", Props: map[string]any{
		"width": 100, "height": 60, "shrink": 0, "snapAlignX": "start",
	}}
	root.Children = []*plugin.UINode{card}
	tt, inst, _ := positioningTester(root)
	tt.Frame()
	tt.Frame()
	scroll := &inst.Scrolls["strip"].State
	if scroll.MaxX != 0 {
		t.Errorf("border caused horizontal overflow of %v", scroll.MaxX)
	}
	root.Children = []*plugin.UINode{card, card, card, card}
	tt.Frame()
	tt.Scroll(50, 50, 75, 0)
	tt.Advance(2 * time.Second)
	if scroll.X != 100 {
		t.Errorf("snapAlignX start = %v, want 100", scroll.X)
	}
	root.Props["scrollSnap"] = "none"
	tt.Frame()
	tt.Scroll(50, 50, 35, 0)
	tt.Advance(2 * time.Second)
	if scroll.X != 135 {
		t.Errorf("scrollSnap none = %v, want 135", scroll.X)
	}
}

func TestPluginImageFitAndObjectPosition(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 40, 20))
	draw.Draw(src, src.Bounds(), image.Black, image.Point{}, draw.Src)
	root := &plugin.UINode{Type: "Image", Props: map[string]any{
		"src": "test.png", "width": 80, "height": 80, "transparent": true,
	}}
	tt, _, mgr := positioningTester(root)
	mgr.putCachedBitmap("test.png", ui.NewBitmap(src))
	black, white := color.RGBA{A: 255}, color.RGBA{255, 255, 255, 255}
	for _, tc := range []struct {
		fit             string
		position        any
		inside, outside image.Point
	}{
		{"fill", "center", image.Pt(5, 5), image.Pt(85, 5)},
		{"contain", "bottom", image.Pt(5, 70), image.Pt(5, 30)},
		{"scale-down", "top-right", image.Pt(75, 5), image.Pt(35, 5)},
		{"none", []any{0.25, 0.5}, image.Pt(15, 35), image.Pt(55, 35)},
		{"none", map[string]any{"y": 1}, image.Pt(25, 65), image.Pt(15, 65)},
	} {
		t.Run(tc.fit, func(t *testing.T) {
			root.Props["fit"], root.Props["objectPosition"] = tc.fit, tc.position
			tt.Frame()
			checkPixel(t, tt, tc.inside.X, tc.inside.Y, black)
			checkPixel(t, tt, tc.outside.X, tc.outside.Y, white)
		})
	}
	// 左侧色带在拉伸时可见，居中裁剪时消失。
	draw.Draw(src, image.Rect(0, 0, 8, 20), image.White, image.Point{}, draw.Src)
	mgr.putCachedBitmap("test.png", ui.NewBitmap(src))
	root.Props["fit"], root.Props["objectPosition"] = "fill", "center"
	tt.Frame()
	checkPixel(t, tt, 5, 40, white)
	root.Props["fit"] = "cover"
	tt.Frame()
	checkPixel(t, tt, 5, 40, black)
	root.Props["objectPosition"] = "left"
	tt.Frame()
	checkPixel(t, tt, 5, 40, white)

	// 在小于原图的容器中，scale-down 等比缩小，none 保留原始尺寸并裁剪。
	root.Props["width"], root.Props["height"], root.Props["objectPosition"] = 20, 20, "top-left"
	root.Props["fit"] = "scale-down"
	tt.Frame()
	checkPixel(t, tt, 12, 15, white)
	root.Props["fit"] = "none"
	tt.Frame()
	checkPixel(t, tt, 12, 15, black)
}
