package better

import (
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/desktop/ui/theme"
)

type textareaHarness struct {
	th      *theme.Theme
	value   string
	focused bool
	changed int
	tt      *ui.Tester
}

func newTextareaHarness(dark bool, p TextareaProps) *textareaHarness {
	h := &textareaHarness{
		th:    theme.New(dark, 1.5),
		value: "Line 1\nLine 2\nLine 3\nLine 4\nLine 5\nLine 6\nLine 7\nLine 8",
	}
	if p.Label == "" {
		p.Label = "Summary"
	}
	h.tt = ui.NewTester(func(c *ui.Context) {
		c.Root().Background(h.th.AppBg)
		ui.Column(c).FillWidth().Padding(20).Children(func() {
			ta := Textarea(c, h.th, "summary", &h.value, p)
			h.focused = ta.Focused()
			if ta.Changed() {
				h.changed++
			}
		})
	}, 520, 480)
	h.tt.SetScale(1.5)
	h.tt.SetDark(dark)
	h.tt.Frame()
	return h
}

func (h *textareaHarness) bounds(t *testing.T, label string) ui.Rect {
	t.Helper()
	r, ok := h.tt.Find(label)
	if !ok {
		t.Fatalf("textarea %q not found in %q", label, h.tt.Texts())
	}
	return r
}

func dragCorner(tt *ui.Tester, r ui.Rect, dy float32) {
	x, y := r.X+r.W-4, r.Y+r.H-4
	tt.Press(x, y)
	tt.Move(x, y+dy/2)
	tt.Move(x, y+dy)
	tt.Frame()
	tt.Release(x, y+dy)
	tt.Frame()
}

func assertNear(t *testing.T, got, want float32, label string) {
	t.Helper()
	if math.Abs(float64(got-want)) > 1 {
		t.Fatalf("%s: got %.2f, want %.2f", label, got, want)
	}
}

func TestTextareaResizeStretchAndShrink(t *testing.T) {
	h := newTextareaHarness(true, TextareaProps{Rows: 6})
	r0 := h.bounds(t, "Summary")
	wantDefault := 6*theme.TextBase.Line + 16 + 2*h.th.HL
	assertNear(t, r0.H, wantDefault, "default height")

	// 悬停右下角时显示垂直缩放光标。
	h.tt.Move(r0.X+r0.W-4, r0.Y+r0.H-4)
	if h.tt.Cursor() != ui.CursorResizeNS {
		t.Fatalf("cursor over grip = %v, want %v", h.tt.Cursor(), ui.CursorResizeNS)
	}

	// 向下拉长。
	dragCorner(h.tt, r0, 80)
	r1 := h.bounds(t, "Summary")
	assertNear(t, r1.H, r0.H+80, "stretched height")

	// 向上缩小到比默认 rows=6 更矮。
	dragCorner(h.tt, r1, -120)
	r2 := h.bounds(t, "Summary")
	assertNear(t, r2.H, r0.H-40, "shrunk below default height")

	// 继续拉过最小高度时夹在 1 行高度；未松手时往下拉少于超出量不会立刻反弹。
	minH := theme.TextBase.Line + 16 + 2*h.th.HL
	x, y := r2.X+r2.W-4, r2.Y+r2.H-4
	h.tt.Press(x, y)
	h.tt.Move(x, y-300)
	h.tt.Frame()
	assertNear(t, h.bounds(t, "Summary").H, minH, "clamped min height")
	h.tt.Move(x, y-260) // 仍在最小高度之上，应保持贴着 minH 不粘滞反弹
	h.tt.Frame()
	assertNear(t, h.bounds(t, "Summary").H, minH, "stays at min while pointer above threshold")
	h.tt.Release(x, y-260)
	h.tt.Frame()
	assertNear(t, h.bounds(t, "Summary").H, minH, "min height persisted after release")

	// 松手后重新向下拉长，应从 minH 立即跟手增长。
	r3 := h.bounds(t, "Summary")
	dragCorner(h.tt, r3, 50)
	assertNear(t, h.bounds(t, "Summary").H, minH+50, "grows immediately from min on next drag")
}

func TestTextareaResizeKeepsFocusAndEditing(t *testing.T) {
	h := newTextareaHarness(true, TextareaProps{Rows: 4})
	r0 := h.bounds(t, "Summary")

	// 点击输入框正文获得焦点并输入。
	h.tt.ClickAt(r0.X+20, r0.Y+20)
	h.tt.Frame()
	if !h.focused {
		t.Fatal("textarea did not take focus")
	}
	prev := h.value
	dragCorner(h.tt, r0, 40)
	if !h.focused {
		t.Fatal("dragging resize grip dropped textarea focus")
	}
	if h.value != prev {
		t.Fatalf("dragging resize grip altered value: got %q, want %q", h.value, prev)
	}
	assertNear(t, h.bounds(t, "Summary").H, r0.H+40, "resized while focused")

	h.tt.Type("!")
	h.tt.Frame()
	if h.changed == 0 {
		t.Fatal("typing after resize did not report Changed")
	}
}

func TestTextareaNoResizeAndDisabled(t *testing.T) {
	for _, tc := range []struct {
		name  string
		props TextareaProps
	}{
		{"disabled", TextareaProps{Rows: 4, Disabled: true}},
		{"noResize", TextareaProps{Rows: 4, NoResize: true}},
		{"borderless", TextareaProps{Rows: 4, Borderless: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newTextareaHarness(true, tc.props)
			r0 := h.bounds(t, "Summary")
			h.tt.Move(r0.X+r0.W-4, r0.Y+r0.H-4)
			if h.tt.Cursor() == ui.CursorResizeNS {
				t.Fatalf("%s unexpectedly showed resize cursor", tc.name)
			}
			dragCorner(h.tt, r0, 60)
			assertNear(t, h.bounds(t, "Summary").H, r0.H, tc.name+" height unchanged")
		})
	}
}

// DESKTOP_MYGO_PNG=<目录> 时渲染深浅两套 Textarea 截图，用于目测右下角缩放手柄。
func TestTextareaDump(t *testing.T) {
	dir := os.Getenv("DESKTOP_MYGO_PNG")
	if dir == "" {
		t.Skip("DESKTOP_MYGO_PNG not set")
	}
	for _, dark := range []bool{true, false} {
		name := "textarea-light.png"
		if dark {
			name = "textarea-dark.png"
		}
		h := newTextareaHarness(dark, TextareaProps{Rows: 6})
		r := h.bounds(t, "Summary")
		h.tt.ClickAt(r.X+20, r.Y+20)
		h.tt.Frame()
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, h.tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}
}
