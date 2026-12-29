package pluginui

import (
	"math"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/theme"
)

func testRichNode(tree *plugin.UINode, dark bool, w, h int) (*ui.Tester, *Manager, *Instance, *formStub) {
	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: float32(w), Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("rich-test", "demo", plugin.SlotSidebarPage, "page", "")
	inst.Tree, inst.Version = tree, 1
	th := theme.New(dark, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(16).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, w, h)
	tt.Frame()
	return tt, mgr, inst, stub
}

func TestIsSafeExternalURL(t *testing.T) {
	cases := []struct {
		url  string
		want bool
	}{
		{"https://example.com/docs", true},
		{"http://localhost:8080/a", true},
		{"MAILTO:test@example.com", true},
		{"javascript:alert(1)", false},
		{"file:///etc/passwd", false},
		{"/internal/route", false},
		{"https://example.com\nEvil", false},
		{"", false},
	}
	for _, tc := range cases {
		if got := isSafeExternalURL(tc.url); got != tc.want {
			t.Errorf("isSafeExternalURL(%q) = %v, want %v", tc.url, got, tc.want)
		}
	}
}

func TestRichTextSpansAndInlineChildren(t *testing.T) {
	t.Run("spans with styled runs and clickable href", func(t *testing.T) {
		node := &plugin.UINode{
			Type: "RichText",
			Key:  "rt-spans",
			Props: map[string]any{
				"size":       "sm",
				"selectable": true,
				"spans": []any{
					map[string]any{"text": "Saved "},
					map[string]any{"text": "report.pdf", "weight": "bold", "background": "chipBg", "radius": 4.0, "paddingX": 4.0, "paddingY": 1.0},
					map[string]any{"text": " to "},
					map[string]any{"text": "Documents", "href": "https://example.com/docs", "underline": true},
					map[string]any{"text": " (old)", "italic": true, "strikethrough": true, "tone": "muted"},
				},
			},
			Events: map[string]string{"linkPress": "on-link"},
		}
		tt, _, _, stub := testRichNode(node, false, 500, 200)
		all := strings.Join(tt.Texts(), " ")
		for _, want := range []string{"Saved", "report.pdf", "Documents", "(old)"} {
			if !strings.Contains(all, want) {
				t.Fatalf("missing %q in %q", want, all)
			}
		}
		linkInfo, ok := tt.AccessByRole(ui.RoleLink, "Documents")
		if !ok {
			t.Fatalf("missing inline link role for Documents")
		}
		tt.ClickAt(linkInfo.Bounds.X+linkInfo.Bounds.W/2, linkInfo.Bounds.Y+linkInfo.Bounds.H/2)
		tt.Frame()
		if len(stub.events) != 1 || stub.events[0].HandlerID != "on-link" || stub.events[0].Payload != "https://example.com/docs" {
			t.Fatalf("expected linkPress event, got %+v", stub.events)
		}
	})

	t.Run("inline JSX children Text Link RichText", func(t *testing.T) {
		node := &plugin.UINode{
			Type: "RichText",
			Key:  "rt-kids",
			Props: map[string]any{
				"size":  "base",
				"align": "start",
			},
			Events: map[string]string{"linkPress": "parent-link"},
			Children: []*plugin.UINode{
				{Type: "Text", Props: map[string]any{"text": "Read "}},
				{Type: "Link", Key: "lk-own", Props: map[string]any{"label": "the guide", "href": "/guide"}, Events: map[string]string{"press": "own-press"}},
				{Type: "Text", Props: map[string]any{"text": " or "}},
				{Type: "Link", Key: "lk-inherit", Props: map[string]any{"label": "docs", "href": "https://example.com"}},
				{Type: "RichText", Key: "rt-nested", Props: map[string]any{
					"spans": []any{map[string]any{"text": " now!", "weight": "semibold", "tone": "brand"}},
				}},
			},
		}
		tt, _, _, stub := testRichNode(node, true, 500, 200)
		all := strings.Join(tt.Texts(), " ")
		for _, want := range []string{"Read", "the guide", "docs", "now!"} {
			if !strings.Contains(all, want) {
				t.Fatalf("missing %q in %q", want, all)
			}
		}
		lk1, ok := tt.AccessByRole(ui.RoleLink, "the guide")
		if !ok {
			t.Fatalf("missing inline link 'the guide'")
		}
		tt.ClickAt(lk1.Bounds.X+lk1.Bounds.W/2, lk1.Bounds.Y+lk1.Bounds.H/2)
		tt.Frame()
		if len(stub.events) != 1 || stub.events[0].HandlerID != "own-press" || stub.events[0].Payload != "/guide" {
			t.Fatalf("expected own-press event, got %+v", stub.events)
		}
		lk2, ok := tt.AccessByRole(ui.RoleLink, "docs")
		if !ok {
			t.Fatalf("missing inline link 'docs'")
		}
		tt.ClickAt(lk2.Bounds.X+lk2.Bounds.W/2, lk2.Bounds.Y+lk2.Bounds.H/2)
		tt.Frame()
		if len(stub.events) != 2 || stub.events[1].HandlerID != "parent-link" || stub.events[1].Payload != "https://example.com" {
			t.Fatalf("expected inherited parent-link event, got %+v", stub.events)
		}
	})
}

func TestLinkStandaloneUnderlineDisabledAndRouter(t *testing.T) {
	stub := &formStub{}
	router := ui.NewRouter("/")
	mgr := New(&env.Env{MainWidth: 600, Router: router, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("link-test", "demo", plugin.SlotSidebarPage, "page", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type:  "Column",
		Key:   "col",
		Props: map[string]any{"gap": 12.0},
		Children: []*plugin.UINode{
			{Type: "Link", Key: "lk-route", Props: map[string]any{"label": "Open Settings", "href": "/settings", "underline": "always"}},
			{Type: "Link", Key: "lk-none", Props: map[string]any{"label": "No Underline", "href": "https://example.com", "underline": "none"}, Events: map[string]string{"press": "pressed"}},
			{Type: "Link", Key: "lk-dis", Props: map[string]any{"label": "Disabled Link", "href": "/ignored", "disabled": true}, Events: map[string]string{"press": "should-not-fire"}},
		},
	}
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Fill().Padding(16).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 600, 300)
	tt.Frame()

	// Internal route pushes to env.Router
	rInfo, ok := tt.AccessByRole(ui.RoleLink, "Open Settings")
	if !ok {
		t.Fatal("missing Open Settings link")
	}
	tt.ClickAt(rInfo.Bounds.X+rInfo.Bounds.W/2, rInfo.Bounds.Y+rInfo.Bounds.H/2)
	tt.Frame()
	if got := router.Path(); got != "/settings" {
		t.Fatalf("router.Path() = %q, want /settings", got)
	}

	// underline="none" with onPress dispatches event
	nInfo, ok := tt.AccessByRole(ui.RoleLink, "No Underline")
	if !ok {
		t.Fatal("missing No Underline link")
	}
	tt.ClickAt(nInfo.Bounds.X+nInfo.Bounds.W/2, nInfo.Bounds.Y+nInfo.Bounds.H/2)
	tt.Frame()
	if len(stub.events) != 1 || stub.events[0].HandlerID != "pressed" || stub.events[0].Payload != "https://example.com" {
		t.Fatalf("expected pressed event, got %+v", stub.events)
	}

	// Disabled link ignores clicks
	dInfo, ok := tt.AccessByRole(ui.RoleLink, "Disabled Link")
	if !ok {
		t.Fatal("missing Disabled Link")
	}
	tt.ClickAt(dInfo.Bounds.X+dInfo.Bounds.W/2, dInfo.Bounds.Y+dInfo.Bounds.H/2)
	tt.Frame()
	if len(stub.events) != 1 {
		t.Fatalf("disabled link should not dispatch, got %+v", stub.events)
	}
}

func TestChartAllTypesHoverAndEdgeCases(t *testing.T) {
	types := []string{"line", "area", "bar", "horizontal-bar", "pie", "donut"}
	for _, ct := range types {
		for _, dark := range []bool{false, true} {
			name := ct
			if dark {
				name += "-dark"
			}
			t.Run(name, func(t *testing.T) {
				series := []any{
					map[string]any{"name": "Hours", "data": []any{12.0, 28.0, 19.0, 35.0}},
				}
				if ct == "line" || ct == "area" || ct == "bar" || ct == "horizontal-bar" {
					series = append(series, map[string]any{"name": "Target", "data": []any{15.0, 20.0, 25.0, 30.0}, "color": "success"})
				}
				node := &plugin.UINode{
					Type: "Chart",
					Key:  "ch-" + ct,
					Props: map[string]any{
						"type":        ct,
						"title":       "Playtime Stats",
						"labels":      []any{"Mon", "Tue", "Wed", "Thu"},
						"series":      series,
						"height":      220.0,
						"showLegend":  true,
						"showGrid":    true,
						"showTooltip": true,
						"yUnit":       "h",
					},
				}
				tt, _, _, _ := testRichNode(node, dark, 520, 360)
				if !tt.HasText("Playtime Stats") {
					t.Fatalf("%s: missing chart title in %v", ct, tt.Texts())
				}
				// Hover near center of canvas to trigger interactive tooltip
				tt.Move(260, 170)
				tt.Frame()
				all := strings.Join(tt.Texts(), " | ")
				if !strings.Contains(all, "h") {
					t.Fatalf("%s: expected tooltip with yUnit 'h' on hover, got %q", ct, all)
				}
			})
		}
	}

	// Edge cases: empty series, empty data, all zeros, single point, negative & NaN
	edgeCases := []struct {
		name  string
		props map[string]any
	}{
		{"empty-line", map[string]any{"type": "line", "series": []any{}}},
		{"empty-data-bar", map[string]any{"type": "bar", "series": []any{map[string]any{"name": "A", "data": []any{}}}}},
		{"all-zero-area", map[string]any{"type": "area", "labels": []any{"A", "B"}, "series": []any{map[string]any{"data": []any{0.0, 0.0}}}}},
		{"all-zero-pie", map[string]any{"type": "pie", "labels": []any{"A", "B"}, "series": []any{map[string]any{"data": []any{0.0, 0.0}}}}},
		{"all-zero-donut", map[string]any{"type": "donut", "labels": []any{"A"}, "series": []any{map[string]any{"data": []any{0.0}}}}},
		{"single-point-line", map[string]any{"type": "line", "labels": []any{"Only"}, "series": []any{map[string]any{"data": []any{42.0}}}}},
		{"single-slice-donut", map[string]any{"type": "donut", "labels": []any{"Full"}, "series": []any{map[string]any{"data": []any{100.0}}}}},
		{"negative-and-nan-hbar", map[string]any{"type": "horizontal-bar", "labels": []any{"Neg", "NaN", "Pos"}, "series": []any{map[string]any{"data": []any{-10.0, math.NaN(), 25.0}}}}},
	}
	for _, tc := range edgeCases {
		t.Run(tc.name, func(t *testing.T) {
			node := &plugin.UINode{Type: "Chart", Key: tc.name, Props: tc.props}
			tt, _, _, _ := testRichNode(node, false, 400, 300)
			tt.Move(200, 150)
			tt.Frame()
		})
	}
}

func TestSVGMulticolorTintedInvalidAndCache(t *testing.T) {
	validSVG := `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24"><circle cx="12" cy="12" r="10" fill="#10b981"/></svg>`

	node := &plugin.UINode{
		Type: "Row",
		Key:  "svg-row",
		Props: map[string]any{
			"gap": 12.0,
		},
		Children: []*plugin.UINode{
			{Type: "SVG", Key: "svg-multi", Props: map[string]any{"content": validSVG, "width": 32.0, "height": 32.0, "fit": "contain", "label": "Multicolor Badge"}},
			{Type: "SVG", Key: "svg-tinted", Props: map[string]any{"content": validSVG, "color": "accent", "width": 24.0, "height": 24.0, "label": "Tinted Icon"}},
			{Type: "SVG", Key: "svg-tone", Props: map[string]any{"content": validSVG, "tone": "success"}},
			{Type: "SVG", Key: "svg-invalid", Props: map[string]any{"content": "<not-valid-svg"}},
			{Type: "SVG", Key: "svg-empty", Props: map[string]any{"content": "   "}},
		},
	}
	_, mgr, _, _ := testRichNode(node, false, 400, 200)
	_, _, _, _ = testRichNode(node, true, 400, 200)

	mgr.imgMu.Lock()
	cacheLen := len(mgr.svgCache)
	mgr.imgMu.Unlock()
	if cacheLen != 2 {
		// 1 valid SVG hash + 1 invalid SVG hash (empty string skips cache)
		t.Fatalf("expected 2 svgCache entries (valid + invalid), got %d", cacheLen)
	}
}

func TestTableEnhancedWidthsSortStickyMaxHeightAndCustomCells(t *testing.T) {
	t.Run("widths, alignment, sort toggle, row press, and custom cell VNodes", func(t *testing.T) {
		node := &plugin.UINode{
			Type: "Table",
			Key:  "tbl",
			Props: map[string]any{
				"columns": []any{
					map[string]any{"key": "id", "label": "ID", "fixedWidth": 60.0, "align": "center"},
					map[string]any{"key": "name", "label": "Name", "width": 2.0, "sortable": true},
					map[string]any{"key": "status", "label": "Status", "width": 1.0, "align": "end"},
				},
				"rows": []any{
					map[string]any{"id": 1, "name": "Alpha", "status": "ok"},
					map[string]any{"id": 2, "name": "Beta", "status": "warn"},
				},
				"sortBy":    "name",
				"sortOrder": "asc",
				"striped":   true,
			},
			Events: map[string]string{
				"sort":     "on-sort",
				"rowPress": "on-row",
			},
			Children: []*plugin.UINode{
				{
					Type:  "Box",
					Key:   "cell:0:status",
					Props: map[string]any{"__cellSlot": true},
					Children: []*plugin.UINode{
						{Type: "Badge", Key: "b-0", Props: map[string]any{"label": "Running", "tone": "success"}},
					},
				},
				{
					Type:  "Button",
					Key:   "cell:1:status",
					Props: map[string]any{"label": "Retry", "size": "sm"},
					Events: map[string]string{
						"press": "cell-btn",
					},
				},
			},
		}
		tt, _, inst, stub := testRichNode(node, false, 600, 300)

		for _, want := range []string{"ID", "Name", "Status", "Alpha", "Beta", "Running", "Retry"} {
			if !tt.HasText(want) {
				t.Fatalf("missing %q in table texts %v", want, tt.Texts())
			}
		}
		// Custom cell overrides raw "ok" / "warn" text
		if tt.HasText("ok") || tt.HasText("warn") {
			t.Fatalf("custom cells should replace raw cell strings, got %v", tt.Texts())
		}

		// Click sortable header "Name" -> currently asc, should dispatch desc
		tt.Click("Name")
		tt.Frame()
		if len(stub.events) != 1 || stub.events[0].HandlerID != "on-sort" {
			t.Fatalf("expected on-sort event, got %+v", stub.events)
		}
		payload, ok := stub.events[0].Payload.(map[string]any)
		if !ok || payload["key"] != "name" || payload["order"] != "desc" {
			t.Fatalf("unexpected sort payload: %#v", stub.events[0].Payload)
		}

		// Update sortOrder to desc and click again -> should toggle back to asc
		node.Props["sortOrder"] = "desc"
		inst.Version++
		tt.Frame()
		tt.Click("Name")
		tt.Frame()
		payload2, _ := stub.events[1].Payload.(map[string]any)
		if payload2["order"] != "asc" {
			t.Fatalf("expected asc on second toggle, got %#v", payload2)
		}

		// Click custom cell Button
		tt.Click("Retry")
		tt.Frame()
		foundCellBtn := false
		for _, ev := range stub.events {
			if ev.HandlerID == "cell-btn" {
				foundCellBtn = true
			}
		}
		if !foundCellBtn {
			t.Fatalf("expected cell-btn event from custom cell Button, got %+v", stub.events)
		}

		// Click row text "Alpha" -> dispatches rowPress
		tt.Click("Alpha")
		tt.Frame()
		foundRowPress := false
		for _, ev := range stub.events {
			if ev.HandlerID == "on-row" {
				if mp, ok := ev.Payload.(map[string]any); ok && mp["index"] == 0 {
					foundRowPress = true
				}
			}
		}
		if !foundRowPress {
			t.Fatalf("expected on-row event for index 0, got %+v", stub.events)
		}
	})

	t.Run("sticky maxHeight and emptyText and backwards-compatible string columns", func(t *testing.T) {
		rows := make([]any, 20)
		for i := range rows {
			rows[i] = map[string]any{"colA": "Row " + string(rune('A'+i))}
		}
		node := &plugin.UINode{
			Type: "Table",
			Key:  "tbl-scroll",
			Props: map[string]any{
				"columns":   []any{"colA"},
				"rows":      rows,
				"maxHeight": 160.0,
			},
		}
		tt, _, _, _ := testRichNode(node, true, 500, 400)
		if !tt.HasText("colA") || !tt.HasText("Row A") {
			t.Fatalf("expected header and first row in scrollable table, got %v", tt.Texts())
		}

		emptyNode := &plugin.UINode{
			Type: "Table",
			Key:  "tbl-empty",
			Props: map[string]any{
				"columns":   []any{map[string]any{"key": "name", "label": "Name"}},
				"rows":      []any{},
				"emptyText": "No records yet",
			},
		}
		tt2, _, _, _ := testRichNode(emptyNode, false, 500, 200)
		if !tt2.HasText("Name") || !tt2.HasText("No records yet") {
			t.Fatalf("expected empty table text, got %v", tt2.Texts())
		}
	})
}
