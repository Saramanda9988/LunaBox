package pluginui

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/assets"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/theme"
)

func (m *Manager) flushDebouncedInputs(c *ui.Context, inst *Instance) {
	now := c.Now()
	for _, st := range inst.Inputs {
		if !st.Dirty || st.PendingEvent == "" {
			continue
		}
		if st.DirtyAt.IsZero() {
			st.DirtyAt = now
		}
		wait := inputDebounce - now.Sub(st.DirtyAt)
		if wait > 0 {
			c.After(wait)
			continue
		}
		st.Dirty = false
		st.DirtyAt = time.Time{}
		m.dispatch(inst, st.PendingEvent, st.Value)
	}
}

func (m *Manager) getInputState(inst *Instance, key string, incoming string) *InputState {
	st, ok := inst.Inputs[key]
	if !ok {
		st = &InputState{Value: incoming, LastSent: incoming}
		inst.Inputs[key] = st
		return st
	}
	// 插件主动下发了不同于上次的值时，覆盖本地；相同时保留本地正在输入的内容（见 §9.7）
	if incoming != st.LastSent {
		st.Value = incoming
		st.LastSent = incoming
		st.Dirty = false
		st.DirtyAt = time.Time{}
	}
	return st
}

func (m *Manager) pressNode(inst *Instance, n *plugin.UINode, pressID string) {
	if pressID == "" {
		return
	}
	// 表单提交可能早于输入框的防抖事件，按需读取此实例内最新的文字。
	if keys, ok := n.Props["inputKeys"].([]any); ok {
		values := make(map[string]string, len(keys))
		for _, raw := range keys {
			if k, ok := raw.(string); ok && inst.Inputs[k] != nil {
				values[k] = inst.Inputs[k].Value
			}
		}
		m.dispatch(inst, pressID, values)
		return
	}
	m.dispatch(inst, pressID, nil)
}

type scrollViewportState struct {
	emitted      bool
	askedFrame   bool
	scrollBucket int
	lastY        float32
	lastW        int
	lastH        int
}

func (m *Manager) renderScrollArea(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots) ui.Element {
	p := n.Props
	sb := m.getScrollBar(inst, key)
	h := propFloat(p, "height")
	autoBottom := propBool(p, "autoScrollBottom")
	if autoBottom {
		st := m.getScrollAuto(inst, key)
		curY, curMaxY := sb.State.Y, sb.State.MaxY
		maxGrew := curMaxY > st.lastMaxY+0.5
		if !st.initialized {
			st.pinned = true
			sb.State.Y = math.MaxFloat32
			st.initialized = true
		} else if maxGrew && st.pinned && curY >= st.lastMaxY-1 && curY < curMaxY-1 {
			sb.State.Y = math.MaxFloat32
		} else {
			st.pinned = curY >= curMaxY-1
			if st.pinned && inst.Version != st.lastVersion {
				sb.State.Y = math.MaxFloat32
			}
		}
		st.lastVersion = inst.Version
		st.lastMaxY = curMaxY
	}
	sc := ui.Scroll(c.Key(key)).TrackScroll(&sb.State)
	sc.FillWidth()
	if h > 0 {
		sc.Height(h)
	} else if g := propFloat(p, "grow"); g > 0 {
		sc.Grow(g).Basis(0).MinHeight(0)
	} else {
		sc.Fill()
	}
	applyPaddingProps(sc, p)

	bounds := sc.Bounds()
	prevViewport := m.viewport
	if bounds.H > 0 {
		overscan := max(float32(240), bounds.H*0.5)
		nextTop := bounds.Y - overscan
		nextBottom := bounds.Y + bounds.H + overscan
		if prevViewport.active && !prevViewport.measuring {
			nextTop = max(nextTop, prevViewport.top)
			nextBottom = min(nextBottom, prevViewport.bottom)
		}
		m.viewport = activeViewport{active: true, top: nextTop, bottom: nextBottom}
	} else {
		m.viewport = activeViewport{active: true, measuring: true}
	}
	sc.Children(func() {
		defer func() { m.viewport = prevViewport }()
		ui.Column(c).FillWidth().Gap(propSpacing(p, "gap")).Children(func() {
			for i, child := range n.Children {
				m.renderNode(c, t, inst, child, fmt.Sprintf("%s-%d", key, i), natives)
			}
		})
	})

	if vpHandler := eventID(n, "viewportChange", "ViewportChange"); vpHandler != "" {
		vpState := ui.Local(sc, "vp-state", func() scrollViewportState { return scrollViewportState{} })
		if bounds.W <= 0 || bounds.H <= 0 {
			if !vpState.emitted && !vpState.askedFrame {
				vpState.askedFrame = true
				c.Invalidate()
			}
		} else {
			step := propFloat(p, "viewportStep")
			if step <= 0 {
				step = 48
			}
			if step < 1 {
				step = 1
			}
			curY := sb.State.Y
			if curY < 0 {
				curY = 0
			}
			if sb.State.MaxY >= 0 && curY > sb.State.MaxY {
				curY = sb.State.MaxY
			}
			bucket := int(math.Floor(float64(curY / step)))
			w := int(math.Round(float64(bounds.W)))
			vh := int(math.Round(float64(bounds.H)))
			atTopEdge := curY <= 0.5 && vpState.lastY > 0.5
			atBottomEdge := sb.State.MaxY > 0 && curY >= sb.State.MaxY-1 && vpState.lastY < sb.State.MaxY-1
			if !vpState.emitted || bucket != vpState.scrollBucket || w != vpState.lastW || vh != vpState.lastH || atTopEdge || atBottomEdge {
				vpState.emitted = true
				vpState.scrollBucket = bucket
				vpState.lastY = curY
				vpState.lastW = w
				vpState.lastH = vh
				m.dispatch(inst, vpHandler, map[string]any{
					"scrollTop":      curY,
					"viewportHeight": bounds.H,
					"viewportWidth":  bounds.W,
					"maxScroll":      sb.State.MaxY,
				})
			}
		}
	}

	if reachHandler := eventID(n, "reachBottom", "ReachBottom"); reachHandler != "" {
		if sb.State.MaxY > 0 && sb.State.Y >= sb.State.MaxY-24 {
			lastMax := ui.Local(sc, "reach-max", func() float32 { return -1 })
			if *lastMax != sb.State.MaxY {
				*lastMax = sb.State.MaxY
				m.dispatch(inst, reachHandler, nil)
			}
		}
	}
	return sc
}

func (m *Manager) renderGrid(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots) ui.Element {
	p := n.Props
	gap := propSpacing(p, "gap")
	if gap == 0 {
		gap = 12
	}
	cols := int(propFloat(p, "cols"))
	minColW := propFloat(p, "minColWidth")
	if cols <= 0 {
		if minColW <= 0 {
			minColW = 220
		}
		avail := m.env.MainWidth - 64
		if avail < minColW {
			avail = minColW
		}
		cols = max(1, int((avail+gap)/(minColW+gap)))
	}
	el := ui.Column(c.Key(key)).FillWidth().Gap(gap)
	el.Children(func() {
		for start := 0; start < len(n.Children); start += cols {
			end := min(start+cols, len(n.Children))
			rowChildren := n.Children[start:end]
			ui.Row(c.Key(fmt.Sprintf("%s-r%d", key, start))).FillWidth().Gap(gap).AlignItems(ui.Stretch).Children(func() {
				for j, child := range rowChildren {
					ui.Column(c.Key(fmt.Sprintf("%s-c%d", key, start+j))).Grow(1).Basis(0).MinWidth(0).Children(func() {
						m.renderNode(c, t, inst, child, fmt.Sprintf("%s-%d", key, start+j), natives)
					})
				}
				for pad := len(rowChildren); pad < cols; pad++ {
					ui.Box(c.Key(fmt.Sprintf("%s-pad%d", key, start+pad))).Grow(1).Basis(0)
				}
			})
		}
	})
	return el
}

func (m *Manager) renderButton(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	pressID := eventID(n, "press", "click")
	ic := propStr(p, "icon")
	if ic != "" {
		ic = assets.SafeIcon(ic, "")
	}
	return better.Button(c, t, key, better.ButtonProps{
		Label:    propStr(p, "label"),
		Icon:     ic,
		Variant:  mapButtonVariant(propStr(p, "variant")),
		Size:     mapButtonSize(propStr(p, "size")),
		Disabled: propBool(p, "disabled"),
		Loading:  propBool(p, "loading"),
		OnClick: func() {
			m.pressNode(inst, n, pressID)
		},
	})
}

func (m *Manager) renderIconButton(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	pressID := eventID(n, "press", "click")
	icon := assets.SafeIcon(propStr(p, "icon"), "dots-horizontal")
	pad := float32(8)
	if propStr(p, "size") == "sm" {
		pad = 6
	}
	btn := better.IconButton(c, t, key, icon, pad, propBool(p, "active"), !propBool(p, "disabled"))
	if lbl := propStr(p, "label"); lbl != "" {
		btn.Label(lbl)
	}
	if pressID != "" {
		btn.OnClick(func() { m.dispatch(inst, pressID, nil) })
	}
	return btn
}

func (m *Manager) renderDropdownMenu(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	selectID := eventID(n, "select")
	open := m.getMenuState(inst, key)
	icon := assets.SafeIcon(propStr(p, "icon"), "dots-horizontal")
	disabled := propBool(p, "disabled")
	sz := float32(28)
	iconSz := float32(16)
	if propStr(p, "size") == "sm" {
		sz = 22
		iconSz = 15
	}
	trigger := ui.ButtonBase(c.Key(key+"-trigger")).Size(sz, sz).Radius(6).Center().Shrink(0).FocusRing(false)
	if lbl := propStr(p, "label"); lbl != "" {
		trigger.Label(lbl)
	}
	fg := t.TextMuted
	if !disabled && (trigger.Hovered() || *open) {
		trigger.Background(t.MenuHover)
		fg = t.TextStrong
	}
	if disabled {
		components.Disable(trigger, 0.5)
	}
	trigger.Transition(theme.ColorsTransition(120 * time.Millisecond)).Children(func() {
		components.Icon(c, icon, iconSz, fg)
	})

	var items []better.MenuItem
	if rawItems, ok := p["items"].([]any); ok {
		for _, raw := range rawItems {
			mp, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			itemKey := strVal(mp["key"])
			ic := assets.SafeIcon(strVal(mp["icon"]), "")
			var icCol ui.Color
			if danger, _ := mp["danger"].(bool); danger {
				icCol = t.Pick(theme.Error500, theme.Error400)
			}
			divBefore, _ := mp["dividerBefore"].(bool)
			itemDisabled, _ := mp["disabled"].(bool)
			kCopy := itemKey
			items = append(items, better.MenuItem{
				Key:           itemKey,
				Label:         strVal(mp["label"]),
				Description:   strVal(mp["description"]),
				Icon:          ic,
				IconColor:     icCol,
				DividerBefore: divBefore,
				Disabled:      itemDisabled,
				OnClick: func() {
					if selectID != "" {
						m.dispatch(inst, selectID, kCopy)
					}
				},
			})
		}
	}
	minW := propFloat(p, "minWidth")
	if minW <= 0 {
		minW = 160
	}
	better.DropdownMenu(c, t, trigger, better.MenuProps{
		Open:       open,
		Items:      items,
		MinWidth:   minW,
		Disabled:   disabled,
		AlignStart: propStr(p, "align") == "start",
	})
	return trigger
}

func (m *Manager) renderInput(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	st := m.getInputState(inst, key, propStr(p, "value"))
	changeID := eventID(n, "change")
	submitID := eventID(n, "submit")
	in := better.Input(c, t, key, &st.Value, better.InputProps{
		Placeholder: propStr(p, "placeholder"),
		Disabled:    propBool(p, "disabled"),
		Password:    propBool(p, "password"),
	})
	if in.Changed() && changeID != "" {
		st.Dirty = true
		st.DirtyAt = c.Now()
		st.PendingEvent = changeID
		c.After(inputDebounce)
	}
	if in.Submitted() && submitID != "" {
		st.Dirty = false
		st.DirtyAt = time.Time{}
		m.dispatch(inst, submitID, st.Value)
	}
	return in
}

func (m *Manager) renderTextarea(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	st := m.getInputState(inst, key, propStr(p, "value"))
	changeID := eventID(n, "change")
	submitID := eventID(n, "submit")
	rows := int(propFloat(p, "rows"))
	if propBool(p, "autoResize") {
		lines := strings.Count(st.Value, "\n") + 1
		if lines > rows {
			rows = min(lines, 10)
		}
	}
	ta := better.Textarea(c, t, key, &st.Value, better.TextareaProps{
		Placeholder: propStr(p, "placeholder"),
		Rows:        rows,
		Disabled:    propBool(p, "disabled"),
		Borderless:  propBool(p, "borderless"),
	})
	if ta.Changed() && changeID != "" {
		st.Dirty = true
		st.DirtyAt = c.Now()
		st.PendingEvent = changeID
		c.After(inputDebounce)
	}
	if ta.Focused() && submitID != "" && c.Shortcut(ui.Cmd, ui.KeyEnter) {
		st.Dirty = false
		st.DirtyAt = time.Time{}
		m.dispatch(inst, submitID, st.Value)
	}
	return ta
}

func (m *Manager) renderSwitch(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	changeID := eventID(n, "change")
	return better.Switch(c, t, key, propBool(p, "checked"), propBool(p, "disabled"), func(v bool) {
		if changeID != "" {
			m.dispatch(inst, changeID, v)
		}
	})
}

func (m *Manager) renderCheckbox(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	changeID := eventID(n, "change")
	lbl := propStr(p, "label")
	return ui.Row(c.Key(key)).Gap(8).AlignItems(ui.Center).Children(func() {
		components.Checkbox(c, key+"-box", components.CheckboxProps{
			Checked:  propBool(p, "checked"),
			Disabled: propBool(p, "disabled"),
			Label:    lbl,
			OnChange: func(v bool) {
				if changeID != "" {
					m.dispatch(inst, changeID, v)
				}
			},
		})
		if lbl != "" {
			components.Text(c, lbl, theme.TextSM, theme.WeightNormal, t.Text)
		}
	})
}

func (m *Manager) renderSelect(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	changeID := eventID(n, "change")
	var opts []better.SelectOption
	if rawOpts, ok := p["options"].([]any); ok {
		for _, item := range rawOpts {
			if mp, ok := item.(map[string]any); ok {
				opts = append(opts, better.SelectOption{
					Value: strVal(mp["value"]),
					Label: strVal(mp["label"]),
				})
			}
		}
	}
	return better.Select(c, t, key, better.SelectProps{
		Value:       propStr(p, "value"),
		Options:     opts,
		Placeholder: propStr(p, "placeholder"),
		Disabled:    propBool(p, "disabled"),
		OnChange: func(v string) {
			if changeID != "" {
				m.dispatch(inst, changeID, v)
			}
		},
	})
}

func (m *Manager) renderNumberInput(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	changeID := eventID(n, "change")
	val := int(math.Round(float64(propFloat(p, "value"))))
	np := better.NumberInputProps{
		Step:     int(propFloat(p, "step")),
		Disabled: propBool(p, "disabled"),
		OnChange: func(v int) {
			if changeID != "" {
				m.dispatch(inst, changeID, v)
			}
		},
	}
	if _, ok := p["min"]; ok {
		np.Min = better.Bound(int(propFloat(p, "min")))
	}
	if _, ok := p["max"]; ok {
		np.Max = better.Bound(int(propFloat(p, "max")))
	}
	return better.NumberInput(c, t, key, val, np)
}

func (m *Manager) renderTabs(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	changeID := eventID(n, "change")
	cur := propStr(p, "value")
	return ui.Row(c.Key(key)).FillWidth().Gap(4).BorderWidth(0, 0, t.HL, 0).BorderColor(t.Divider).Children(func() {
		if rawItems, ok := p["items"].([]any); ok {
			for _, item := range rawItems {
				mp, ok := item.(map[string]any)
				if !ok {
					continue
				}
				tk := strVal(mp["key"])
				lbl := strVal(mp["label"])
				badge := strVal(mp["badge"])
				active := tk == cur
				col := t.TextMuted
				if active {
					col = t.TextStrong
				}
				btn := ui.ButtonBase(c.Key(key+"-tab-"+tk)).Padding(8, 12).Gap(6).AlignItems(ui.Center).FocusRing(false)
				if active {
					btn.BorderWidth(0, 0, 2, 0).BorderColor(t.Accent)
				} else if btn.Hovered() {
					col = t.Text
				}
				tabKey := tk
				press := func() { m.dispatch(inst, changeID, tabKey) }
				if m.recording != nil && changeID != "" {
					m.DevelopmentButton(inst.PluginID, key+"-tab-"+tk, lbl, btn.Bounds(), press)
				}
				btn.OnClick(press).Children(func() {
					components.Text(c, lbl, theme.TextSM, theme.WeightMedium, col).NoWrap()
					if badge != "" {
						ui.Box(c).Padding(1, 6).Radius(999).Background(t.ChipBg).Children(func() {
							components.Text(c, badge, theme.TextXS, theme.WeightMedium, t.ChipText)
						})
					}
				})
			}
		}
	})
}
