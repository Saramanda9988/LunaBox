package pluginui

import "github.com/egoist/mygo/ui"

func propOffset(p map[string]any, key string) (value float32, percent, ok bool) {
	if v, ok := propSignedPercent(p, key); ok {
		return v, true, true
	}
	v, ok := numberValue(p[key])
	return v, false, ok
}

func applyPositionProps(el ui.Element, p map[string]any) {
	switch propStr(p, "position") {
	case "absolute":
		el.Absolute()
	case "sticky":
		el.Sticky()
	}

	if v, pct, ok := propOffset(p, "inset"); ok {
		if pct {
			el.TopPercent(v).RightPercent(v).BottomPercent(v).LeftPercent(v)
		} else {
			el.Top(v).Right(v).Bottom(v).Left(v)
		}
	}
	// 单边设置优先于 inset，包括显式指定的零值。
	edge := func(key string, set, setPercent func(float32) ui.Element) {
		if v, pct, ok := propOffset(p, key); ok {
			if pct {
				setPercent(v)
			} else {
				set(v)
			}
		}
	}
	edge("top", el.Top, el.TopPercent)
	edge("right", el.Right, el.RightPercent)
	edge("bottom", el.Bottom, el.BottomPercent)
	edge("left", el.Left, el.LeftPercent)
}

func applyVisibilityProps(el ui.Element, p map[string]any) {
	if propBool(p, "hidden") {
		el.Hidden(true)
	}
	if propBool(p, "invisible") {
		el.Invisible()
	}
}

func applySnapItemProps(el ui.Element, p map[string]any) {
	align := func(key string, set func(ui.Align) ui.Element) {
		if a, ok := mapAlign(propStr(p, key)); ok && (a == ui.Start || a == ui.Center || a == ui.End) {
			set(a)
		}
	}
	align("snapAlign", el.SnapAlign)
	align("snapAlignX", el.SnapAlignX)
	align("snapAlignY", el.SnapAlignY)
}

// 元素变换原点与图片位置均使用比例坐标，省略的轴取中心。
func parseTransformOrigin(raw any) (float32, float32, bool) {
	switch v := raw.(type) {
	case []any:
		if len(v) == 2 {
			x, hasX := numberValue(v[0])
			y, hasY := numberValue(v[1])
			return x, y, hasX && hasY
		}
	case map[string]any:
		x, hasX := numberValue(v["x"])
		y, hasY := numberValue(v["y"])
		if !hasX {
			x = 0.5
		}
		if !hasY {
			y = 0.5
		}
		return x, y, hasX || hasY
	}
	return 0, 0, false
}

func parseStaticTransform(p map[string]any) (
	sx, sy float32, hasScale bool,
	tx, ty float32, txPct, tyPct, hasTx, hasTy bool,
	ox, oy float32, hasOrigin bool,
) {
	sx, sy, hasScale = parseScaleProp(p["scale"])
	tx, txPct, hasTx = propOffset(p, "translateX")
	ty, tyPct, hasTy = propOffset(p, "translateY")
	ox, oy, hasOrigin = parseTransformOrigin(p["transformOrigin"])
	return
}

func mapScrollSnap(v string) (ui.Snap, bool) {
	switch v {
	case "none":
		return ui.SnapNone, true
	case "mandatory":
		return ui.SnapMandatory, true
	case "proximity":
		return ui.SnapProximity, true
	default:
		return ui.SnapNone, false
	}
}

func mapImageFit(v string) ui.Fit {
	switch v {
	case "contain":
		return ui.Contain
	case "fill":
		return ui.FillBox
	case "scale-down":
		return ui.ScaleDown
	case "none":
		return ui.NaturalSize
	default:
		return ui.Cover
	}
}

func parseObjectPosition(raw any) (float32, float32, bool) {
	switch raw {
	case "center":
		return 0.5, 0.5, true
	case "top":
		return 0.5, 0, true
	case "bottom":
		return 0.5, 1, true
	case "left":
		return 0, 0.5, true
	case "right":
		return 1, 0.5, true
	case "top-left":
		return 0, 0, true
	case "top-right":
		return 1, 0, true
	case "bottom-left":
		return 0, 1, true
	case "bottom-right":
		return 1, 1, true
	default:
		return parseTransformOrigin(raw)
	}
}
