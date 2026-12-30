package pluginui

import (
	"bytes"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/theme"
)

func flexTester(node *plugin.UINode) *ui.Tester {
	mgr := New(&env.Env{MainWidth: 400}, HostCallbacks{})
	inst := newInstance("layout", "demo", plugin.SlotSidebarPage, "test", "")
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().AlignItems(ui.Start).Background(theme.White).Children(func() {
			mgr.renderNode(c, th, inst, node, "root", nil).Label("subject")
		})
	}, 400, 240)
	tt.Frame()
	return tt
}

func flexBounds(t *testing.T, tt *ui.Tester, label string) ui.Rect {
	t.Helper()
	r, ok := tt.Find(label)
	if !ok {
		t.Fatalf("missing %q in %v", label, tt.Texts())
	}
	return r
}

func flexBox(label string, w, h int) *plugin.UINode {
	return &plugin.UINode{Type: "Box", Key: label, Props: map[string]any{"label": label, "width": w, "height": h}}
}

func TestFlexItemRenderers(t *testing.T) {
	for _, kind := range []string{
		"Button", "IconButton", "DropdownMenu", "Input", "Textarea", "Switch", "Checkbox",
		"Select", "NumberInput", "Tabs", "Badge", "Card", "Collapsible", "Progress", "Avatar",
		"Empty", "Skeleton", "Table", "Markdown", "CodeBlock", "Icon", "Text", "ScrollArea", "Divider", "Spacer",
	} {
		t.Run(kind, func(t *testing.T) {
			props := map[string]any{
				"width": "50%", "height": "50%", "alignSelf": "end", "marginRight": "md", "marginTop": 6,
				"name": "home", "icon": "home", "text": "test", "content": "test", "code": "test",
			}
			if kind == "Spacer" {
				props["size"] = 10
			}
			tt := flexTester(&plugin.UINode{Type: kind, Props: props})
			if got := flexBounds(t, tt, "subject"); got != (ui.Rect{X: 188, Y: 6, W: 200, H: 120}) {
				t.Errorf("unexpected flex item bounds: %+v", got)
			}
		})
	}
}

func TestFlexDefaultSizes(t *testing.T) {
	for _, kind := range []string{"Card", "Progress", "Tabs", "Table", "Empty", "Skeleton", "CodeBlock", "Divider", "ScrollArea"} {
		t.Run(kind, func(t *testing.T) {
			got := flexBounds(t, flexTester(&plugin.UINode{Type: kind}), "subject")
			if got.W != 400 {
				t.Errorf("default width = %v, want 400", got.W)
			}
			heights := map[string]float32{"Divider": 1, "ScrollArea": 240, "Skeleton": 64}
			if want, ok := heights[kind]; ok && got.H != want {
				t.Errorf("default height = %v, want %v", got.H, want)
			}
		})
	}
}

func TestFlexCardPaddingAndGap(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		props                         map[string]any
		top, right, bottom, left, gap float32
	}{
		{"default", nil, 12, 12, 12, 12, 8},
		{"numeric", map[string]any{"padding": 17.0, "gap": "xs"}, 17, 17, 17, 17, 4},
		{"zero", map[string]any{"padding": 0, "gap": 0}, 0, 0, 0, 0, 0},
		{"none", map[string]any{"padding": "none"}, 0, 0, 0, 0, 8},
		{"horizontal zero", map[string]any{"padding": "lg", "paddingX": 0}, 16, 0, 16, 0, 8},
		{"horizontal none", map[string]any{"padding": "lg", "paddingX": "none", "paddingTop": 7}, 7, 0, 16, 0, 8},
		{"vertical zero", map[string]any{"padding": "lg", "paddingY": 0, "paddingLeft": 2}, 0, 16, 0, 2, 8},
		{"sides only", map[string]any{"paddingBottom": "md", "paddingRight": 5}, 0, 5, 12, 0, 8},
		{"all", map[string]any{"padding": "xs", "paddingX": "sm", "paddingY": "xl", "paddingTop": 1, "paddingRight": 2, "paddingBottom": 3, "paddingLeft": 4}, 1, 2, 3, 4, 8},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, b := flexBox("first", 10, 10), flexBox("second", 10, 10)
			a.Props["width"] = "full"
			tt := flexTester(&plugin.UINode{Type: "Card", Props: tc.props, Children: []*plugin.UINode{a, b}})
			card := flexBounds(t, tt, "subject")
			first, second := flexBounds(t, tt, "first"), flexBounds(t, tt, "second")
			// Exclude the card's one-pixel border.
			got := [5]float32{first.Y - 1, card.W - first.X - first.W - 1, card.H - second.Y - second.H - 1, first.X - 1, second.Y - first.Y - first.H}
			if want := [5]float32{tc.top, tc.right, tc.bottom, tc.left, tc.gap}; got != want {
				t.Errorf("padding and gap = %v, want %v", got, want)
			}
		})
	}
}

func TestFlexAutoMargins(t *testing.T) {
	for _, tc := range []struct {
		key  string
		x, y float32
	}{
		{"margin", 180, 110}, {"marginX", 180, 0}, {"marginY", 0, 110},
		{"marginTop", 0, 220}, {"marginRight", 0, 0}, {"marginBottom", 0, 0}, {"marginLeft", 360, 0},
		{"centerX", 180, 0},
	} {
		t.Run(tc.key, func(t *testing.T) {
			n := flexBox("box", 40, 20)
			n.Props[tc.key] = "auto"
			if tc.key == "marginRight" {
				n.Props["alignSelf"] = "end"
			}
			if tc.key == "centerX" {
				n.Props[tc.key] = true
			}
			tt := flexTester(n)
			got := flexBounds(t, tt, "subject")
			if got.X != tc.x || got.Y != tc.y {
				t.Fatalf("position = (%v,%v), want (%v,%v)", got.X, got.Y, tc.x, tc.y)
			}
		})
	}
	n := flexBox("box", 40, 20)
	n.Props["margin"] = "auto"
	n.Props["marginLeft"], n.Props["marginTop"] = 0, "sm"
	if got := flexBounds(t, flexTester(n), "subject"); got.X != 0 || got.Y != 8 {
		t.Errorf("explicit sides must override auto margin: %+v", got)
	}
}

func TestFlexWrapAndReverse(t *testing.T) {
	for _, wrap := range []any{true, "reverse"} {
		n := &plugin.UINode{Type: "Row", Props: map[string]any{
			"width": 110, "height": 100, "gap": 30, "gapX": "sm", "gapY": 4,
			"wrap": wrap, "reverse": true, "alignContent": "center",
		}, Children: []*plugin.UINode{flexBox("a", 50, 20), flexBox("b", 50, 20), flexBox("c", 50, 20)}}
		tt := flexTester(n)
		a, b, c := flexBounds(t, tt, "a"), flexBounds(t, tt, "b"), flexBounds(t, tt, "c")
		first, last := float32(28), float32(52)
		if wrap == "reverse" {
			first, last = last, first
		}
		if a.X != 60 || b.X != 2 || a.Y != first || b.Y != first || c.Y != last {
			t.Errorf("wrap=%v: a=%+v b=%+v c=%+v", wrap, a, b, c)
		}
	}
}

func TestFlexBasisAndConstraints(t *testing.T) {
	for _, tc := range []struct {
		props map[string]any
		w, h  float32
	}{
		{map[string]any{"basis": "25%", "height": 20}, 100, 20},
		{map[string]any{"basis": 65, "height": 20}, 65, 20},
		{map[string]any{"minWidth": "25%", "minHeight": "50%", "width": 12, "height": 12}, 100, 120},
		{map[string]any{"maxWidth": "25%", "maxHeight": "50%", "width": "full", "height": "full"}, 100, 120},
		{map[string]any{"width": 100, "aspectRatio": 2}, 100, 50},
		{map[string]any{"width": 390, "height": 20, "shrink": 0}, 390, 20},
	} {
		tc.props["label"] = "item"
		n := &plugin.UINode{Type: "Row", Props: map[string]any{"width": "full", "height": "full", "align": "start"}, Children: []*plugin.UINode{
			{Type: "Box", Key: "item", Props: tc.props}, flexBox("next", 50, 20),
		}}
		n.Children[1].Props["shrink"] = 0
		tt := flexTester(n)
		if got := flexBounds(t, tt, "item"); got.W != tc.w || got.H != tc.h {
			t.Errorf("%v: bounds=%+v, want %v x %v", tc.props, got, tc.w, tc.h)
		}
	}
}

// Compare paint output with native MyGo on the same platform, without font-specific snapshots.
func checkFlexPaint(t *testing.T, node *plugin.UINode, draw func(*ui.Context)) {
	t.Helper()
	got := flexTester(node)
	want := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().AlignItems(ui.Start).Background(theme.White).Children(func() { draw(c) })
	}, 400, 240)
	want.Frame()
	if !bytes.Equal(got.Image().Pix, want.Image().Pix) {
		t.Errorf("%s paint differs from native MyGo for %v", node.Type, node.Props)
	}
}

func TestFlexText(t *testing.T) {
	const text = "first line\nsecond line is long enough to truncate here\nlast line"
	for _, tc := range []struct {
		align, truncate string
		nativeAlign     ui.Align
		lines           int
	}{
		{"start", "end", ui.Start, 1},
		{"center", "middle", ui.Center, 2},
		{"end", "start", ui.End, 2},
	} {
		n := &plugin.UINode{Type: "Text", Props: map[string]any{
			"text": text, "width": 160, "align": tc.align, "maxLines": tc.lines, "truncate": tc.truncate,
		}}
		checkFlexPaint(t, n, func(c *ui.Context) {
			el := components.Text(c, text, theme.TextBase, theme.WeightNormal, theme.New(false, 1).Text).Width(160).TextAlign(tc.nativeAlign)
			if tc.lines == 1 {
				el.SingleLine()
			} else {
				el.MaxLines(tc.lines)
			}
			switch tc.truncate {
			case "start":
				el.TruncateStart()
			case "middle":
				el.TruncateMiddle()
			}
		})
	}
}

func TestFlexBorderSidesAndStyle(t *testing.T) {
	n := &plugin.UINode{Type: "Box", Props: map[string]any{
		"width": 100, "height": 60, "borderTop": true, "borderRight": 3, "borderBottom": 4, "borderLeft": 2,
		"borderColor": "black", "borderStyle": "solid", "hoverBorderColor": "white",
	}}
	checkFlexPaint(t, n, func(c *ui.Context) {
		ui.Box(c).Size(100, 60).BorderWidth(1, 3, 4, 2).BorderColor(theme.Black).BorderStyle(ui.BorderSolid)
	})
	n.Props = map[string]any{"width": 100, "height": 60, "border": 2, "borderLeft": false, "borderBottom": 0, "borderColor": "black"}
	checkFlexPaint(t, n, func(c *ui.Context) {
		ui.Box(c).Size(100, 60).BorderWidth(2, 2, 0, 0).BorderColor(theme.Black)
	})
	n.Props = map[string]any{"width": 100, "height": 60, "border": 2, "borderColor": "black", "borderStyle": "dashed"}
	checkFlexPaint(t, n, func(c *ui.Context) {
		ui.Box(c).Size(100, 60).Border(2, theme.Black).BorderStyle(ui.BorderDashed)
	})
}

func TestFlexRadiiAndClipping(t *testing.T) {
	for _, tc := range []struct {
		props map[string]any
		radii [4]float32
		clip  bool
	}{
		{map[string]any{"radius": []any{"sm", 10.0, "lg", 0}}, [4]float32{6, 10, 14, 0}, true},
		{map[string]any{"radiusTop": "md", "radiusBottom": 12, "radiusRight": 0}, [4]float32{10, 0, 0, 12}, true},
		{map[string]any{"radius": "lg", "radiusLeft": 6, "clip": false}, [4]float32{6, 14, 14, 6}, false},
		{map[string]any{"radiusRight": "md", "overflow": "visible"}, [4]float32{0, 10, 10, 0}, false},
	} {
		tl, tr, br, bl := resolveRadii(tc.props)
		if got := [4]float32{tl, tr, br, bl}; got != tc.radii {
			t.Errorf("%v: radii=%v, want %v", tc.props, got, tc.radii)
		}
		tc.props["width"], tc.props["height"] = 100, 60
		child := flexBox("child", 100, 60)
		child.Props["background"] = "black"
		n := &plugin.UINode{Type: "Box", Props: tc.props, Children: []*plugin.UINode{child}}
		checkFlexPaint(t, n, func(c *ui.Context) {
			el := ui.Box(c).Size(100, 60).Radius(tc.radii[:]...)
			if tc.clip {
				el.Clip()
			}
			el.Children(func() { ui.Box(c).Size(100, 60).Background(theme.Black) })
		})
	}
}

func TestFlexContainerDividers(t *testing.T) {
	for _, tc := range []struct {
		value any
		width float32
	}{{true, 1}, {3, 3}, {false, 0}} {
		n := &plugin.UINode{Type: "Row", Props: map[string]any{"gap": "sm", "dividers": tc.value, "dividerColor": "black"},
			Children: []*plugin.UINode{flexBox("a", 20, 30), flexBox("b", 20, 30)}}
		checkFlexPaint(t, n, func(c *ui.Context) {
			ui.Row(c).Gap(8).Dividers(tc.width, theme.Black).Children(func() {
				ui.Box(c).Size(20, 30)
				ui.Box(c).Size(20, 30)
			})
		})
	}
}

func TestFlexDivider(t *testing.T) {
	for _, tc := range []struct {
		props map[string]any
		want  ui.Rect
	}{
		{map[string]any{"direction": "vertical", "marginX": "sm"}, ui.Rect{X: 8, W: 1, H: 240}},
		{map[string]any{"vertical": true, "height": "50%", "marginLeft": 15}, ui.Rect{X: 15, W: 1, H: 120}},
		{map[string]any{"direction": "horizontal", "width": 110, "marginY": "md"}, ui.Rect{Y: 12, W: 110, H: 1}},
	} {
		tc.props["color"] = "black"
		tt := flexTester(&plugin.UINode{Type: "Divider", Props: tc.props})
		if got := flexBounds(t, tt, "subject"); got != tc.want {
			t.Errorf("%v: bounds=%+v, want %+v", tc.props, got, tc.want)
		}
		if px := tt.Image().RGBAAt(int(tc.want.X), int(tc.want.Y)); px.R != 0 || px.A != 255 {
			t.Errorf("divider color=%v, want black", px)
		}
	}
}

func TestFlexSpacer(t *testing.T) {
	for _, tc := range []struct {
		props map[string]any
		w, h  float32
	}{
		{map[string]any{"size": "lg"}, 16, 16},
		{map[string]any{"size": 5.0, "width": 11}, 11, 5},
		{map[string]any{"size": "xs", "grow": 1}, 4, 240},
		{map[string]any{"grow": 0, "size": 9}, 9, 9},
	} {
		got := flexBounds(t, flexTester(&plugin.UINode{Type: "Spacer", Props: tc.props}), "subject")
		if got.W != tc.w || got.H != tc.h {
			t.Errorf("%v: bounds=%+v, want %v x %v", tc.props, got, tc.w, tc.h)
		}
	}
	column := &plugin.UINode{Type: "Column", Props: map[string]any{"height": 240}, Children: []*plugin.UINode{
		{Type: "Spacer"}, flexBox("end", 30, 10),
	}}
	if got := flexBounds(t, flexTester(column), "end"); got.Y != 230 {
		t.Errorf("default spacer: Y=%v, want 230", got.Y)
	}
	n := &plugin.UINode{Type: "Row", Props: map[string]any{"width": 330}, Children: []*plugin.UINode{
		{Type: "Spacer", Props: map[string]any{"grow": 2}}, flexBox("middle", 30, 10), {Type: "Spacer"},
	}}
	if got := flexBounds(t, flexTester(n), "middle"); got.X != 200 {
		t.Errorf("weighted spacer: X=%v, want 200", got.X)
	}
}

func TestFlexScrollAndTextareaDefaults(t *testing.T) {
	for _, tc := range []struct {
		kind  string
		props map[string]any
		want  ui.Rect
	}{
		{"Skeleton", map[string]any{"height": 18}, ui.Rect{W: 400, H: 18}},
		{"ScrollArea", map[string]any{"width": 132}, ui.Rect{W: 132, H: 240}},
		{"ScrollArea", map[string]any{"grow": 1, "maxHeight": 80, "marginX": "auto", "width": "25%"}, ui.Rect{X: 150, W: 100, H: 80}},
		{"Textarea", map[string]any{"width": 160, "marginLeft": 8, "rows": 2}, ui.Rect{X: 8, W: 160, H: theme.TextBase.Line*2 + 18}},
		{"Progress", map[string]any{"width": 120, "height": 32, "indeterminate": true}, ui.Rect{W: 120, H: 32}},
		{"Markdown", map[string]any{"width": 120, "height": 32, "streaming": true, "content": "abc"}, ui.Rect{W: 120, H: 32}},
	} {
		tt := flexTester(&plugin.UINode{Type: tc.kind, Props: tc.props})
		if got := flexBounds(t, tt, "subject"); got != tc.want {
			t.Errorf("%s %v: got %+v, want %+v", tc.kind, tc.props, got, tc.want)
		}
	}
}

func TestFlexAlignContent(t *testing.T) {
	for name, align := range map[string]ui.Align{
		"start": ui.Start, "center": ui.Center, "end": ui.End, "stretch": ui.Stretch,
		"between": ui.SpaceBetween, "space-between": ui.SpaceBetween,
		"around": ui.SpaceAround, "space-around": ui.SpaceAround,
		"evenly": ui.SpaceEvenly, "space-evenly": ui.SpaceEvenly,
	} {
		n := &plugin.UINode{Type: "Row", Props: map[string]any{"width": 60, "height": 120, "gap": 12, "gapX": 0, "gapY": "none", "alignContent": name, "wrap": true}}
		for _, label := range []string{"a", "b", "c"} {
			child := flexBox(label, 30, 20)
			child.Props["background"] = "black"
			n.Children = append(n.Children, child)
		}
		checkFlexPaint(t, n, func(c *ui.Context) {
			ui.Row(c).Size(60, 120).AlignContent(align).Wrap().Children(func() {
				for range 3 {
					ui.Box(c).Size(30, 20).Background(theme.Black)
				}
			})
		})
	}
}
