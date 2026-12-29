package pluginui

import (
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/theme"
)

type hoverBaseState struct {
	borderWidth    float32
	hasBorderSides bool
	opacity        float32
	hasOpacity     bool
	rotate         float32
}

func childNeedsParentHover(n *plugin.UINode) bool {
	if n == nil || n.Props == nil {
		return false
	}
	return propBool(n.Props, "showOnHover") ||
		propBool(n.Props, "hideOnHover") ||
		n.Props["groupHover"] != nil ||
		n.Props["groupHoverColor"] != nil ||
		n.Props["groupHoverTone"] != nil
}

func hoverStyleMap(p map[string]any, key string) map[string]any {
	if p == nil {
		return nil
	}
	mp, _ := p[key].(map[string]any)
	return mp
}

func hasSelfHoverSpec(p map[string]any, events map[string]string) bool {
	if events != nil && events["hoverChange"] != "" {
		return true
	}
	if p == nil {
		return false
	}
	return p["hover"] != nil || p["hoverBackground"] != nil || p["hoverBorderColor"] != nil
}

func hoverSpecDuration(specs ...map[string]any) time.Duration {
	const defaultDur = 150 * time.Millisecond
	for i := len(specs) - 1; i >= 0; i-- {
		s := specs[i]
		if s == nil {
			continue
		}
		if raw, ok := s["duration"]; ok {
			switch v := raw.(type) {
			case float64:
				if v <= 0 {
					return 0
				}
				return time.Duration(v * float64(time.Millisecond))
			case int:
				if v <= 0 {
					return 0
				}
				return time.Duration(v) * time.Millisecond
			}
		}
	}
	return defaultDur
}

func (m *Manager) notifyHoverChange(el ui.Element, inst *Instance, handlerID string, hovered bool) {
	if handlerID == "" {
		return
	}
	wasHovered := ui.Local(el, "hover-was", func() bool { return false })
	if hovered != *wasHovered {
		*wasHovered = hovered
		m.dispatch(inst, handlerID, hovered)
	}
}

// applyHoverEffects 将插件声明的 hover / groupHover / hoverBackground / hoverBorderColor / onHoverChange
// 直接映射到 MyGo 原生 el.Hovered()、Transition 与 AnimateWith，避免逐帧往返 JS。
func (m *Manager) applyHoverEffects(
	el ui.Element,
	t *theme.Theme,
	p map[string]any,
	events map[string]string,
	inst *Instance,
	disabled bool,
	parentHovered bool,
	base hoverBaseState,
) {
	hoverMap := hoverStyleMap(p, "hover")
	groupHoverMap := hoverStyleMap(p, "groupHover")
	hoverBg, hasHoverBg := resolveColor(t, p["hoverBackground"])
	hoverBorderCol, hasHoverBorderCol := resolveColor(t, p["hoverBorderColor"])
	hoverChangeID := ""
	if events != nil {
		hoverChangeID = events["hoverChange"]
	}

	needsSelf := hoverMap != nil || hasHoverBg || hasHoverBorderCol || hoverChangeID != ""
	selfHovered := false
	if !disabled && needsSelf {
		selfHovered = el.Hovered()
	}
	if hoverChangeID != "" {
		m.notifyHoverChange(el, inst, hoverChangeID, selfHovered)
	}

	if hoverMap == nil && groupHoverMap == nil && !hasHoverBg && !hasHoverBorderCol {
		if base.hasOpacity && base.opacity < 1 {
			el.Opacity(base.opacity)
		}
		if base.rotate != 0 {
			el.Rotate(base.rotate)
		}
		return
	}

	specHas := func(k string) bool {
		return (hoverMap != nil && hoverMap[k] != nil) || (groupHoverMap != nil && groupHoverMap[k] != nil)
	}

	hasColorHover := hasHoverBg || hasHoverBorderCol || specHas("background") || specHas("borderColor") || specHas("border")
	hasShadowHover := specHas("shadow")
	hasOpacityHover := specHas("opacity")
	hasScaleHover := specHas("scale")
	hasTranslateHover := specHas("translateX") || specHas("translateY")
	hasRotateHover := specHas("rotate")

	dur := hoverSpecDuration(groupHoverMap, hoverMap)
	if dur > 0 && (hasColorHover || hasShadowHover) {
		el.Transition(ui.ElementTransition{
			Duration: dur,
			Colors:   hasColorHover,
			Shadows:  hasShadowHover,
		})
	}

	groupActive := !disabled && parentHovered && groupHoverMap != nil
	selfActive := !disabled && selfHovered

	// 汇总当前激活的悬停覆盖层：先应用 groupHover，再由自身 hover 覆盖。
	activeSpecs := make([]map[string]any, 0, 2)
	if groupActive {
		activeSpecs = append(activeSpecs, groupHoverMap)
	}
	if selfActive && hoverMap != nil {
		activeSpecs = append(activeSpecs, hoverMap)
	}

	if selfActive && hasHoverBg {
		el.Background(hoverBg)
	}
	for _, s := range activeSpecs {
		if bg, ok := resolveColor(t, s["background"]); ok {
			el.Background(bg)
		}
		if grad, ok := resolveGradient(t, s["gradient"]); ok {
			el.LinearGradient(grad)
		}
	}

	// 悬停边框：未设基础边框但设了悬停边框色时，悬停前铺一层透明发丝线以便平滑过渡颜色。
	hoverBW := base.borderWidth
	keepSides := base.hasBorderSides
	var activeBorderCol ui.Color
	hasActiveBorder := false
	if selfActive && hasHoverBorderCol {
		activeBorderCol = hoverBorderCol
		hasActiveBorder = true
	}
	for _, s := range activeSpecs {
		if bw := resolveBorderWidth(s["border"], t.HL); bw > 0 {
			hoverBW = bw
			keepSides = false
		}
		if bc, ok := resolveColor(t, s["borderColor"]); ok {
			activeBorderCol = bc
			hasActiveBorder = true
		}
	}
	if hasActiveBorder && keepSides {
		el.BorderColor(activeBorderCol)
	} else if hasActiveBorder {
		if hoverBW <= 0 {
			hoverBW = t.HL
		}
		el.Border(hoverBW, activeBorderCol)
	} else if !base.hasBorderSides && base.borderWidth == 0 && (hasHoverBorderCol || specHas("borderColor")) {
		el.Border(t.HL, ui.Transparent)
	}

	for _, s := range activeSpecs {
		if x, y, blur, spread, col, ok := resolveShadow(t, s["shadow"]); ok {
			el.Shadow(x, y, blur, spread, col)
		}
		if cur, ok := mapCursor(propStr(s, "cursor")); ok {
			el.Cursor(cur)
		}
	}

	if hasOpacityHover {
		targetOp := base.opacity
		for _, s := range activeSpecs {
			if _, ok := s["opacity"]; ok {
				op := propFloat(s, "opacity")
				if op < 0 {
					op = 0
				} else if op > 1 {
					op = 1
				}
				targetOp = op
			}
		}
		op := targetOp
		if dur > 0 {
			op = el.AnimateWith("hover-opacity", targetOp, dur, ui.EaseOut)
		}
		if op < 1 || base.hasOpacity {
			el.Opacity(op)
		}
	} else if base.hasOpacity && base.opacity < 1 {
		el.Opacity(base.opacity)
	}

	if hasScaleHover {
		targetSX, targetSY := float32(1), float32(1)
		for _, s := range activeSpecs {
			if sx, sy, ok := parseScaleProp(s["scale"]); ok {
				targetSX, targetSY = sx, sy
			}
		}
		sx, sy := targetSX, targetSY
		if dur > 0 {
			sx = el.AnimateWith("hover-sx", targetSX, dur, ui.EaseOut)
			sy = el.AnimateWith("hover-sy", targetSY, dur, ui.EaseOut)
		}
		if sx != 1 || sy != 1 {
			el.Scale(sx, sy)
		}
	}

	if hasTranslateHover {
		targetTX, targetTY := float32(0), float32(0)
		for _, s := range activeSpecs {
			if _, ok := s["translateX"]; ok {
				targetTX = propFloat(s, "translateX")
			}
			if _, ok := s["translateY"]; ok {
				targetTY = propFloat(s, "translateY")
			}
		}
		tx, ty := targetTX, targetTY
		if dur > 0 {
			tx = el.AnimateWith("hover-tx", targetTX, dur, ui.EaseOut)
			ty = el.AnimateWith("hover-ty", targetTY, dur, ui.EaseOut)
		}
		if tx != 0 || ty != 0 {
			el.Translate(tx, ty)
		}
	}

	if hasRotateHover {
		targetRot := base.rotate
		for _, s := range activeSpecs {
			if _, ok := s["rotate"]; ok {
				r := propFloat(s, "rotate")
				if r >= -360 && r <= 360 {
					targetRot = r
				}
			}
		}
		rot := targetRot
		if dur > 0 {
			rot = el.AnimateWith("hover-rot", targetRot, dur, ui.EaseOut)
		}
		if rot != 0 {
			el.Rotate(rot)
		}
	} else if base.rotate != 0 {
		el.Rotate(base.rotate)
	}
}
