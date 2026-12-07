package better

import (
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/theme"
)

// TextareaProps 是多行输入框的属性。
type TextareaProps struct {
	Placeholder string
	Label       string         // 无障碍名称，默认用 Placeholder
	Rows        int            // rows，决定高度，默认 3
	Font        theme.FontStep // 默认 text-base
	Disabled    bool
	Borderless  bool // 透明无边框模式：融入外层自定义卡片容器（如对话输入卡片）
}

// Textarea 是原版 <textarea className="glass-input w-full px-3 py-2 border rounded-md resize-none ..."> 的默认样式：
// border-brand-300 dark:border-brand-600 bg-white dark:bg-brand-700，聚焦时 ring-2 ring-neutral-500。
// 返回输入框元素，调用方可以再改圆角、内边距、颜色（如评价页的 rounded-xl bg-brand-50 px-5 py-4）。
func Textarea(c *ui.Context, t *theme.Theme, key string, value *string, p TextareaProps) ui.Element {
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
	ta := ui.TextAreaBase(c.Key(key), value).FillWidth().Padding(padY, padX).
		Height(float32(rows)*f.Line + extraH).FontSize(f.Size).FixedLineHeight(f.Line).TextColor(t.TextStrong).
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
	if p.Disabled {
		components.Disable(ta, 0.6)
	}
	return ta
}
