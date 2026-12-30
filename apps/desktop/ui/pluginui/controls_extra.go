package pluginui

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/assets"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/components/gamefield"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

// ─────────────────────────── 状态类型 ───────────────────────────

type sliderState struct {
	Value       float64
	LastProp    float64
	HasLastProp bool
}

type rangeSliderState struct {
	Low         float64
	High        float64
	LastPropLow float64
	LastPropHi  float64
	HasLastProp bool
}

type datePickerState struct {
	Open     bool
	Month    time.Time
	LastProp string
}

type colorPickerState struct {
	Open        bool
	Color       ui.Color
	HexInput    string
	HasColor    bool
	LastProp    string
	Initialized bool
}

type comboboxState struct {
	Open        bool
	Query       string
	Scroll      components.ScrollBar
	Single      string
	Multiple    []string
	LastPropKey string
	Initialized bool
}

// ─────────────────────────── 通用工具 ───────────────────────────

func propFloat64Default(p map[string]any, key string, def float64) float64 {
	if p == nil {
		return def
	}
	raw, ok := p[key]
	if !ok || raw == nil {
		return def
	}
	switch v := raw.(type) {
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return def
		}
		return v
	case float32:
		return float64(v)
	case int:
		return float64(v)
	case int64:
		return float64(v)
	default:
		return def
	}
}

func clampFloat64(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func formatSliderNumber(v, step float64) string {
	if step > 0 {
		// 按步长精度四舍五入，避免浮点拖动产生长尾小数。
		if math.Abs(step-math.Round(step)) < 1e-9 {
			return strconv.FormatInt(int64(math.Round(v)), 10)
		}
		decimals := 0
		s := strconv.FormatFloat(step, 'f', -1, 64)
		if idx := strings.IndexByte(s, '.'); idx >= 0 {
			decimals = len(s) - idx - 1
		}
		if decimals > 4 {
			decimals = 4
		}
		return strconv.FormatFloat(v, 'f', decimals, 64)
	}
	if math.Abs(v-math.Round(v)) < 1e-6 {
		return strconv.FormatInt(int64(math.Round(v)), 10)
	}
	return strconv.FormatFloat(v, 'f', 1, 64)
}

func drawSliderThumb(pt *ui.Painter, t *theme.Theme, cx, cy, size float32, accent ui.Color, disabled bool) {
	r := ui.Rect{X: cx - size/2, Y: cy - size/2, W: size, H: size}
	rad := size / 2
	fill := t.Pick(theme.White, theme.Brand100)
	border := accent
	if disabled {
		fill = t.Pick(theme.Brand100, theme.Brand700)
		border = t.Pick(theme.Brand300, theme.Brand600)
	} else {
		pt.Shadow(r, rad, 0, 1, 3, 0, ui.RGBA(0, 0, 0, 0.22))
	}
	pt.Fill(r, fill, rad)
	pt.Stroke(r, border, rad, 2)
}

// ─────────────────────────── Slider ───────────────────────────

func (m *Manager) getSliderState(inst *Instance, key string, incoming, lo, hi float64) *sliderState {
	if inst.Sliders == nil {
		inst.Sliders = make(map[string]*sliderState)
	}
	st, ok := inst.Sliders[key]
	if !ok {
		v := clampFloat64(incoming, lo, hi)
		st = &sliderState{Value: v, LastProp: incoming, HasLastProp: true}
		inst.Sliders[key] = st
		return st
	}
	if !st.HasLastProp || st.LastProp != incoming {
		st.Value = clampFloat64(incoming, lo, hi)
		st.LastProp = incoming
		st.HasLastProp = true
	} else {
		st.Value = clampFloat64(st.Value, lo, hi)
	}
	return st
}

func (m *Manager) renderSlider(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	lo := propFloat64Default(p, "min", 0)
	hi := propFloat64Default(p, "max", 100)
	if hi < lo {
		hi = lo
	}
	step := max(0.0, propFloat64Default(p, "step", 0))
	incoming := propFloat64Default(p, "value", lo)
	st := m.getSliderState(inst, key, incoming, lo, hi)

	label := propStr(p, "label")
	showValue := propBool(p, "showValue")
	disabled := propBool(p, "disabled")
	changeID := eventID(n, "change")

	col := ui.Column(c.Key(key)).Gap(6)
	if p["width"] == nil {
		col.FillWidth()
	}
	col.Children(func() {
		if label != "" || showValue {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				if label != "" {
					components.Text(c, label, theme.TextSM, theme.WeightMedium, t.Text)
				} else {
					ui.Spacer(c)
				}
				if showValue {
					components.Text(c, formatSliderNumber(st.Value, step), theme.TextSM, theme.WeightNormal, t.TextMuted).NoWrap()
				}
			})
		}

		const thumbSize = float32(16)
		const trackHeight = float32(8)
		prev := st.Value
		sl := ui.SliderBase(c.Key(key+"-base"), &st.Value, lo, hi).FillWidth().Height(20).PaddingX(thumbSize / 2).
			Cursor(ui.CursorPointer)
		if step > 0 {
			sl.Step(step)
		}
		if label != "" {
			sl.Label(label)
		}
		if disabled {
			components.Disable(sl, 0.5)
		}
		if (sl.Changed() || st.Value != prev) && !disabled && changeID != "" {
			m.dispatch(inst, changeID, st.Value)
		}

		frac := float32(0)
		if hi > lo {
			frac = float32(clampFloat64((st.Value-lo)/(hi-lo), 0, 1))
		}
		trackCol := t.Pick(theme.Brand200, theme.Brand700)
		fillCol := t.Accent
		if disabled {
			fillCol = t.Pick(theme.Brand300, theme.Brand600)
		}
		sl.Draw(func(pt *ui.Painter, r ui.Rect) {
			cy := r.Y + r.H/2
			trackY := cy - trackHeight/2
			pt.Fill(ui.Rect{X: r.X, Y: trackY, W: r.W, H: trackHeight}, trackCol, trackHeight/2)
			x := r.X + thumbSize/2 + (r.W-thumbSize)*frac
			if activeW := min(max(x-r.X, 0), r.W); activeW > 0 {
				pt.Fill(ui.Rect{X: r.X, Y: trackY, W: activeW, H: trackHeight}, fillCol, trackHeight/2)
			}
			drawSliderThumb(pt, t, x, cy, thumbSize, fillCol, disabled)
		})
	})

	applyFlexItemProps(col, p)
	return col
}

// ─────────────────────────── RangeSlider ───────────────────────────

func parseRangeValues(p map[string]any, lo, hi float64) (float64, float64) {
	inLow, inHigh := lo, hi
	if raw, ok := p["value"].([]any); ok && len(raw) >= 2 {
		if v, ok := numberValue(raw[0]); ok {
			inLow = float64(v)
		}
		if v, ok := numberValue(raw[1]); ok {
			inHigh = float64(v)
		}
	} else {
		inLow = propFloat64Default(p, "low", lo)
		inHigh = propFloat64Default(p, "high", hi)
	}
	inLow = clampFloat64(inLow, lo, hi)
	inHigh = clampFloat64(inHigh, lo, hi)
	if inLow > inHigh {
		inLow, inHigh = inHigh, inLow
	}
	return inLow, inHigh
}

func (m *Manager) getRangeSliderState(inst *Instance, key string, inLow, inHigh, lo, hi float64) *rangeSliderState {
	if inst.RangeSliders == nil {
		inst.RangeSliders = make(map[string]*rangeSliderState)
	}
	st, ok := inst.RangeSliders[key]
	if !ok {
		st = &rangeSliderState{
			Low: inLow, High: inHigh,
			LastPropLow: inLow, LastPropHi: inHigh,
			HasLastProp: true,
		}
		inst.RangeSliders[key] = st
		return st
	}
	if !st.HasLastProp || st.LastPropLow != inLow || st.LastPropHi != inHigh {
		st.Low, st.High = inLow, inHigh
		st.LastPropLow, st.LastPropHi = inLow, inHigh
		st.HasLastProp = true
	} else {
		st.Low = clampFloat64(st.Low, lo, hi)
		st.High = clampFloat64(st.High, st.Low, hi)
	}
	return st
}

func (m *Manager) renderRangeSlider(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	lo := propFloat64Default(p, "min", 0)
	hi := propFloat64Default(p, "max", 100)
	if hi < lo {
		hi = lo
	}
	step := max(0.0, propFloat64Default(p, "step", 0))
	inLow, inHigh := parseRangeValues(p, lo, hi)
	st := m.getRangeSliderState(inst, key, inLow, inHigh, lo, hi)

	label := propStr(p, "label")
	showValue := propBool(p, "showValue")
	disabled := propBool(p, "disabled")
	changeID := eventID(n, "change")

	col := ui.Column(c.Key(key)).Gap(6)
	if p["width"] == nil {
		col.FillWidth()
	}
	col.Children(func() {
		if label != "" || showValue {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(8).Children(func() {
				if label != "" {
					components.Text(c, label, theme.TextSM, theme.WeightMedium, t.Text)
				} else {
					ui.Spacer(c)
				}
				if showValue {
					valText := fmt.Sprintf("%s – %s", formatSliderNumber(st.Low, step), formatSliderNumber(st.High, step))
					components.Text(c, valText, theme.TextSM, theme.WeightNormal, t.TextMuted).NoWrap()
				}
			})
		}

		// ui.RangeSlider 内部使用 kw = 20 (PaddingX(10)) 定位两个可拖拽旋钮，保持该内边距使绘制与命中区精确对齐。
		const knobPad = float32(10)
		const thumbSize = float32(16)
		const trackHeight = float32(8)
		prevLow, prevHigh := st.Low, st.High
		rs := ui.RangeSlider(c.Key(key+"-base"), &st.Low, &st.High, lo, hi, step).FillWidth().Height(20).Cursor(ui.CursorPointer)
		if label != "" {
			rs.Label(label)
		}
		if disabled {
			components.Disable(rs, 0.5)
		}
		if (rs.Changed() || st.Low != prevLow || st.High != prevHigh) && !disabled && changeID != "" {
			m.dispatch(inst, changeID, []float64{st.Low, st.High})
		}

		f0, f1 := float32(0), float32(0)
		if hi > lo {
			f0 = float32(clampFloat64((st.Low-lo)/(hi-lo), 0, 1))
			f1 = float32(clampFloat64((st.High-lo)/(hi-lo), 0, 1))
		}
		trackCol := t.Pick(theme.Brand200, theme.Brand700)
		fillCol := t.Accent
		if disabled {
			fillCol = t.Pick(theme.Brand300, theme.Brand600)
		}
		rs.Draw(func(pt *ui.Painter, r ui.Rect) {
			cy := r.Y + r.H/2
			trackY := cy - trackHeight/2
			pt.Fill(ui.Rect{X: r.X, Y: trackY, W: r.W, H: trackHeight}, trackCol, trackHeight/2)
			span := max(r.W-2*knobPad, 0)
			x0 := r.X + knobPad + span*f0
			x1 := r.X + knobPad + span*f1
			left, right := min(x0, x1), max(x0, x1)
			if right > left {
				pt.Fill(ui.Rect{X: left, Y: trackY, W: right - left, H: trackHeight}, fillCol, trackHeight/2)
			}
			drawSliderThumb(pt, t, x0, cy, thumbSize, fillCol, disabled)
			drawSliderThumb(pt, t, x1, cy, thumbSize, fillCol, disabled)
		})
	})

	applyFlexItemProps(col, p)
	return col
}

// ─────────────────────────── Segmented ───────────────────────────

func (m *Manager) renderSegmented(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	changeID := eventID(n, "change")
	var opts []components.SlideButtonOption
	if rawOpts, ok := p["options"].([]any); ok {
		for _, item := range rawOpts {
			mp, ok := item.(map[string]any)
			if !ok {
				continue
			}
			ic := strVal(mp["icon"])
			if ic != "" {
				ic = assets.SafeIcon(ic, "")
			}
			opts = append(opts, components.SlideButtonOption{
				Value: strVal(mp["value"]),
				Label: strVal(mp["label"]),
				Icon:  ic,
			})
		}
	}
	el := components.SlideButton(c, t, key, components.SlideButtonProps{
		Options:  opts,
		Value:    propStr(p, "value"),
		Disabled: propBool(p, "disabled"),
		OnChange: func(v string) {
			if changeID != "" {
				m.dispatch(inst, changeID, v)
			}
		},
	})
	applyFlexItemProps(el, p)
	return el
}

// ─────────────────────────── RadioGroup ───────────────────────────

type radioOption struct {
	Value       string
	Label       string
	Description string
	Disabled    bool
}

func (m *Manager) renderRadioGroup(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	changeID := eventID(n, "change")
	curVal := propStr(p, "value")
	groupDisabled := propBool(p, "disabled")
	horizontal := propStr(p, "direction") == "horizontal"

	var opts []radioOption
	if rawOpts, ok := p["options"].([]any); ok {
		for _, item := range rawOpts {
			mp, ok := item.(map[string]any)
			if !ok {
				continue
			}
			dis, _ := mp["disabled"].(bool)
			opts = append(opts, radioOption{
				Value:       strVal(mp["value"]),
				Label:       strVal(mp["label"]),
				Description: strVal(mp["description"]),
				Disabled:    dis,
			})
		}
	}

	gap := propSpacing(p, "gap")
	if p["gap"] == nil {
		if horizontal {
			gap = 12
		} else {
			gap = 6
		}
	}

	var container ui.Element
	if horizontal {
		container = ui.Row(c.Key(key)).Wrap().Gap(gap).AlignItems(ui.Center)
	} else {
		container = ui.Column(c.Key(key)).Gap(gap)
		if p["width"] == nil {
			container.FillWidth()
		}
	}

	container.Children(func() {
		for i, opt := range opts {
			selected := opt.Value == curVal
			disabled := groupDisabled || opt.Disabled
			optKey := fmt.Sprintf("%s-opt-%d-%s", key, i, opt.Value)
			row := ui.ButtonBase(c.Key(optKey)).Row().Gap(10).Padding(8, 10).AlignItems(ui.Center).
				Radius(t.ControlRadius(8)).FocusRing(false).Cursor(ui.CursorPointer).Label(opt.Label)
			if !horizontal {
				row.FillWidth().Justify(ui.Start)
			}
			if disabled {
				components.Disable(row, 0.5)
			} else if row.Hovered() {
				row.Background(t.MenuHover)
			}
			row.Transition(theme.ColorsTransition(150 * time.Millisecond))
			if !disabled {
				valCopy := opt.Value
				row.OnClick(func() {
					if valCopy != curVal && changeID != "" {
						m.dispatch(inst, changeID, valCopy)
					}
				})
			}
			row.Children(func() {
				ringColor := t.TextFaint
				if selected {
					ringColor = t.Accent
				} else if !disabled && row.Hovered() {
					ringColor = t.TextMuted
				}
				ui.Box(c).Size(16, 16).Radius(999).Border(1.5, ringColor).Center().Shrink(0).Children(func() {
					if selected {
						ui.Box(c).Size(8, 8).Radius(999).Background(t.Accent)
					}
				})
				textCol := ui.Column(c).Gap(2)
				if !horizontal {
					textCol.Grow(1).Basis(0).MinWidth(0)
				}
				textCol.Children(func() {
					lblColor := t.Text
					if selected {
						lblColor = t.TextStrong
					}
					components.Text(c, opt.Label, theme.TextSM, theme.WeightMedium, lblColor)
					if opt.Description != "" {
						components.Text(c, opt.Description, theme.TextXS, theme.WeightNormal, t.TextMuted)
					}
				})
			})
		}
	})

	applyFlexItemProps(container, p)
	return container
}

// ─────────────────────────── DateInput ───────────────────────────

func (m *Manager) getDatePickerState(inst *Instance, key, incoming string) *datePickerState {
	if inst.DatePickers == nil {
		inst.DatePickers = make(map[string]*datePickerState)
	}
	st, ok := inst.DatePickers[key]
	if !ok {
		st = &datePickerState{LastProp: incoming}
		if d, valid := gamefield.ParseDateInputValue(incoming); valid {
			st.Month = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.Local)
		}
		inst.DatePickers[key] = st
		return st
	}
	if incoming != st.LastProp {
		st.LastProp = incoming
		if d, valid := gamefield.ParseDateInputValue(incoming); valid {
			st.Month = time.Date(d.Year(), d.Month(), 1, 0, 0, 0, 0, time.Local)
		}
	}
	return st
}

func (m *Manager) renderDateInput(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	val := gamefield.FormatDateInputValue(propStr(p, "value"))
	st := m.getDatePickerState(inst, key, val)
	disabled := propBool(p, "disabled")
	clearable := propBoolDefault(p, "clearable", true)
	changeID := eventID(n, "change")

	placeholder := propStr(p, "placeholder")
	if placeholder == "" {
		placeholder = "YYYY-MM-DD"
	}
	if disabled {
		st.Open = false
	}

	box := ui.Box(c.Key(key))
	if p["width"] == nil {
		box.FillWidth()
	}
	if disabled {
		components.Disable(box, 0.5)
	}
	box.Children(func() {
		gamefield.DatePicker(c, t, key+"-picker", gamefield.DatePickerProps{
			Value:      val,
			Label:      placeholder,
			ClearLabel: locales.SettingsAppearanceClearBtn(),
			CanClear:   clearable && val != "" && !disabled,
			Open:       &st.Open,
			Month:      &st.Month,
			OnChange: func(next string) {
				if !disabled && changeID != "" {
					m.dispatch(inst, changeID, next)
				}
			},
		})
	})

	applyFlexItemProps(box, p)
	return box
}

// ─────────────────────────── ColorPicker ───────────────────────────

var defaultColorPresets = []string{
	"#6366f1", "#8b5cf6", "#ec4899", "#ef4444", "#f97316", "#f59e0b",
	"#10b981", "#14b8a6", "#06b6d4", "#3b82f6", "#64748b", "#1e293b",
}

func parseHexColor(raw string) (ui.Color, string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ui.Color{}, "", false
	}
	s = strings.TrimPrefix(s, "#")
	switch len(s) {
	case 3:
		r, err1 := strconv.ParseUint(s[0:1], 16, 8)
		g, err2 := strconv.ParseUint(s[1:2], 16, 8)
		b, err3 := strconv.ParseUint(s[2:3], 16, 8)
		if err1 != nil || err2 != nil || err3 != nil {
			return ui.Color{}, "", false
		}
		col := ui.RGB(uint8(r*17), uint8(g*17), uint8(b*17))
		return col, formatHexColor(col), true
	case 6:
		v, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return ui.Color{}, "", false
		}
		col := ui.RGB(uint8(v>>16), uint8(v>>8), uint8(v))
		return col, formatHexColor(col), true
	case 8:
		v, err := strconv.ParseUint(s, 16, 32)
		if err != nil {
			return ui.Color{}, "", false
		}
		col := ui.Color{R: uint8(v >> 24), G: uint8(v >> 16), B: uint8(v >> 8), A: uint8(v)}
		return col, formatHexColor(col), true
	default:
		return ui.Color{}, "", false
	}
}

func formatHexColor(col ui.Color) string {
	if col.A < 255 {
		return fmt.Sprintf("#%02x%02x%02x%02x", col.R, col.G, col.B, col.A)
	}
	return fmt.Sprintf("#%02x%02x%02x", col.R, col.G, col.B)
}

func (m *Manager) getColorPickerState(inst *Instance, key, incoming string) *colorPickerState {
	if inst.ColorPickers == nil {
		inst.ColorPickers = make(map[string]*colorPickerState)
	}
	st, ok := inst.ColorPickers[key]
	if !ok {
		st = &colorPickerState{
			Color: ui.RGB(0x63, 0x66, 0xf1),
		}
		inst.ColorPickers[key] = st
	}
	if !st.Initialized || incoming != st.LastProp {
		st.Initialized = true
		st.LastProp = incoming
		if col, norm, valid := parseHexColor(incoming); valid {
			st.Color = col
			st.HexInput = norm
			st.HasColor = true
		} else if incoming == "" {
			st.HasColor = false
			st.HexInput = ""
		}
	}
	return st
}

func (m *Manager) renderColorPicker(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	incoming := strings.TrimSpace(propStr(p, "value"))
	st := m.getColorPickerState(inst, key, incoming)
	disabled := propBool(p, "disabled")
	changeID := eventID(n, "change")

	presets := defaultColorPresets
	if rawPresets, ok := p["presets"].([]any); ok && len(rawPresets) > 0 {
		custom := make([]string, 0, len(rawPresets))
		for _, raw := range rawPresets {
			if _, norm, valid := parseHexColor(strVal(raw)); valid {
				custom = append(custom, norm)
			}
		}
		if len(custom) > 0 {
			presets = custom
		}
	}

	placeholder := propStr(p, "placeholder")
	if placeholder == "" {
		placeholder = locales.NativeSelectPlaceholder()
	}

	fieldBg, fieldBorder := t.FieldColors()
	btn := ui.ButtonBase(c.Key(key)).Padding(6, 10).Gap(8).AlignItems(ui.Center).Justify(ui.SpaceBetween).
		Radius(t.ControlRadius(6)).Background(fieldBg).Border(t.HL, fieldBorder).FocusRing(false).Cursor(ui.CursorPointer)
	if p["width"] == nil {
		btn.FillWidth()
	}
	if disabled {
		components.Disable(btn, 0.5)
		st.Open = false
	} else {
		btn.OnClick(func() { st.Open = !st.Open })
	}
	if btn.Focused() || st.Open {
		btn.Shadow(0, 0, 0, 2, t.FieldFocus().Alpha(0.3))
	}

	displayText := placeholder
	labelCol := t.FieldPlaceholder()
	if st.HasColor {
		displayText = strings.ToUpper(formatHexColor(st.Color))
		labelCol = t.TextStrong
	}
	btn.Label(displayText).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).MinWidth(0).Shrink(1).Children(func() {
			swatch := ui.Box(c).Size(20, 20).Radius(t.ControlRadius(4)).Border(t.HL, t.PanelBorder).Shrink(0)
			if st.HasColor {
				swatch.Background(st.Color)
			} else {
				swatch.Background(t.ChipBg)
			}
			components.Text(c, displayText, theme.TextSM, theme.WeightMedium, labelCol).SingleLine()
		})
		components.Icon(c, "chevron-down", 18, t.TextFaint).Shrink(0)
	})

	emitColor := func(col ui.Color) {
		norm := formatHexColor(col)
		st.Color = col
		st.HexInput = norm
		st.HasColor = true
		if !disabled && changeID != "" {
			m.dispatch(inst, changeID, norm)
		}
	}

	ui.PopoverBase(c.Key(key+"-pop"), btn, &st.Open, func(panel ui.Element) {
		pBg, pBorder := t.GlassPanel(t.PanelBg, t.PanelBorder)
		panel.Margin(6, 0, 0, 0).Padding(12).Radius(t.PanelRadius(10)).Background(pBg).Border(t.HL, pBorder).
			Shadow(0, 14, 28, -4, ui.RGBA(0, 0, 0, 0.22))
		panel.Children(func() {
			ui.Column(c).Gap(10).Children(func() {
				// 预设色板网格（每行 6 格）
				ui.Grid(c.Key(key+"-presets")).ColumnTracks(ui.Fr(1), ui.Fr(1), ui.Fr(1), ui.Fr(1), ui.Fr(1), ui.Fr(1)).Gap(6).Children(func() {
					for i, hexStr := range presets {
						col, norm, valid := parseHexColor(hexStr)
						if !valid {
							continue
						}
						active := st.HasColor && strings.EqualFold(formatHexColor(st.Color), norm)
						sw := ui.ButtonBase(c.Key(fmt.Sprintf("%s-swatch-%d", key, i))).Size(26, 26).Radius(t.ControlRadius(6)).
							Background(col).FocusRing(false).Cursor(ui.CursorPointer).Label(strings.ToUpper(norm))
						if active {
							sw.Border(2, t.TextStrong)
						} else {
							sw.Border(t.HL, t.PanelBorder)
						}
						colCopy := col
						sw.OnClick(func() { emitColor(colCopy) })
					}
				})

				// 原生交互式取色器（色相/饱和度/亮度/透明度）
				picker := ui.ColorPicker(c.Key(key+"-native"), &st.Color)
				if picker.Changed() {
					emitColor(st.Color)
				}

				// Hex 输入框（即时校验与同步）
				hexIn := better.Input(c, t, key+"-hex", &st.HexInput, better.InputProps{
					Placeholder: "#6366F1",
					Label:       "Hex",
				})
				if hexIn.Changed() || hexIn.Submitted() {
					if col, norm, valid := parseHexColor(st.HexInput); valid {
						prevNorm := ""
						if st.HasColor {
							prevNorm = formatHexColor(st.Color)
						}
						st.Color = col
						st.HasColor = true
						if (norm != prevNorm || hexIn.Submitted()) && !disabled && changeID != "" {
							m.dispatch(inst, changeID, norm)
						}
					}
				}
			})
		})
	})

	applyFlexItemProps(btn, p)
	return btn
}

// ─────────────────────────── Combobox ───────────────────────────

type comboboxOption struct {
	Value       string
	Label       string
	Description string
	Icon        string
	Disabled    bool
}

func parseComboboxValue(p map[string]any, multiple bool) (string, []string, string) {
	if !multiple {
		v := propStr(p, "value")
		return v, nil, "s:" + v
	}
	var vals []string
	if raw, ok := p["value"].([]any); ok {
		for _, item := range raw {
			if s := strVal(item); s != "" {
				vals = append(vals, s)
			}
		}
	} else if s := propStr(p, "value"); s != "" {
		vals = append(vals, s)
	}
	return "", vals, "m:" + strings.Join(vals, "\x00")
}

func (m *Manager) getComboboxState(inst *Instance, key string, multiple bool, single string, multi []string, propKey string) *comboboxState {
	if inst.Comboboxes == nil {
		inst.Comboboxes = make(map[string]*comboboxState)
	}
	st, ok := inst.Comboboxes[key]
	if !ok {
		st = &comboboxState{}
		inst.Comboboxes[key] = st
	}
	if !st.Initialized || st.LastPropKey != propKey {
		st.Initialized = true
		st.LastPropKey = propKey
		st.Single = single
		if multiple {
			st.Multiple = append([]string(nil), multi...)
		} else {
			st.Multiple = nil
		}
	}
	return st
}

func (m *Manager) renderCombobox(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	p := n.Props
	multiple := propBool(p, "multiple")
	searchable := propBoolDefault(p, "searchable", true)
	clearable := propBool(p, "clearable")
	disabled := propBool(p, "disabled")
	changeID := eventID(n, "change")

	inSingle, inMulti, propKey := parseComboboxValue(p, multiple)
	st := m.getComboboxState(inst, key, multiple, inSingle, inMulti, propKey)

	var opts []comboboxOption
	optByVal := make(map[string]comboboxOption)
	if rawOpts, ok := p["options"].([]any); ok {
		for _, item := range rawOpts {
			mp, ok := item.(map[string]any)
			if !ok {
				continue
			}
			ic := strVal(mp["icon"])
			if ic != "" {
				ic = assets.SafeIcon(ic, "")
			}
			dis, _ := mp["disabled"].(bool)
			opt := comboboxOption{
				Value:       strVal(mp["value"]),
				Label:       strVal(mp["label"]),
				Description: strVal(mp["description"]),
				Icon:        ic,
				Disabled:    dis,
			}
			opts = append(opts, opt)
			optByVal[opt.Value] = opt
		}
	}

	selectedSet := make(map[string]bool)
	if multiple {
		for _, v := range st.Multiple {
			selectedSet[v] = true
		}
	} else if st.Single != "" {
		selectedSet[st.Single] = true
	}

	hasSelection := (!multiple && st.Single != "") || (multiple && len(st.Multiple) > 0)
	placeholder := propStr(p, "placeholder")
	if placeholder == "" {
		placeholder = locales.NativeSelectPlaceholder()
	}

	fieldBg, fieldBorder := t.FieldColors()
	trigger := ui.Row(c.Key(key)).MinWidth(0).MinHeight(36).Padding(6, 10).Gap(6).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Radius(t.ControlRadius(6)).
		Background(fieldBg).Border(t.HL, fieldBorder).Cursor(ui.CursorPointer)
	if p["width"] == nil {
		trigger.FillWidth()
	}
	if disabled {
		components.Disable(trigger, 0.5)
		st.Open = false
	}
	if st.Open {
		trigger.Shadow(0, 0, 0, 2, t.FieldFocus().Alpha(0.3))
	}

	childHandled := false
	removeMulti := func(val string) {
		next := make([]string, 0, len(st.Multiple))
		for _, cur := range st.Multiple {
			if cur != val {
				next = append(next, cur)
			}
		}
		st.Multiple = next
		if changeID != "" {
			m.dispatch(inst, changeID, next)
		}
	}

	trigger.Children(func() {
		left := ui.Row(c).Grow(1).Basis(0).MinWidth(0).Wrap().Gap(4).AlignItems(ui.Center)
		left.Children(func() {
			switch {
			case multiple && len(st.Multiple) > 0:
				for i, v := range st.Multiple {
					lbl := v
					if opt, ok := optByVal[v]; ok && opt.Label != "" {
						lbl = opt.Label
					}
					valCopy := v
					ui.Row(c.Key(fmt.Sprintf("%s-pill-%d-%s", key, i, v))).Padding(2, 6).Radius(999).Gap(4).
						AlignItems(ui.Center).Background(t.ChipBg).Children(func() {
						components.Text(c, lbl, theme.TextXS, theme.WeightMedium, t.ChipText).NoWrap()
						if !disabled {
							rmBtn := ui.ButtonBase(c.Key(fmt.Sprintf("%s-rm-%d-%s", key, i, v))).
								Size(14, 14).Radius(999).Center().FocusRing(false).Cursor(ui.CursorPointer).
								Label(locales.SettingsAppearanceClearBtn() + " " + lbl)
							rmBtn.OnClick(func() {
								childHandled = true
								removeMulti(valCopy)
							}).Children(func() {
								components.Icon(c, "close", 12, t.ChipText)
							})
						}
					})
				}
			case !multiple && st.Single != "":
				opt := optByVal[st.Single]
				lbl := opt.Label
				if lbl == "" {
					lbl = st.Single
				}
				if opt.Icon != "" {
					components.Icon(c, opt.Icon, 16, t.TextMuted).Shrink(0)
				}
				components.Text(c, lbl, theme.TextSM, theme.WeightNormal, t.TextStrong).SingleLine()
			default:
				components.Text(c, placeholder, theme.TextSM, theme.WeightNormal, t.FieldPlaceholder()).SingleLine()
			}
		})

		ui.Row(c).Gap(4).AlignItems(ui.Center).Shrink(0).Children(func() {
			if clearable && hasSelection && !disabled {
				clearBtn := ui.ButtonBase(c.Key(key+"-clear")).Size(20, 20).Radius(999).Center().
					FocusRing(false).Cursor(ui.CursorPointer).Label(locales.SettingsAppearanceClearBtn())
				if clearBtn.Hovered() {
					clearBtn.Background(t.MenuHover)
				}
				clearBtn.OnClick(func() {
					childHandled = true
					if multiple {
						st.Multiple = []string{}
						if changeID != "" {
							m.dispatch(inst, changeID, []string{})
						}
					} else {
						st.Single = ""
						if changeID != "" {
							m.dispatch(inst, changeID, "")
						}
					}
				}).Children(func() {
					components.Icon(c, "close-circle-outline", 16, t.TextFaint)
				})
			}
			components.Icon(c, "chevron-down", 18, t.TextFaint)
		})
	})

	if !disabled {
		trigger.OnClick(func() {
			if childHandled {
				return
			}
			st.Open = !st.Open
			if !st.Open {
				st.Query = ""
			}
		})
	}

	width := max(trigger.Bounds().W, 220)
	pop := ui.PopoverBase(c.Key(key+"-pop"), trigger, &st.Open, func(panel ui.Element) {
		pBg, pBorder := t.GlassPanel(t.PanelBg, t.PanelBorder)
		panel.Width(width).Margin(4, 0, 0, 0).Radius(t.PanelRadius(8)).Background(pBg).Border(t.HL, pBorder).
			Shadow(0, 12, 24, -4, ui.RGBA(0, 0, 0, 0.18))
		panel.Children(func() {
			ui.Column(c).FillWidth().Padding(6).Gap(6).Children(func() {
				if searchable {
					searchPh := propStr(p, "searchPlaceholder")
					if searchPh == "" {
						searchPh = locales.CommonSearch()
					}
					better.Input(c, t, key+"-search", &st.Query, better.InputProps{
						Placeholder: searchPh,
					})
				}

				q := strings.ToLower(strings.TrimSpace(st.Query))
				filtered := make([]comboboxOption, 0, len(opts))
				for _, opt := range opts {
					if q == "" ||
						strings.Contains(strings.ToLower(opt.Label), q) ||
						strings.Contains(strings.ToLower(opt.Value), q) ||
						strings.Contains(strings.ToLower(opt.Description), q) {
						filtered = append(filtered, opt)
					}
				}

				components.ScrollArea(c, t, key+"-scroll", &st.Scroll, func(w ui.Element) {
					w.FillWidth().MaxHeight(240)
				}, func(sc ui.Element) {
					gutter := float32(0)
					if st.Scroll.Overflowing() {
						gutter = t.Gutter()
					}
					sc.Children(func() {
						ui.Column(c).FillWidth().Gap(2).Padding(0, gutter, 0, 0).Children(func() {
							if len(filtered) == 0 {
								emptyTxt := propStr(p, "emptyText")
								if emptyTxt == "" {
									emptyTxt = locales.HomeNoData()
								}
								ui.Box(c).FillWidth().Padding(16, 8).Center().Children(func() {
									components.Text(c, emptyTxt, theme.TextSM, theme.WeightNormal, t.TextFaint)
								})
								return
							}

							selectedBg := t.Themed("menuSelected", t.MenuSelected, t.ListSelected)
							checkCol := t.Themed("menuCheck", t.MenuCheck, t.Accent)
							for i, opt := range filtered {
								isSel := selectedSet[opt.Value]
								optKey := fmt.Sprintf("%s-opt-%d-%s", key, i, opt.Value)
								item := ui.ButtonBase(c.Key(optKey)).FillWidth().Padding(8, 10).Radius(t.ControlRadius(6)).
									Gap(8).AlignItems(ui.Center).Justify(ui.Start).FocusRing(false).Label(opt.Label)
								switch {
								case opt.Disabled:
									components.Disable(item, 0.5)
								case item.Hovered():
									item.Background(t.MenuHover)
								case isSel:
									item.Background(selectedBg)
								}
								if !opt.Disabled {
									valCopy := opt.Value
									item.OnClick(func() {
										if !multiple {
											st.Single = valCopy
											st.Open = false
											st.Query = ""
											if changeID != "" {
												m.dispatch(inst, changeID, valCopy)
											}
											return
										}
										if selectedSet[valCopy] {
											removeMulti(valCopy)
										} else {
											next := append(append([]string(nil), st.Multiple...), valCopy)
											st.Multiple = next
											if changeID != "" {
												m.dispatch(inst, changeID, next)
											}
										}
									})
								}
								item.Children(func() {
									if opt.Icon != "" {
										components.Icon(c, opt.Icon, 16, t.TextMuted).Shrink(0)
									}
									ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(2).Children(func() {
										w := theme.WeightNormal
										col := t.Text
										if isSel {
											w = theme.WeightMedium
											col = t.TextStrong
										}
										components.Text(c, opt.Label, theme.TextSM, w, col).SingleLine()
										if opt.Description != "" {
											components.Text(c, opt.Description, theme.TextXS, theme.WeightNormal, t.TextMuted).SingleLine()
										}
									})
									if isSel {
										components.Icon(c, "check", 16, checkCol).Shrink(0)
									}
								})
							}
						})
					})
				})
			})
		})
	})
	if pop.Dismissed() {
		st.Query = ""
	}

	applyFlexItemProps(trigger, p)
	return trigger
}
