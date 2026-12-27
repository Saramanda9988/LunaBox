package pluginui

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/theme"
)

type panDragState struct {
	active bool
	lastX  float32
	lastY  float32
}

type layoutReportState struct {
	emitted    bool
	askedFrame bool
	lastW      int
	lastH      int
}

func (m *Manager) hasOpenDescendantMenu(inst *Instance, n *plugin.UINode, fallbackKey string) bool {
	if n == nil || len(inst.Menus) == 0 {
		return false
	}
	key := n.Key
	if key == "" {
		key = fallbackKey
	}
	if n.Type == "DropdownMenu" {
		if open, ok := inst.Menus[key]; ok && open != nil && *open {
			return true
		}
	}
	for i, child := range n.Children {
		if m.hasOpenDescendantMenu(inst, child, fmt.Sprintf("%s-%d", key, i)) {
			return true
		}
	}
	return false
}

func (m *Manager) renderContainerChildren(c *ui.Context, t *theme.Theme, inst *Instance, el ui.Element, n *plugin.UINode, key string, natives NativeSlots) {
	// 快捷键只在当前容器具有焦点时处理，按住按键时忽略系统重复事件。
	if !propBool(n.Props, "disabled") {
		if propBool(n.Props, "autoFocus") {
			el.Focusable().AutoFocus(ui.FocusOptions{PreventScroll: true})
		}
		if id := n.Events["enter"]; id != "" && el.Focusable().Shortcut(0, ui.KeyEnter) && !c.ShortcutRepeated() {
			m.dispatch(inst, id, nil)
		}
		if id := n.Events["escape"]; id != "" && el.Shortcut(0, ui.KeyEscape) && !c.ShortcutRepeated() {
			m.dispatch(inst, id, nil)
		}
	}
	hasHoverVisibility := false
	needsParentHover := false
	for _, child := range n.Children {
		if child == nil {
			continue
		}
		if propBool(child.Props, "showOnHover") || propBool(child.Props, "hideOnHover") {
			hasHoverVisibility = true
			needsParentHover = true
		} else if childNeedsParentHover(child) {
			needsParentHover = true
		}
	}
	parentHovered := false
	hoverReveal := false
	if needsParentHover && !propBool(n.Props, "disabled") {
		parentHovered = el.Hovered()
		if hasHoverVisibility {
			hoverReveal = parentHovered || m.hasOpenDescendantMenu(inst, n, key)
		}
	}
	for i, child := range n.Children {
		if child != nil && hasHoverVisibility {
			if propBool(child.Props, "showOnHover") && !hoverReveal {
				continue
			}
			if propBool(child.Props, "hideOnHover") && hoverReveal {
				continue
			}
		}
		m.renderNodeWithHover(c, t, inst, child, fmt.Sprintf("%s-%d", key, i), natives, parentHovered)
	}
}

func (m *Manager) applyLayoutProps(c *ui.Context, el ui.Element, t *theme.Theme, p map[string]any, events map[string]string, inst *Instance) {
	m.applyLayoutPropsWithHover(c, el, t, p, events, inst, false)
}

func (m *Manager) applyLayoutPropsWithHover(c *ui.Context, el ui.Element, t *theme.Theme, p map[string]any, events map[string]string, inst *Instance, parentHovered bool) {
	if gap := propSpacing(p, "gap"); gap > 0 {
		el.Gap(gap)
	}
	applyPaddingProps(el, p)
	applyMarginProps(el, p)

	disabled := propBool(p, "disabled")
	borderWidth := propBorderWidth(p, t.HL)
	customBorderCol, hasCustomBorderCol := resolveColor(t, p["borderColor"])
	var surfaceBorder ui.Color
	hasSurfaceBorder := false

	switch propStr(p, "surface") {
	case "glass":
		el.Background(t.Pick(theme.White.Alpha(0.68), theme.Brand900.Alpha(0.72)))
		surfaceBorder = t.Pick(theme.Brand300.Alpha(0.65), theme.White.Alpha(0.18))
		hasSurfaceBorder = true
	case "glass-card":
		el.Background(t.Pick(theme.White.Alpha(0.42), theme.Brand800.Alpha(0.48)))
		surfaceBorder = t.Pick(theme.Brand200.Alpha(0.55), theme.White.Alpha(0.14))
		hasSurfaceBorder = true
	case "panel":
		bg, border := t.GlassPanel(t.PanelBg, t.PanelBorder)
		el.Background(bg)
		surfaceBorder = border
		hasSurfaceBorder = true
	case "card":
		bg, border := t.GlassCard(t.CardBg, t.CardBorder)
		el.Background(bg)
		surfaceBorder = border
		hasSurfaceBorder = true
	case "chip":
		el.Background(t.ChipBg)
		surfaceBorder = t.Divider
		hasSurfaceBorder = true
	case "subtle":
		el.Background(t.Pick(theme.Brand150.Alpha(0.55), theme.White.Alpha(0.05)))
		surfaceBorder = t.Divider.Alpha(0.5)
		hasSurfaceBorder = true
	}

	if bg, ok := resolveColor(t, p["background"]); ok {
		el.Background(bg)
	}
	if grad, ok := resolveGradient(t, p["gradient"]); ok {
		el.LinearGradient(grad)
	}

	if borderWidth > 0 {
		bc := t.PanelBorder
		if hasSurfaceBorder {
			bc = surfaceBorder
		}
		if hasCustomBorderCol {
			bc = customBorderCol
		}
		el.Border(borderWidth, bc)
	}
	if propBool(p, "borderBottom") {
		bc := t.Divider.Alpha(0.5)
		if hasCustomBorderCol {
			bc = customBorderCol
		}
		el.BorderWidth(0, 0, t.HL, 0).BorderColor(bc)
	}
	if propBool(p, "borderLeft") {
		bc := t.Divider.Alpha(0.5)
		if hasCustomBorderCol {
			bc = customBorderCol
		}
		el.BorderWidth(0, 0, 0, t.HL).BorderColor(bc)
	}

	if x, y, blur, spread, col, ok := resolveShadow(t, p["shadow"]); ok {
		el.Shadow(x, y, blur, spread, col)
	}

	baseOp := float32(1)
	_, hasOp := p["opacity"]
	if hasOp {
		baseOp = propFloat(p, "opacity")
		if baseOp < 0 {
			baseOp = 0
		} else if baseOp > 1 {
			baseOp = 1
		}
	}
	baseRot := float32(0)
	if deg := propFloat(p, "rotate"); deg != 0 && deg >= -360 && deg <= 360 {
		baseRot = deg
	}

	overflow := propStr(p, "overflow")
	if rad := propRadius(p, "radius"); rad > 0 {
		el.Radius(rad)
		if overflow == "" {
			if clipVal, hasClip := p["clip"]; !hasClip || clipVal != false {
				el.Clip()
			}
		}
	}
	switch overflow {
	case "hidden", "clip":
		el.Clip()
	case "clip-x":
		el.ClipX()
	case "clip-y":
		el.ClipY()
	case "visible":
		// 显式关闭裁剪（含 radius 默认裁剪）
	default:
		if propBool(p, "clip") {
			el.Clip()
		}
	}

	if propStr(p, "position") == "absolute" {
		el.Absolute()
	}
	if _, hasInset := p["inset"]; hasInset {
		v := propFloat(p, "inset")
		el.Top(v).Right(v).Bottom(v).Left(v)
	}
	if _, ok := p["top"]; ok {
		el.Top(propFloat(p, "top"))
	}
	if _, ok := p["right"]; ok {
		el.Right(propFloat(p, "right"))
	}
	if _, ok := p["bottom"]; ok {
		el.Bottom(propFloat(p, "bottom"))
	}
	if _, ok := p["left"]; ok {
		el.Left(propFloat(p, "left"))
	}
	if _, ok := p["zIndex"]; ok {
		el.ZIndex(int(propFloat(p, "zIndex")))
	}
	if propStr(p, "pointerEvents") == "none" {
		el.PassThrough()
	}

	if a, ok := mapAlign(propStr(p, "align")); ok {
		el.AlignItems(a)
	}
	if a, ok := mapAlign(propStr(p, "alignSelf")); ok {
		el.AlignSelf(a)
	}
	if j, ok := mapJustify(propStr(p, "justify")); ok {
		el.Justify(j)
	}
	applySizeProps(el, p)
	if propBool(p, "wrap") {
		el.Wrap()
	}
	if propBool(p, "dragWindow") {
		el.DragWindow()
	}
	if lbl := propStr(p, "label"); lbl != "" {
		el.Label(lbl)
	}
	if cur, ok := mapCursor(propStr(p, "cursor")); ok {
		el.Cursor(cur)
	}
	if pressID := events["press"]; pressID != "" && !disabled {
		if _, hasCur := mapCursor(propStr(p, "cursor")); !hasCur {
			el.Cursor(ui.CursorPointer)
		}
		el.OnClick(func() { m.dispatch(inst, pressID, nil) })
	}
	m.applyHoverEffects(el, t, p, events, inst, disabled, parentHovered, hoverBaseState{
		borderWidth: borderWidth,
		opacity:     baseOp,
		hasOpacity:  hasOp,
		rotate:      baseRot,
	})
	if ctxID := events["contextMenu"]; ctxID != "" && !disabled && el.RightClicked() {
		m.dispatch(inst, ctxID, nil)
	}
	wheelID := events["wheel"]
	panID := events["pan"]
	if !disabled && (wheelID != "" || panID != "") {
		var panState *panDragState
		if panID != "" {
			panState = ui.Local(el, "pan-state", func() panDragState { return panDragState{} })
			if panState.active {
				el.Cursor(ui.CursorGrabbing)
			} else {
				el.Cursor(ui.CursorGrab)
			}
		}
		el.HandleInput(func(ev ui.InputEvent) bool {
			if wheelID != "" {
				switch ev.Kind {
				case ui.InputScroll:
					if ev.DX != 0 || ev.DY != 0 {
						m.dispatch(inst, wheelID, map[string]any{
							"dx":      ev.DX,
							"dy":      ev.DY,
							"precise": ev.Precise,
						})
						return true
					}
				case ui.InputZoom:
					if ev.Scale != 0 {
						m.dispatch(inst, wheelID, map[string]any{
							"dx":    float32(0),
							"dy":    float32(0),
							"scale": ev.Scale,
						})
						return true
					}
				}
			}
			if panState != nil {
				switch ev.Kind {
				case ui.InputPointerDown:
					if ev.Button == 0 {
						panState.active = true
						panState.lastX = ev.X
						panState.lastY = ev.Y
						return true
					}
				case ui.InputPointerMove:
					if panState.active {
						dx := ev.X - panState.lastX
						dy := ev.Y - panState.lastY
						if dx != 0 || dy != 0 {
							panState.lastX = ev.X
							panState.lastY = ev.Y
							m.dispatch(inst, panID, map[string]any{"dx": dx, "dy": dy})
						}
						return true
					}
				case ui.InputPointerUp:
					if panState.active {
						panState.active = false
						return true
					}
				}
			}
			return false
		})
	}
	m.reportElementLayout(c, el, inst, events)
}

// reportElementLayout 在元素变换前布局盒（LayoutBounds）首次测量完成或整数宽高变化时触发 onLayout。
// 忽略仅由滚动引起的 x/y 位移与悬停视觉变换，避免逐帧派发事件。
func (m *Manager) reportElementLayout(c *ui.Context, el ui.Element, inst *Instance, events map[string]string) {
	if len(events) == 0 {
		return
	}
	layoutID := events["layout"]
	if layoutID == "" {
		layoutID = events["Layout"]
	}
	if layoutID == "" {
		return
	}
	st := ui.Local(el, "layout-state", func() layoutReportState { return layoutReportState{} })
	lb := el.LayoutBounds()
	if lb.W <= 0 && lb.H <= 0 {
		if !st.emitted && !st.askedFrame && c != nil {
			st.askedFrame = true
			c.Invalidate()
		}
		return
	}
	w := int(math.Round(float64(lb.W)))
	h := int(math.Round(float64(lb.H)))
	if !st.emitted || w != st.lastW || h != st.lastH {
		st.emitted = true
		st.lastW = w
		st.lastH = h
		m.dispatch(inst, layoutID, map[string]any{
			"x":      lb.X,
			"y":      lb.Y,
			"width":  lb.W,
			"height": lb.H,
		})
	}
}

func applySizeProps(el ui.Element, p map[string]any) {
	if p == nil {
		return
	}
	if w := propFloat(p, "width"); w > 0 {
		el.Width(w)
	} else if propStr(p, "width") == "full" {
		el.FillWidth()
	} else if pct, ok := propPercent(p, "width"); ok && pct > 0 {
		el.WidthPercent(pct)
	}
	if h := propFloat(p, "height"); h > 0 {
		el.Height(h)
	} else if propStr(p, "height") == "full" {
		el.FillHeight()
	} else if pct, ok := propPercent(p, "height"); ok && pct > 0 {
		el.HeightPercent(pct)
	}
	if ar := propFloat(p, "aspectRatio"); ar > 0 {
		el.AspectRatio(ar)
	}
	if g := propFloat(p, "grow"); g > 0 {
		el.Grow(g)
	}
	if _, hasShrink := p["shrink"]; hasShrink {
		el.Shrink(propFloat(p, "shrink"))
	}
	if _, hasBasis := p["basis"]; hasBasis {
		el.Basis(propFloat(p, "basis"))
	}
	if pct, ok := propPercent(p, "minWidth"); ok {
		el.MinWidthPercent(pct)
	} else if mw := propFloat(p, "minWidth"); mw > 0 || p["minWidth"] != nil {
		el.MinWidth(mw)
	}
	if pct, ok := propPercent(p, "maxWidth"); ok && pct > 0 {
		el.MaxWidthPercent(pct)
	} else if mxw := propFloat(p, "maxWidth"); mxw > 0 {
		el.MaxWidth(mxw)
	}
	if pct, ok := propPercent(p, "minHeight"); ok {
		el.MinHeightPercent(pct)
	} else if mh := propFloat(p, "minHeight"); mh > 0 || p["minHeight"] != nil {
		el.MinHeight(mh)
	}
	if pct, ok := propPercent(p, "maxHeight"); ok && pct > 0 {
		el.MaxHeightPercent(pct)
	} else if mxh := propFloat(p, "maxHeight"); mxh > 0 {
		el.MaxHeight(mxh)
	}
}

func applyPaddingProps(el ui.Element, p map[string]any) {
	if pt, pr, pb, pl, ok := resolvePaddingValues(p); ok {
		el.Padding(pt, pr, pb, pl)
	}
}

func applyMarginProps(el ui.Element, p map[string]any) {
	if p == nil {
		return
	}
	centerX := propBool(p, "centerX") || propStr(p, "marginX") == "auto"
	_, hasM := p["margin"]
	_, hasMX := p["marginX"]
	_, hasMY := p["marginY"]
	_, hasMT := p["marginTop"]
	_, hasMR := p["marginRight"]
	_, hasMB := p["marginBottom"]
	_, hasML := p["marginLeft"]
	if !centerX && !hasM && !hasMX && !hasMY && !hasMT && !hasMR && !hasMB && !hasML {
		return
	}
	base := propSpacing(p, "margin")
	mx := propSpacing(p, "marginX")
	my := propSpacing(p, "marginY")
	if !hasMX {
		mx = base
	}
	if !hasMY {
		my = base
	}
	mt, mr, mb, ml := my, mx, my, mx
	if hasMT {
		mt = propSpacing(p, "marginTop")
	}
	if hasMR {
		mr = propSpacing(p, "marginRight")
	}
	if hasMB {
		mb = propSpacing(p, "marginBottom")
	}
	if hasML {
		ml = propSpacing(p, "marginLeft")
	}
	if centerX {
		mr = ui.Auto
		ml = ui.Auto
	}
	el.Margin(mt, mr, mb, ml)
}
