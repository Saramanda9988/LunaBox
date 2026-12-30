package pluginui

import (
	"fmt"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/theme"
)

type splitState struct {
	size        float32
	lastProp    float32
	hasLastProp bool
	initialized bool
	isPercent   bool
}

func splitSize(p map[string]any, name string) (float32, bool) {
	if pct, ok := propPercent(p, name); ok {
		return min(pct, 100), true
	}
	return max(propFloat(p, name), 0), false
}

func (m *Manager) getSplitState(inst *Instance, key string, p map[string]any) *splitState {
	if inst.Splits == nil {
		inst.Splits = make(map[string]*splitState)
	}
	st := inst.Splits[key]
	if st == nil {
		st = &splitState{}
		inst.Splits[key] = st
	}
	// 只有插件更换数值或单位时才覆盖本地拖动结果。
	if p["size"] != nil {
		size, percent := splitSize(p, "size")
		if !st.hasLastProp || st.lastProp != size || st.isPercent != percent {
			st.size, st.isPercent = size, percent
			st.lastProp, st.hasLastProp = size, true
		}
	} else if !st.initialized {
		if p["defaultSize"] != nil {
			st.size, st.isPercent = splitSize(p, "defaultSize")
		} else if _, percent := propPercent(p, "resetSize"); percent {
			st.size, st.isPercent = 50, true
		} else {
			st.size = 240
		}
	} else {
		st.hasLastProp = false
	}
	st.initialized = true
	return st
}

// SplitReset 使用分隔条当前的单位，混用单位时按照两个窗格的可用空间换算。
func splitResetSize(el ui.Element, p map[string]any, percent, vertical bool, gap, hairline float32) float32 {
	reset, resetPercent := splitSize(p, "resetSize")
	if resetPercent == percent {
		return reset
	}
	b := el.LayoutBounds()
	top, right, bottom, left, _ := resolvePaddingValues(p)
	room := b.W - left - right - gap
	if vertical {
		room = b.H - top - bottom - gap
	}
	baseBorder := resolveBorderWidth(p["border"], hairline)
	side := func(key string) float32 {
		if v, ok := p[key]; ok {
			return resolveBorderWidth(v, hairline)
		}
		return baseBorder
	}
	if vertical {
		room -= side("borderTop") + side("borderBottom")
	} else {
		room -= side("borderLeft") + side("borderRight")
	}
	if room <= 0 {
		return 0
	}
	if resetPercent {
		return reset * room / 100
	}
	return reset * 100 / room
}

func (m *Manager) renderSplit(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots, parentHovered bool) ui.Element {
	p := n.Props
	st := m.getSplitState(inst, key, p)
	vertical := propStr(p, "direction") == "vertical"
	split := ui.Split
	switch {
	case vertical && st.isPercent:
		split = ui.SplitVerticalPercent
	case vertical:
		split = ui.SplitVertical
	case st.isPercent:
		split = ui.SplitPercent
	}

	pane := func(i int) func() {
		return func() {
			if i < len(n.Children) {
				m.renderNode(c, t, inst, n.Children[i], fmt.Sprintf("%s-%d", key, i), natives)
			}
		}
	}
	el := split(c.Key(key), &st.size, pane(0), pane(1))
	m.applyLayoutPropsWithHover(c, el, t, p, n.Events, inst, parentHovered)
	if propBool(p, "second") {
		el.SplitSecond()
	}
	limits := ui.SplitLimits{
		FirstMin: propFloat(p, "minFirst"), FirstMax: propFloat(p, "maxFirst"),
		SecondMin: propFloat(p, "minSecond"), SecondMax: propFloat(p, "maxSecond"),
	}
	if limits != (ui.SplitLimits{}) {
		el.SplitLimits(limits)
	}
	gap := float32(1)
	if p["dividerGap"] != nil {
		gap = max(propFloat(p, "dividerGap"), 0)
		el.SplitGap(gap)
	}
	if p["resetSize"] != nil {
		el.SplitReset(splitResetSize(el, p, st.isPercent, vertical, gap, t.HL))
	}
	if el.Changed() {
		m.dispatch(inst, eventID(n, "resize"), st.size)
	}
	return el
}

type popoverState struct {
	open           bool
	lastControlled *bool
	initialized    bool
}

func (m *Manager) getPopoverState(inst *Instance, key string, p map[string]any) *popoverState {
	if inst.Popovers == nil {
		inst.Popovers = make(map[string]*popoverState)
	}
	st := inst.Popovers[key]
	if st == nil {
		st = &popoverState{}
		inst.Popovers[key] = st
	}
	if open, controlled := p["open"].(bool); controlled {
		// 关闭后等待插件更新属性，避免旧树在下一帧重新打开面板。
		if st.lastControlled == nil || *st.lastControlled != open {
			st.open = open
			st.lastControlled = &open
		}
	} else {
		st.lastControlled = nil
		if !st.initialized {
			st.open = propBool(p, "defaultOpen")
		}
	}
	st.initialized = true
	return st
}

func attachPopover(panel, anchor ui.Element, placement string, offset float32) {
	switch placement {
	case "bottom":
		components.AttachPopover(panel, anchor, ui.AnchorBottom, ui.AnchorTop, offset)
	case "bottom-end":
		components.AttachPopover(panel, anchor, ui.AnchorBottomEnd, ui.AnchorTopEnd, offset)
	case "top-start":
		components.AttachPopover(panel, anchor, ui.AnchorTopStart, ui.AnchorBottomStart, 0, 0, offset)
	case "top":
		components.AttachPopover(panel, anchor, ui.AnchorTop, ui.AnchorBottom, 0, 0, offset)
	case "top-end":
		components.AttachPopover(panel, anchor, ui.AnchorTopEnd, ui.AnchorBottomEnd, 0, 0, offset)
	case "left":
		components.AttachPopover(panel, anchor, ui.AnchorLeft, ui.AnchorRight, 0, offset)
	case "right":
		components.AttachPopover(panel, anchor, ui.AnchorRight, ui.AnchorLeft, 0, 0, 0, offset)
	default:
		components.AttachPopover(panel, anchor, ui.AnchorBottomStart, ui.AnchorTopStart, offset)
	}
}

func (m *Manager) renderPopover(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots, parentHovered bool) ui.Element {
	if len(n.Children) == 0 {
		return ui.Element{}
	}
	anchor := m.renderNodeWithHover(c, t, inst, n.Children[0], key+"-0", natives, parentHovered)
	if !anchor.Valid() {
		return anchor
	}
	p := n.Props
	st := m.getPopoverState(inst, key, p)
	notify := func() {
		m.dispatch(inst, eventID(n, "openChange"), st.open)
		if !st.open {
			m.dispatch(inst, eventID(n, "close"), nil)
		}
	}
	if st.lastControlled == nil && !propBool(n.Children[0].Props, "disabled") && anchor.Clicked() {
		st.open = !st.open
		notify()
	}
	if !st.open {
		return anchor
	}
	pop := ui.PopoverBase(c.Key(key+"-pop"), anchor, &st.open, func(panel ui.Element) {
		t.WithoutGlass(func() {
			style := map[string]any{
				"surface": "panel", "radius": "md", "padding": "md", "shadow": "md", "border": true,
			}
			for _, name := range []string{"surface", "radius", "padding", "width", "minWidth", "maxWidth", "maxHeight"} {
				if p[name] != nil {
					style[name] = p[name]
				}
			}
			m.applyLayoutProps(c, panel, t, style, nil, inst)
			offset := float32(6)
			if p["offset"] != nil {
				offset = propFloat(p, "offset")
			}
			attachPopover(panel, anchor, propStr(p, "placement"), offset)
			for i, child := range n.Children[1:] {
				m.renderNode(c, t, inst, child, fmt.Sprintf("%s-%d", key, i+1), natives)
			}
		})
	})
	if pop.Dismissed() {
		notify()
	}
	return anchor
}
