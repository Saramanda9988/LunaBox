package pluginui

import (
	"image/color"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/theme"
)

func newGridTester(tree *plugin.UINode) (*ui.Tester, *formStub) {
	stub := &formStub{}
	m := New(&env.Env{MainWidth: 1600, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("grid", "demo", plugin.SlotSidebarPage, "grid", "")
	inst.Tree = tree
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().AlignItems(ui.Start).Children(func() {
			m.RenderInstance(c, th, inst)
		})
	}, 600, 400)
	return tt, stub
}

func gridBox(label string, p map[string]any) *plugin.UINode {
	if p == nil {
		p = map[string]any{}
	}
	p["label"] = label
	return &plugin.UINode{Type: "Box", Key: label, Props: p}
}

func checkGridRect(t *testing.T, tt *ui.Tester, label string, x, y, w, h float32) {
	t.Helper()
	want := ui.Rect{X: x, Y: y, W: w, H: h}
	if got, ok := tt.Find(label); !ok || got != want {
		t.Errorf("%s: found=%v, got %+v, want %+v", label, ok, got, want)
	}
}

func TestGridColumnsAndGaps(t *testing.T) {
	for _, tc := range []struct {
		name  string
		props map[string]any
		x, y  float32
	}{
		{"default", map[string]any{}, 12, 12},
		{"zero", map[string]any{"gap": 0}, 0, 0},
		{"none", map[string]any{"gap": "none"}, 0, 0},
		{"axes", map[string]any{"gapX": "sm", "gapY": 6}, 8, 6},
		{"one axis", map[string]any{"gapY": "lg"}, 0, 16},
		{"override", map[string]any{"gap": "md", "gapX": 0}, 0, 12},
	} {
		t.Run(tc.name, func(t *testing.T) {
			tc.props["cols"] = 2
			tt, _ := newGridTester(&plugin.UINode{Type: "Grid", Props: tc.props, Children: []*plugin.UINode{
				gridBox("a", map[string]any{"height": 20}),
				gridBox("b", map[string]any{"height": 20}),
				gridBox("c", map[string]any{"height": 20}),
			}})
			w := (600 - tc.x) / 2
			checkGridRect(t, tt, "a", 0, 0, w, 20)
			checkGridRect(t, tt, "b", w+tc.x, 0, w, 20)
			checkGridRect(t, tt, "c", 0, 20+tc.y, w, 20)
		})
	}
}

func TestGridColumnTracks(t *testing.T) {
	for _, tc := range []struct {
		name   string
		tracks any
		widths []float32
	}{
		{"fixed and fractional", "240px 1fr", []float32{240, 360}},
		{"array", []any{120.0, "1fr", map[string]any{"fr": 2.0}}, []float32{120, 160, 320}},
		{"minimum", "minmax(240px, 1fr) 2fr", []float32{240, 360}},
		{"object minimum", []any{map[string]any{"fr": 1, "min": 240}, "2fr"}, []float32{240, 360}},
		{"repeat", "repeat(3, 1fr)", []float32{200, 200, 200}},
		{"auto", "1fr 2fr auto", []float32{180, 360, 60}},
		{"fit", []any{map[string]any{"fixed": 140}, "1fr", "fit-content"}, []float32{140, 400, 60}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			grid := &plugin.UINode{Type: "Grid", Props: map[string]any{"columns": tc.tracks, "cols": 4, "gap": 0}}
			for i := range tc.widths {
				child := gridBox(string(rune('a'+i)), map[string]any{"height": 20})
				if i == 2 {
					child.Children = []*plugin.UINode{gridBox("content", map[string]any{"width": 60, "height": 10})}
				}
				grid.Children = append(grid.Children, child)
			}
			tt, _ := newGridTester(grid)
			var x float32
			for i, w := range tc.widths {
				checkGridRect(t, tt, grid.Children[i].Key, x, 0, w, 20)
				x += w
			}
		})
	}
}

func TestGridRowsAndPlacement(t *testing.T) {
	grid := &plugin.UINode{
		Type: "Grid", Props: map[string]any{"width": 320, "height": 170, "cols": 3, "rows": 3, "gap": 10},
		Children: []*plugin.UINode{
			gridBox("span", map[string]any{"colStart": 2, "rowStart": 2, "colSpan": 2, "rowSpan": 2}),
			gridBox("first", map[string]any{"width": 40, "justifySelf": "end"}),
			gridBox("second", nil),
		},
	}
	tt, _ := newGridTester(grid)
	checkGridRect(t, tt, "span", 110, 60, 210, 110)
	checkGridRect(t, tt, "first", 60, 0, 40, 50)
	checkGridRect(t, tt, "second", 110, 0, 100, 50)

	for _, rows := range []any{"30px 1fr 2fr", []any{30, "1fr", "2fr"}} {
		grid.Props["rowTracks"] = rows
		tt.Frame()
		checkGridRect(t, tt, "span", 110, 40, 210, 130)
		checkGridRect(t, tt, "first", 60, 0, 40, 30)
	}
}

func TestGridAlignment(t *testing.T) {
	tt, _ := newGridTester(&plugin.UINode{
		Type: "Grid", Props: map[string]any{
			"cols": 1, "height": 120, "rowTracks": "20px 20px", "justifyItems": "center", "alignContent": "space-between",
		},
		Children: []*plugin.UINode{
			gridBox("center", map[string]any{"width": 80}),
			gridBox("start", map[string]any{"width": 80, "justifySelf": "start"}),
		},
	})
	checkGridRect(t, tt, "center", 260, 0, 80, 20)
	checkGridRect(t, tt, "start", 0, 100, 80, 20)
}

func TestGridAutoColumnsUseMeasuredContentWidth(t *testing.T) {
	parent := &plugin.UINode{Type: "Column", Props: map[string]any{"width": 330}, Children: []*plugin.UINode{{
		Type: "Grid", Props: map[string]any{"minColWidth": 100, "paddingLeft": 12, "paddingRight": 8, "gapX": 10},
		Children: []*plugin.UINode{
			gridBox("a", map[string]any{"height": 20}),
			gridBox("b", map[string]any{"height": 20}),
			gridBox("c", map[string]any{"height": 20}),
		},
	}}}
	tt, _ := newGridTester(parent)
	checkGridRect(t, tt, "a", 12, 0, 150, 20)
	checkGridRect(t, tt, "c", 12, 20, 150, 20)
	parent.Props["width"] = 340
	tt.Frame()
	tt.Frame()
	checkGridRect(t, tt, "c", 232, 0, 100, 20)
}

func TestGridLayoutPropsAndEvents(t *testing.T) {
	tt, stub := newGridTester(&plugin.UINode{
		Type: "Grid", Props: map[string]any{
			"cols": 2, "padding": "sm", "maxWidth": 240, "background": "#ff0000", "autoFocus": true,
		},
		Events: map[string]string{"layout": "measured", "enter": "submit"},
		Children: []*plugin.UINode{
			gridBox("visible", map[string]any{"height": 20}),
			gridBox("reveal", map[string]any{"showOnHover": true, "height": 20}),
		},
	})
	tt.Frame()
	checkGridRect(t, tt, "visible", 8, 8, 106, 20)
	if got := tt.Image().RGBAAt(3, 3); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("unexpected grid background: %v", got)
	}
	if len(stub.events) != 1 || stub.events[0].HandlerID != "measured" {
		t.Fatalf("expected one layout event, got %+v", stub.events)
	}
	if p := stub.events[0].Payload.(map[string]any); p["width"] != float32(240) || p["height"] != float32(36) {
		t.Errorf("unexpected layout: %v", p)
	}
	if _, ok := tt.Find("reveal"); ok {
		t.Error("hover item visible before pointer entry")
	}
	tt.Move(20, 20)
	checkGridRect(t, tt, "reveal", 126, 8, 106, 20)
	tt.Key(0, ui.KeyEnter)
	if len(stub.events) != 2 || stub.events[1].HandlerID != "submit" {
		t.Errorf("expected enter shortcut, got %+v", stub.events)
	}
}

func TestGridGroupHover(t *testing.T) {
	tt, _ := newGridTester(&plugin.UINode{
		Type: "Column", Props: map[string]any{"width": 300, "height": 100},
		Children: []*plugin.UINode{{
			Type: "Grid", Props: map[string]any{
				"cols": 1, "width": 120, "height": 40, "background": "white",
				"groupHover": map[string]any{"background": "black", "duration": 0},
			},
			Children: []*plugin.UINode{gridBox("item", map[string]any{
				"width": 40, "groupHover": map[string]any{"background": "white", "duration": 0},
			})},
		}},
	})
	tt.Move(180, 20)
	if got := tt.Image().RGBAAt(20, 20); got != (color.RGBA{A: 255}) {
		t.Errorf("parent hover did not change the grid background: %v", got)
	}
	tt.Move(80, 20)
	if got := tt.Image().RGBAAt(20, 20); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Errorf("grid hover did not change the item background: %v", got)
	}
}

func TestParseGridTracks(t *testing.T) {
	want := []ui.Track{ui.Fr(1).MinContent(), ui.FitContent().Min(40)}
	for _, raw := range []any{
		"minmax(min-content, 1fr) minmax(40px, fit-content)",
		[]any{map[string]any{"fr": 1, "minContent": true}, map[string]any{"fitContent": true, "min": 40}},
	} {
		if got := parseGridTracks(raw); !slices.Equal(got, want) {
			t.Errorf("%v: got %v, want %v", raw, got, want)
		}
	}
	repeated := "repeat(2, minmax(180px, 1fr) 2fr)"
	pair := []ui.Track{ui.Fr(1).Min(180), ui.Fr(2)}
	if got := parseGridTracks(repeated); !slices.Equal(got, slices.Repeat(pair, 2)) {
		t.Errorf("%s: got %v", repeated, got)
	}
	for _, raw := range []string{"repeat(999999999, 1fr)", "repeat(0, 1fr)", "minmax(1fr)", "NaNfr", "1fr invalid", "repeat(2, 1fr"} {
		if got := parseGridTracks(raw); len(got) != 0 {
			t.Errorf("invalid tracks %q parsed as %v", raw, got)
		}
	}
}
