package better

import (
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/theme"
)

// textareaResizeGripSize 是右下角垂直缩放手柄的命中区尺寸（DIP），与浏览器 <textarea> 右下角手柄一致。
const textareaResizeGripSize float32 = 16

type textareaResizeState struct {
	customized bool    // 用户是否拖动调整过高度
	height     float32 // 拖动后的目标高度
	resizing   bool    // 是否正在拖动
	dragH      float32 // 拖动中的未截断高度，避免拉过最小高度后反向拖回时粘滞
}

// TextareaProps 是多行输入框的属性。
type TextareaProps struct {
	Placeholder string
	Label       string         // 无障碍名称，默认用 Placeholder
	Rows        int            // rows，决定默认高度，默认 3
	Font        theme.FontStep // 默认 text-base
	Disabled    bool
	Borderless  bool // 透明无边框模式：融入外层自定义卡片容器（如对话输入卡片）
	NoResize    bool // 禁用右下角垂直拖动调整高度（Borderless 模式也会自动禁用）
}

// Textarea 是与浏览器 <textarea> 对齐的多行输入框：
// border-brand-300 dark:border-brand-600 bg-white dark:bg-brand-700，聚焦时 ring-2 ring-neutral-500；
// 默认支持右下角上下拖动拉长或缩小高度（最小 1 行），Borderless 或 NoResize 时不显示缩放手柄。
// 返回内部的输入框元素，调用方用 Changed / Focused 观察编辑与焦点，也可以再设阴影、圆角等样式；
// 若需要在外层加外边距，请加在父容器或相邻元素上，避免把缩放手柄与文本框错开。
func Textarea(c *ui.Context, t *theme.Theme, key string, value *string, p TextareaProps) ui.Element {
	ta, _ := TextareaWithContainer(c, t, key, value, p)
	return ta
}

// TextareaWithContainer 返回输入框和参与父级布局的元素，禁用缩放时两者相同。
func TextareaWithContainer(c *ui.Context, t *theme.Theme, key string, value *string, p TextareaProps) (ui.Element, ui.Element) {
	f := p.Font
	if f.Size == 0 {
		f = theme.TextBase
	}
	rows := p.Rows
	if rows <= 0 {
		rows = 3
	}
	padY, padX := float32(8), float32(12)
	extraH := float32(16) + 2*t.HL
	if p.Borderless {
		padY, padX = 2, 2
		extraH = 4
	}
	defaultH := float32(rows)*f.Line + extraH

	buildInput := func(k string) ui.Element {
		ta := ui.TextAreaBase(c.Key(k), value).FillWidth().Padding(padY, padX).
			Height(defaultH).FontSize(f.Size).FixedLineHeight(f.Line).TextColor(t.TextStrong).
			Placeholder(p.Placeholder)
		if !p.Borderless {
			ta.Radius(t.ControlRadius(6))
		}
		if theme.UIFont != "" {
			ta.Font(theme.UIFont)
		}
		label := p.Label
		if label == "" {
			label = p.Placeholder
		}
		if label != "" {
			ta.Label(label)
		}
		if p.Borderless {
			ta.Background(ui.Transparent).FocusRing(false)
		} else {
			bg, border := t.FieldColors() // glass-input
			ta.Background(bg).Border(t.HL, border).Transition(theme.ColorsTransition(150 * time.Millisecond))
			if ta.Focused() {
				ta.Shadow(0, 0, 0, 2, t.FieldFocus())
			}
		}
		return ta
	}

	if p.Borderless || p.NoResize {
		ta := buildInput(key)
		if p.Disabled {
			components.Disable(ta, 0.6)
		}
		return ta, ta
	}

	minH := min(defaultH, f.Line+extraH)
	wrap := ui.Box(c.Key(key)).FillWidth()
	if p.Disabled {
		components.Disable(wrap, 0.6)
	}
	var ta ui.Element
	wrap.Children(func() {
		ta = buildInput("input")
		TextareaResizer(c, t, wrap, ta, defaultH, minH, wrap.IsDisabled())
	})
	return ta, wrap
}

// TextareaResizer 在包着多行输入框的容器右下角挂载与浏览器 <textarea> 一致的垂直缩放手柄：
// 上下拖动可拉长或缩小高度（不小于 minH），松手后保持用户调好的高度；同时给文本框设置底部滚动条内缩，
// 避免滚动条滑块与右下角手柄重叠。必须在 container.Children 内、创建 ta 之后调用。
func TextareaResizer(c *ui.Context, t *theme.Theme, container, ta ui.Element, defaultH, minH float32, disabled bool) float32 {
	if minH <= 0 {
		minH = defaultH
	}
	if defaultH < minH {
		defaultH = minH
	}
	ta.ScrollbarInsets(0, 0, textareaResizeGripSize, 0)

	st := ui.Local(container, "textarea-resize", func() textareaResizeState { return textareaResizeState{} })
	grip := ui.Box(c.Key("resizer")).Absolute().Bottom(0).Right(0).
		Size(textareaResizeGripSize, textareaResizeGripSize).KeepFocus()

	if !disabled {
		grip.Cursor(ui.CursorResizeNS)
		_, dy, pressed := grip.Dragged()
		switch {
		case pressed:
			if !st.resizing {
				st.resizing = true
				if st.customized {
					st.dragH = max(minH, st.height)
				} else {
					st.dragH = defaultH
				}
			}
			if dy != 0 {
				st.dragH += dy
				st.height = max(minH, st.dragH)
				st.customized = true
			}
		case st.resizing:
			st.resizing = false
		}
	} else {
		st.resizing = false
	}

	height := defaultH
	if st.customized {
		height = max(minH, st.height)
	}
	ta.Height(height)

	gripColor := t.FieldPlaceholder()
	if !disabled {
		switch {
		case st.resizing:
			gripColor = t.Text
		case grip.Hovered():
			gripColor = t.TextMuted
		}
	}
	gripColor = grip.AnimateColor("grip", gripColor, theme.Tween(150*time.Millisecond))
	grip.Draw(func(p *ui.Painter, r ui.Rect) {
		drawTextareaResizeGrip(p, r, gripColor)
	})
	return height
}

// drawTextareaResizeGrip 在右下角画两条 45° 斜线，对齐浏览器 <textarea> 的缩放指示符。
func drawTextareaResizeGrip(p *ui.Painter, r ui.Rect, c ui.Color) {
	const (
		inset   float32 = 4
		strokeW float32 = 1.2
	)
	x2, y2 := r.X+r.W-inset, r.Y+r.H-inset
	p.StrokePolyline([][2]float32{{x2 - 6.5, y2}, {x2, y2 - 6.5}}, strokeW, c)
	p.StrokePolyline([][2]float32{{x2 - 2.5, y2}, {x2, y2 - 2.5}}, strokeW, c)
}
