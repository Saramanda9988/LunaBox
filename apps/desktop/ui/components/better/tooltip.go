package better

import (
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/theme"
)

// tooltipDelay 是 BetterTooltip 的默认 delay。
const tooltipDelay = 300 * time.Millisecond

type tooltipSide uint8

const (
	tooltipTop tooltipSide = iota
	tooltipRight
)

// Tooltip 对应 BetterTooltip（side="top"）：悬停 300ms 后在 anchor 上方 8px 处显示
// rounded-md px-2.5 py-1.5 text-xs font-medium 的提示，max-w-72。文字不换行，用于短的提示。
func Tooltip(c *ui.Context, t *theme.Theme, anchor ui.Element, content string) {
	tooltip(c, t, anchor, content, false, tooltipTop)
}

// TooltipRight 同 Tooltip，但显示在 anchor 右侧 8px 处（用于收起的侧边栏等左边缘图标）。
func TooltipRight(c *ui.Context, t *theme.Theme, anchor ui.Element, content string) {
	tooltip(c, t, anchor, content, false, tooltipRight)
}

// TooltipWrap 同 Tooltip，但最宽 360（原版没有），文字超出时换行（content 里的换行符也换行），用于较长的提示。
func TooltipWrap(c *ui.Context, t *theme.Theme, anchor ui.Element, content string) {
	tooltip(c, t, anchor, content, true, tooltipTop)
}

// showTooltipNow 让 anchor 的提示立刻显示（点击问号时），不等悬停的延迟；指针离开后照常收起。
func showTooltipNow(c *ui.Context, anchor ui.Element) {
	*ui.Local(anchor, "tooltip", func() time.Time { return time.Time{} }) = c.Now().Add(-tooltipDelay)
}

func tooltip(c *ui.Context, t *theme.Theme, anchor ui.Element, content string, wrap bool, side tooltipSide) {
	maxW := float32(288)
	if wrap {
		maxW = 360
	}
	since := ui.Local(anchor, "tooltip", func() time.Time { return time.Time{} })
	if !anchor.Hovered() {
		*since = time.Time{}
		return
	}
	now := c.Now()
	if since.IsZero() {
		*since = now
	}
	if wait := tooltipDelay - now.Sub(*since); wait > 0 {
		c.After(wait)
		return
	}
	at, self := ui.AnchorTop, ui.AnchorBottom
	tx, ty := float32(0), float32(-8)
	if side == tooltipRight {
		at, self = ui.AnchorRight, ui.AnchorLeft
		tx, ty = 8, 0
	}
	ui.Overlay(c, func() {
		components.AttachPopover(ui.Box(c), anchor, at, self).Translate(tx, ty).
			Padding(6, 10).Radius(t.PanelRadius(6)).MaxWidth(maxW).Background(t.TooltipBg).Border(t.HL, t.TooltipBorder).
			PassThrough().DrawOver(func(p *ui.Painter, r ui.Rect) {
			if side == tooltipRight {
				p.FillPath(tooltipArrow(r.X, r.Y+r.H/2), t.TooltipBg)
			} else {
				p.FillPath(tooltipArrow(r.X+r.W/2, r.Y+r.H), t.TooltipBg)
			}
		}).Children(func() {
			text := components.Text(c, content, theme.TextXS, theme.WeightMedium, t.TooltipText)
			if !wrap {
				text.NoWrap()
			}
		})
	})
}

// tooltipArrow 对应 h-2 w-2 rotate-45 的箭头：8px 方块转 45° 后中心落在下边框中点 (cx, cy)，
// 画在内容之后，盖住那一段边框。
func tooltipArrow(cx, cy float32) *ui.Path {
	const d = 5.657 // 4√2，转 45° 后的半对角线
	p := &ui.Path{}
	p.MoveTo(cx, cy-d).LineTo(cx+d, cy).LineTo(cx, cy+d).LineTo(cx-d, cy)
	return p.Close()
}
