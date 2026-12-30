package pluginui

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/theme"
)

// ─────────────────────────── RichText & Link ───────────────────────────

func isSafeExternalURL(raw string) bool {
	u := strings.TrimSpace(raw)
	if u == "" || strings.ContainsAny(u, "\r\n\x00") {
		return false
	}
	lower := strings.ToLower(u)
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "mailto:")
}

func (m *Manager) openLinkHref(href string) {
	href = strings.TrimSpace(href)
	if href == "" {
		return
	}
	if strings.HasPrefix(href, "/") && !strings.HasPrefix(href, "//") {
		if m.env != nil && m.env.Router != nil {
			m.env.Router.Push(href)
		}
		return
	}
	if isSafeExternalURL(href) {
		_ = mygo.Shell.OpenExternal(href)
	}
}

func (m *Manager) renderLink(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	return m.renderLinkNode(c, t, inst, key, n, false, "")
}

func (m *Manager) renderLinkNode(
	c *ui.Context,
	t *theme.Theme,
	inst *Instance,
	key string,
	n *plugin.UINode,
	inline bool,
	parentLinkPressID string,
) ui.Element {
	p := n.Props
	href := propStr(p, "href")
	label := propStr(p, "label")
	if label == "" && len(n.Children) == 0 {
		label = href
	}
	underline := propStr(p, "underline")
	if underline == "" {
		underline = "hover"
	}
	disabled := propBool(p, "disabled")
	pressID := eventID(n, "press")

	col := t.AccentText
	if customCol, ok := resolveColor(t, p["color"]); ok {
		col = customCol
	}
	if disabled {
		col = t.TextFaint
	}

	var el ui.Element
	if disabled || underline == "none" {
		el = ui.Text(c.Key(key), label).Role(ui.RoleLink).TextColor(col)
		if disabled {
			el.Disabled(true).Opacity(0.55)
		} else {
			el.Cursor(ui.CursorPointer).Focusable()
		}
	} else {
		// Pass empty URL to ui.Link so click routing stays controlled by openLinkHref/onPress.
		el = ui.Link(c.Key(key), label, "").TextColor(col)
		if underline == "always" {
			el.Underline()
		}
	}

	if !inline {
		step := mapFontStepProp(p)
		weight := mapFontWeight(propStr(p, "weight"))
		el.FontSize(step.Size).FixedLineHeight(step.Line).FontWeight(weight)
		if theme.UIFont != "" {
			el.Font(theme.UIFont)
		}
	} else {
		if p["size"] != nil {
			step := mapFontStepProp(p)
			el.FontSize(step.Size)
		}
		if w := propStr(p, "weight"); w != "" {
			el.FontWeight(mapFontWeight(w))
		}
	}

	if !disabled {
		el.OnClick(func() {
			if pressID != "" {
				var payload any
				if href != "" {
					payload = href
				}
				m.dispatch(inst, pressID, payload)
				return
			}
			if parentLinkPressID != "" && href != "" {
				m.dispatch(inst, parentLinkPressID, href)
				return
			}
			m.openLinkHref(href)
		})
	}

	if len(n.Children) > 0 {
		el.Children(func() {
			for i, child := range n.Children {
				m.renderInlineTextChild(c, t, inst, fmt.Sprintf("%s-%d", key, i), child, parentLinkPressID)
			}
		})
	}

	if !inline {
		applyFlexItemProps(el, p)
	}
	return el
}

type parsedRichSpan struct {
	span     ui.Span
	href     string
	hasColor bool
}

func parseRichSpan(t *theme.Theme, raw any) (parsedRichSpan, bool) {
	sm, ok := raw.(map[string]any)
	if !ok || sm == nil {
		return parsedRichSpan{}, false
	}
	sp := ui.Span{
		Text:          propStr(sm, "text"),
		Italic:        propBool(sm, "italic"),
		Underline:     propBool(sm, "underline"),
		Strikethrough: propBool(sm, "strikethrough"),
		Radius:        propFloat(sm, "radius"),
		PaddingX:      propFloat(sm, "paddingX"),
		PaddingY:      propFloat(sm, "paddingY"),
	}
	hasColor := false
	if tone := propStr(sm, "tone"); tone != "" {
		sp.Color = mapToneColor(t, tone)
		hasColor = true
	}
	if customCol, ok := resolveColor(t, sm["color"]); ok {
		sp.Color = customCol
		hasColor = true
	}
	if bg, ok := resolveColor(t, sm["background"]); ok {
		sp.Background = bg
	}
	if sm["size"] != nil {
		if sz := propFloat(sm, "size"); sz > 0 {
			sp.Size = sz
		} else if szToken := propStr(sm, "size"); szToken != "" {
			sp.Size = mapFontStep(szToken).Size
		}
	}
	if w := propStr(sm, "weight"); w != "" {
		sp.Weight = mapFontWeight(w)
	}
	return parsedRichSpan{
		span:     sp,
		href:     propStr(sm, "href"),
		hasColor: hasColor,
	}, true
}

func (m *Manager) renderRichText(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode) ui.Element {
	return m.renderRichTextNode(c, t, inst, key, n, false, "")
}

func (m *Manager) renderRichTextNode(
	c *ui.Context,
	t *theme.Theme,
	inst *Instance,
	key string,
	n *plugin.UINode,
	inline bool,
	inheritedLinkPressID string,
) ui.Element {
	p := n.Props
	linkPressID := eventID(n, "linkPress")
	if linkPressID == "" {
		linkPressID = inheritedLinkPressID
	}

	var parsedSpans []parsedRichSpan
	hasLinkSpan := false
	if rawSpans, ok := p["spans"].([]any); ok {
		parsedSpans = make([]parsedRichSpan, 0, len(rawSpans))
		for _, item := range rawSpans {
			if ps, ok := parseRichSpan(t, item); ok {
				if ps.href != "" {
					hasLinkSpan = true
				}
				parsedSpans = append(parsedSpans, ps)
			}
		}
	}

	var rt ui.Element
	if !hasLinkSpan && len(parsedSpans) > 0 {
		spans := make([]ui.Span, len(parsedSpans))
		for i, ps := range parsedSpans {
			spans[i] = ps.span
		}
		rt = ui.RichText(c.Key(key), spans...)
	} else {
		rt = ui.RichText(c.Key(key))
	}

	if !inline {
		step := mapFontStepProp(p)
		weight := mapFontWeight(propStr(p, "weight"))
		col := mapToneColor(t, propStr(p, "tone"))
		if customCol, ok := resolveColor(t, p["color"]); ok {
			col = customCol
		}
		rt.FontSize(step.Size).FixedLineHeight(step.Line).FontWeight(weight).TextColor(col)
		if theme.UIFont != "" {
			rt.Font(theme.UIFont)
		}
		if wrapVal, hasWrap := p["wrap"]; hasWrap {
			if b, ok := wrapVal.(bool); ok && !b {
				rt.NoWrap()
			}
		}
		if maxLines := int(propFloat(p, "maxLines")); maxLines == 1 {
			rt.SingleLine()
		} else if maxLines > 1 {
			rt.MaxLines(maxLines)
		}
		if a, ok := mapAlign(propStr(p, "align")); ok {
			rt.TextAlign(a)
		}
		if propBool(p, "selectable") {
			rt.Selectable()
		}
		if lbl := propStr(p, "label"); lbl != "" {
			rt.Label(lbl)
		}
		applyFlexItemProps(rt, p)
	} else {
		if p["size"] != nil {
			rt.FontSize(mapFontStepProp(p).Size)
		}
		if w := propStr(p, "weight"); w != "" {
			rt.FontWeight(mapFontWeight(w))
		}
		if tone := propStr(p, "tone"); tone != "" {
			rt.TextColor(mapToneColor(t, tone))
		}
		if customCol, ok := resolveColor(t, p["color"]); ok {
			rt.TextColor(customCol)
		}
	}

	if hasLinkSpan || len(n.Children) > 0 {
		rt.Children(func() {
			if hasLinkSpan {
				var batch []ui.Span
				flushBatch := func(idx int) {
					if len(batch) == 0 {
						return
					}
					ui.RichText(c.Key(fmt.Sprintf("%s-sp%d", key, idx)), batch...)
					batch = nil
				}
				for i, ps := range parsedSpans {
					if ps.href == "" {
						batch = append(batch, ps.span)
						continue
					}
					flushBatch(i)
					href := ps.href
					col := t.AccentText
					if ps.hasColor {
						col = ps.span.Color
					}
					lk := ui.Link(c.Key(fmt.Sprintf("%s-lk%d", key, i)), ps.span.Text, "").TextColor(col)
					if ps.span.Size > 0 {
						lk.FontSize(ps.span.Size)
					}
					if ps.span.Weight > 0 {
						lk.FontWeight(ps.span.Weight)
					}
					if ps.span.Italic {
						lk.Italic()
					}
					if ps.span.Underline {
						lk.Underline()
					}
					if ps.span.Strikethrough {
						lk.Strikethrough()
					}
					if ps.span.Background.A > 0 {
						lk.TextBackground(ps.span.Background)
					}
					lk.OnClick(func() {
						if linkPressID != "" {
							m.dispatch(inst, linkPressID, href)
							return
						}
						m.openLinkHref(href)
					})
				}
				flushBatch(len(parsedSpans))
			}
			for i, child := range n.Children {
				m.renderInlineTextChild(c, t, inst, fmt.Sprintf("%s-c%d", key, i), child, linkPressID)
			}
		})
	}

	return rt
}

func (m *Manager) renderInlineTextChild(
	c *ui.Context,
	t *theme.Theme,
	inst *Instance,
	fallbackKey string,
	child *plugin.UINode,
	linkPressID string,
) {
	if child == nil {
		return
	}
	ckey := child.Key
	if ckey == "" {
		ckey = fallbackKey
	}
	switch child.Type {
	case "Text":
		cp := child.Props
		el := ui.Text(c.Key(ckey), propStr(cp, "text"))
		if cp["size"] != nil {
			el.FontSize(mapFontStepProp(cp).Size)
		}
		if w := propStr(cp, "weight"); w != "" {
			el.FontWeight(mapFontWeight(w))
		}
		if tone := propStr(cp, "tone"); tone != "" {
			el.TextColor(mapToneColor(t, tone))
		}
		if customCol, ok := resolveColor(t, cp["color"]); ok {
			el.TextColor(customCol)
		}
		if propBool(cp, "italic") {
			el.Italic()
		}
		if propBool(cp, "underline") {
			el.Underline()
		}
		if propBool(cp, "strikethrough") {
			el.Strikethrough()
		}
		if bg, ok := resolveColor(t, cp["background"]); ok {
			el.TextBackground(bg)
		}
	case "Link":
		m.renderLinkNode(c, t, inst, ckey, child, true, linkPressID)
	case "RichText":
		m.renderRichTextNode(c, t, inst, ckey, child, true, linkPressID)
	}
}

// ─────────────────────────── SVG ───────────────────────────

func (m *Manager) getOrParseInlineSVG(content string) *ui.SVG {
	sum := sha1.Sum([]byte(content))
	cacheKey := "inline:" + hex.EncodeToString(sum[:])

	m.imgMu.Lock()
	if cached, ok := m.svgCache[cacheKey]; ok {
		m.imgMu.Unlock()
		return cached
	}
	m.imgMu.Unlock()

	parsed, err := ui.ParseSVG([]byte(content))
	if err != nil {
		parsed = nil
	}

	m.imgMu.Lock()
	if len(m.svgCache) >= 256 {
		clear(m.svgCache)
	}
	m.svgCache[cacheKey] = parsed
	m.imgMu.Unlock()
	return parsed
}

func (m *Manager) renderSVG(c *ui.Context, t *theme.Theme, key string, p map[string]any) ui.Element {
	content := strings.TrimSpace(propStr(p, "content"))
	if content == "" {
		return ui.Element{}
	}
	svg := m.getOrParseInlineSVG(content)
	if svg == nil {
		return ui.Element{}
	}
	themed := svg.WithDark(t.Dark)

	hasTone := propStr(p, "tone") != ""
	customCol, hasColor := resolveColor(t, p["color"])
	var el ui.Element
	if hasColor || hasTone {
		col := mapToneColor(t, propStr(p, "tone"))
		if hasColor {
			col = customCol
		}
		el = ui.Icon(c.Key(key), themed).TextColor(col)
	} else {
		fit := ui.Contain
		if fitStr := propStr(p, "fit"); fitStr != "" {
			fit = mapImageFit(fitStr)
		}
		el = ui.Image(c.Key(key), themed).Fit(fit)
	}
	if p["width"] == nil && p["height"] == nil {
		if sw, sh := themed.Size(); sw > 0 && sh > 0 {
			el.Size(sw, sh)
		}
	}
	if lbl := propStr(p, "label"); lbl != "" {
		el.Label(lbl)
	}
	applyFlexItemProps(el, p)
	return el
}

// ─────────────────────────── Chart ───────────────────────────

type chartSeriesData struct {
	name  string
	data  []float64
	color ui.Color
	hasC  bool
}

type chartSlice struct {
	label string
	value float64
	color ui.Color
	start float64 // radians from -pi/2
	sweep float64 // radians
}

type chartTipItem struct {
	color ui.Color
	text  string
}

type chartTip struct {
	title   string
	items   []chartTipItem
	anchorX float32
	anchorY float32
}

func chartDefaultPalette(t *theme.Theme) []ui.Color {
	return []ui.Color{
		t.Accent,
		theme.Success500,
		theme.Warning500,
		theme.Error500,
		theme.Info500,
		theme.Purple500,
		theme.Orange500,
		theme.Rose500,
		theme.Brand500,
	}
}

func sanitizeChartNum(v float64) float64 {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return 0
	}
	return v
}

func formatChartValue(v float64, unit string) string {
	v = sanitizeChartNum(v)
	absV := math.Abs(v)
	var num string
	switch {
	case absV >= 1_000_000:
		num = trimZeroDecimal(v/1_000_000, 1) + "M"
	case absV >= 10_000:
		num = trimZeroDecimal(v/1_000, 1) + "k"
	case absV == math.Trunc(absV):
		num = strconv.FormatInt(int64(v), 10)
	case absV >= 100:
		num = trimZeroDecimal(v, 1)
	default:
		num = trimZeroDecimal(v, 2)
	}
	if unit != "" {
		return num + unit
	}
	return num
}

func trimZeroDecimal(v float64, prec int) string {
	s := strconv.FormatFloat(v, 'f', prec, 64)
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	if s == "-0" {
		return "0"
	}
	return s
}

func chartNiceStep(span float64, targetTicks int) float64 {
	if span <= 0 || math.IsNaN(span) || math.IsInf(span, 0) {
		return 1
	}
	if targetTicks < 2 {
		targetTicks = 2
	}
	raw := span / float64(targetTicks-1)
	pow := math.Pow(10, math.Floor(math.Log10(raw)))
	f := raw / pow
	switch {
	case f <= 1:
		f = 1
	case f <= 2:
		f = 2
	case f <= 5:
		f = 5
	default:
		f = 10
	}
	return f * pow
}

func computeChartTicks(minVal, maxVal float64, includeZero bool, target int) (lo, hi float64, ticks []float64) {
	if includeZero {
		if minVal > 0 {
			minVal = 0
		}
		if maxVal < 0 {
			maxVal = 0
		}
	}
	if minVal == maxVal {
		if maxVal == 0 {
			minVal, maxVal = 0, 1
		} else if maxVal > 0 {
			minVal, maxVal = 0, maxVal*1.2
		} else {
			minVal, maxVal = minVal*1.2, 0
		}
	}
	step := chartNiceStep(maxVal-minVal, target)
	lo = math.Floor(minVal/step) * step
	hi = math.Ceil(maxVal/step) * step
	if hi <= lo {
		hi = lo + step
	}
	for v := lo; v <= hi+step*0.001 && len(ticks) < 16; v += step {
		if math.Abs(v) < step*1e-9 {
			v = 0
		}
		ticks = append(ticks, v)
	}
	if len(ticks) < 2 {
		ticks = []float64{lo, hi}
	}
	return lo, hi, ticks
}

func addCubicArc(p *ui.Path, cx, cy, r float32, startAngle, endAngle float64) {
	delta := endAngle - startAngle
	if math.Abs(delta) < 1e-6 {
		return
	}
	segments := int(math.Ceil(math.Abs(delta) / (math.Pi / 2)))
	if segments < 1 {
		segments = 1
	}
	step := delta / float64(segments)
	alpha := (4.0 / 3.0) * math.Tan(step/4.0)
	for i := 0; i < segments; i++ {
		a0 := startAngle + float64(i)*step
		a1 := a0 + step
		cos0, sin0 := math.Cos(a0), math.Sin(a0)
		cos1, sin1 := math.Cos(a1), math.Sin(a1)
		x0, y0 := cx+r*float32(cos0), cy+r*float32(sin0)
		x1, y1 := cx+r*float32(cos1), cy+r*float32(sin1)
		c1x := x0 - float32(alpha)*r*float32(sin0)
		c1y := y0 + float32(alpha)*r*float32(cos0)
		c2x := x1 + float32(alpha)*r*float32(sin1)
		c2y := y1 - float32(alpha)*r*float32(cos1)
		p.CubeTo(c1x, c1y, c2x, c2y, x1, y1)
	}
}

func buildWedgePath(cx, cy, outerR, innerR float32, startAngle, sweep float64) *ui.Path {
	p := &ui.Path{}
	if sweep >= 2*math.Pi-1e-4 {
		// Full 360-degree circle or ring
		end1 := startAngle + math.Pi
		end2 := startAngle + 2*math.Pi
		ox0 := cx + outerR*float32(math.Cos(startAngle))
		oy0 := cy + outerR*float32(math.Sin(startAngle))
		p.MoveTo(ox0, oy0)
		addCubicArc(p, cx, cy, outerR, startAngle, end1)
		addCubicArc(p, cx, cy, outerR, end1, end2)
		p.Close()
		if innerR > 0 {
			ix0 := cx + innerR*float32(math.Cos(startAngle))
			iy0 := cy + innerR*float32(math.Sin(startAngle))
			p.MoveTo(ix0, iy0)
			addCubicArc(p, cx, cy, innerR, startAngle, startAngle-math.Pi)
			addCubicArc(p, cx, cy, innerR, startAngle-math.Pi, startAngle-2*math.Pi)
			p.Close()
		}
		return p
	}
	endAngle := startAngle + sweep
	ox0 := cx + outerR*float32(math.Cos(startAngle))
	oy0 := cy + outerR*float32(math.Sin(startAngle))
	if innerR <= 0 {
		p.MoveTo(cx, cy)
		p.LineTo(ox0, oy0)
		addCubicArc(p, cx, cy, outerR, startAngle, endAngle)
		p.Close()
		return p
	}
	p.MoveTo(ox0, oy0)
	addCubicArc(p, cx, cy, outerR, startAngle, endAngle)
	ix1 := cx + innerR*float32(math.Cos(endAngle))
	iy1 := cy + innerR*float32(math.Sin(endAngle))
	p.LineTo(ix1, iy1)
	addCubicArc(p, cx, cy, innerR, endAngle, startAngle)
	p.Close()
	return p
}

func extractChartSlices(labels []string, series []chartSeriesData, palette []ui.Color) ([]chartSlice, float64) {
	var slices []chartSlice
	if len(series) == 1 || (len(series) > 0 && len(series[0].data) > 1) {
		s0 := series[0]
		for i, raw := range s0.data {
			v := max(0.0, sanitizeChartNum(raw))
			lbl := fmt.Sprintf("#%d", i+1)
			if i < len(labels) && labels[i] != "" {
				lbl = labels[i]
			}
			slices = append(slices, chartSlice{
				label: lbl,
				value: v,
				color: palette[i%len(palette)],
			})
		}
	} else if len(series) > 1 {
		for i, s := range series {
			v := 0.0
			if len(s.data) > 0 {
				v = max(0.0, sanitizeChartNum(s.data[0]))
			}
			lbl := s.name
			if lbl == "" && i < len(labels) {
				lbl = labels[i]
			}
			if lbl == "" {
				lbl = fmt.Sprintf("#%d", i+1)
			}
			col := s.color
			if !s.hasC {
				col = palette[i%len(palette)]
			}
			slices = append(slices, chartSlice{
				label: lbl,
				value: v,
				color: col,
			})
		}
	}
	total := 0.0
	for _, sl := range slices {
		total += sl.value
	}
	if total > 0 {
		cur := -math.Pi / 2
		for i := range slices {
			sw := (slices[i].value / total) * 2 * math.Pi
			slices[i].start = cur
			slices[i].sweep = sw
			cur += sw
		}
	}
	return slices, total
}

func (m *Manager) renderChart(c *ui.Context, t *theme.Theme, key string, p map[string]any) ui.Element {
	chartType := propStr(p, "type")
	if chartType == "" {
		chartType = "line"
	}
	isPie := chartType == "pie" || chartType == "donut"

	var labels []string
	if rawLabels, ok := p["labels"].([]any); ok {
		labels = make([]string, len(rawLabels))
		for i, l := range rawLabels {
			labels[i] = strVal(l)
		}
	}

	palette := chartDefaultPalette(t)
	var series []chartSeriesData
	maxPoints := 0
	if rawSeries, ok := p["series"].([]any); ok {
		for i, item := range rawSeries {
			sm, ok := item.(map[string]any)
			if !ok || sm == nil {
				continue
			}
			sd := chartSeriesData{
				name:  propStr(sm, "name"),
				color: palette[i%len(palette)],
			}
			if col, ok := resolveColor(t, sm["color"]); ok {
				sd.color = col
				sd.hasC = true
			}
			if rawData, ok := sm["data"].([]any); ok {
				sd.data = make([]float64, len(rawData))
				for j, dv := range rawData {
					if fv, ok := numberValue(dv); ok {
						sd.data[j] = sanitizeChartNum(float64(fv))
					}
				}
			}
			if len(sd.data) > maxPoints {
				maxPoints = len(sd.data)
			}
			series = append(series, sd)
		}
	}

	title := propStr(p, "title")
	chartH := propFloat(p, "height")
	if chartH <= 0 {
		chartH = 220
	}
	yUnit := propStr(p, "yUnit")

	defaultLegend := len(series) > 1 || isPie
	showLegend := propBoolDefault(p, "showLegend", defaultLegend)
	showGrid := propBoolDefault(p, "showGrid", !isPie)
	showTooltip := propBoolDefault(p, "showTooltip", true)

	var slices []chartSlice
	var sliceTotal float64
	if isPie {
		slices, sliceTotal = extractChartSlices(labels, series, palette)
	}

	root := ui.Column(c.Key(key)).FillWidth().Gap(8)
	// Numeric height sizes the chart canvas itself so title/legend are not clipped.
	if _, isNum := numberValue(p["height"]); isNum {
		rootProps := make(map[string]any, len(p))
		for k, v := range p {
			if k != "height" {
				rootProps[k] = v
			}
		}
		applyFlexItemProps(root, rootProps)
	} else {
		applyFlexItemProps(root, p)
	}

	root.Children(func() {
		if title != "" {
			components.Text(c, title, theme.TextSM, theme.WeightSemibold, t.TextStrong)
		}

		// Legend
		if showLegend {
			type legItem struct {
				color ui.Color
				name  string
			}
			var items []legItem
			if isPie {
				for _, sl := range slices {
					items = append(items, legItem{color: sl.color, name: sl.label})
				}
			} else {
				for i, s := range series {
					name := s.name
					if name == "" {
						name = fmt.Sprintf("#%d", i+1)
					}
					items = append(items, legItem{color: s.color, name: name})
				}
			}
			if len(items) > 0 {
				ui.Row(c.Key(key+"-legend")).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
					for i, it := range items {
						ui.Row(c.Key(fmt.Sprintf("%s-lg-%d", key, i))).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Size(8, 8).Radius(4).Background(it.color).Shrink(0)
							components.Text(c, it.name, theme.TextXS, theme.WeightNormal, t.TextMuted).NoWrap()
						})
					}
				})
			}
		}

		canvas := ui.Box(c.Key(key + "-canvas")).FillWidth().Height(chartH)
		var mx, my float32
		var hovered bool
		if showTooltip {
			mx, my, hovered = canvas.PointerPosition()
		}
		bounds := canvas.Bounds()

		// Compute shared layout & hover state for both Draw and floating tooltip overlay
		labelAt := func(i int) string {
			if i >= 0 && i < len(labels) && labels[i] != "" {
				return labels[i]
			}
			return fmt.Sprintf("#%d", i+1)
		}

		measureTextW := func(s string, sz float32) float32 {
			if s == "" {
				return 0
			}
			w, _ := c.MeasureText(0, ui.Span{Text: s, Font: theme.UIFont, Size: sz})
			return w
		}

		var tip *chartTip
		activeIdx := -1

		if isPie {
			if hovered && sliceTotal > 0 && bounds.W > 0 && bounds.H > 0 {
				cx, cy := bounds.W/2, bounds.H/2
				outerR := max(float32(12), min(bounds.W, bounds.H)/2-14)
				innerR := float32(0)
				if chartType == "donut" {
					innerR = outerR * 0.58
				}
				dx, dy := float64(mx-cx), float64(my-cy)
				dist := float32(math.Hypot(dx, dy))
				if dist >= innerR && dist <= outerR+8 {
					ang := math.Atan2(dy, dx)
					rel := ang - (-math.Pi / 2)
					for rel < 0 {
						rel += 2 * math.Pi
					}
					for rel >= 2*math.Pi {
						rel -= 2 * math.Pi
					}
					acc := 0.0
					for i, sl := range slices {
						if sl.sweep > 0 && rel >= acc && rel <= acc+sl.sweep {
							activeIdx = i
							break
						}
						acc += sl.sweep
					}
				}
				if activeIdx >= 0 {
					sl := slices[activeIdx]
					mid := sl.start + sl.sweep/2
					midR := (outerR + innerR) / 2
					if innerR == 0 {
						midR = outerR * 0.62
					}
					pct := 0.0
					if sliceTotal > 0 {
						pct = sl.value / sliceTotal * 100
					}
					tip = &chartTip{
						title: sl.label,
						items: []chartTipItem{{
							color: sl.color,
							text:  fmt.Sprintf("%s (%s%%)", formatChartValue(sl.value, yUnit), trimZeroDecimal(pct, 1)),
						}},
						anchorX: cx + midR*float32(math.Cos(mid)),
						anchorY: cy + midR*float32(math.Sin(mid)),
					}
				}
			}

			canvas.Draw(func(p *ui.Painter, r ui.Rect) {
				cx, cy := r.X+r.W/2, r.Y+r.H/2
				outerR := max(float32(12), min(r.W, r.H)/2-14)
				innerR := float32(0)
				if chartType == "donut" {
					innerR = outerR * 0.58
				}
				if sliceTotal <= 0 || len(slices) == 0 {
					ring := buildWedgePath(cx, cy, outerR, innerR, -math.Pi/2, 2*math.Pi)
					p.FillPath(ring, t.Divider.Alpha(0.35))
					return
				}
				for i, sl := range slices {
					if sl.sweep <= 0 {
						continue
					}
					scx, scy := cx, cy
					col := sl.color
					if activeIdx >= 0 {
						if i == activeIdx {
							mid := sl.start + sl.sweep/2
							scx += 4 * float32(math.Cos(mid))
							scy += 4 * float32(math.Sin(mid))
						} else {
							col = col.Alpha(0.75)
						}
					}
					wedge := buildWedgePath(scx, scy, outerR, innerR, sl.start, sl.sweep)
					p.FillPath(wedge, col)
				}
				if chartType == "donut" {
					centerStr := formatChartValue(sliceTotal, yUnit)
					if activeIdx >= 0 && activeIdx < len(slices) {
						pct := slices[activeIdx].value / sliceTotal * 100
						centerStr = trimZeroDecimal(pct, 1) + "%"
					}
					tw, th := p.MeasureText(0, ui.Span{Text: centerStr, Size: 13, Weight: theme.WeightSemibold})
					p.RichText(cx-tw/2, cy-th/2, tw+4, ui.Span{
						Text:   centerStr,
						Size:   13,
						Weight: theme.WeightSemibold,
						Color:  t.TextStrong,
					})
				}
			})
		} else {
			// Cartesian charts: line, area, bar, horizontal-bar
			minVal, maxVal := math.Inf(1), math.Inf(-1)
			hasVal := false
			for _, s := range series {
				for _, v := range s.data {
					if v < minVal {
						minVal = v
					}
					if v > maxVal {
						maxVal = v
					}
					hasVal = true
				}
			}
			if !hasVal {
				minVal, maxVal = 0, 1
			}
			lo, hi, ticks := computeChartTicks(minVal, maxVal, true, 5)
			valSpan := hi - lo
			if valSpan <= 0 {
				valSpan = 1
			}

			isHoriz := chartType == "horizontal-bar"

			computePlot := func(w, h float32) ui.Rect {
				if isHoriz {
					maxLblW := float32(36)
					for i := 0; i < maxPoints; i++ {
						if lw := measureTextW(labelAt(i), 11); lw > maxLblW {
							maxLblW = lw
						}
					}
					padL := min(max(44, maxLblW+12), max(44, w*0.35))
					return ui.Rect{
						X: padL,
						Y: 10,
						W: max(1, w-padL-16),
						H: max(1, h-34),
					}
				}
				maxTickW := float32(28)
				for _, tk := range ticks {
					if lw := measureTextW(formatChartValue(tk, yUnit), 11); lw > maxTickW {
						maxTickW = lw
					}
				}
				padL := min(max(36, maxTickW+10), max(36, w*0.3))
				return ui.Rect{
					X: padL,
					Y: 12,
					W: max(1, w-padL-14),
					H: max(1, h-38),
				}
			}

			if hovered && maxPoints > 0 && bounds.W > 0 && bounds.H > 0 {
				plot := computePlot(bounds.W, bounds.H)
				if mx >= plot.X-8 && mx <= plot.X+plot.W+8 && my >= plot.Y-8 && my <= plot.Y+plot.H+8 {
					if isHoriz {
						slotH := plot.H / float32(maxPoints)
						idx := int((my - plot.Y) / slotH)
						activeIdx = max(0, min(maxPoints-1, idx))
					} else if chartType == "bar" {
						slotW := plot.W / float32(maxPoints)
						idx := int((mx - plot.X) / slotW)
						activeIdx = max(0, min(maxPoints-1, idx))
					} else {
						if maxPoints == 1 {
							activeIdx = 0
						} else {
							ratio := (mx - plot.X) / plot.W
							idx := int(math.Round(float64(ratio) * float64(maxPoints-1)))
							activeIdx = max(0, min(maxPoints-1, idx))
						}
					}
				}
				if activeIdx >= 0 {
					var items []chartTipItem
					bestVal := lo
					hasBest := false
					for i, s := range series {
						v := 0.0
						if activeIdx < len(s.data) {
							v = s.data[activeIdx]
						}
						if !hasBest || v > bestVal {
							bestVal = v
							hasBest = true
						}
						valStr := formatChartValue(v, yUnit)
						if s.name != "" {
							valStr = s.name + ": " + valStr
						} else if len(series) > 1 {
							valStr = fmt.Sprintf("#%d: %s", i+1, valStr)
						}
						items = append(items, chartTipItem{color: s.color, text: valStr})
					}
					var ax, ay float32
					if isHoriz {
						slotH := plot.H / float32(maxPoints)
						ay = plot.Y + (float32(activeIdx)+0.5)*slotH
						ax = plot.X + float32((bestVal-lo)/valSpan)*plot.W
					} else {
						if chartType == "bar" {
							slotW := plot.W / float32(maxPoints)
							ax = plot.X + (float32(activeIdx)+0.5)*slotW
						} else if maxPoints == 1 {
							ax = plot.X + plot.W/2
						} else {
							ax = plot.X + float32(activeIdx)/float32(maxPoints-1)*plot.W
						}
						ay = plot.Y + plot.H - float32((bestVal-lo)/valSpan)*plot.H
					}
					tip = &chartTip{
						title:   labelAt(activeIdx),
						items:   items,
						anchorX: ax,
						anchorY: ay,
					}
				}
			}

			canvas.Draw(func(p *ui.Painter, r ui.Rect) {
				plotLocal := computePlot(r.W, r.H)
				plot := ui.Rect{X: r.X + plotLocal.X, Y: r.Y + plotLocal.Y, W: plotLocal.W, H: plotLocal.H}

				gridCol := t.Divider.Alpha(0.55)
				axisCol := t.Divider
				tickCol := t.TextMuted

				if maxPoints == 0 {
					// Draw clean empty frame grid
					if showGrid {
						for i := 0; i <= 3; i++ {
							gy := plot.Y + plot.H*float32(i)/3
							p.Line(plot.X, gy, plot.X+plot.W, gy, t.HL, gridCol)
						}
					}
					return
				}

				if isHoriz {
					// Vertical grid + X ticks
					zeroX := plot.X + float32((0-lo)/valSpan)*plot.W
					for _, tk := range ticks {
						tx := plot.X + float32((tk-lo)/valSpan)*plot.W
						if showGrid {
							col := gridCol
							if tk == 0 {
								col = axisCol
							}
							p.Line(tx, plot.Y, tx, plot.Y+plot.H, t.HL, col)
						}
						txt := formatChartValue(tk, yUnit)
						tw, _ := p.MeasureText(0, ui.Span{Text: txt, Size: 11})
						lx := max(r.X, min(tx-tw/2, r.X+r.W-tw-2))
						p.Text(lx, plot.Y+plot.H+6, txt, 11, tickCol)
					}

					// Category rows
					slotH := plot.H / float32(maxPoints)
					nSer := max(1, len(series))
					barGap := float32(2)
					groupH := min(slotH*0.72, float32(nSer)*24+float32(nSer-1)*barGap)
					barH := max(2, (groupH-float32(nSer-1)*barGap)/float32(nSer))

					for i := 0; i < maxPoints; i++ {
						rowTop := plot.Y + float32(i)*slotH
						if i == activeIdx {
							p.Fill(ui.Rect{X: plot.X, Y: rowTop, W: plot.W, H: slotH}, t.Text.Alpha(0.05), 4)
						}
						lbl := labelAt(i)
						tw, th := p.MeasureText(0, ui.Span{Text: lbl, Size: 11})
						maxLblW := plot.X - r.X - 8
						if tw > maxLblW && maxLblW > 0 {
							tw = maxLblW
						}
						p.RichText(plot.X-tw-8, rowTop+(slotH-th)/2, maxLblW, ui.Span{
							Text:  lbl,
							Size:  11,
							Color: tickCol,
						})

						startY := rowTop + (slotH-groupH)/2
						for si, s := range series {
							v := 0.0
							if i < len(s.data) {
								v = s.data[i]
							}
							vx := plot.X + float32((v-lo)/valSpan)*plot.W
							bx := min(zeroX, vx)
							bw := max(float32(0), float32(math.Abs(float64(vx-zeroX))))
							by := startY + float32(si)*(barH+barGap)
							col := s.color
							if activeIdx >= 0 && activeIdx != i {
								col = col.Alpha(0.72)
							}
							rad := min(float32(3), barH/2, bw/2)
							var radii [4]float32
							if v >= 0 {
								radii = [4]float32{0, rad, rad, 0}
							} else {
								radii = [4]float32{rad, 0, 0, rad}
							}
							if bw > 0 {
								p.FillRadii(ui.Rect{X: bx, Y: by, W: bw, H: barH}, radii, col)
							}
						}
					}
					return
				}

				// Vertical cartesian (line, area, bar)
				zeroY := plot.Y + plot.H - float32((0-lo)/valSpan)*plot.H
				for _, tk := range ticks {
					ty := plot.Y + plot.H - float32((tk-lo)/valSpan)*plot.H
					if showGrid {
						col := gridCol
						if tk == 0 {
							col = axisCol
						}
						p.Line(plot.X, ty, plot.X+plot.W, ty, t.HL, col)
					}
					txt := formatChartValue(tk, yUnit)
					tw, th := p.MeasureText(0, ui.Span{Text: txt, Size: 11})
					p.Text(max(r.X, plot.X-tw-8), ty-th/2, txt, 11, tickCol)
				}

				// X-axis labels with auto-skip
				maxXLblW := float32(24)
				for i := 0; i < maxPoints; i++ {
					if lw, _ := p.MeasureText(0, ui.Span{Text: labelAt(i), Size: 11}); lw > maxXLblW {
						maxXLblW = lw
					}
				}
				stepX := 1
				if maxSlots := int(plot.W / (maxXLblW + 10)); maxSlots > 0 && maxPoints > maxSlots {
					stepX = int(math.Ceil(float64(maxPoints) / float64(maxSlots)))
				}
				xPosFor := func(i int) float32 {
					if chartType == "bar" {
						slotW := plot.W / float32(maxPoints)
						return plot.X + (float32(i)+0.5)*slotW
					}
					if maxPoints == 1 {
						return plot.X + plot.W/2
					}
					return plot.X + float32(i)/float32(maxPoints-1)*plot.W
				}
				for i := 0; i < maxPoints; i += stepX {
					lbl := labelAt(i)
					tw, _ := p.MeasureText(0, ui.Span{Text: lbl, Size: 11})
					cx := xPosFor(i)
					lx := max(r.X, min(cx-tw/2, r.X+r.W-tw-2))
					p.Text(lx, plot.Y+plot.H+8, lbl, 11, tickCol)
				}

				if chartType == "bar" {
					slotW := plot.W / float32(maxPoints)
					nSer := max(1, len(series))
					barGap := float32(3)
					groupW := min(slotW*0.72, float32(nSer)*32+float32(nSer-1)*barGap)
					barW := max(2, (groupW-float32(nSer-1)*barGap)/float32(nSer))

					for i := 0; i < maxPoints; i++ {
						slotLeft := plot.X + float32(i)*slotW
						if i == activeIdx {
							p.Fill(ui.Rect{X: slotLeft, Y: plot.Y, W: slotW, H: plot.H}, t.Text.Alpha(0.05), 4)
						}
						startX := slotLeft + (slotW-groupW)/2
						for si, s := range series {
							v := 0.0
							if i < len(s.data) {
								v = s.data[i]
							}
							vy := plot.Y + plot.H - float32((v-lo)/valSpan)*plot.H
							by := min(zeroY, vy)
							bh := max(float32(0), float32(math.Abs(float64(vy-zeroY))))
							bx := startX + float32(si)*(barW+barGap)
							col := s.color
							if activeIdx >= 0 && activeIdx != i {
								col = col.Alpha(0.72)
							}
							rad := min(float32(4), barW/2, bh/2)
							var radii [4]float32
							if v >= 0 {
								radii = [4]float32{rad, rad, 0, 0}
							} else {
								radii = [4]float32{0, 0, rad, rad}
							}
							if bh > 0 {
								p.FillRadii(ui.Rect{X: bx, Y: by, W: barW, H: bh}, radii, col)
							}
						}
					}
					return
				}

				// Line / Area
				if activeIdx >= 0 && activeIdx < maxPoints {
					hx := xPosFor(activeIdx)
					p.Line(hx, plot.Y, hx, plot.Y+plot.H, t.HL, t.Divider)
				}

				baseY := min(plot.Y+plot.H, max(plot.Y, zeroY))
				for _, s := range series {
					if len(s.data) == 0 {
						continue
					}
					linePath := &ui.Path{}
					linePath.Cap(ui.RoundCap).Join(ui.RoundJoin)
					var firstX, lastX float32
					for i, v := range s.data {
						px := xPosFor(i)
						py := plot.Y + plot.H - float32((v-lo)/valSpan)*plot.H
						if i == 0 {
							linePath.MoveTo(px, py)
							firstX = px
						} else {
							linePath.LineTo(px, py)
						}
						lastX = px
					}
					if chartType == "area" && len(s.data) >= 2 {
						areaPath := &ui.Path{}
						for i, v := range s.data {
							px := xPosFor(i)
							py := plot.Y + plot.H - float32((v-lo)/valSpan)*plot.H
							if i == 0 {
								areaPath.MoveTo(px, py)
							} else {
								areaPath.LineTo(px, py)
							}
						}
						areaPath.LineTo(lastX, baseY).LineTo(firstX, baseY).Close()
						p.FillPathGradient(areaPath, ui.LinearGradient{
							Angle: 180,
							From:  s.color.Alpha(0.32),
							To:    s.color.Alpha(0.02),
						})
					}
					if len(s.data) >= 2 {
						p.StrokePath(linePath, 2, s.color)
					}
					// Data point markers
					drawAllDots := len(s.data) <= 24
					for i, v := range s.data {
						isAct := i == activeIdx
						if !drawAllDots && !isAct {
							continue
						}
						px := xPosFor(i)
						py := plot.Y + plot.H - float32((v-lo)/valSpan)*plot.H
						if isAct {
							halo := &ui.Path{}
							halo.Circle(px, py, 7)
							p.FillPath(halo, s.color.Alpha(0.22))
							dot := &ui.Path{}
							dot.Circle(px, py, 4)
							p.FillPath(dot, s.color)
							inner := &ui.Path{}
							inner.Circle(px, py, 1.8)
							p.FillPath(inner, t.PanelBg)
						} else {
							dot := &ui.Path{}
							dot.Circle(px, py, 2.5)
							p.FillPath(dot, s.color)
						}
					}
				}
			})
		}

		// Floating dark/light adaptive tooltip overlay
		if tip != nil && bounds.W > 0 && bounds.H > 0 {
			estW := float32(100)
			if w := measureTextW(tip.title, 12) + 24; w > estW {
				estW = w
			}
			for _, it := range tip.items {
				if w := measureTextW(it.text, 12) + 36; w > estW {
					estW = w
				}
			}
			estH := float32(16) + 18 + float32(len(tip.items))*18
			tx := tip.anchorX + 12
			if tx+estW > bounds.W-6 {
				tx = tip.anchorX - estW - 12
			}
			tx = max(6, min(tx, max(6, bounds.W-estW-6)))
			ty := tip.anchorY - estH/2
			ty = max(6, min(ty, max(6, bounds.H-estH-6)))

			canvas.Children(func() {
				ui.Column(c.Key(key+"-tip")).Absolute().Left(tx).Top(ty).Padding(6, 10).Gap(4).
					Radius(6).Background(t.TooltipBg).Border(t.HL, t.TooltipBorder).
					Shadow(0, 4, 12, 0, theme.Black.Alpha(0.22)).PassThrough().Children(func() {
					if tip.title != "" {
						components.Text(c, tip.title, theme.TextXS, theme.WeightSemibold, t.TooltipText).NoWrap()
					}
					for i, it := range tip.items {
						ui.Row(c.Key(fmt.Sprintf("%s-ti-%d", key, i))).Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Box(c).Size(8, 8).Radius(4).Background(it.color).Shrink(0)
							components.Text(c, it.text, theme.TextXS, theme.WeightNormal, t.TooltipText).NoWrap()
						})
					}
				})
			})
		}
	})

	return root
}
