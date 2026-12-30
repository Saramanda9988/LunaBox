package pluginui

import (
	"fmt"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/assets"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

func (m *Manager) renderText(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, parentHovered bool) ui.Element {
	p := n.Props
	txt := propStr(p, "text")
	step := mapFontStepProp(p)
	weight := mapFontWeight(propStr(p, "weight"))
	col := mapToneColor(t, propStr(p, "tone"))
	if customCol, ok := resolveColor(t, p["color"]); ok {
		col = customCol
	}
	if parentHovered {
		if gt := propStr(p, "groupHoverTone"); gt != "" {
			col = mapToneColor(t, gt)
		}
		if gc, ok := resolveColor(t, p["groupHoverColor"]); ok {
			col = gc
		}
	}
	hoverChangeID := eventID(n, "hoverChange")
	hasSelfHover := p["hoverColor"] != nil || p["hoverTone"] != nil || hoverChangeID != ""
	ctx := c
	if hasSelfHover {
		ctx = c.Key(key)
	}
	el := components.Text(ctx, txt, step, weight, col)
	if cur, ok := mapCursor(propStr(p, "cursor")); ok {
		el.Cursor(cur)
	}
	if hasSelfHover {
		hovered := el.Hovered()
		if hovered {
			if ht := propStr(p, "hoverTone"); ht != "" {
				el.TextColor(mapToneColor(t, ht))
			}
			if hc, ok := resolveColor(t, p["hoverColor"]); ok {
				el.TextColor(hc)
			}
		}
		if hoverChangeID != "" {
			m.notifyHoverChange(el, inst, hoverChangeID, hovered)
		}
	}
	if wrapVal, hasWrap := p["wrap"]; hasWrap {
		if b, ok := wrapVal.(bool); ok && !b {
			el.NoWrap()
		}
	}
	if maxLines := int(propFloat(p, "maxLines")); maxLines == 1 {
		el.SingleLine()
	} else if maxLines > 1 {
		el.MaxLines(maxLines)
	}
	if a, ok := mapAlign(propStr(p, "align")); ok {
		el.TextAlign(a)
	}
	switch p["truncate"] {
	case "middle":
		el.TruncateMiddle()
	case "start":
		el.TruncateStart()
	}
	if propBool(p, "selectable") {
		el.Selectable()
	}
	if lbl := propStr(p, "label"); lbl != "" {
		el.Label(lbl)
	}
	applyFlexItemProps(el, p)
	return el
}

func (m *Manager) renderBadge(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, parentHovered bool) ui.Element {
	p := n.Props
	pressID := eventID(n, "press")
	closeID := eventID(n, "close")
	lbl := propStr(p, "label")
	tone := propStr(p, "tone")
	bg, fg := mapBadgeColors(t, tone)
	el := ui.Row(c.Key(key)).Padding(2, 8).Radius(999).Gap(4).AlignItems(ui.Center).Background(bg)
	if cur, ok := mapCursor(propStr(p, "cursor")); ok {
		el.Cursor(cur)
	} else if pressID != "" {
		el.Cursor(ui.CursorPointer)
	}
	m.applyHoverEffects(el, t, p, n.Events, inst, false, parentHovered, hoverBaseState{
		borderWidth: 0,
		opacity:     1,
	})
	if pressID != "" {
		el.OnClick(func() { m.dispatch(inst, pressID, nil) })
	}
	el.Children(func() {
		if ic := assets.SafeIcon(propStr(p, "icon"), ""); ic != "" {
			components.Icon(c, ic, 14, fg)
		}
		components.Text(c, lbl, theme.TextXS, theme.WeightMedium, fg).NoWrap()
		if propBool(p, "closable") && closeID != "" {
			ui.ButtonBase(c.Key(key + "-close")).FocusRing(false).OnClick(func() {
				m.dispatch(inst, closeID, nil)
			}).Children(func() {
				components.Icon(c, "close", 12, fg)
			})
		}
	})
	applyFlexItemProps(el, p)
	return el
}

func (m *Manager) renderCard(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots, parentHovered bool) ui.Element {
	p := n.Props
	pressID := eventID(n, "press")
	bg, border := t.GlassCard(t.CardBg, t.CardBorder)
	card := ui.Column(c.Key(key)).Radius(12).Clip().Background(bg).Border(t.HL, border)
	if p["width"] == nil {
		card.FillWidth()
	}
	applyFlexItemProps(card, p)
	if propBool(p, "dragWindow") {
		card.DragWindow()
	}
	if cur, ok := mapCursor(propStr(p, "cursor")); ok {
		card.Cursor(cur)
	} else if pressID != "" {
		card.Cursor(ui.CursorPointer)
	}
	cardHovered := false
	hoverable := propBool(p, "hoverable")
	childWantsHover := false
	for _, child := range n.Children {
		if childNeedsParentHover(child) {
			childWantsHover = true
			break
		}
	}
	if hoverable || childWantsHover || hasSelfHoverSpec(p, n.Events) {
		cardHovered = card.Hovered()
	}
	if hoverable && cardHovered {
		card.Border(t.HL, t.CardBorderHover)
	}
	m.applyHoverEffects(card, t, p, n.Events, inst, false, parentHovered, hoverBaseState{
		borderWidth: t.HL,
		opacity:     1,
	})
	if pressID != "" {
		card.OnClick(func() { m.dispatch(inst, pressID, nil) })
	}
	card.Children(func() {
		if cover := propStr(p, "cover"); cover != "" {
			if bmp := m.loadBitmap(cover); bmp != nil {
				ui.Image(c, bmp).FillWidth().Height(160).Fit(ui.Cover)
			} else {
				ui.Box(c).FillWidth().Height(160).Background(t.CoverBg)
			}
		}
		body := ui.Column(c).FillWidth().Padding(12).Gap(8)
		applyPaddingProps(body, p)
		if _, ok := p["gap"]; ok {
			body.Gap(propSpacing(p, "gap"))
		}
		body.Children(func() {
			if title := propStr(p, "title"); title != "" {
				components.Text(c, title, theme.TextBase, theme.WeightSemibold, t.TextStrong)
			}
			for i, child := range n.Children {
				if child != nil && childWantsHover {
					if propBool(child.Props, "showOnHover") && !cardHovered {
						continue
					}
					if propBool(child.Props, "hideOnHover") && cardHovered {
						continue
					}
				}
				m.renderNodeWithHover(c, t, inst, child, fmt.Sprintf("%s-%d", key, i), natives, cardHovered)
			}
		})
	})
	return card
}

func (m *Manager) renderCollapsible(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots) ui.Element {
	p := n.Props
	open := m.getCollapsibleState(inst, key, propBool(p, "defaultOpen"))
	icon := assets.SafeIcon(propStr(p, "icon"), "")
	if icon == "" {
		switch propStr(p, "status") {
		case "running":
			icon = "loading"
		case "done":
			icon = "check-circle-outline"
		case "error":
			icon = "alert-circle-outline"
		default:
			icon = "chevron-right"
		}
	}
	el := components.CollapsibleSection(c, t, key, components.CollapsibleSectionProps{
		Title: propStr(p, "title"),
		Icon:  icon,
		Open:  open,
	}, func() {
		for i, child := range n.Children {
			m.renderNode(c, t, inst, child, fmt.Sprintf("%s-%d", key, i), natives)
		}
	})
	applyFlexItemProps(el, p)
	return el
}

func (m *Manager) renderProgress(c *ui.Context, t *theme.Theme, key string, p map[string]any) ui.Element {
	lbl := propStr(p, "label")
	if propBool(p, "indeterminate") {
		el := ui.Row(c.Key(key)).Gap(8).AlignItems(ui.Center).Children(func() {
			components.Spinner(c, 16, t.Accent)
			if lbl != "" {
				components.Text(c, lbl, theme.TextSM, theme.WeightNormal, t.TextMuted)
			}
		})
		applyFlexItemProps(el, p)
		return el
	}
	val := float64(propFloat(p, "value"))
	if val > 1 {
		val = val / 100
	}
	if val < 0 {
		val = 0
	}
	barColor := t.Accent
	switch propStr(p, "tone") {
	case "success":
		barColor = theme.Success500
	case "warning":
		barColor = theme.Warning500
	case "danger":
		barColor = theme.Error500
	}
	el := ui.Column(c.Key(key)).FillWidth().Gap(4).Children(func() {
		if lbl != "" {
			components.Text(c, lbl, theme.TextXS, theme.WeightMedium, t.TextMuted)
		}
		components.ProgressBar(c, t, val, barColor)
	})
	applyFlexItemProps(el, p)
	return el
}

func (m *Manager) renderAvatar(c *ui.Context, t *theme.Theme, key string, p map[string]any) ui.Element {
	sz := propFloat(p, "size")
	if sz <= 0 {
		sz = 32
	}
	src := propStr(p, "src")
	fb := propStr(p, "fallback")
	box := ui.Box(c.Key(key)).Size(sz, sz).Radius(sz / 2).Clip().Center().Background(t.ChipBg)
	box.Children(func() {
		if bmp := m.loadBitmap(src); bmp != nil {
			ui.Image(c, bmp).Fill().Fit(ui.Cover)
		} else if fb != "" {
			components.Text(c, fb, theme.TextXS, theme.WeightSemibold, t.TextStrong)
		}
	})
	applyFlexItemProps(box, p)
	return box
}

func (m *Manager) renderEmpty(c *ui.Context, t *theme.Theme, key string, p map[string]any) ui.Element {
	icon := assets.SafeIcon(propStr(p, "icon"), "package-variant")
	el := ui.Column(c.Key(key)).FillWidth().Padding(24).Gap(8).Center().Children(func() {
		components.Icon(c, icon, 36, t.TextFaint)
		if title := propStr(p, "title"); title != "" {
			components.Text(c, title, theme.TextBase, theme.WeightMedium, t.TextMuted)
		}
		if desc := propStr(p, "description"); desc != "" {
			components.Text(c, desc, theme.TextSM, theme.WeightNormal, t.TextFaint)
		}
	})
	applyFlexItemProps(el, p)
	return el
}

func (m *Manager) renderSkeleton(c *ui.Context, t *theme.Theme, key string, p map[string]any) ui.Element {
	lines := int(propFloat(p, "lines"))
	if lines <= 0 {
		lines = 3
	}
	gap := float32(8)
	if h := propFloat(p, "height"); h > 0 {
		// 较矮的占位区域也要为每行保留绘制空间。
		gap = min(gap, h/(2*float32(lines)))
	}
	el := ui.Column(c.Key(key)).FillWidth().Gap(gap)
	el.Children(func() {
		for i := 0; i < lines; i++ {
			line := ui.Box(c.Key(fmt.Sprintf("%s-sk%d", key, i))).FillWidth().Radius(6).Background(t.ChipBg)
			if p["height"] == nil {
				line.Height(16)
			} else {
				line.Grow(1)
			}
		}
	})
	applyFlexItemProps(el, p)
	return el
}

func (m *Manager) renderTooltip(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots) ui.Element {
	var childEl ui.Element
	if len(n.Children) > 0 {
		childEl = m.renderNode(c, t, inst, n.Children[0], key+"-child", natives)
	}
	if tip := propStr(n.Props, "content"); tip != "" && childEl.Valid() {
		better.Tooltip(c, t, childEl, tip)
	}
	return childEl
}

func (m *Manager) renderDivider(c *ui.Context, t *theme.Theme, key string, p map[string]any) ui.Element {
	col := t.Divider
	if propBool(p, "subtle") {
		col = t.Divider.Alpha(0.45)
	}
	if custom, ok := resolveColor(t, p["color"]); ok {
		col = custom
	}
	el := ui.Box(c.Key(key)).Background(col)
	if propStr(p, "direction") == "vertical" || propBool(p, "vertical") {
		el.Width(t.HL)
		if p["height"] == nil {
			el.FillHeight()
		}
	} else {
		el.Height(t.HL)
		if p["width"] == nil {
			el.FillWidth()
		}
	}
	applyFlexItemProps(el, p)
	return el
}

func (m *Manager) renderIcon(c *ui.Context, t *theme.Theme, key string, p map[string]any, parentHovered bool) ui.Element {
	fallback := "circle-medium"
	if _, hasFb := p["fallback"]; hasFb {
		fallback = propStr(p, "fallback")
	}
	name := assets.SafeIcon(propStr(p, "name"), fallback)
	if name == "" {
		return ui.Element{}
	}
	sz := propFloat(p, "size")
	if sz <= 0 {
		sz = 16
	}
	col := mapToneColor(t, propStr(p, "tone"))
	if customCol, ok := resolveColor(t, p["color"]); ok {
		col = customCol
	}
	if parentHovered {
		if gt := propStr(p, "groupHoverTone"); gt != "" {
			col = mapToneColor(t, gt)
		}
		if gc, ok := resolveColor(t, p["groupHoverColor"]); ok {
			col = gc
		}
	}
	hasSelfHover := p["hoverColor"] != nil || p["hoverTone"] != nil
	ctx := c
	if hasSelfHover {
		ctx = c.Key(key)
	}
	el := components.Icon(ctx, name, sz, col)
	if hasSelfHover && el.Hovered() {
		if ht := propStr(p, "hoverTone"); ht != "" {
			el.TextColor(mapToneColor(t, ht))
		}
		if hc, ok := resolveColor(t, p["hoverColor"]); ok {
			el.TextColor(hc)
		}
	}
	applyFlexItemProps(el, p)
	return el
}

var springSquishEase = theme.CubicBezier(0.34, 1.56, 0.64, 1)

// renderSpringPressBox 为支持按压 Q 弹（springPress: true）的容器提供原生帧率弹簧压扁动画与 pressIn/pressOut 事件。
// 外层使用稳定尺寸的 ButtonBase 承接命中测试，内层围绕底边中心 (0.5, 1.0) 做弹性形变，避免按压边缘抖动。
func (m *Manager) renderSpringPressBox(
	c *ui.Context,
	t *theme.Theme,
	inst *Instance,
	key string,
	p map[string]any,
	events map[string]string,
	children []*plugin.UINode,
	natives NativeSlots,
	parentHovered bool,
) ui.Element {
	btn := ui.ButtonBase(c.Key(key)).FocusRing(false).Cursor(ui.CursorPointer)
	m.applyLayoutPropsWithHover(c, btn, t, p, events, inst, parentHovered)
	if events["press"] == "" {
		btn.OnClick(func() {})
	}

	pressed := btn.Pressed()
	wasPressed := ui.Local(btn, "spring-was-pressed", func() bool { return false })
	bounceUntil := ui.Local(btn, "spring-until", func() time.Time { return time.Time{} })

	if pressed && !*wasPressed {
		*wasPressed = true
		*bounceUntil = c.Now().Add(95 * time.Millisecond)
		c.After(95 * time.Millisecond)
		if id := events["pressIn"]; id != "" {
			m.dispatch(inst, id, nil)
		}
	} else if !pressed && *wasPressed {
		*wasPressed = false
		if id := events["pressOut"]; id != "" {
			m.dispatch(inst, id, nil)
		}
	}

	squished := pressed
	if !squished && !bounceUntil.IsZero() {
		if rem := bounceUntil.Sub(c.Now()); rem > 0 {
			squished = true
			c.After(rem)
		} else {
			*bounceUntil = time.Time{}
		}
	}

	squishX := propFloat(p, "squishX")
	if squishX <= 0 {
		squishX = 1.05
	}
	squishY := propFloat(p, "squishY")
	if squishY <= 0 {
		squishY = 0.88
	}
	targetSX, targetSY := float32(1.0), float32(1.0)
	if squished {
		targetSX, targetSY = squishX, squishY
	}
	sx := btn.AnimateWith("spring-sx", targetSX, 220*time.Millisecond, springSquishEase)
	sy := btn.AnimateWith("spring-sy", targetSY, 220*time.Millisecond, springSquishEase)
	if propBool(p, "flipX") {
		sx = -sx
	}

	btn.Children(func() {
		ui.Box(c.Key(key+"-spring-body")).Fill().TransformOrigin(0.5, 1.0).Scale(sx, sy).Children(func() {
			for i, child := range children {
				m.renderNode(c, t, inst, child, fmt.Sprintf("%s-%d", key, i), natives)
			}
		})
	})
	return btn
}

// renderImage 渲染通用图片原语：支持回退图（fallbackSrc）、按自然宽高比适配 maxWidth/maxHeight、
// 绝对定位铺底（position="absolute" + inset）、高斯模糊（blur）、点击预览（previewable）以及 onLoad/onError 去重回调。
func (m *Manager) renderImage(
	c *ui.Context,
	t *theme.Theme,
	inst *Instance,
	key string,
	n *plugin.UINode,
) ui.Element {
	return m.renderImageWithHover(c, t, inst, key, n, false)
}

func (m *Manager) renderImageWithHover(
	c *ui.Context,
	t *theme.Theme,
	inst *Instance,
	key string,
	n *plugin.UINode,
	parentHovered bool,
) ui.Element {
	p := n.Props
	src := propStr(p, "src")
	fallbackSrc := propStr(p, "fallbackSrc")
	if src == "" && fallbackSrc != "" {
		src = fallbackSrc
		fallbackSrc = ""
	}
	w := propFloat(p, "width")
	h := propFloat(p, "height")
	maxW := propFloat(p, "maxWidth")
	maxH := propFloat(p, "maxHeight")
	pressID := eventID(n, "press")
	loadID := eventID(n, "load")
	errorID := eventID(n, "error")
	previewable := propBool(p, "previewable")
	transparent := propBool(p, "transparent")
	hoverBorder := propBool(p, "hoverBorder")
	hideWhenEmpty := propBool(p, "hideWhenEmpty")
	blurRadius := propBlur(p, "blur")
	fit := mapImageFit(propStr(p, "fit"))

	isAbsolute := propStr(p, "position") == "absolute"
	box := ui.Box(c.Key(key))

	// 在 ScrollArea 内时自动懒加载：完全位于视口（含缓冲）之外的图片不触发磁盘/网络解码，
	// 仅读取已命中内存缓存的位图，滚近视口后再按需加载。
	deferLoad := false
	if m.viewport.active && !hideWhenEmpty && !propBool(p, "eager") {
		bb := box.Bounds()
		if m.viewport.measuring || (bb.W <= 0 && bb.H <= 0) {
			deferLoad = true
			asked := ui.Local(box, "lazy-measured", func() bool { return false })
			if !*asked {
				*asked = true
				c.Invalidate()
			}
		} else if (m.viewport.hasY && (bb.Y+bb.H < m.viewport.top || bb.Y > m.viewport.bottom)) ||
			(m.viewport.hasX && (bb.X+bb.W < m.viewport.left || bb.X > m.viewport.right)) {
			deferLoad = true
		}
	}

	var primarySrc, imgSrc ui.ImageSource
	if deferLoad {
		primarySrc = m.peekLoadedImage(src)
		imgSrc = primarySrc
		if imgSrc == nil && fallbackSrc != "" && fallbackSrc != src {
			imgSrc = m.peekLoadedImage(fallbackSrc)
		}
	} else {
		primarySrc = m.LoadImageSource(src)
		imgSrc = primarySrc
		if imgSrc == nil && fallbackSrc != "" && fallbackSrc != src {
			imgSrc = m.LoadImageSource(fallbackSrc)
		}
	}

	if src != "" && !deferLoad {
		if primarySrc != nil && loadID != "" {
			token := "ok:" + src
			if inst.ImageNotified[key] != token {
				inst.ImageNotified[key] = token
				var iw, ih int
				if bmp, ok := primarySrc.(*ui.Bitmap); ok && bmp != nil {
					iw, ih = bmp.Size()
				}
				m.dispatch(inst, loadID, map[string]any{"src": src, "width": iw, "height": ih})
			}
		} else if primarySrc == nil && errorID != "" && m.isImageFailed(src) {
			token := "err:" + src
			if inst.ImageNotified[key] != token {
				inst.ImageNotified[key] = token
				m.dispatch(inst, errorID, map[string]any{"src": src})
			}
		}
	}

	if hideWhenEmpty && imgSrc == nil {
		return ui.Element{}
	}

	// 未显式指定 width/height 但给了 maxWidth/maxHeight 时，按自然宽高比等比缩放（不放大超过原图）
	naturalFit := w <= 0 && h <= 0 && (maxW > 0 || maxH > 0) && !isAbsolute &&
		propStr(p, "width") != "full" && propStr(p, "height") != "full"
	if naturalFit {
		if maxW <= 0 {
			maxW = 460
		}
		if maxH <= 0 {
			maxH = 160
		}
		w, h = maxW*0.75, maxH*0.75
		if bmp, ok := imgSrc.(*ui.Bitmap); ok && bmp != nil {
			bw, bh := bmp.Size()
			if bw > 0 && bh > 0 {
				scale := min(maxW/float32(bw), maxH/float32(bh))
				if scale > 1 {
					scale = 1
				}
				w = float32(bw) * scale
				h = float32(bh) * scale
			}
		}
	}

	if !transparent {
		box.Background(t.CoverBg)
		if propStr(p, "overflow") == "" && propBoolDefault(p, "clip", true) {
			box.Clip()
		}
	}

	var imgLayoutEvents map[string]string
	if len(n.Events) > 0 {
		for k, v := range n.Events {
			if k == "press" || k == "load" || k == "error" {
				continue
			}
			if imgLayoutEvents == nil {
				imgLayoutEvents = make(map[string]string, len(n.Events))
			}
			imgLayoutEvents[k] = v
		}
	}
	m.applyLayoutPropsWithHover(c, box, t, p, imgLayoutEvents, inst, parentHovered)

	if !isAbsolute {
		_, hasWPct := propPercent(p, "width")
		_, hasHPct := propPercent(p, "height")
		ar := propFloat(p, "aspectRatio")
		if w > 0 {
			box.Width(w)
		} else if !hasWPct && (propStr(p, "width") == "full" || !naturalFit) {
			box.FillWidth()
		}
		if h > 0 {
			box.Height(h)
		} else if propStr(p, "height") == "full" {
			box.FillHeight()
		} else if hasHPct {
			// 已由 applySizeProps 设定 HeightPercent
		} else if ar > 0 {
			if w > 0 {
				box.Height(w / ar)
			}
		} else if !naturalFit {
			box.Height(160)
		}
	}

	if previewable || pressID != "" {
		box.Cursor(ui.CursorPointer)
		if hoverBorder {
			if box.Hovered() {
				box.Border(1.5, theme.White.Alpha(0.85))
			} else {
				box.Border(t.HL, theme.White.Alpha(0.22))
			}
		}
		box.OnClick(func() {
			if previewable && src != "" {
				inst.PreviewSrc = src
				inst.PreviewOpen = true
			}
			if pressID != "" {
				m.dispatch(inst, pressID, src)
			}
		})
	}
	box.Children(func() {
		if imgSrc != nil {
			img := ui.Image(c, imgSrc).Fill().Fit(fit)
			if ox, oy, ok := parseObjectPosition(p["objectPosition"]); ok {
				img.ObjectPosition(ox, oy)
			}
			if blurRadius > 0 {
				img.Blur(blurRadius)
			}
		}
	})
	return box
}

func (m *Manager) renderTable(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots) ui.Element {
	p := n.Props
	rowPressID := eventID(n, "rowPress")
	sortID := eventID(n, "sort")
	sortBy := propStr(p, "sortBy")
	sortOrder := propStr(p, "sortOrder")
	striped := propBool(p, "striped")
	emptyText := propStr(p, "emptyText")
	maxHeight := propFloat(p, "maxHeight")

	type colDef struct {
		Key        string
		Label      string
		Width      float32
		FixedWidth float32
		Align      string
		Sortable   bool
	}
	var cols []colDef
	if rawCols, ok := p["columns"].([]any); ok {
		for _, item := range rawCols {
			if mp, ok := item.(map[string]any); ok {
				cols = append(cols, colDef{
					Key:        strVal(mp["key"]),
					Label:      strVal(mp["label"]),
					Width:      propFloat(mp, "width"),
					FixedWidth: propFloat(mp, "fixedWidth"),
					Align:      propStr(mp, "align"),
					Sortable:   propBool(mp, "sortable"),
				})
			} else if s, ok := item.(string); ok {
				cols = append(cols, colDef{Key: s, Label: s})
			}
		}
	}
	rawRows, _ := p["rows"].([]any)

	// Custom cell VNodes keyed by "cell:<rowIdx>:<colKey>"
	var cellMap map[string]*plugin.UINode
	if len(n.Children) > 0 {
		cellMap = make(map[string]*plugin.UINode, len(n.Children))
		for _, ch := range n.Children {
			if ch != nil && ch.Key != "" {
				cellMap[ch.Key] = ch
			}
		}
	}

	box := ui.Column(c.Key(key)).FillWidth().Radius(t.PanelRadius(8)).Clip().Border(t.HL, t.PanelBorder).
		Background(t.IfGlass(
			t.Themed("cardBg", t.CardBg, t.Pick(theme.White.Alpha(0.8), theme.Brand900.Alpha(0.5))),
			theme.White.Alpha(0.1), theme.Black.Alpha(0.1),
		))
	sb := ui.Local(box, "table-scroll", func() components.ScrollBar { return components.ScrollBar{} })

	sizeCell := func(e ui.Element, col colDef) ui.Element {
		if col.FixedWidth > 0 {
			return e.Width(col.FixedWidth).Shrink(0)
		}
		g := col.Width
		if g <= 0 {
			g = 1
		}
		return e.Grow(g).Basis(0).MinWidth(0)
	}
	alignCell := func(e ui.Element, align string) ui.Element {
		switch align {
		case "center":
			return e.Justify(ui.Center)
		case "end":
			return e.Justify(ui.End)
		default:
			return e.Justify(ui.Start)
		}
	}

	gutter := float32(0)
	if maxHeight > 0 && sb.Overflowing() {
		gutter = t.Gutter()
	}

	theadBg := t.IfGlass(
		t.Themed("panelBg", t.PanelBg, t.Pick(theme.Brand50.Alpha(0.95), theme.Brand800.Alpha(0.95))),
		theme.White.Alpha(0.2), theme.Black.Alpha(0.3),
	)
	headColor := t.Themed("textMuted", t.TextMuted, t.Pick(theme.Brand600, theme.Brand300))
	headBorder := t.PanelBorder
	rowHoverBg := t.Themed("listFocus", t.ListFocus, t.Pick(theme.Brand50.Alpha(0.8), theme.Brand800.Alpha(0.7)))
	stripeBg := t.Pick(theme.Brand50.Alpha(0.6), theme.White.Alpha(0.03))

	box.Children(func() {
		if len(cols) > 0 {
			ui.Row(c.Key(key+"-hdr")).FillWidth().Padding(0, gutter, 0, 0).AlignItems(ui.Stretch).Background(theadBg).Children(func() {
				for _, col := range cols {
					colCopy := col
					th := alignCell(sizeCell(ui.Row(c.Key(key+"-h-"+col.Key)), col), col.Align).
						Padding(8, 12).Gap(4).AlignItems(ui.Center).
						BorderWidth(0, 0, t.HL, 0).BorderColor(headBorder)
					if col.Sortable {
						th.Cursor(ui.CursorPointer)
						if th.Hovered() {
							th.Background(t.Text.Alpha(0.04))
						}
						th.OnClick(func() {
							if sortID == "" {
								return
							}
							nextOrder := "asc"
							if sortBy == colCopy.Key && sortOrder == "asc" {
								nextOrder = "desc"
							}
							m.dispatch(inst, sortID, map[string]any{"key": colCopy.Key, "order": nextOrder})
						})
					}
					th.Children(func() {
						txtColor := headColor
						if col.Sortable && sortBy == col.Key {
							txtColor = t.TextStrong
						}
						components.Text(c, col.Label, theme.TextXS, theme.WeightSemibold, txtColor).SingleLine()
						if col.Sortable {
							iconName := "chevron-down"
							iconCol := t.TextFaint.Alpha(0.55)
							if sortBy == col.Key {
								iconCol = t.AccentText
								if sortOrder == "asc" {
									iconName = "chevron-up"
								} else {
									iconName = "chevron-down"
								}
							}
							components.Icon(c, iconName, 14, iconCol)
						}
					})
				}
			})
		}

		if len(rawRows) == 0 {
			if emptyText != "" {
				ui.Column(c.Key(key+"-empty")).FillWidth().Padding(24).AlignItems(ui.Center).Children(func() {
					components.Text(c, emptyText, theme.TextSM, theme.WeightNormal, t.TextFaint)
				})
			}
			return
		}

		body := func() {
			for i, rawRow := range rawRows {
				rowMap, _ := rawRow.(map[string]any)
				rIdx := i
				row := ui.Row(c.Key(fmt.Sprintf("%s-r%d", key, i))).FillWidth().AlignItems(ui.Stretch).
					BorderWidth(0, 0, t.HL, 0).BorderColor(t.Divider.Alpha(0.5))
				if striped && i%2 == 1 {
					row.Background(stripeBg)
				}
				if row.Hovered() {
					row.Background(rowHoverBg)
				}
				if rowPressID != "" {
					row.Cursor(ui.CursorPointer)
					row.OnClick(func() {
						m.dispatch(inst, rowPressID, map[string]any{"index": rIdx, "row": rowMap})
					})
				}
				row.Transition(theme.ColorsTransition(150 * time.Millisecond)).Children(func() {
					for _, col := range cols {
						cellKey := fmt.Sprintf("cell:%d:%s", i, col.Key)
						td := alignCell(sizeCell(ui.Row(c.Key(fmt.Sprintf("%s-r%d-%s", key, i, col.Key))), col), col.Align).
							Padding(8, 12).AlignItems(ui.Center)
						td.Children(func() {
							if custom, ok := cellMap[cellKey]; ok && custom != nil {
								if custom.Type == "Box" && propBool(custom.Props, "__cellSlot") {
									for ci, ch := range custom.Children {
										m.renderNode(c, t, inst, ch, fmt.Sprintf("%s-r%d-%s-%d", key, i, col.Key, ci), natives)
									}
								} else {
									m.renderNode(c, t, inst, custom, fmt.Sprintf("%s-r%d-%s-v", key, i, col.Key), natives)
								}
								return
							}
							val := ""
							if rowMap != nil {
								val = strVal(rowMap[col.Key])
							}
							components.Text(c, val, theme.TextSM, theme.WeightNormal, t.Text).SingleLine()
						})
					}
				})
			}
		}

		if maxHeight <= 0 {
			body()
			return
		}
		maxH := max(0, maxHeight-34-3*t.HL)
		components.ScrollArea(c, t, key+"-scroll", sb, func(w ui.Element) { w.FillWidth().MaxHeight(maxH) }, func(sc ui.Element) {
			sc.Children(func() {
				ui.Column(c).FillWidth().Padding(0, gutter, 0, 0).Children(body)
			})
		})
	})

	applyFlexItemProps(box, p)
	return box
}

func (m *Manager) renderCodeBlock(c *ui.Context, t *theme.Theme, key string, p map[string]any) ui.Element {
	code, lang := propStr(p, "code"), propStr(p, "language")
	copyable := propBool(p, "copyable")
	services := c.Services()
	bg := t.Pick(theme.Brand100, theme.Brand900)
	border := t.Divider
	el := ui.Column(c.Key(key)).FillWidth().Radius(8).Clip().Background(bg).Border(t.HL, border).Children(func() {
		if lang != "" || copyable {
			ui.Row(c).FillWidth().Padding(4, 10).AlignItems(ui.Center).Justify(ui.SpaceBetween).
				BorderWidth(0, 0, t.HL, 0).BorderColor(border).Children(func() {
				components.Text(c, lang, theme.TextXS, theme.WeightMedium, t.TextMuted)
				if copyable {
					better.Button(c, t, key+"-copy", better.ButtonProps{
						Label:   locales.NativePluginsCopyCode(),
						Variant: better.ButtonGhost,
						Size:    better.ButtonSM,
						OnClick: func() {
							services.WriteClipboard(code)
							m.env.Toast(c, env.Success(locales.NativePluginsCopied()))
						},
					})
				}
			})
		}
		ui.Box(c).FillWidth().Padding(10).Children(func() {
			el := components.Text(c, code, theme.TextXS, theme.WeightNormal, t.TextStrong).Selectable()
			if mf := theme.ActiveMonoFont(); mf != "" {
				el.Font(mf)
			}
		})
	})
	applyFlexItemProps(el, p)
	return el
}

type marqueeState struct {
	offset        float32
	lastTick      time.Time
	wasRunning    bool
	askedFrame    bool
	emittedOV     bool
	lastOverflow  bool
	lastContainer int
	lastContent   int
	measuredW     float32
}

// renderMarquee 提供原生 60fps 溢出感知无缝循环滚动容器：
// 默认 auto=true，内容未超出容器宽度时静态排布（支持 idleJustify 对齐），超出后自动无缝循环滚动；
// 默认 pauseOnHover=true，悬停时原地平滑暂停且不回跳，所有时间推进基于帧时钟 c.Now()。
func (m *Manager) renderMarquee(c *ui.Context, t *theme.Theme, inst *Instance, key string, n *plugin.UINode, natives NativeSlots, parentHovered bool) ui.Element {
	p := n.Props
	wrap := ui.Row(c.Key(key))
	if p["width"] == nil && propFloat(p, "grow") <= 0 {
		wrap.FillWidth()
	}
	if p["minWidth"] == nil {
		wrap.MinWidth(0)
	}
	m.applyLayoutPropsWithHover(c, wrap, t, p, n.Events, inst, parentHovered)
	// gap 属于内部条目行，不作用在外层包装器上。
	wrap.Gap(0)
	if propStr(p, "overflow") == "" {
		if clipVal, hasClip := p["clip"]; !hasClip || clipVal != false {
			wrap.ClipX()
		}
	}

	gap := propSpacing(p, "gap")
	if p["gapX"] != nil {
		gap = propSpacing(p, "gapX")
	}
	repeatGap := propSpacing(p, "repeatGap")
	if p == nil || p["repeatGap"] == nil {
		if gap > 0 {
			repeatGap = gap
		} else {
			repeatGap = 24
		}
	}
	auto := propBoolDefault(p, "auto", true)
	pauseOnHover := propBoolDefault(p, "pauseOnHover", true)
	pausedProp := propBool(p, "paused")
	dirRight := propStr(p, "direction") == "right"
	speed := propFloat(p, "speed")
	if speed <= 0 {
		speed = 48
	}
	durationMs := propFloat(p, "duration")
	idleJustify := ui.Start
	if j, ok := mapJustify(propStr(p, "idleJustify")); ok {
		idleJustify = j
	} else if j, ok := mapJustify(propStr(p, "justify")); ok {
		idleJustify = j
	}
	itemAlign, hasItemAlign := mapAlign(propStr(p, "align"))

	st := ui.Local(wrap, "marquee-state", func() marqueeState { return marqueeState{} })
	if len(n.Children) == 0 {
		st.measuredW = 0
	}

	_, padR, _, padL, _ := resolvePaddingValues(p)
	wrapLB := wrap.LayoutBounds()
	containerW := max(float32(0), wrapLB.W-padL-padR)
	contentW := st.measuredW

	if (wrapLB.W <= 0 || (len(n.Children) > 0 && contentW <= 0)) && !st.askedFrame {
		st.askedFrame = true
		c.Invalidate()
	}

	measured := wrapLB.W > 0 && (len(n.Children) == 0 || contentW > 0)
	overflow := measured && contentW > containerW+1

	if ovID := eventID(n, "overflowChange", "OverflowChange"); ovID != "" && measured {
		cw := int(math.Round(float64(containerW)))
		ctw := int(math.Round(float64(contentW)))
		if !st.emittedOV || overflow != st.lastOverflow || cw != st.lastContainer || ctw != st.lastContent {
			st.emittedOV = true
			st.lastOverflow = overflow
			st.lastContainer = cw
			st.lastContent = ctw
			m.dispatch(inst, ovID, map[string]any{
				"overflow":       overflow,
				"containerWidth": containerW,
				"contentWidth":   contentW,
			})
		}
	}

	cycle := contentW + repeatGap
	shouldScroll := measured && len(n.Children) > 0 && cycle > 0 && (!auto || overflow)
	isPaused := pausedProp || (pauseOnHover && wrap.Hovered())

	var translateX float32
	copies := 1
	if !shouldScroll {
		st.offset = 0
		st.wasRunning = false
		wrap.Justify(idleJustify)
	} else {
		wrap.Justify(ui.Start)
		now := c.Now()
		if !isPaused {
			if st.wasRunning && !st.lastTick.IsZero() {
				dt := float32(now.Sub(st.lastTick).Seconds())
				if dt < 0 {
					dt = 0
				} else if dt > 0.1 {
					dt = 0.1
				}
				pxPerSec := speed
				if durationMs > 0 {
					pxPerSec = cycle / (durationMs / 1000)
				}
				st.offset = float32(math.Mod(float64(st.offset+dt*pxPerSec), float64(cycle)))
			}
			st.lastTick = now
			st.wasRunning = true
			_ = wrap.Loop("marquee-drive", time.Second, ui.Linear)
		} else {
			st.wasRunning = false
			st.lastTick = now
		}
		if dirRight {
			translateX = -(cycle - st.offset)
		} else {
			translateX = -st.offset
		}
		copies = max(2, int(math.Ceil(float64(containerW)/float64(cycle)))+1)
		if copies > 16 {
			copies = 16
		}
	}

	renderCopy := func(copyKey string) ui.Element {
		row := ui.Row(c.Key(copyKey)).Gap(gap).Shrink(0)
		if hasItemAlign {
			row.AlignItems(itemAlign)
		}
		row.Children(func() {
			for i, child := range n.Children {
				m.renderNodeWithHover(c, t, inst, child, fmt.Sprintf("%s-%d", copyKey, i), natives, parentHovered)
			}
		})
		return row
	}

	wrap.Children(func() {
		track := ui.Row(c.Key(key + "-track")).Shrink(0)
		if hasItemAlign {
			track.AlignItems(itemAlign)
		}
		if shouldScroll {
			track.Translate(translateX, 0)
		}
		track.Children(func() {
			first := renderCopy(key + "-a")
			if fw := first.LayoutBounds().W; fw > 0 {
				prevW := st.measuredW
				st.measuredW = fw
				if prevW == 0 || (math.Abs(float64(fw-prevW)) > 0.5 && (fw > containerW+1) != overflow) {
					c.Invalidate()
				}
			}
			for copyIdx := 1; copyIdx < copies; copyIdx++ {
				if repeatGap > 0 {
					ui.Box(c.Key(fmt.Sprintf("%s-sp-%d", key, copyIdx))).Width(repeatGap).Shrink(0)
				}
				renderCopy(fmt.Sprintf("%s-copy-%d", key, copyIdx))
			}
		})
	})

	return wrap
}
