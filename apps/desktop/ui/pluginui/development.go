package pluginui

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
)

// DevAction refers to a control rendered by the attached plugin. The CLI cannot
// submit an arbitrary handler ID or target a different plugin's window.
type DevAction struct {
	Window           int
	ID, Action, Text string
	X, Y, DY         float32
}

type devBounds struct {
	X float32 `json:"x"`
	Y float32 `json:"y"`
	W float32 `json:"width"`
	H float32 `json:"height"`
}

type devControl struct {
	ID          string    `json:"id"`
	Key         string    `json:"key"`
	Role        string    `json:"role"`
	Label       string    `json:"label,omitempty"`
	Placeholder string    `json:"placeholder,omitempty"`
	Value       string    `json:"value,omitempty"`
	States      []string  `json:"states,omitempty"`
	Actions     []string  `json:"actions,omitempty"`
	Bounds      devBounds `json:"bounds"`
	run         func(string)
	scroll      *ui.ScrollState
}

type devFrame struct {
	pluginID string
	zoom     float32
	nodes    []*devControl
	window   *mygo.Window
	recheck  bool
}

// BeginDevelopmentFrame records controls as the actual view is built. Only
// retain values and callbacks: MyGo element handles expire after each frame.
func (m *Manager) BeginDevelopmentFrame(win *mygo.Window, zoom float32) {
	m.recording = nil
	if win == nil || m.env.Svc == nil || m.env.Svc.PluginDev == nil {
		return
	}
	id := m.env.Svc.PluginDev.PluginID()
	if id == "" {
		m.frames = nil
		return
	}
	if m.frames == nil {
		m.frames = make(map[int]*devFrame)
	}
	prev := m.frames[win.ID()]
	m.recording = &devFrame{pluginID: id, zoom: zoom, nodes: make([]*devControl, 0), window: win,
		recheck: prev == nil || prev.pluginID != id || len(prev.nodes) == 0}
	m.frames[win.ID()] = m.recording
}

func (f *devFrame) add(ctrl *devControl, r ui.Rect) {
	ctrl.Bounds = devBounds{r.X * f.zoom, r.Y * f.zoom, r.W * f.zoom, r.H * f.zoom}
	f.nodes = append(f.nodes, ctrl)
	// Bounds is the previous frame’s box. Request one more frame when a
	// plugin first appears in an otherwise idle window.
	if f.recheck {
		f.recheck = false
		f.window.Invalidate()
	}
}

func (m *Manager) DevelopmentButton(id, key, label string, bounds ui.Rect, press func()) {
	if f := m.recording; f != nil && f.pluginID == id {
		f.add(&devControl{ID: key, Key: key, Label: label, Role: "button", Actions: []string{"press"}, run: func(string) { press() }}, bounds)
	}
}

func (m *Manager) recordNode(inst *Instance, n *plugin.UINode, key, path string, el ui.Element) {
	p := n.Props
	ctrl := &devControl{ID: inst.ID + ":" + path, Key: key, Role: n.Type, Label: propStr(p, "label")}
	if el != (ui.Element{}) {
		ctrl.ID = strconv.FormatUint(el.ID(), 10)
	}
	press, change := eventID(n, "press", "click"), eventID(n, "change")
	switch n.Type {
	case "Text":
		ctrl.Role = "text"
		if ctrl.Label == "" {
			ctrl.Label = propStr(p, "text")
		}
	case "Markdown", "CodeBlock":
		ctrl.Value = propStr(p, "content")
		if n.Type == "CodeBlock" {
			ctrl.Value = propStr(p, "code")
		}
	case "ScrollArea":
		ctrl.Role = "scroll"
		ctrl.scroll = &m.getScrollBar(inst, key).State
	case "Input", "Textarea":
		ctrl.Role = "textField"
		ctrl.Placeholder = propStr(p, "placeholder")
		if propBool(p, "password") {
			ctrl.States = []string{"password"}
			break
		}
		if st := inst.Inputs[key]; st != nil {
			ctrl.Value = st.Value
			ctrl.Actions = []string{"setValue"}
			ctrl.run = func(text string) {
				st.Value, st.Dirty, st.PendingEvent = text, false, ""
				m.dispatch(inst, change, text)
			}
		}
	case "Switch", "Checkbox":
		checked := propBool(p, "checked")
		if checked {
			ctrl.States = []string{"checked"}
		}
		if change != "" {
			ctrl.run = func(string) { m.dispatch(inst, change, !checked) }
		}
	case "Select":
		ctrl.Value = propStr(p, "value")
		ctrl.Placeholder = propStr(p, "placeholder")
		if options, ok := p["options"].([]any); ok {
			for _, raw := range options {
				if opt, ok := raw.(map[string]any); ok && strVal(opt["value"]) == ctrl.Value {
					ctrl.Label = strVal(opt["label"])
				}
			}
		}
	case "DropdownMenu":
		ctrl.run = func(string) { open := m.getMenuState(inst, key); *open = !*open }
	case "Button", "IconButton":
		ctrl.Role = "button"
	}
	if press != "" && ctrl.run == nil {
		ctrl.run = func(string) { m.pressNode(inst, n, press) }
	}
	if ctrl.run != nil && len(ctrl.Actions) == 0 {
		ctrl.Actions = []string{"press"}
	}
	if propBool(p, "disabled") || propBool(p, "loading") {
		ctrl.States = append(ctrl.States, "disabled")
		ctrl.Actions = nil
		ctrl.run = nil
	}
	m.recording.add(ctrl, el.Bounds())
}

func (f *devFrame) act(a DevAction) error {
	for _, n := range f.nodes {
		if n.ID == a.ID && n.run != nil && slices.Contains(n.Actions, a.Action) {
			n.run(a.Text)
			return nil
		}
	}
	return fmt.Errorf("control is unavailable, refresh ui snapshot")
}

func (f *devFrame) scroll(a DevAction) error {
	for _, n := range f.nodes {
		r := n.Bounds
		if n.scroll != nil && a.X >= r.X && a.X < r.X+r.W && a.Y >= r.Y && a.Y < r.Y+r.H {
			n.scroll.Y = max(0, min(n.scroll.MaxY, n.scroll.Y+a.DY/f.zoom))
			return nil
		}
	}
	return fmt.Errorf("no plugin scroll area at this position")
}

// DevelopmentAction runs on the UI thread. The HTTP handler encodes the PNG
// outside the UI thread via Window.CapturePage.
func (m *Manager) DevelopmentAction(id, method string, a DevAction) (*mygo.Window, any, error) {
	wins := []*mygo.Window{m.env.Win}
	for _, pw := range m.windows {
		if pw.spec.PluginID == id && pw.win != nil && !pw.win.IsDestroyed() {
			wins = append(wins, pw.win)
		}
	}
	if method == "windows" {
		var result []any
		for _, w := range wins {
			b := w.ContentBounds()
			result = append(result, map[string]any{"id": w.ID(), "title": w.Title(), "focused": w.IsFocused(), "visible": w.IsVisible(), "kind": "content",
				"contentBounds": devBounds{float32(b.X), float32(b.Y), float32(b.Width), float32(b.Height)}})
		}
		return nil, map[string]any{"windows": result}, nil
	}
	var win *mygo.Window
	for _, w := range wins {
		if a.Window == w.ID() || (a.Window == 0 && (win == nil || w.IsFocused())) {
			win = w
		}
	}
	if win == nil {
		return nil, nil, fmt.Errorf("no matching plugin window")
	}
	if method == "capture" {
		return win, nil, nil
	}
	f := m.frames[win.ID()]
	if f == nil || f.pluginID != id {
		return nil, nil, fmt.Errorf("waiting for the plugin window to render")
	}
	switch method {
	case "tree":
		return win, map[string]any{"window": win.ID(), "nodes": f.nodes}, nil
	case "act":
		if err := f.act(a); err != nil {
			return nil, nil, err
		}
	case "scroll":
		if err := f.scroll(a); err != nil {
			return nil, nil, err
		}
	default:
		return nil, nil, fmt.Errorf("unknown plugin UI method")
	}
	win.Invalidate()
	return win, true, nil
}
