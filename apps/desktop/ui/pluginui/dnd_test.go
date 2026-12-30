package pluginui

import (
	"image/color"
	"reflect"
	"slices"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/theme"
)

func TestExternalFileDropAndDragOver(t *testing.T) {
	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 400, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("dnd-file-inst", "demo", plugin.SlotSidebarPage, "dnd", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type:  "Column",
		Key:   "root",
		Props: map[string]any{"width": 200.0, "height": 200.0},
		Children: []*plugin.UINode{
			{
				Type: "Box",
				Key:  "drop-zone",
				Props: map[string]any{
					"width":      160.0,
					"height":     80.0,
					"background": "#112233",
					"fileDragOver": map[string]any{
						"background": "#00ff00",
						"duration":   0.0,
					},
				},
				Events: map[string]string{
					"dropFiles":    "h-drop-files",
					"fileDragOver": "h-file-over",
				},
			},
			{
				Type: "Box",
				Key:  "non-drop",
				Props: map[string]any{
					"width":      160.0,
					"height":     80.0,
					"background": "#333333",
				},
			},
		},
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(240, 200).Background(theme.White).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 240, 200)
	tt.Frame()

	baseColor := color.RGBA{R: 0x11, G: 0x22, B: 0x33, A: 0xff}
	overColor := color.RGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}
	checkPixel(t, tt, 40, 40, baseColor)
	if len(stub.events) != 0 {
		t.Fatalf("expected no initial events, got %+v", stub.events)
	}

	// Dragging files over a non-drop container is ignored.
	if tt.DragFiles(40, 120) {
		t.Fatal("expected non-drop container to reject DragFiles")
	}
	checkPixel(t, tt, 40, 40, baseColor)
	if len(stub.events) != 0 {
		t.Fatalf("expected no events outside drop zone, got %+v", stub.events)
	}

	// Dragging files over the drop zone highlights it and edge-triggers onFileDragOver(true) once.
	if !tt.DragFiles(40, 40) {
		t.Fatal("expected drop zone to accept DragFiles")
	}
	checkPixel(t, tt, 40, 40, overColor)
	tt.Frame()
	tt.Frame()
	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-file-over" || stub.events[0].Payload != true {
		t.Fatalf("expected single fileDragOver(true), got %+v", stub.events)
	}

	// Leaving the window clears the highlight and edge-triggers onFileDragOver(false) once.
	tt.DragFilesOut()
	tt.Frame()
	checkPixel(t, tt, 40, 40, baseColor)
	if len(stub.events) != 2 || stub.events[1].HandlerID != "h-file-over" || stub.events[1].Payload != false {
		t.Fatalf("expected single fileDragOver(false), got %+v", stub.events)
	}

	// Entering again and dropping files dispatches paths and clears fileDragOver.
	if !tt.DragFiles(40, 40) {
		t.Fatal("expected drop zone to accept DragFiles on re-entry")
	}
	checkPixel(t, tt, 40, 40, overColor)
	wantPaths := []string{"/tmp/game.zip", "/tmp/readme.txt"}
	if !tt.DropFiles(40, 40, wantPaths...) {
		t.Fatal("expected drop zone to accept DropFiles")
	}
	tt.Frame()
	checkPixel(t, tt, 40, 40, baseColor)

	var droppedPaths []string
	dropCount := 0
	var overSeq []bool
	for _, ev := range stub.events {
		switch ev.HandlerID {
		case "h-drop-files":
			dropCount++
			paths, ok := ev.Payload.([]string)
			if !ok {
				t.Fatalf("expected []string payload, got %T (%#v)", ev.Payload, ev.Payload)
			}
			droppedPaths = paths
		case "h-file-over":
			b, ok := ev.Payload.(bool)
			if !ok {
				t.Fatalf("expected bool payload, got %T (%#v)", ev.Payload, ev.Payload)
			}
			overSeq = append(overSeq, b)
		}
	}
	if dropCount != 1 || !slices.Equal(droppedPaths, wantPaths) {
		t.Fatalf("expected single dropFiles=%v, got count=%d paths=%v", wantPaths, dropCount, droppedPaths)
	}
	if !slices.Equal(overSeq, []bool{true, false, true, false}) {
		t.Fatalf("unexpected fileDragOver sequence: %v", overSeq)
	}
}

func TestInWindowDragDropAcceptAndVisualHighlight(t *testing.T) {
	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 500, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("dnd-item-inst", "demo", plugin.SlotSidebarPage, "dnd", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type:  "Column",
		Key:   "root",
		Props: map[string]any{"width": 400.0, "height": 200.0},
		Children: []*plugin.UINode{
			{
				Type:  "Row",
				Key:   "sources",
				Props: map[string]any{"width": 400.0, "height": 80.0, "align": "start"},
				Children: []*plugin.UINode{
					{
						Type: "Box",
						Key:  "src-card",
						Props: map[string]any{
							"label":      "src-card",
							"width":      20.0,
							"height":     20.0,
							"background": "#444444",
							"dragData": map[string]any{
								"type": "card",
								"data": map[string]any{"id": 1},
							},
						},
					},
					{
						Type: "Box",
						Key:  "src-tag",
						Props: map[string]any{
							"label":      "src-tag",
							"width":      20.0,
							"height":     20.0,
							"background": "#666666",
							"dragData": map[string]any{
								"type": "tag",
								"data": "rpg",
							},
						},
					},
				},
			},
			{
				Type:  "Row",
				Key:   "targets",
				Props: map[string]any{"width": 400.0, "height": 100.0, "align": "start"},
				Children: []*plugin.UINode{
					{
						Type: "Box",
						Key:  "target-card",
						Props: map[string]any{
							"label":      "target-card",
							"width":      100.0,
							"height":     80.0,
							"background": "#222222",
							"dropAccept": "card",
							"dragOver": map[string]any{
								"background": "#0000ff",
								"duration":   0.0,
							},
						},
						Events: map[string]string{
							"drop":           "t-card-drop",
							"dragOverChange": "t-card-over",
						},
					},
					{
						Type: "Box",
						Key:  "target-list",
						Props: map[string]any{
							"label":      "target-list",
							"width":      100.0,
							"height":     80.0,
							"background": "#222222",
							"dropAccept": []any{"tag", "folder"},
							"dragOver": map[string]any{
								"background": "#00ff00",
								"duration":   0.0,
							},
						},
						Events: map[string]string{
							"drop":           "t-list-drop",
							"dragOverChange": "t-list-over",
						},
					},
					{
						Type: "Box",
						Key:  "target-any",
						Props: map[string]any{
							"label":      "target-any",
							"width":      100.0,
							"height":     80.0,
							"background": "#222222",
							"dropAccept": "*",
							"dragOver": map[string]any{
								"background": "#ff00ff",
								"duration":   0.0,
							},
						},
						Events: map[string]string{
							"drop":           "t-any-drop",
							"dragOverChange": "t-any-over",
						},
					},
				},
			},
		},
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(400, 200).Background(theme.White).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 400, 200)
	tt.Frame()

	idleCol := color.RGBA{R: 0x22, G: 0x22, B: 0x22, A: 0xff}
	blueCol := color.RGBA{R: 0x00, G: 0x00, B: 0xff, A: 0xff}
	greenCol := color.RGBA{R: 0x00, G: 0xff, B: 0x00, A: 0xff}
	magentaCol := color.RGBA{R: 0xff, G: 0x00, B: 0xff, A: 0xff}

	// 1. Drag "card" (center 10,10) over matching target-card (0..100, 80..160): highlight + edge-triggered over + drop.
	// Sample corner (90,150) away from the 20x20 drag ghost centered at pointer (20,100).
	tt.Press(10, 10)
	tt.Move(10, 30) // exceed dragStart threshold
	tt.Move(20, 100)
	tt.Frame()
	tt.Frame()
	checkPixel(t, tt, 90, 150, blueCol)
	if len(stub.events) != 1 || stub.events[0].HandlerID != "t-card-over" {
		t.Fatalf("expected single t-card-over enter event, got %+v", stub.events)
	}
	wantEnter := map[string]any{"over": true, "type": "card", "data": map[string]any{"id": 1}}
	if !reflect.DeepEqual(stub.events[0].Payload, wantEnter) {
		t.Fatalf("unexpected enter payload: got %#v, want %#v", stub.events[0].Payload, wantEnter)
	}

	// Move to mismatched target-list (100..200, 80..160): target-card leaves, target-list rejects "card".
	tt.Move(120, 100)
	tt.Frame()
	checkPixel(t, tt, 90, 150, idleCol)
	checkPixel(t, tt, 190, 150, idleCol)
	if len(stub.events) != 2 || stub.events[1].HandlerID != "t-card-over" || !reflect.DeepEqual(stub.events[1].Payload, map[string]any{"over": false}) {
		t.Fatalf("expected t-card-over leave and no t-list-over event, got %+v", stub.events)
	}
	// Dropping "card" on target-list does not fire t-list-drop.
	tt.Release(120, 100)
	tt.Frame()
	if len(stub.events) != 2 {
		t.Fatalf("expected mismatched target to ignore drop, got %+v", stub.events)
	}

	// 2. Drag "card" and drop onto matching target-card.
	stub.events = nil
	tt.Press(10, 10)
	tt.Move(20, 100)
	tt.Release(20, 100)
	tt.Frame()
	checkPixel(t, tt, 90, 150, idleCol)
	var cardDrops []any
	var cardOvers []any
	for _, ev := range stub.events {
		switch ev.HandlerID {
		case "t-card-drop":
			cardDrops = append(cardDrops, ev.Payload)
		case "t-card-over":
			cardOvers = append(cardOvers, ev.Payload)
		}
	}
	wantDrop := map[string]any{"type": "card", "data": map[string]any{"id": 1}}
	if len(cardDrops) != 1 || !reflect.DeepEqual(cardDrops[0], wantDrop) {
		t.Fatalf("expected single card drop %#v, got %#v", wantDrop, cardDrops)
	}
	if len(cardOvers) != 2 || !reflect.DeepEqual(cardOvers[0], wantEnter) || !reflect.DeepEqual(cardOvers[1], map[string]any{"over": false}) {
		t.Fatalf("unexpected card over events: %#v", cardOvers)
	}

	// 3. Drag "tag" (center 30,10) over target-list ([]any{"tag", "folder"}) and drop.
	stub.events = nil
	tt.Press(30, 10)
	tt.Move(120, 100)
	checkPixel(t, tt, 190, 150, greenCol)
	tt.Release(120, 100)
	tt.Frame()
	checkPixel(t, tt, 190, 150, idleCol)
	foundListDrop := false
	for _, ev := range stub.events {
		if ev.HandlerID == "t-list-drop" && reflect.DeepEqual(ev.Payload, map[string]any{"type": "tag", "data": "rpg"}) {
			foundListDrop = true
		}
	}
	if !foundListDrop {
		t.Fatalf("expected t-list-drop for tag payload, got %+v", stub.events)
	}

	// 4. Drag "tag" over wildcard target-any ("*") and drop.
	stub.events = nil
	tt.Press(30, 10)
	tt.Move(220, 100)
	checkPixel(t, tt, 290, 150, magentaCol)
	tt.Release(220, 100)
	tt.Frame()
	checkPixel(t, tt, 290, 150, idleCol)
	foundAnyDrop := false
	for _, ev := range stub.events {
		if ev.HandlerID == "t-any-drop" && reflect.DeepEqual(ev.Payload, map[string]any{"type": "tag", "data": "rpg"}) {
			foundAnyDrop = true
		}
	}
	if !foundAnyDrop {
		t.Fatalf("expected t-any-drop for wildcard target, got %+v", stub.events)
	}
}

func TestInWindowDragDropInstanceIsolation(t *testing.T) {
	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 300, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})

	instA := newInstance("inst-A", "plugin-a", plugin.SlotSidebarPage, "a", "")
	instA.Version = 1
	instA.Tree = &plugin.UINode{
		Type: "Box",
		Key:  "src-a",
		Props: map[string]any{
			"width":      20.0,
			"height":     20.0,
			"background": "#444444",
			"dragData": map[string]any{
				"type": "card",
				"data": "from-A",
			},
		},
	}

	instB := newInstance("inst-B", "plugin-b", plugin.SlotSidebarPage, "b", "")
	instB.Version = 1
	instB.Tree = &plugin.UINode{
		Type: "Box",
		Key:  "target-b",
		Props: map[string]any{
			"width":      100.0,
			"height":     100.0,
			"background": "#222222",
			"dropAccept": "*",
			"dragOver": map[string]any{
				"background": "#ff0000",
				"duration":   0.0,
			},
		},
		Events: map[string]string{
			"drop":           "b-drop",
			"dragOverChange": "b-over",
		},
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Row(c).Size(240, 120).AlignItems(ui.Start).Background(theme.White).Children(func() {
			mgr.RenderInstance(c, th, instA)
			mgr.RenderInstance(c, th, instB)
		})
	}, 240, 120)
	tt.Frame()

	idleCol := color.RGBA{R: 0x22, G: 0x22, B: 0x22, A: 0xff}
	tt.Press(10, 10)
	tt.Move(40, 20)
	tt.Frame()
	checkPixel(t, tt, 110, 90, idleCol)
	tt.Release(40, 20)
	tt.Frame()
	if len(stub.events) != 0 {
		t.Fatalf("expected cross-instance drag to be isolated, got %+v", stub.events)
	}
}

func TestDisabledContainerIgnoresDragDrop(t *testing.T) {
	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 400, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("dnd-disabled-inst", "demo", plugin.SlotSidebarPage, "dnd", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type:  "Row",
		Key:   "root",
		Props: map[string]any{"width": 320.0, "height": 100.0, "align": "start"},
		Children: []*plugin.UINode{
			{
				Type: "Box",
				Key:  "enabled-src",
				Props: map[string]any{
					"width":      20.0,
					"height":     20.0,
					"background": "#444444",
					"dragData":   map[string]any{"type": "card", "data": "ok"},
				},
			},
			{
				Type: "Box",
				Key:  "disabled-src",
				Props: map[string]any{
					"width":      20.0,
					"height":     20.0,
					"background": "#555555",
					"disabled":   true,
					"dragData":   map[string]any{"type": "card", "data": "blocked"},
				},
			},
			{
				Type: "Box",
				Key:  "disabled-target",
				Props: map[string]any{
					"width":      80.0,
					"height":     80.0,
					"background": "#222222",
					"disabled":   true,
					"dropAccept": "*",
					"fileDragOver": map[string]any{
						"background": "#00ff00",
						"duration":   0.0,
					},
					"dragOver": map[string]any{
						"background": "#0000ff",
						"duration":   0.0,
					},
				},
				Events: map[string]string{
					"dropFiles":      "d-files",
					"fileDragOver":   "d-file-over",
					"drop":           "d-drop",
					"dragOverChange": "d-over",
				},
			},
			{
				Type: "Box",
				Key:  "enabled-target",
				Props: map[string]any{
					"width":      80.0,
					"height":     80.0,
					"background": "#333333",
					"dropAccept": "*",
					"dragOver": map[string]any{
						"background": "#ff0000",
						"duration":   0.0,
					},
				},
				Events: map[string]string{
					"drop":           "e-drop",
					"dragOverChange": "e-over",
				},
			},
		},
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(340, 100).Background(theme.White).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 340, 100)
	tt.Frame()

	disabledTargetCol := color.RGBA{R: 0x22, G: 0x22, B: 0x22, A: 0xff}
	enabledTargetCol := color.RGBA{R: 0x33, G: 0x33, B: 0x33, A: 0xff}

	// Disabled target (x: 40..120, y: 0..80) rejects external files.
	if tt.DragFiles(60, 20) {
		t.Fatal("expected disabled container to reject DragFiles")
	}
	checkPixel(t, tt, 110, 70, disabledTargetCol)
	if tt.DropFiles(60, 20, "/tmp/x.zip") {
		t.Fatal("expected disabled container to reject DropFiles")
	}

	// Enabled source (x: 0..20, y: 0..20) dragged onto disabled target (x: 40..120) is ignored.
	tt.Press(10, 10)
	tt.Move(60, 20)
	tt.Frame()
	checkPixel(t, tt, 110, 70, disabledTargetCol)
	tt.Release(60, 20)
	tt.Frame()

	// Disabled source (x: 20..40, y: 0..20) cannot be dragged onto enabled target (x: 120..200).
	tt.Press(30, 10)
	tt.Move(140, 20)
	tt.Frame()
	checkPixel(t, tt, 190, 70, enabledTargetCol)
	tt.Release(140, 20)
	tt.Frame()

	if len(stub.events) != 0 {
		t.Fatalf("expected disabled drag/drop operations to emit no events, got %+v", stub.events)
	}
}
