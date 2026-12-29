package pluginui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/theme"
)

func testContainer(tree *plugin.UINode) (*ui.Tester, *Instance, *formStub) {
	stub := &formStub{}
	mgr := New(&env.Env{Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("containers", "demo", plugin.SlotSidebarPage, "page", "")
	inst.Tree, inst.Version = tree, 1
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Center().Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 800, 600)
	tt.Frame()
	return tt, inst, stub
}

func containerBounds(t *testing.T, tt *ui.Tester, role ui.Role) ui.Rect {
	t.Helper()
	info, ok := tt.AccessByRole(role, "")
	if !ok {
		t.Fatalf("missing role %v in %v", role, tt.Texts())
	}
	return info.Bounds
}

func testSplitNode() *plugin.UINode {
	return &plugin.UINode{
		Type: "Split", Key: "split",
		Props:  map[string]any{"width": 410, "height": 310, "dividerGap": 10},
		Events: map[string]string{"resize": "resized"},
		Children: []*plugin.UINode{
			{Type: "Text", Props: map[string]any{"text": "First"}},
			{Type: "Text", Props: map[string]any{"text": "Second"}},
		},
	}
}

func TestSplitLayout(t *testing.T) {
	for _, tc := range []struct {
		name  string
		props map[string]any
		first float32
	}{
		{"default", nil, 240},
		{"vertical", map[string]any{"direction": "vertical", "defaultSize": 110}, 110},
		{"percent", map[string]any{"defaultSize": "30%"}, 120},
		{"vertical percent", map[string]any{"direction": "vertical", "size": "40%"}, 120},
		{"second", map[string]any{"second": true, "size": 100}, 300},
		{"second percent", map[string]any{"second": true, "size": "25%"}, 300},
		{"percent default", map[string]any{"resetSize": "30%"}, 200},
		{"first min", map[string]any{"size": 80, "minFirst": 150}, 150},
		{"first max", map[string]any{"size": "75%", "maxFirst": 150}, 150},
		{"second min", map[string]any{"size": 300, "minSecond": 160}, 240},
		{"second max", map[string]any{"second": true, "size": 200, "maxSecond": 100}, 300},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := testSplitNode()
			for k, v := range tc.props {
				node.Props[k] = v
			}
			tt, _, stub := testContainer(node)
			r := containerBounds(t, tt, ui.RoleSplitter)
			want := ui.Rect{X: 195 + tc.first, Y: 145, W: 10, H: 310}
			if node.Props["direction"] == "vertical" {
				want = ui.Rect{X: 195, Y: 145 + tc.first, W: 410, H: 10}
			}
			if r != want || !tt.HasText("First") || !tt.HasText("Second") || len(stub.events) != 0 {
				t.Fatalf("divider %+v, want %+v, children %v, events %+v", r, want, tt.Texts(), stub.events)
			}
		})
	}
}

func TestSplitDragAndPropChanges(t *testing.T) {
	for _, tc := range []struct {
		name     string
		size     any
		vertical bool
		want     float32
	}{
		{"DIPs", 100, false, 160},
		{"percent", "30%", true, 50},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := testSplitNode()
			node.Props["size"] = tc.size
			if tc.vertical {
				node.Props["direction"] = "vertical"
			}
			tt, inst, stub := testContainer(node)
			r := containerBounds(t, tt, ui.RoleSplitter)
			x, y := r.X+r.W/2, r.Y+r.H/2
			tt.Press(x, y)
			if tc.vertical {
				y += 60
			} else {
				x += 60
			}
			tt.Move(x, y)
			tt.Release(x, y)
			inst.Version++
			tt.Frame()
			st := inst.Splits["split"]
			if st.size != tc.want || len(stub.events) != 1 || stub.events[0].HandlerID != "resized" || stub.events[0].Payload != tc.want {
				t.Fatalf("after drag: %+v, events %+v", st, stub.events)
			}
			node.Props["size"] = 70
			inst.Version++
			tt.Frame()
			if st.size != 70 || st.isPercent {
				t.Fatalf("size change ignored: %+v", st)
			}
			node.Props["size"] = "70%"
			inst.Version++
			tt.Frame()
			if st.size != 70 || !st.isPercent || len(stub.events) != 1 {
				t.Fatalf("unit change: %+v, events %+v", st, stub.events)
			}
		})
	}
}

func TestSplitResetAndMissingChildren(t *testing.T) {
	for _, tc := range []struct {
		name           string
		initial, reset any
		want           float32
	}{
		{"percent", "30%", "60%", 60},
		{"DIPs to percent", 120, "60%", 240},
		{"percent to DIPs", "30%", 240, 60},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := testSplitNode()
			node.Props["defaultSize"], node.Props["resetSize"] = tc.initial, tc.reset
			node.Props["width"], node.Props["padding"], node.Props["border"] = 428, "sm", true
			node.Children = node.Children[:1]
			tt, inst, stub := testContainer(node)
			r := containerBounds(t, tt, ui.RoleSplitter)
			tt.ClickAt(r.X+5, r.Y+20)
			tt.Advance(60 * time.Millisecond)
			tt.ClickAt(r.X+5, r.Y+20)
			node.Children = nil
			tt.Frame()
			if st := inst.Splits["split"]; st.size != tc.want || len(stub.events) != 1 || stub.events[0].Payload != tc.want {
				t.Fatalf("double click reset: %+v, events %+v", st, stub.events)
			}
		})
	}
}

func testPopoverNode() *plugin.UINode {
	return &plugin.UINode{
		Type: "Popover", Key: "menu",
		Props:  map[string]any{"width": 120},
		Events: map[string]string{"openChange": "changed", "close": "closed"},
		Children: []*plugin.UINode{
			{Type: "Box", Props: map[string]any{"width": 80, "height": 40}},
			{Type: "Text", Props: map[string]any{"text": "Content"}},
			{Type: "Text", Props: map[string]any{"text": "More"}},
		},
	}
}

func TestPopoverToggle(t *testing.T) {
	for _, trigger := range []string{"Button", "Box"} {
		t.Run(trigger, func(t *testing.T) {
			node := testPopoverNode()
			anchor := node.Children[0]
			anchor.Type = trigger
			anchor.Props["label"] = "Open"
			anchor.Events = map[string]string{"press": "pressed"}
			tt, inst, stub := testContainer(node)
			if tt.HasText("Content") {
				t.Fatal("unexpected open panel")
			}
			tt.ClickAt(400, 300)
			tt.Frame()
			if !tt.HasText("Content") || !tt.HasText("More") || !inst.Popovers["menu"].open {
				t.Fatalf("click failed to open: %v, %+v", tt.Texts(), stub.events)
			}
			tt.ClickAt(400, 300)
			tt.Frame()
			if tt.HasText("Content") || inst.Popovers["menu"].open {
				t.Fatal("click failed to close")
			}
			var presses, closes int
			var changes []any
			for _, ev := range stub.events {
				switch ev.HandlerID {
				case "pressed":
					presses++
				case "changed":
					changes = append(changes, ev.Payload)
				case "closed":
					closes++
				}
			}
			if presses != 2 || closes != 1 || len(changes) != 2 || changes[0] != true || changes[1] != false {
				t.Fatalf("unexpected trigger events: %+v", stub.events)
			}
		})
	}
}

func TestPopoverDismiss(t *testing.T) {
	for _, controlled := range []bool{false, true} {
		node := testPopoverNode()
		node.Props["defaultOpen"] = true
		if controlled {
			node.Props["open"] = false
		}
		tt, inst, stub := testContainer(node)
		if controlled {
			tt.ClickAt(400, 300)
			if tt.HasText("Content") || len(stub.events) != 0 {
				t.Fatal("controlled trigger toggled the panel")
			}
			node.Props["open"] = true
			tt.Frame()
		}
		for _, method := range []string{"outside", "escape"} {
			if !tt.HasText("Content") {
				t.Fatalf("panel missing before %s, controlled=%v", method, controlled)
			}
			panel := containerBounds(t, tt, ui.RolePopup)
			tt.ClickAt(panel.X+10, panel.Y+10)
			if !tt.HasText("Content") || len(stub.events) != 0 {
				t.Fatalf("inside click dismissed panel: %+v", stub.events)
			}
			if method == "outside" {
				tt.ClickAt(20, 20)
			} else {
				tt.Key(0, ui.KeyEscape)
			}
			tt.Frame()
			if tt.HasText("Content") || inst.Popovers["menu"].open || len(stub.events) != 2 ||
				stub.events[0].HandlerID != "changed" || stub.events[0].Payload != false ||
				stub.events[1].HandlerID != "closed" || stub.events[1].Payload != nil {
				t.Fatalf("%s, controlled=%v: %v, events %+v", method, controlled, tt.Texts(), stub.events)
			}
			if method == "outside" {
				if controlled {
					node.Props["open"] = false
					tt.Frame()
					node.Props["open"] = true
					tt.Frame()
				} else {
					tt.ClickAt(400, 300)
				}
				stub.events = nil
			}
		}
	}
}

func TestPopoverPlacement(t *testing.T) {
	for _, tc := range []struct {
		placement string
		x, y      float32
	}{
		{"", 360, 326},
		{"bottom-start", 360, 330}, {"bottom", 340, 330}, {"bottom-end", 320, 330},
		{"top-start", 360, 210}, {"top", 340, 210}, {"top-end", 320, 210},
		{"left", 230, 270}, {"right", 450, 270},
	} {
		t.Run(tc.placement, func(t *testing.T) {
			node := testPopoverNode()
			node.Props["open"] = true
			if tc.placement != "" {
				node.Props["placement"], node.Props["offset"] = tc.placement, 10
			}
			node.Props["padding"] = "none"
			// 58 DIP 的内容加上、下两条边框，面板总高为 60 DIP。
			node.Children = append(node.Children[:1], &plugin.UINode{Type: "Box", Props: map[string]any{"height": 58}})
			tt, _, _ := testContainer(node)
			got := containerBounds(t, tt, ui.RolePopup)
			if want := (ui.Rect{X: tc.x, Y: tc.y, W: 120, H: 60}); got != want {
				t.Fatalf("panel %+v, want %+v", got, want)
			}
		})
	}
}

func TestPopoverSizeAndControlledClose(t *testing.T) {
	node := testPopoverNode()
	node.Props["open"], node.Props["offset"] = true, 0
	node.Props["minWidth"], node.Props["maxHeight"] = 140, 50
	tt, inst, stub := testContainer(node)
	panel := containerBounds(t, tt, ui.RolePopup)
	if panel.W != 140 || panel.H != 50 || panel.Y != 320 {
		t.Fatalf("minWidth, maxHeight and zero offset: %+v", panel)
	}
	node.Props["width"], node.Props["maxWidth"] = 300, 180
	tt.Frame()
	if got := containerBounds(t, tt, ui.RolePopup); got.W != 180 {
		t.Fatalf("maxWidth: %+v", got)
	}
	node.Props["open"] = false
	tt.Frame()
	if tt.HasText("Content") || inst.Popovers["menu"].open || len(stub.events) != 0 {
		t.Fatalf("controlled close: %v, events %+v", tt.Texts(), stub.events)
	}
}
