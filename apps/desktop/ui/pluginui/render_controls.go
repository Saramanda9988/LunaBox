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
	emitted       bool
	askedFrame    bool
	scrollBucketX int
	scrollBucketY int
	lastX         float32
	lastY         float32
	lastW         int
	lastH         int
	lastMaxX      int
	lastMaxY      int
	lastOverflowX bool
	lastOverflowY bool
}

func (m *Manager) renderScrollArea(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots) ui.Element {
	p := n.Props
	sb := m.getScrollBar(inst, key)
	dir := propStr(p, "direction")
	if dir == "" && propBool(p, "horizontal") {
		dir = "horizontal"
	}
	isHorizontal := dir == "horizontal"
	isBoth := dir == "both"
	isVertical := !isHorizontal && !isBoth

	autoBottom := !isHorizontal && propBool(p, "autoScrollBottom")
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

	var sc ui.Element
	switch {
	case isHorizontal:
		sc = ui.ScrollHorizontal(c.Key(key))
	case isBoth:
		sc = ui.ScrollBoth(c.Key(key))
	default:
		sc = ui.Scroll(c.Key(key))
	}
	sc.TrackScroll(&sb.State)
	if !propBoolDefault(p, "showScrollbars", true) {
		sc.Scrollbars(false)
	}

	if w := propFloat(p, "width"); w > 0 {
		sc.Width(w)
	} else if pct, ok := propPercent(p, "width"); ok && pct > 0 {
		sc.WidthPercent(pct)
	} else {
		sc.FillWidth()
	}
	if pct, ok := propPercent(p, "minWidth"); ok {
		sc.MinWidthPercent(pct)
	} else if mw := propFloat(p, "minWidth"); mw > 0 || p["minWidth"] != nil {
		sc.MinWidth(mw)
	} else {
		sc.MinWidth(0)
	}
	if pct, ok := propPercent(p, "maxWidth"); ok && pct > 0 {
		sc.MaxWidthPercent(pct)
	} else if mxw := propFloat(p, "maxWidth"); mxw > 0 {
		sc.MaxWidth(mxw)
	}
	if _, hasShrink := p["shrink"]; hasShrink {
		sc.Shrink(propFloat(p, "shrink"))
	}

	h := propFloat(p, "height")
	if h > 0 {
		sc.Height(h)
	} else if propStr(p, "height") == "full" {
		sc.FillHeight()
	} else if pct, ok := propPercent(p, "height"); ok && pct > 0 {
		sc.HeightPercent(pct)
	} else if g := propFloat(p, "grow"); g > 0 {
		sc.Grow(g).Basis(0).MinHeight(0)
	} else if !isHorizontal {
		sc.Fill()
	}
	if pct, ok := propPercent(p, "minHeight"); ok {
		sc.MinHeightPercent(pct)
	} else if mh := propFloat(p, "minHeight"); mh > 0 || p["minHeight"] != nil {
		sc.MinHeight(mh)
	}
	if pct, ok := propPercent(p, "maxHeight"); ok && pct > 0 {
		sc.MaxHeightPercent(pct)
	} else if mxh := propFloat(p, "maxHeight"); mxh > 0 {
		sc.MaxHeight(mxh)
	}
	applyPaddingProps(sc, p)
	_, padR, _, padL, _ := resolvePaddingValues(p)

	bounds := sc.LayoutBounds()
	prevViewport := m.viewport
	if bounds.W > 0 || bounds.H > 0 {
		nextVP := activeViewport{active: true}
		if bounds.H > 0 {
			overscanY := max(float32(240), bounds.H*0.5)
			nextTop := bounds.Y - overscanY
			nextBottom := bounds.Y + bounds.H + overscanY
			if prevViewport.active && !prevViewport.measuring && prevViewport.hasY {
				nextTop = max(nextTop, prevViewport.top)
				nextBottom = min(nextBottom, prevViewport.bottom)
			}
			nextVP.hasY = true
			nextVP.top = nextTop
			nextVP.bottom = nextBottom
		}
		if (isHorizontal || isBoth) && bounds.W > 0 {
			overscanX := max(float32(240), bounds.W*0.5)
			nextLeft := bounds.X - overscanX
			nextRight := bounds.X + bounds.W + overscanX
			if prevViewport.active && !prevViewport.measuring && prevViewport.hasX {
				nextLeft = max(nextLeft, prevViewport.left)
				nextRight = min(nextRight, prevViewport.right)
			}
			nextVP.hasX = true
			nextVP.left = nextLeft
			nextVP.right = nextRight
		} else if prevViewport.active && !prevViewport.measuring && prevViewport.hasX {
			nextVP.hasX = true
			nextVP.left = prevViewport.left
			nextVP.right = prevViewport.right
		}
		m.viewport = nextVP
	} else {
		m.viewport = activeViewport{active: true, measuring: true}
	}

	sc.Children(func() {
		defer func() { m.viewport = prevViewport }()
		switch {
		case isHorizontal:
			row := ui.Row(c).Gap(propSpacing(p, "gap"))
			if a, ok := mapAlign(propStr(p, "align")); ok {
				row.AlignItems(a)
			}
			if j, ok := mapJustify(propStr(p, "justify")); ok {
				row.Justify(j)
				if innerW := bounds.W - padL - padR; innerW > 0 {
					row.MinWidth(innerW)
				}
			}
			row.Children(func() {
				for i, child := range n.Children {
					m.renderNode(c, t, inst, child, fmt.Sprintf("%s-%d", key, i), natives)
				}
			})
		case isBoth:
			inner := ui.Column(c).Gap(propSpacing(p, "gap"))
			if a, ok := mapAlign(propStr(p, "align")); ok {
				inner.AlignItems(a)
			}
			if j, ok := mapJustify(propStr(p, "justify")); ok {
				inner.Justify(j)
			}
			inner.Children(func() {
				for i, child := range n.Children {
					m.renderNode(c, t, inst, child, fmt.Sprintf("%s-%d", key, i), natives)
				}
			})
		default:
			col := ui.Column(c).FillWidth().Gap(propSpacing(p, "gap"))
			if a, ok := mapAlign(propStr(p, "align")); ok {
				col.AlignItems(a)
			}
			if j, ok := mapJustify(propStr(p, "justify")); ok {
				col.Justify(j)
			}
			col.Children(func() {
				for i, child := range n.Children {
					m.renderNode(c, t, inst, child, fmt.Sprintf("%s-%d", key, i), natives)
				}
			})
		}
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
			maxX := max(float32(0), sb.State.MaxX)
			maxY := max(float32(0), sb.State.MaxY)
			curX := sb.State.X
			if curX < 0 {
				curX = 0
			}
			if curX > maxX {
				curX = maxX
			}
			curY := sb.State.Y
			if curY < 0 {
				curY = 0
			}
			if curY > maxY {
				curY = maxY
			}
			bucketX := int(math.Floor(float64(curX / step)))
			bucketY := int(math.Floor(float64(curY / step)))
			w := int(math.Round(float64(bounds.W)))
			vh := int(math.Round(float64(bounds.H)))
			maxXI := int(math.Round(float64(maxX)))
			maxYI := int(math.Round(float64(maxY)))
			overflowX := maxX > 1
			overflowY := maxY > 1
			atTopEdge := curY <= 0.5 && vpState.lastY > 0.5
			atBottomEdge := maxY > 0 && curY >= maxY-1 && vpState.lastY < maxY-1
			atLeftEdge := curX <= 0.5 && vpState.lastX > 0.5
			atRightEdge := maxX > 0 && curX >= maxX-1 && vpState.lastX < maxX-1
			if !vpState.emitted ||
				bucketY != vpState.scrollBucketY ||
				bucketX != vpState.scrollBucketX ||
				w != vpState.lastW ||
				vh != vpState.lastH ||
				maxXI != vpState.lastMaxX ||
				maxYI != vpState.lastMaxY ||
				overflowX != vpState.lastOverflowX ||
				overflowY != vpState.lastOverflowY ||
				atTopEdge || atBottomEdge || atLeftEdge || atRightEdge {
				vpState.emitted = true
				vpState.scrollBucketX = bucketX
				vpState.scrollBucketY = bucketY
				vpState.lastX = curX
				vpState.lastY = curY
				vpState.lastW = w
				vpState.lastH = vh
				vpState.lastMaxX = maxXI
				vpState.lastMaxY = maxYI
				vpState.lastOverflowX = overflowX
				vpState.lastOverflowY = overflowY
				m.dispatch(inst, vpHandler, map[string]any{
					"scrollTop":      curY,
					"scrollLeft":     curX,
					"viewportHeight": bounds.H,
					"viewportWidth":  bounds.W,
					"contentWidth":   bounds.W + maxX,
					"contentHeight":  bounds.H + maxY,
					"maxScroll":      maxY,
					"maxScrollX":     maxX,
					"maxScrollY":     maxY,
					"overflowX":      overflowX,
					"overflowY":      overflowY,
				})
			}
		}
	}

	if (isVertical || isBoth) && eventID(n, "reachBottom", "ReachBottom") != "" {
		reachHandler := eventID(n, "reachBottom", "ReachBottom")
		if sb.State.MaxY > 0 && sb.State.Y >= sb.State.MaxY-24 {
			lastMax := ui.Local(sc, "reach-max", func() float32 { return -1 })
			if *lastMax != sb.State.MaxY {
				*lastMax = sb.State.MaxY
				m.dispatch(inst, reachHandler, nil)
			}
		}
	}
	if (isHorizontal || isBoth) && eventID(n, "reachEnd", "ReachEnd") != "" {
		reachEnd := eventID(n, "reachEnd", "ReachEnd")
		if sb.State.MaxX > 0 && sb.State.X >= sb.State.MaxX-24 {
			lastMaxX := ui.Local(sc, "reach-max-x", func() float32 { return -1 })
			if *lastMaxX != sb.State.MaxX {
				*lastMaxX = sb.State.MaxX
				m.dispatch(inst, reachEnd, nil)
			}
		}
	}

	m.reportElementLayout(c, sc, inst, n.Events)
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
	autoResize := propBool(p, "autoResize")
	if autoResize {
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
		NoResize:    autoResize,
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
