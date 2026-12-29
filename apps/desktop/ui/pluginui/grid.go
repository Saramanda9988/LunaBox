package pluginui

import (
	"math"
	"strconv"
	"strings"
	"unicode"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/theme"
)

func (m *Manager) renderGrid(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots, parentHovered bool) ui.Element {
	p := n.Props
	el := ui.Grid(c.Key(key))
	if p["width"] == nil && propFloat(p, "grow") <= 0 {
		el.FillWidth()
	}
	m.applyLayoutPropsWithHover(c, el, t, p, n.Events, inst, parentHovered)

	gapX := max(0, propSpacing(p, "gap"))
	if p["gap"] == nil && p["gapX"] == nil && p["gapY"] == nil {
		gapX = 12
		el.Gap(gapX)
	}
	if p["gapX"] != nil {
		gapX = max(0, propSpacing(p, "gapX"))
	}
	if a, ok := mapGridAlign(propStr(p, "justifyItems")); ok {
		el.JustifyItems(a)
	}
	if tracks := parseGridTracks(p["rowTracks"]); len(tracks) > 0 {
		el.RowTracks(tracks...)
	} else if rows := gridCount(p, "rows"); rows > 0 {
		el.GridRows(rows)
	}
	if tracks := parseGridTracks(p["columns"]); len(tracks) > 0 {
		el.ColumnTracks(tracks...)
	} else if cols := gridCount(p, "cols"); cols > 0 {
		el.Columns(cols)
	} else {
		el.Columns(m.gridAutoColumns(c, el, p, gapX))
	}
	el.Children(func() { m.renderContainerChildren(c, t, inst, el, n, key, natives) })
	return el
}

func (m *Manager) gridAutoColumns(c *ui.Context, el ui.Element, p map[string]any, gapX float32) int {
	// LayoutBounds 返回上一帧的尺寸。首次测量前仅请求一次重绘。
	measured := el.LayoutBounds().W
	width := ui.Local(el, "grid-width", func() float32 {
		if measured > 0 {
			return measured
		}
		c.Invalidate()
		return m.env.MainWidth - 64
	})
	if measured > 0 {
		*width = measured
	}
	_, right, _, left, _ := resolvePaddingValues(p)
	minWidth := propFloat(p, "minColWidth")
	if minWidth <= 0 {
		minWidth = 220
	}
	cols := (*width - left - right + gapX) / (minWidth + gapX)
	return max(1, int(min(cols, plugin.MaxUITreeNodes)))
}

// 限制插件指定的轨道数量，避免超大网格占用过多布局内存。
func gridCount(p map[string]any, key string) int {
	return int(max(-1, min(propFloat(p, key), plugin.MaxUITreeNodes)))
}

func applyGridItemProps(el ui.Element, p map[string]any) {
	if n := gridCount(p, "colSpan"); n != 0 {
		el.ColumnSpan(n)
	}
	if n := gridCount(p, "rowSpan"); n != 0 {
		el.RowSpan(n)
	}
	if n := gridCount(p, "colStart"); n > 0 {
		el.ColumnStart(n)
	}
	if n := gridCount(p, "rowStart"); n > 0 {
		el.RowStart(n)
	}
	if a, ok := mapGridAlign(propStr(p, "justifySelf")); ok {
		el.JustifySelf(a)
	}
}

func mapGridAlign(v string) (ui.Align, bool) {
	a, ok := mapAlign(v)
	return a, ok && a != ui.Baseline
}

func parseGridTracks(raw any) []ui.Track {
	var tracks []ui.Track
	switch v := raw.(type) {
	case []any:
		if len(v) > plugin.MaxUITreeNodes {
			return nil
		}
		tracks = make([]ui.Track, 0, len(v))
		for _, spec := range v {
			track, ok := parseGridTrack(spec)
			if !ok {
				return nil
			}
			tracks = append(tracks, track)
		}
	case string:
		for _, token := range gridTrackFields(v) {
			count := 1
			fields := []string{token}
			if strings.HasPrefix(token, "repeat(") && strings.HasSuffix(token, ")") {
				n, body, ok := strings.Cut(token[len("repeat("):len(token)-1], ",")
				var err error
				count, err = strconv.Atoi(strings.TrimSpace(n))
				if !ok || err != nil || count <= 0 {
					return nil
				}
				fields = gridTrackFields(body)
			}
			if len(fields) == 0 || count > (plugin.MaxUITreeNodes-len(tracks))/len(fields) {
				return nil
			}
			start := len(tracks)
			for _, field := range fields {
				track, ok := parseGridTrackString(field)
				if !ok {
					return nil
				}
				tracks = append(tracks, track)
			}
			group := tracks[start:]
			for i := 1; i < count; i++ {
				tracks = append(tracks, group...)
			}
		}
	}
	return tracks
}

// 只在括号外按空白切分，保留 repeat 和 minmax 的参数。
func gridTrackFields(s string) []string {
	var fields []string
	depth, start := 0, -1
	for i, r := range s {
		if depth == 0 && unicode.IsSpace(r) {
			if start >= 0 {
				fields = append(fields, s[start:i])
				start = -1
			}
			continue
		}
		if start < 0 {
			start = i
		}
		switch r {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 {
				return nil
			}
		}
	}
	if depth != 0 {
		return nil
	}
	if start >= 0 {
		fields = append(fields, s[start:])
	}
	return fields
}

func parseGridTrack(spec any) (ui.Track, bool) {
	switch obj := spec.(type) {
	case string:
		return parseGridTrackString(strings.TrimSpace(obj))
	case map[string]any:
		var track ui.Track
		switch {
		case obj["fixed"] != nil:
			v, ok := gridTrackNumber(obj["fixed"])
			if !ok {
				return ui.Track{}, false
			}
			track = ui.Fixed(v)
		case obj["fr"] != nil:
			v, ok := gridTrackNumber(obj["fr"])
			if !ok {
				return ui.Track{}, false
			}
			track = ui.Fr(v)
		case propBool(obj, "fitContent"):
			track = ui.FitContent()
		default:
			return ui.Track{}, false
		}
		if propBool(obj, "minContent") {
			track = track.MinContent()
		}
		if obj["min"] != nil {
			v, ok := gridTrackNumber(obj["min"])
			return track.Min(v), ok
		}
		return track, true
	default:
		v, ok := gridTrackNumber(spec)
		return ui.Fixed(v), ok
	}
}

func parseGridTrackString(s string) (ui.Track, bool) {
	var minimum string
	if strings.HasPrefix(s, "minmax(") && strings.HasSuffix(s, ")") {
		lo, hi, ok := strings.Cut(s[len("minmax("):len(s)-1], ",")
		if !ok || strings.TrimSpace(lo) == "" {
			return ui.Track{}, false
		}
		minimum, s = strings.TrimSpace(lo), strings.TrimSpace(hi)
	}
	track := ui.FitContent()
	if s != "auto" && s != "fit-content" {
		size, fr := strings.CutSuffix(s, "fr")
		if !fr {
			size = strings.TrimSuffix(size, "px")
		}
		value, ok := gridTrackNumber(size)
		if !ok {
			return ui.Track{}, false
		}
		if fr {
			track = ui.Fr(value)
		} else {
			track = ui.Fixed(value)
		}
	}
	switch minimum {
	case "":
		return track, true
	case "auto", "min-content":
		return track.MinContent(), true
	default:
		value, ok := gridTrackNumber(strings.TrimSuffix(minimum, "px"))
		return track.Min(value), ok
	}
}

func gridTrackNumber(raw any) (float32, bool) {
	var n float64
	switch v := raw.(type) {
	case float64:
		n = v
	case float32:
		n = float64(v)
	case int:
		n = float64(v)
	case string:
		var err error
		n, err = strconv.ParseFloat(v, 32)
		if err != nil {
			return 0, false
		}
	default:
		return 0, false
	}
	return float32(n), n >= 0 && n <= math.MaxFloat32
}
