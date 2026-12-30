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

type boxAppearance struct {
	borderWidth    float32
	hasBorderSides bool
	borderLeft     float32
	borderRight    float32
	opacity        float32
	hasOpacity     bool
}

func applyBoxAppearance(el ui.Element, t *theme.Theme, p map[string]any) boxAppearance {
	surfaceBorder := t.PanelBorder

	switch propStr(p, "surface") {
	case "glass":
		el.Background(t.Pick(theme.White.Alpha(0.68), theme.Brand900.Alpha(0.72)))
		surfaceBorder = t.Pick(theme.Brand300.Alpha(0.65), theme.White.Alpha(0.18))
	case "glass-card":
		el.Background(t.Pick(theme.White.Alpha(0.42), theme.Brand800.Alpha(0.48)))
		surfaceBorder = t.Pick(theme.Brand200.Alpha(0.55), theme.White.Alpha(0.14))
	case "panel":
		bg, border := t.GlassPanel(t.PanelBg, t.PanelBorder)
		el.Background(bg)
		surfaceBorder = border
	case "card":
		bg, border := t.GlassCard(t.CardBg, t.CardBorder)
		el.Background(bg)
		surfaceBorder = border
	case "chip":
		el.Background(t.ChipBg)
		surfaceBorder = t.Divider
	case "subtle":
		el.Background(t.Pick(theme.Brand150.Alpha(0.55), theme.White.Alpha(0.05)))
		surfaceBorder = t.Divider.Alpha(0.5)
	}

	if bg, ok := resolveColor(t, p["background"]); ok {
		el.Background(bg)
	}
	if grad, ok := resolveGradient(t, p["gradient"]); ok {
		el.LinearGradient(grad)
	}

	borderWidth := resolveBorderWidth(p["border"], t.HL)
	hasSides := false
	width := func(key string) float32 {
		if v, ok := p[key]; ok {
			hasSides = true
			return resolveBorderWidth(v, t.HL)
		}
		return borderWidth
	}
	bt, br, bb, bl := width("borderTop"), width("borderRight"), width("borderBottom"), width("borderLeft")
	if hasSides || borderWidth > 0 {
		bc := surfaceBorder
		if hasSides && borderWidth == 0 {
			bc = t.Divider.Alpha(0.5)
		}
		if col, ok := resolveColor(t, p["borderColor"]); ok {
			bc = col
		}
		el.BorderWidth(bt, br, bb, bl).BorderColor(bc)
		switch p["borderStyle"] {
		case "solid":
			el.BorderStyle(ui.BorderSolid)
		case "dashed":
			el.BorderStyle(ui.BorderDashed)
		}
	}

	if x, y, blur, spread, col, ok := resolveShadow(t, p["shadow"]); ok {
		el.Shadow(x, y, blur, spread, col)
	}

	baseOp := float32(1)
	_, hasOp := p["opacity"]
	if hasOp {
		baseOp = min(1, max(0, propFloat(p, "opacity")))
	}

	overflow := propStr(p, "overflow")
	if tl, tr, br, bl := resolveRadii(p); max(tl, tr, br, bl) > 0 {
		el.Radius(tl, tr, br, bl)
		if overflow == "" && propBoolDefault(p, "clip", true) {
			el.Clip()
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

	return boxAppearance{
		borderWidth:    borderWidth,
		hasBorderSides: hasSides,
		borderLeft:     bl,
		borderRight:    br,
		opacity:        baseOp,
		hasOpacity:     hasOp,
	}
}

func (m *Manager) applyLayoutPropsWithHover(c *ui.Context, el ui.Element, t *theme.Theme, p map[string]any, events map[string]string, inst *Instance, parentHovered bool) {
	if gap := propSpacing(p, "gap"); gap > 0 {
		el.Gap(gap)
	}
	if _, ok := p["gapX"]; ok {
		el.GapX(propSpacing(p, "gapX"))
	}
	if _, ok := p["gapY"]; ok {
		el.GapY(propSpacing(p, "gapY"))
	}
	applyPaddingProps(el, p)
	applyFlexItemProps(el, p)

	disabled := propBool(p, "disabled")
	app := applyBoxAppearance(el, t, p)
	if w := resolveBorderWidth(p["dividers"], t.HL); w > 0 {
		col, ok := resolveColor(t, p["dividerColor"])
		if !ok {
			col = t.Divider
		}
		el.Dividers(w, col)
	}

	baseRot := float32(0)
	if deg := propFloat(p, "rotate"); deg != 0 && deg >= -360 && deg <= 360 {
		baseRot = deg
	}

	applyPositionProps(el, p)
	applyChildExit(el, p)
	applyVisibilityProps(el, p)
	applySnapItemProps(el, p)
	if _, ok := p["zIndex"]; ok {
		el.ZIndex(int(propFloat(p, "zIndex")))
	}
	if propStr(p, "pointerEvents") == "none" {
		el.PassThrough()
	}

	if a, ok := mapAlign(propStr(p, "align")); ok {
		el.AlignItems(a)
	}
	if v := propStr(p, "alignContent"); v == "stretch" {
		el.AlignContent(ui.Stretch)
	} else if a, ok := mapJustify(v); ok {
		el.AlignContent(a)
	}
	if j, ok := mapJustify(propStr(p, "justify")); ok {
		el.Justify(j)
	}
	if propBool(p, "reverse") {
		el.Reverse()
	}
	switch p["wrap"] {
	case true:
		el.Wrap()
	case "reverse":
		el.WrapReverse()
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
	fileDragActive, itemDragActive := m.applyDragDrop(el, p, events, inst, disabled)
	sx, sy, hasScale, tx, ty, txPct, tyPct, hasTx, hasTy, ox, oy, hasOrigin := parseStaticTransform(p)
	m.applyHoverEffects(el, t, p, events, inst, disabled, parentHovered, hoverBaseState{
		borderWidth:    app.borderWidth,
		hasBorderSides: app.hasBorderSides,
		opacity:        app.opacity,
		hasOpacity:     app.hasOpacity,
		rotate:         baseRot,
		scaleX:         sx,
		scaleY:         sy,
		hasScale:       hasScale,
		translateX:     tx,
		translateY:     ty,
		txPercent:      txPct,
		tyPercent:      tyPct,
		hasTranslate:   hasTx || hasTy,
		originX:        ox,
		originY:        oy,
		hasOrigin:      hasOrigin,
		fileDragActive: fileDragActive,
		itemDragActive: itemDragActive,
	})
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

func applyFlexItemProps(el ui.Element, p map[string]any) {
	applySizeProps(el, p)
	applyMarginProps(el, p)
	if a, ok := mapAlign(propStr(p, "alignSelf")); ok {
		el.AlignSelf(a)
	}
	applyGridItemProps(el, p)
}

func applySizeProps(el ui.Element, p map[string]any) {
	if p == nil {
		return
	}
	setLength := func(key string, pixels, percent func(float32) ui.Element) {
		raw := p[key]
		if raw == nil {
			return
		}
		if v, ok := numberValue(raw); ok && v >= 0 {
			pixels(v)
		} else if pct, ok := propPercent(p, key); ok {
			percent(pct)
		}
	}
	if p["width"] == "full" {
		el.FillWidth()
	} else {
		setLength("width", el.Width, el.WidthPercent)
	}
	if p["height"] == "full" {
		el.FillHeight()
	} else {
		setLength("height", el.Height, el.HeightPercent)
	}
	if ar := propFloat(p, "aspectRatio"); ar > 0 {
		el.AspectRatio(ar)
	}
	if g := propFloat(p, "grow"); g > 0 {
		el.Grow(g)
	}
	if shrink, ok := numberValue(p["shrink"]); ok {
		el.Shrink(shrink)
	}
	setLength("basis", el.Basis, el.BasisPercent)
	setLength("minWidth", el.MinWidth, el.MinWidthPercent)
	setLength("maxWidth", el.MaxWidth, el.MaxWidthPercent)
	setLength("minHeight", el.MinHeight, el.MinHeightPercent)
	setLength("maxHeight", el.MaxHeight, el.MaxHeightPercent)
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
	hasMargin := false
	margin := func(key string, fallback float32) float32 {
		v, ok := p[key]
		if !ok {
			return fallback
		}
		hasMargin = true
		if v == "auto" {
			return ui.Auto
		}
		return propSpacing(p, key)
	}
	base := margin("margin", 0)
	x, y := margin("marginX", base), margin("marginY", base)
	if propBool(p, "centerX") {
		x = ui.Auto
		hasMargin = true
	}
	mt, mr := margin("marginTop", y), margin("marginRight", x)
	mb, ml := margin("marginBottom", y), margin("marginLeft", x)
	if hasMargin {
		el.Margin(mt, mr, mb, ml)
	}
}
