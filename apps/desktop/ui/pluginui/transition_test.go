package pluginui

import (
	"image/color"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
)

func TestPluginTransitionDefault(t *testing.T) {
	box := flexBox("tile", 40, 40)
	box.Props["transition"] = true
	box.Props["background"] = "#ff0000"
	tt := flexTester(box)
	box.Props["marginLeft"], box.Props["width"], box.Props["background"] = 80, 120, "#0000ff"
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	r := flexBounds(t, tt, "subject")
	if r.X <= 0 || r.X >= 80 || r.W <= 40 || r.W >= 120 {
		t.Fatalf("expected intermediate position and size, got %v", r)
	}
	if c := tt.Image().RGBAAt(int(r.X)+10, 10); c.R == 0 || c.B == 0 || c.G != 0 {
		t.Errorf("expected a blend of red and blue, got %v", c)
	}
	tt.Advance(120 * time.Millisecond)
	if r := flexBounds(t, tt, "subject"); r.X != 80 || r.W != 120 {
		t.Errorf("final bounds = %v", r)
	}
	checkPixel(t, tt, 90, 10, color.RGBA{B: 255, A: 255})
}

func TestPluginTransitionEnterExit(t *testing.T) {
	list := &plugin.UINode{Type: "Column", Props: map[string]any{"width": 100, "height": 120}}
	tt := flexTester(list)
	item := flexBox("item", 60, 40)
	item.Props["background"] = "#000000"
	item.Props["transition"] = map[string]any{
		"duration": 200,
		"enter":    map[string]any{"opacity": 0, "y": 20},
		"exit":     map[string]any{"opacity": 0, "collapse": true},
	}
	list.Children = []*plugin.UINode{item}
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if r := flexBounds(t, tt, "item"); r.Y <= 0 || r.Y >= 20 {
		t.Errorf("enter bounds = %v", r)
	}
	if c := tt.Image().RGBAAt(10, 25); c.R == 0 || c.R == 255 {
		t.Errorf("expected partial opacity during enter, got %v", c)
	}
	tt.Advance(200 * time.Millisecond)
	checkPixel(t, tt, 10, 1, color.RGBA{A: 255})

	list.Children = nil
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	if c := tt.Image().RGBAAt(10, 2); c.R == 0 || c.R == 255 {
		t.Errorf("expected a fading exit copy, got %v", c)
	}
	white := color.RGBA{255, 255, 255, 255}
	checkPixel(t, tt, 10, 35, white)
	tt.Advance(200 * time.Millisecond)
	checkPixel(t, tt, 10, 2, white)
}

func TestPluginTransitionChildExit(t *testing.T) {
	item := flexBox("page", 40, 40)
	item.Props["background"] = "#000000"
	item.Props["transition"] = map[string]any{
		"ease": "linear", "exit": map[string]any{"x": -40, "opacity": 1},
	}
	parent := flexBox("parent", 120, 60)
	parent.Children = []*plugin.UINode{item}
	tt := flexTester(parent)
	parent.Props["childExit"] = map[string]any{"x": "200%", "opacity": 1}
	parent.Children = nil
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	checkPixel(t, tt, 60, 10, color.RGBA{A: 255})
	checkPixel(t, tt, 10, 10, color.RGBA{255, 255, 255, 255})
	tt.Advance(120 * time.Millisecond)
	checkPixel(t, tt, 60, 10, color.RGBA{255, 255, 255, 255})
}

func TestPluginTransitionSpring(t *testing.T) {
	physical := ui.SpringOptions{Stiffness: 180, Damping: 20}
	for _, tc := range []struct {
		name   string
		spring any
		want   ui.SpringOptions
	}{
		{"smooth", "smooth", ui.Smooth.Spring},
		{"snappy", "snappy", ui.Snappy.Spring},
		{"bouncy", "bouncy", ui.Bouncy.Spring},
		{"perceptual", map[string]any{"duration": 450, "bounce": 0.2}, ui.SpringOptions{Duration: 450 * time.Millisecond, Bounce: 0.2}},
		{"physical", map[string]any{"stiffness": 180, "damping": 20}, physical},
		{"mixed", map[string]any{"duration": 300, "bounce": 0.5, "stiffness": 180, "damping": 20}, physical},
	} {
		t.Run(tc.name, func(t *testing.T) {
			box := flexBox("tile", 40, 40)
			box.Props["background"] = "#ff0000"
			box.Props["transition"] = map[string]any{"spring": tc.spring, "properties": []any{"position", "size"}}
			tt := flexTester(box)
			box.Props["width"], box.Props["marginLeft"], box.Props["background"] = 140, 100, "#0000ff"
			tt.Frame()
			tt.Advance(100 * time.Millisecond)
			r := flexBounds(t, tt, "subject")
			want := 100 * float32(tc.want.Progress(100*time.Millisecond))
			if !nearTransitionValue(r.X, want) || !nearTransitionValue(r.W, 40+want) {
				t.Errorf("spring bounds = %v, want x=%v width=%v", r, want, 40+want)
			}
			checkPixel(t, tt, int(r.X)+10, 10, color.RGBA{B: 255, A: 255})
			tt.Advance(2 * time.Second)
			if r := flexBounds(t, tt, "subject"); r.X != 100 || r.W != 140 {
				t.Errorf("final spring bounds = %v", r)
			}
		})
	}
}

func nearTransitionValue(got, want float32) bool {
	return got >= want-1 && got <= want+1
}

func TestPluginTransitionFlyAcrossParents(t *testing.T) {
	left, right := flexBox("left", 100, 40), flexBox("right", 100, 40)
	left.Props["clip"], right.Props["clip"] = true, true
	pill := flexBox("pill", 20, 20)
	pill.Props["background"] = "#000000"
	pill.Props["transition"] = map[string]any{"layoutId": "pill", "fly": true, "ease": "linear"}
	left.Children = []*plugin.UINode{pill}
	tt := flexTester(&plugin.UINode{Type: "Row", Children: []*plugin.UINode{left, right}})
	left.Children, right.Children = nil, left.Children
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
	if c := tt.Image().RGBAAt(60, 10); c.R == 255 {
		t.Errorf("expected pill halfway outside the destination clip, got %v", c)
	}
	tt.Advance(120 * time.Millisecond)
	checkPixel(t, tt, 60, 10, color.RGBA{255, 255, 255, 255})
	checkPixel(t, tt, 110, 10, color.RGBA{A: 255})
}

func TestPluginTransitionWithHover(t *testing.T) {
	for _, props := range [][]any{{"width"}, {"width", "all"}} {
		box := flexBox("tile", 40, 40)
		box.Props["background"] = "#000000"
		box.Props["transition"] = map[string]any{"properties": props, "ease": "linear"}
		box.Props["hover"] = map[string]any{"background": "#ff0000", "duration": 50}
		tt := flexTester(box)
		box.Props["width"] = 120
		tt.Move(10, 10)
		tt.Advance(100 * time.Millisecond)
		if r := flexBounds(t, tt, "subject"); !nearTransitionValue(r.W, 80) {
			t.Errorf("properties %v: halfway bounds = %v", props, r)
		}
		if c := tt.Image().RGBAAt(10, 10); c.R < 125 || c.R > 130 {
			t.Errorf("properties %v: halfway hover color = %v", props, c)
		}
		tt.Advance(120 * time.Millisecond)
		checkPixel(t, tt, 110, 10, color.RGBA{R: 255, A: 255})
	}
}

func TestPluginTransitionDisplayComponents(t *testing.T) {
	for _, kind := range []string{"Card", "Badge"} {
		n := &plugin.UINode{Type: kind, Props: map[string]any{"width": 80, "label": "A", "transition": true}}
		tt := flexTester(n)
		n.Props["width"] = 180
		tt.Frame()
		tt.Advance(70 * time.Millisecond)
		if r := flexBounds(t, tt, "subject"); r.W <= 80 || r.W >= 180 {
			t.Errorf("%s intermediate bounds = %v", kind, r)
		}
	}
}

func TestPluginTransitionConfig(t *testing.T) {
	config := map[string]any{
		"duration": 0, "ease": "ease-in", "delay": 25, "oklab": true,
		"exitDuration": 80, "exitEase": "ease-in-out", "exitDelay": -1,
		"afterExits": true, "layoutId": "pill", "fly": true, "scaleContent": true,
		"properties": []any{"height", "colors", "shadows"},
		"enter":      map[string]any{"x": "-100%", "y": 5, "scale": 0.8, "rotate": 20, "blur": 4, "flip": true},
		"exit":       map[string]any{"x": -10, "y": "50%", "opacity": 0.5},
	}
	tr, ok := parseTransitionSpec(config, &Instance{ID: "first"})
	if !ok || tr.Animation == nil {
		t.Fatal("expected a delayed curve")
	}
	a := tr.Animation
	if a.Duration != 200*time.Millisecond || a.Delay != 25*time.Millisecond || !a.Oklab || a.Ease == nil || a.Ease(0.5) != ui.EaseIn(0.5) {
		t.Errorf("unexpected curve: %+v", a)
	}
	if tr.ExitDuration != 80*time.Millisecond || tr.ExitDelay != -time.Millisecond || tr.ExitEase == nil || tr.ExitEase(0.25) != ui.EaseInOut(0.25) || !tr.AfterExits {
		t.Errorf("unexpected exit timing: %+v", tr)
	}
	if !tr.Height || !tr.Colors || !tr.Shadows || tr.Position || tr.Size || tr.Width || !tr.ScaleContent {
		t.Errorf("unexpected property flags: %+v", tr)
	}
	if tr.Enter == nil || *tr.Enter != (ui.Motion{XPercent: -100, Y: 5, Scale: 0.8, Rotate: 20, Blur: 4, Flip: true}) {
		t.Errorf("unexpected enter motion: %+v", tr.Enter)
	}
	if tr.Exit == nil || *tr.Exit != (ui.Motion{X: -10, YPercent: 50, Opacity: 0.5}) {
		t.Errorf("unexpected exit motion: %+v", tr.Exit)
	}
	other, _ := parseTransitionSpec(config, &Instance{ID: "second"})
	if !tr.Fly || tr.Match != (transitionMatchKey{instID: "first", id: "pill"}) || tr.Match == other.Match {
		t.Errorf("unexpected match keys: %v and %v", tr.Match, other.Match)
	}
}

func TestPluginTransitionFallbacks(t *testing.T) {
	for _, raw := range []any{nil, false, "bad", map[string]any{"duration": -1, "spring": "bouncy"}} {
		if _, ok := parseTransitionSpec(raw, nil); ok {
			t.Errorf("expected disabled transition for %v", raw)
		}
	}
	for _, raw := range []any{"bad", map[string]any{"bounce": -1}, map[string]any{"bounce": 1},
		map[string]any{"duration": -5}, map[string]any{"mass": -1}, map[string]any{"damping": -1}} {
		tr, ok := parseTransitionSpec(map[string]any{"spring": raw, "fly": true}, nil)
		if !ok || tr.Animation != nil || tr.Fly || tr.Duration != 200*time.Millisecond {
			t.Errorf("expected default curve without fly for %v, got %+v", raw, tr)
		}
	}
}
