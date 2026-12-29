package components

import (
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/desktop/ui/theme"
)

const (
	marqueeStartDelay   = 250 * time.Millisecond
	marqueeEndPause     = 900 * time.Millisecond
	marqueeStartPause   = 900 * time.Millisecond
	marqueeForwardSpeed = float32(42)            // 向左滚动速度（DIP/s）
	marqueeBackSpeed    = float32(72)            // 回滚速度（DIP/s）
	marqueeMinForward   = 350 * time.Millisecond // 短溢出时的最短正向滚动时长
	marqueeMinBack      = 300 * time.Millisecond
	marqueeMaxBack      = 1200 * time.Millisecond
	marqueeRampRatio    = float32(0.12) // 正向滚动起止加减速占比
	marqueeOverflowEps  = float32(1)
)

type marqueeState struct {
	text       string
	family     string
	lang       string
	size       float32
	weight     int
	layout     *ui.TextLayout
	textW      float32
	textH      float32
	hoverStart time.Time
}

// MarqueeText 构建单行文字：静止或未溢出时与 Text(...).SingleLine() 一致，
// active 为 true 且内容超出容器宽度时，停顿片刻后在绘制层水平来回滚动展示完整标题。
// 滚动由 Painter.AnimationFrame / Painter.After 驱动，只重绘不重建视图树。
func MarqueeText(c *ui.Context, key any, s string, f theme.FontStep, weight int, color ui.Color, active bool) ui.Element {
	return MarqueeTextMargin(c, key, s, f, weight, color, active, 0, 0, 0, 0)
}

// MarqueeTextMargin 同 MarqueeText，另带外边距。
func MarqueeTextMargin(c *ui.Context, key any, s string, f theme.FontStep, weight int, color ui.Color, active bool, top, right, bottom, left float32) ui.Element {
	wrap := ui.Box(c.Key(key)).FillWidth().Height(f.Line).Margin(top, right, bottom, left)
	st := ui.Local(wrap, "marquee", func() marqueeState { return marqueeState{} })
	if !active || s == "" || c.Preferences().ReduceMotion {
		st.hoverStart = time.Time{}
		wrap.Children(func() {
			Text(c, s, f, weight, color).SingleLine()
		})
		return wrap
	}

	line := singleLineText(s)
	family := marqueeFontFamily(c)
	lang := c.Locale()
	if st.layout == nil || st.text != line || st.family != family || st.lang != lang || st.size != f.Size || st.weight != weight {
		st.layout = ui.ShapeText(line, ui.Font{Family: family, Size: f.Size, Weight: weight}, 0)
		st.textW, st.textH = st.layout.Size()
		st.text, st.family, st.lang, st.size, st.weight = line, family, lang, f.Size, weight
		st.hoverStart = time.Time{}
	}

	now := c.Now()
	availW := wrap.LayoutBounds().W
	if availW <= 0 {
		// 首帧还没有上一帧布局宽度：先保持省略号，等待停顿结束后再按实际宽度判断。
		if st.hoverStart.IsZero() {
			st.hoverStart = now
		}
		if wait := marqueeStartDelay - now.Sub(st.hoverStart); wait > 0 {
			c.After(wait)
		} else {
			c.AnimationFrame()
		}
		wrap.Children(func() {
			Text(c, s, f, weight, color).SingleLine()
		})
		return wrap
	}

	if st.textW <= availW+marqueeOverflowEps {
		st.hoverStart = time.Time{}
		wrap.Children(func() {
			Text(c, s, f, weight, color).SingleLine()
		})
		return wrap
	}

	if st.hoverStart.IsZero() {
		st.hoverStart = now
	}
	scrollStart := st.hoverStart.Add(marqueeStartDelay)
	if wait := scrollStart.Sub(now); wait > 0 {
		// 悬停初始停顿期间保留省略号，避免指针快速扫过卡片时文字闪烁。
		c.After(wait)
		wrap.Children(func() {
			Text(c, s, f, weight, color).SingleLine()
		})
		return wrap
	}

	layout, textW, textH := st.layout, st.textW, st.textH
	wrap.Label(s).Draw(func(p *ui.Painter, r ui.Rect) {
		if r.W <= 0 || r.H <= 0 {
			return
		}
		y := r.Y + (r.H-textH)/2
		overflow := textW - r.W
		if overflow <= marqueeOverflowEps {
			p.TextLayout(layout, r.X, y, color)
			return
		}
		elapsed := p.Now().Sub(scrollStart)
		if elapsed < 0 {
			elapsed = 0
		}
		offset, wait := marqueeOffset(elapsed, overflow)
		// 只裁剪左右边界，上下留出字形溢出余量，避免截掉高字母或中文笔画。
		padY := max(0, (textH-r.H)/2) + 2
		clip := ui.Rect{X: r.X, Y: r.Y - padY, W: r.W, H: r.H + 2*padY}
		p.Clip(clip, 0, func() {
			p.TextLayout(layout, r.X-offset, y, color)
		})
		if wait > time.Millisecond {
			p.After(wait)
		} else {
			p.AnimationFrame()
		}
	})
	return wrap
}

// marqueeOffset 计算跑马灯在 elapsed 时刻的水平偏移量（DIP）以及下次重绘前的停顿时间。
// wait == 0 表示正处于运动阶段，需要逐帧重绘；wait > 0 表示处于首尾停顿阶段。
func marqueeOffset(elapsed time.Duration, overflow float32) (offset float32, wait time.Duration) {
	if overflow <= 0 {
		return 0, 0
	}
	fwdDur := marqueeDuration(overflow, marqueeForwardSpeed, marqueeMinForward, 0)
	backDur := marqueeDuration(overflow, marqueeBackSpeed, marqueeMinBack, marqueeMaxBack)
	cycle := fwdDur + marqueeEndPause + backDur + marqueeStartPause
	t := elapsed % cycle

	if t < fwdDur {
		p := float32(t) / float32(fwdDur)
		return overflow * softLinear(p, marqueeRampRatio), 0
	}
	t -= fwdDur
	if t < marqueeEndPause {
		return overflow, marqueeEndPause - t
	}
	t -= marqueeEndPause
	if t < backDur {
		p := float32(t) / float32(backDur)
		s := p * p * (3 - 2*p)
		return overflow * (1 - s), 0
	}
	t -= backDur
	return 0, marqueeStartPause - t
}

func marqueeDuration(distance, speed float32, minDur, maxDur time.Duration) time.Duration {
	d := time.Duration(float64(distance) / float64(speed) * float64(time.Second))
	if d < minDur {
		d = minDur
	}
	if maxDur > 0 && d > maxDur {
		d = maxDur
	}
	return d
}

// softLinear 是带对称二次加减速过渡的匀速曲线：首尾 r 比例平滑起停，中间保持匀速阅读。
func softLinear(p, r float32) float32 {
	if p <= 0 {
		return 0
	}
	if p >= 1 {
		return 1
	}
	if r <= 0 || r >= 0.5 {
		return p
	}
	switch {
	case p < r:
		return p * p / (2 * r * (1 - r))
	case p > 1-r:
		q := 1 - p
		return 1 - q*q/(2*r*(1-r))
	default:
		return (p - r/2) / (1 - r)
	}
}

func singleLineText(s string) string {
	if !strings.ContainsAny(s, "\r\n") {
		return s
	}
	s = strings.ReplaceAll(s, "\r\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	return strings.ReplaceAll(s, "\n", " ")
}

func marqueeFontFamily(c *ui.Context) string {
	if theme.UIFont != "" {
		return theme.UIFont
	}
	if f := theme.ActiveUIFont(); f != "" {
		return f
	}
	if th := c.Theme(); th != nil {
		return th.Font
	}
	return ""
}
