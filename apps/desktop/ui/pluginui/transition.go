package pluginui

import (
	"math"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"
)

// 同一窗口中的各个插件实例可独立使用相同的 layoutId。
type transitionMatchKey struct {
	instID string
	id     string
}

func parseMotionSpec(raw any) (*ui.Motion, bool) {
	p, ok := raw.(map[string]any)
	if !ok || p == nil {
		return nil, false
	}
	m := &ui.Motion{
		Opacity:  min(1, max(0, propFloat(p, "opacity"))),
		Collapse: propBool(p, "collapse"),
		Scale:    propFloat(p, "scale"),
		Rotate:   propFloat(p, "rotate"),
		Blur:     max(0, propFloat(p, "blur")),
		Flip:     propBool(p, "flip"),
	}
	if x, percent, _ := propOffset(p, "x"); percent {
		m.XPercent = x
	} else {
		m.X = x
	}
	if y, percent, _ := propOffset(p, "y"); percent {
		m.YPercent = y
	} else {
		m.Y = y
	}
	return m, true
}

func parseEasing(name string) ui.Easing {
	switch name {
	case "linear":
		return ui.Linear
	case "ease-in":
		return ui.EaseIn
	case "ease-out":
		return ui.EaseOut
	case "ease-in-out":
		return ui.EaseInOut
	default:
		return nil
	}
}

// 保留 JSON 中弹簧参数和毫秒数的双精度。
func transitionNumber(p map[string]any, key string) float64 {
	if v, ok := p[key].(float64); ok {
		return v
	}
	return float64(propFloat(p, key))
}

func transitionTime(p map[string]any, key string) time.Duration {
	return time.Duration(transitionNumber(p, key) * float64(time.Millisecond))
}

// 限制物理参数的数值范围，避免 MyGo 计算刚度与质量的比值时溢出。
func validSpringParam(v float64) bool {
	return v == 0 || v >= math.SmallestNonzeroFloat32 && v <= math.MaxFloat32
}

func parseSpringOptions(raw any) (ui.SpringOptions, bool) {
	switch v := raw.(type) {
	case string:
		switch v {
		case "smooth":
			return ui.Smooth.Spring, true
		case "snappy":
			return ui.Snappy.Spring, true
		case "bouncy":
			return ui.Bouncy.Spring, true
		}
	case map[string]any:
		if v == nil {
			return ui.SpringOptions{}, false
		}
		// MyGo 禁止混用两组参数。物理参数优先，零值沿用原生默认值。
		if v["mass"] != nil || v["stiffness"] != nil || v["damping"] != nil {
			s := ui.SpringOptions{
				Mass:      transitionNumber(v, "mass"),
				Stiffness: transitionNumber(v, "stiffness"),
				Damping:   transitionNumber(v, "damping"),
			}
			return s, validSpringParam(s.Mass) && validSpringParam(s.Stiffness) && validSpringParam(s.Damping)
		}
		s := ui.SpringOptions{
			Duration: transitionTime(v, "duration"),
			Bounce:   transitionNumber(v, "bounce"),
		}
		return s, s.Duration >= 0 && s.Bounce > -1 && s.Bounce < 1
	}
	return ui.SpringOptions{}, false
}

func parseTransitionSpec(raw any, inst *Instance) (ui.ElementTransition, bool) {
	const defaultDuration = 200 * time.Millisecond
	if raw == true {
		return ui.ElementTransition{Duration: defaultDuration}, true
	}
	p, ok := raw.(map[string]any)
	if !ok || p == nil {
		return ui.ElementTransition{}, false
	}
	duration := transitionTime(p, "duration")
	if duration < 0 {
		return ui.ElementTransition{}, false
	}
	if duration == 0 {
		duration = defaultDuration
	}
	tr := ui.ElementTransition{
		Duration:     duration,
		Ease:         parseEasing(propStr(p, "ease")),
		ExitDuration: transitionTime(p, "exitDuration"),
		ExitEase:     parseEasing(propStr(p, "exitEase")),
		ExitDelay:    transitionTime(p, "exitDelay"),
		AfterExits:   propBool(p, "afterExits"),
		ScaleContent: propBool(p, "scaleContent"),
	}
	tr.Enter, _ = parseMotionSpec(p["enter"])
	tr.Exit, _ = parseMotionSpec(p["exit"])
	if id, _ := p["layoutId"].(string); id != "" && inst != nil {
		tr.Match = transitionMatchKey{instID: inst.ID, id: id}
		tr.Fly = propBool(p, "fly")
	}

	// Animation 的零时长表示弹簧，单独设置延迟或色彩空间时仍需保留曲线时长。
	spring, hasSpring := parseSpringOptions(p["spring"])
	delay, oklab := max(0, transitionTime(p, "delay")), propBool(p, "oklab")
	if hasSpring || delay > 0 || oklab {
		tr.Animation = &ui.Animation{Delay: delay, Oklab: oklab}
		if hasSpring {
			tr.Animation.Spring = spring
		} else {
			tr.Animation.Duration, tr.Animation.Ease = duration, tr.Ease
		}
	}

	if props, ok := p["properties"].([]any); ok && !slices.Contains(props, "all") {
		tr.Position = slices.Contains(props, "position")
		tr.Size = slices.Contains(props, "size")
		tr.Width = slices.Contains(props, "width")
		tr.Height = slices.Contains(props, "height")
		tr.Colors = slices.Contains(props, "colors")
		tr.Shadows = slices.Contains(props, "shadows")
	}
	return tr, true
}

func applyChildExit(el ui.Element, p map[string]any) {
	if m, ok := parseMotionSpec(p["childExit"]); ok {
		el.ChildExit(*m)
	}
}
