package pluginui

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/theme"
)

// ─────────────────────────── 主题令牌与属性解析 ───────────────────────────

func propSpacing(p map[string]any, key string) float32 {
	if p == nil {
		return 0
	}
	v, ok := p[key]
	if !ok || v == nil {
		return 0
	}
	switch x := v.(type) {
	case string:
		return mapSpacing(x)
	case float64:
		return float32(x)
	case int:
		return float32(x)
	case int64:
		return float32(x)
	default:
		return 0
	}
}

func mapSpacing(v string) float32 {
	switch v {
	case "none":
		return 0
	case "xs":
		return 4
	case "sm":
		return 8
	case "md":
		return 12
	case "lg":
		return 16
	case "xl":
		return 24
	default:
		return 0
	}
}

func mapFontStep(v string) theme.FontStep {
	switch v {
	case "xs":
		return theme.TextXS
	case "sm":
		return theme.TextSM
	case "lg":
		return theme.TextLG
	case "xl":
		return theme.TextXL
	case "2xl":
		return theme.FontStep{Size: 24, Line: 32}
	case "3xl":
		return theme.FontStep{Size: 30, Line: 38}
	case "4xl":
		return theme.FontStep{Size: 38, Line: 44}
	default:
		return theme.TextBase
	}
}

func mapFontStepProp(p map[string]any) theme.FontStep {
	if p == nil {
		return theme.TextBase
	}
	if sz := propFloat(p, "size"); sz > 0 {
		line := propFloat(p, "lineHeight")
		if line <= 0 {
			line = sz * 1.25
		}
		return theme.FontStep{Size: sz, Line: line}
	}
	step := mapFontStep(propStr(p, "size"))
	if line := propFloat(p, "lineHeight"); line > 0 {
		step.Line = line
	}
	return step
}

func propRadius(p map[string]any, key string) float32 {
	if p == nil {
		return 0
	}
	switch x := p[key].(type) {
	case float64:
		if x > 0 {
			return float32(x)
		}
	case float32:
		if x > 0 {
			return x
		}
	case int:
		if x > 0 {
			return float32(x)
		}
	case string:
		switch x {
		case "sm":
			return 6
		case "md":
			return 10
		case "lg":
			return 14
		case "full":
			return 999
		}
	}
	return 0
}

func propBlur(p map[string]any, key string) float32 {
	if p == nil {
		return 0
	}
	switch x := p[key].(type) {
	case bool:
		if x {
			return 18
		}
	case float64:
		if x > 0 {
			return float32(x)
		}
	case float32:
		if x > 0 {
			return x
		}
	case int:
		if x > 0 {
			return float32(x)
		}
	}
	return 0
}

func propBorderWidth(p map[string]any, hairline float32) float32 {
	if p == nil {
		return 0
	}
	switch x := p["border"].(type) {
	case bool:
		if x {
			return hairline
		}
	case float64:
		if x > 0 {
			return float32(x)
		}
	case float32:
		if x > 0 {
			return x
		}
	case int:
		if x > 0 {
			return float32(x)
		}
	}
	return 0
}

// resolveColor 解析通用颜色值，支持：
// - 语义色板令牌（"appBg"、"fadeBg"、"scrim"、"white"、"black"、"primary"、"warning400" 等）
// - 可选透明度后缀（"black@0.42"、"scrim@0.84"、"#1a1b26@0.8"）
// - 十六进制色值（"#rgb" / "#rgba" / "#rrggbb" / "#rrggbbaa"）
// - 明暗主题自适应对象（{ light: ColorValue, dark: ColorValue }）或 { color/token, alpha }
func resolveColor(t *theme.Theme, raw any) (ui.Color, bool) {
	if raw == nil {
		return ui.Color{}, false
	}
	switch v := raw.(type) {
	case map[string]any:
		if _, hasLight := v["light"]; hasLight || v["dark"] != nil {
			if t.Dark {
				if col, ok := resolveColor(t, v["dark"]); ok {
					return col, true
				}
				return resolveColor(t, v["light"])
			}
			if col, ok := resolveColor(t, v["light"]); ok {
				return col, true
			}
			return resolveColor(t, v["dark"])
		}
		baseVal := v["color"]
		if baseVal == nil {
			baseVal = v["token"]
		}
		col, ok := resolveColor(t, baseVal)
		if !ok {
			return ui.Color{}, false
		}
		if _, hasAlpha := v["alpha"]; hasAlpha {
			a := propFloat(v, "alpha")
			if a < 0 {
				a = 0
			} else if a > 1 {
				a = 1
			}
			col = col.Alpha(a)
		}
		return col, true
	case string:
		s := strings.TrimSpace(v)
		if s == "" {
			return ui.Color{}, false
		}
		alpha := float32(-1)
		if base, aStr, hasAt := strings.Cut(s, "@"); hasAt {
			s = strings.TrimSpace(base)
			if parsed, err := strconv.ParseFloat(strings.TrimSpace(aStr), 32); err == nil {
				if parsed < 0 {
					parsed = 0
				} else if parsed > 1 {
					parsed = 1
				}
				alpha = float32(parsed)
			}
		}
		col, ok := resolveColorToken(t, s)
		if !ok {
			return ui.Color{}, false
		}
		if alpha >= 0 {
			col = col.Alpha(alpha)
		}
		return col, true
	default:
		return ui.Color{}, false
	}
}

func resolveColorToken(t *theme.Theme, token string) (ui.Color, bool) {
	if strings.HasPrefix(token, "#") {
		hex := token[1:]
		if len(hex) == 3 || len(hex) == 4 || len(hex) == 6 || len(hex) == 8 {
			return ui.Hex(token), true
		}
		return ui.Color{}, false
	}
	switch token {
	case "transparent":
		return ui.Transparent, true
	case "white":
		return theme.White, true
	case "black":
		return theme.Black, true
	case "appBg":
		return t.AppBg, true
	case "fadeBg":
		if t.Glass {
			return t.AppBg.Alpha(0.88), true
		}
		return t.AppBg, true
	case "scrim":
		return t.Pick(theme.Brand900, t.AppBg), true
	case "panelBg":
		return t.PanelBg, true
	case "panelBorder":
		return t.PanelBorder, true
	case "cardBg":
		return t.CardBg, true
	case "cardBorder":
		return t.CardBorder, true
	case "chipBg":
		return t.ChipBg, true
	case "divider":
		return t.Divider, true
	case "text":
		return t.Text, true
	case "textStrong":
		return t.TextStrong, true
	case "textMuted":
		return t.TextMuted, true
	case "textFaint":
		return t.TextFaint, true
	case "primary", "brand":
		return t.Accent, true
	case "accent", "accentText":
		return t.AccentText, true
	case "accentSoft":
		return t.AccentSoft, true
	case "accentSoftText":
		return t.AccentSoftText, true
	case "success":
		return theme.Success500, true
	case "warning":
		return theme.Warning500, true
	case "warning400":
		return theme.Warning400, true
	case "danger":
		return theme.Error500, true
	case "brand700":
		return theme.Brand700, true
	case "brand800":
		return theme.Brand800, true
	case "brand900":
		return theme.Brand900, true
	default:
		return ui.Color{}, false
	}
}

func resolveGradient(t *theme.Theme, raw any) (ui.LinearGradient, bool) {
	mp, ok := raw.(map[string]any)
	if !ok || mp == nil {
		return ui.LinearGradient{}, false
	}
	rawStops, ok := mp["stops"].([]any)
	if !ok || len(rawStops) < 2 {
		return ui.LinearGradient{}, false
	}
	stops := make([]ui.GradientStop, 0, len(rawStops))
	for i, item := range rawStops {
		sm, ok := item.(map[string]any)
		if !ok {
			continue
		}
		col, ok := resolveColor(t, sm["color"])
		if !ok {
			continue
		}
		at := propFloat(sm, "at")
		if _, hasAt := sm["at"]; !hasAt && len(rawStops) > 1 {
			at = float32(i) / float32(len(rawStops)-1)
		}
		stops = append(stops, ui.GradientStop{Color: col, At: at})
	}
	if len(stops) < 2 {
		return ui.LinearGradient{}, false
	}
	angle := propFloat(mp, "angle")
	if _, hasAngle := mp["angle"]; !hasAngle {
		angle = 180
	}
	return ui.LinearGradient{Angle: angle, Stops: stops}, true
}

func resolveShadow(t *theme.Theme, raw any) (x, y, blur, spread float32, col ui.Color, ok bool) {
	if raw == nil {
		return 0, 0, 0, 0, ui.Color{}, false
	}
	switch v := raw.(type) {
	case string:
		switch v {
		case "sm":
			return 0, 2, 8, 0, theme.Black.Alpha(0.18), true
		case "md":
			return 0, 6, 18, 0, theme.Black.Alpha(0.28), true
		case "lg":
			return 0, 14, 32, 0, theme.Black.Alpha(0.45), true
		}
	case map[string]any:
		blur = propFloat(v, "blur")
		if blur <= 0 {
			return 0, 0, 0, 0, ui.Color{}, false
		}
		x = propFloat(v, "x")
		y = propFloat(v, "y")
		spread = propFloat(v, "spread")
		c, hasCol := resolveColor(t, v["color"])
		if !hasCol {
			c = theme.Black.Alpha(0.35)
		}
		return x, y, blur, spread, c, true
	}
	return 0, 0, 0, 0, ui.Color{}, false
}

func mapFontWeight(v string) int {
	switch v {
	case "medium":
		return theme.WeightMedium
	case "semibold":
		return theme.WeightSemibold
	case "bold":
		return theme.WeightBold
	default:
		return theme.WeightNormal
	}
}

func mapToneColor(t *theme.Theme, tone string) ui.Color {
	switch tone {
	case "muted":
		return t.TextMuted
	case "faint":
		return t.TextFaint
	case "strong":
		return t.TextStrong
	case "brand":
		return t.Accent
	case "accent":
		return t.AccentText
	case "success":
		return theme.Success500
	case "warning":
		return theme.Warning500
	case "danger":
		return theme.Error500
	case "light":
		return theme.White
	case "light-muted":
		return theme.White.Alpha(0.82)
	default:
		return t.Text
	}
}

func mapBadgeColors(t *theme.Theme, tone string) (bg, fg ui.Color) {
	switch tone {
	case "brand":
		return t.AccentSoft, t.AccentSoftText
	case "success":
		return t.Pick(theme.Success100, theme.Success900), t.Pick(theme.Success700, theme.Success300)
	case "warning":
		return t.Pick(theme.Warning100, theme.Warning900), t.Pick(theme.Warning700, theme.Warning300)
	case "danger":
		return t.Pick(theme.Error100, theme.Error900), t.Pick(theme.Error700, theme.Error300)
	default:
		return t.ChipBg, t.ChipText
	}
}

func mapButtonVariant(v string) better.ButtonVariant {
	switch v {
	case "primary":
		return better.ButtonPrimary
	case "danger":
		return better.ButtonDanger
	case "ghost":
		return better.ButtonGhost
	default:
		return better.ButtonSecondary
	}
}

func mapButtonSize(v string) better.ButtonSize {
	switch v {
	case "sm":
		return better.ButtonSM
	case "lg":
		return better.ButtonLG
	default:
		return better.ButtonMD
	}
}

func mapCursor(name string) (ui.Cursor, bool) {
	switch strings.TrimSpace(name) {
	case "default":
		return ui.CursorDefault, true
	case "pointer":
		return ui.CursorPointer, true
	case "text":
		return ui.CursorText, true
	case "move":
		return ui.CursorMove, true
	case "grab":
		return ui.CursorGrab, true
	case "grabbing":
		return ui.CursorGrabbing, true
	case "not-allowed":
		return ui.CursorNotAllowed, true
	case "crosshair":
		return ui.CursorCrosshair, true
	case "ew-resize":
		return ui.CursorResizeEW, true
	case "ns-resize":
		return ui.CursorResizeNS, true
	case "nwse-resize":
		return ui.CursorResizeNWSE, true
	case "nesw-resize":
		return ui.CursorResizeNESW, true
	default:
		return 0, false
	}
}

func parseScaleProp(raw any) (sx, sy float32, ok bool) {
	switch v := raw.(type) {
	case float64:
		if v > 0 {
			return float32(v), float32(v), true
		}
	case float32:
		if v > 0 {
			return v, v, true
		}
	case int:
		if v > 0 {
			return float32(v), float32(v), true
		}
	case map[string]any:
		sx, sy = 1, 1
		if x := propFloat(v, "x"); x > 0 {
			sx = x
			ok = true
		}
		if y := propFloat(v, "y"); y > 0 {
			sy = y
			ok = true
		}
		return sx, sy, ok
	}
	return 1, 1, false
}

func propStr(p map[string]any, key string) string {
	if p == nil {
		return ""
	}
	return strVal(p[key])
}

func strVal(v any) string {
	if v == nil {
		return ""
	}
	switch x := v.(type) {
	case string:
		return x
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(x)
	default:
		return fmt.Sprint(x)
	}
}

func propFloat(p map[string]any, key string) float32 {
	if p == nil {
		return 0
	}
	switch x := p[key].(type) {
	case float64:
		return float32(x)
	case int:
		return float32(x)
	case float32:
		return x
	default:
		return 0
	}
}

func propBool(p map[string]any, key string) bool {
	if p == nil {
		return false
	}
	b, _ := p[key].(bool)
	return b
}

func propBoolDefault(p map[string]any, key string, def bool) bool {
	if p == nil {
		return def
	}
	v, ok := p[key]
	if !ok || v == nil {
		return def
	}
	if b, ok := v.(bool); ok {
		return b
	}
	return def
}

// propPercent 解析 Tailwind/CSS 风格的百分比字符串（如 "50%"、"100%"）。
func propPercent(p map[string]any, key string) (float32, bool) {
	if p == nil {
		return 0, false
	}
	s, ok := p[key].(string)
	if !ok {
		return 0, false
	}
	s = strings.TrimSpace(s)
	if !strings.HasSuffix(s, "%") {
		return 0, false
	}
	numStr := strings.TrimSpace(strings.TrimSuffix(s, "%"))
	if numStr == "" {
		return 0, false
	}
	v, err := strconv.ParseFloat(numStr, 32)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) || v < 0 {
		return 0, false
	}
	return float32(v), true
}

func mapAlign(v string) (ui.Align, bool) {
	switch v {
	case "start":
		return ui.Start, true
	case "center":
		return ui.Center, true
	case "end":
		return ui.End, true
	case "stretch":
		return ui.Stretch, true
	case "baseline":
		return ui.Baseline, true
	default:
		return 0, false
	}
}

func mapJustify(v string) (ui.Align, bool) {
	switch v {
	case "start":
		return ui.Start, true
	case "center":
		return ui.Center, true
	case "end":
		return ui.End, true
	case "between", "space-between":
		return ui.SpaceBetween, true
	case "around", "space-around":
		return ui.SpaceAround, true
	case "evenly", "space-evenly":
		return ui.SpaceEvenly, true
	default:
		return 0, false
	}
}

func resolvePaddingValues(p map[string]any) (top, right, bottom, left float32, ok bool) {
	if p == nil {
		return 0, 0, 0, 0, false
	}
	_, hasT := p["paddingTop"]
	_, hasR := p["paddingRight"]
	_, hasB := p["paddingBottom"]
	_, hasL := p["paddingLeft"]
	if hasT || hasR || hasB || hasL {
		base := propSpacing(p, "padding")
		px := propSpacing(p, "paddingX")
		py := propSpacing(p, "paddingY")
		if px == 0 {
			px = base
		}
		if py == 0 {
			py = base
		}
		pt, pr, pb, pl := py, px, py, px
		if hasT {
			pt = propSpacing(p, "paddingTop")
		}
		if hasR {
			pr = propSpacing(p, "paddingRight")
		}
		if hasB {
			pb = propSpacing(p, "paddingBottom")
		}
		if hasL {
			pl = propSpacing(p, "paddingLeft")
		}
		return pt, pr, pb, pl, true
	}
	px := propSpacing(p, "paddingX")
	py := propSpacing(p, "paddingY")
	if px > 0 || py > 0 {
		return py, px, py, px, true
	}
	if pad := propSpacing(p, "padding"); pad > 0 {
		return pad, pad, pad, pad, true
	}
	return 0, 0, 0, 0, false
}

func eventID(n *plugin.UINode, names ...string) string {
	if n == nil || len(n.Events) == 0 {
		return ""
	}
	for _, name := range names {
		if id := n.Events[name]; id != "" {
			return id
		}
	}
	return ""
}
