package pluginui

import (
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/theme"
)

type hoverBaseState struct {
	transition             ui.ElementTransition
	hasTransition          bool
	borderWidth            float32
	hasBorderSides         bool
	opacity                float32
	hasOpacity             bool
	rotate                 float32
	scaleX, scaleY         float32
	hasScale               bool
	translateX, translateY float32
	txPercent, tyPercent   bool
	hasTranslate           bool
	originX, originY       float32
	hasOrigin              bool
	fileDragActive         bool
	itemDragActive         bool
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
	if raw := p["transition"]; raw != nil {
		base.transition, base.hasTransition = parseTransitionSpec(raw, inst)
	}
	hoverMap := hoverStyleMap(p, "hover")
	groupHoverMap := hoverStyleMap(p, "groupHover")
	fileDragOverMap := hoverStyleMap(p, "fileDragOver")
	dragOverMap := hoverStyleMap(p, "dragOver")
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

	if base.hasOrigin {
		el.TransformOrigin(base.originX, base.originY)
	}
	if !base.hasTransition && hoverMap == nil && groupHoverMap == nil && fileDragOverMap == nil && dragOverMap == nil && !hasHoverBg && !hasHoverBorderCol && !base.hasScale && !base.hasTranslate {
		if base.hasOpacity && base.opacity < 1 {
			el.Opacity(base.opacity)
		}
		if base.rotate != 0 {
			el.Rotate(base.rotate)
		}
		return
	}

	specHas := func(k string) bool {
		return (hoverMap != nil && hoverMap[k] != nil) ||
			(groupHoverMap != nil && groupHoverMap[k] != nil) ||
			(fileDragOverMap != nil && fileDragOverMap[k] != nil) ||
			(dragOverMap != nil && dragOverMap[k] != nil)
	}

	hasColorHover := hasHoverBg || hasHoverBorderCol || specHas("background") || specHas("borderColor") || specHas("border")
	hasShadowHover := specHas("shadow")
	hasOpacityHover := specHas("opacity")
	hasScaleHover := specHas("scale")
	hasTXHover, hasTYHover := specHas("translateX"), specHas("translateY")
	hasRotateHover := specHas("rotate")

	dur := hoverSpecDuration(groupHoverMap, hoverMap, dragOverMap, fileDragOverMap)
	if base.hasTransition {
		// 所有标志均为 false 时，MyGo 默认过渡全部属性。
		tr := base.transition
		if tr.Position || tr.Size || tr.Width || tr.Height || tr.Colors || tr.Shadows {
			tr.Colors = tr.Colors || hasColorHover
			tr.Shadows = tr.Shadows || hasShadowHover
		}
		el.Transition(tr)
	} else if dur > 0 && (hasColorHover || hasShadowHover) {
		el.Transition(ui.ElementTransition{
			Duration: dur,
			Colors:   hasColorHover,
			Shadows:  hasShadowHover,
		})
	}

	groupActive := !disabled && parentHovered && groupHoverMap != nil
	selfActive := !disabled && selfHovered
	itemDragStyleActive := !disabled && base.itemDragActive && dragOverMap != nil
	fileDragStyleActive := !disabled && base.fileDragActive && fileDragOverMap != nil

	// 汇总当前激活的覆写层：按 groupHover -> hover -> dragOver -> fileDragOver 依次叠加。
	activeSpecs := make([]map[string]any, 0, 4)
	if groupActive {
		activeSpecs = append(activeSpecs, groupHoverMap)
	}
	if selfActive && hoverMap != nil {
		activeSpecs = append(activeSpecs, hoverMap)
	}
	if itemDragStyleActive {
		activeSpecs = append(activeSpecs, dragOverMap)
	}
	if fileDragStyleActive {
		activeSpecs = append(activeSpecs, fileDragOverMap)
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

	if base.hasScale || hasScaleHover {
		targetSX, targetSY := base.scaleX, base.scaleY
		if !base.hasScale {
			targetSX, targetSY = 1, 1
		}
		for _, s := range activeSpecs {
			targetSX, targetSY, _ = scaleWithDefaults(s["scale"], targetSX, targetSY)
		}
		sx, sy := targetSX, targetSY
		if hasScaleHover && dur > 0 {
			sx = el.AnimateWith("hover-sx", targetSX, dur, ui.EaseOut)
			sy = el.AnimateWith("hover-sy", targetSY, dur, ui.EaseOut)
		}
		if sx != 1 || sy != 1 {
			el.Scale(sx, sy)
		}
	}

	if base.hasTranslate || hasTXHover || hasTYHover {
		// 百分比与 DIP 分开插值，尺寸变化时仍由 MyGo 按本帧的布局计算位移。
		tx, ty := base.translateX, base.translateY
		var px, py float32
		if base.txPercent {
			px, tx = tx, 0
		}
		if base.tyPercent {
			py, ty = ty, 0
		}
		for _, s := range activeSpecs {
			if v, ok := numberValue(s["translateX"]); ok {
				tx, px = v, 0
			}
			if v, ok := numberValue(s["translateY"]); ok {
				ty, py = v, 0
			}
		}
		if hasTXHover && dur > 0 {
			tx = el.AnimateWith("hover-tx", tx, dur, ui.EaseOut)
			if base.txPercent {
				px = el.AnimateWith("hover-tx-percent", px, dur, ui.EaseOut)
			}
		}
		if hasTYHover && dur > 0 {
			ty = el.AnimateWith("hover-ty", ty, dur, ui.EaseOut)
			if base.tyPercent {
				py = el.AnimateWith("hover-ty-percent", py, dur, ui.EaseOut)
			}
		}
		if tx != 0 || ty != 0 {
			el.Translate(tx, ty)
		}
		if px != 0 || py != 0 {
			el.TranslatePercent(px, py)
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
