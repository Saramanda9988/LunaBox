package components

import (
	"image"
	"math"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/desktop/ui/theme"
)

func TestMarqueeOffsetCycle(t *testing.T) {
	const overflow = float32(126) // 正向 3s，回滚 1.2s（封顶）
	fwdDur := marqueeDuration(overflow, marqueeForwardSpeed, marqueeMinForward, 0)
	backDur := marqueeDuration(overflow, marqueeBackSpeed, marqueeMinBack, marqueeMaxBack)

	// 1. 正向滚动单调递增，且处于连续动画阶段（wait == 0）。
	prev := float32(-1)
	for i := 0; i <= 10; i++ {
		at := time.Duration(int64(fwdDur)*int64(i)/10) - time.Nanosecond
		if i == 0 {
			at = 0
		}
		off, wait := marqueeOffset(at, overflow)
		if wait != 0 {
			t.Fatalf("forward step %d: wait = %v, want 0", i, wait)
		}
		if off < prev-1e-4 {
			t.Fatalf("forward step %d: offset %.3f < prev %.3f", i, off, prev)
		}
		prev = off
	}
	if math.Abs(float64(prev-overflow)) > 0.5 {
		t.Fatalf("end of forward: offset = %.3f, want %.3f", prev, overflow)
	}

	// 2. 末尾停顿期间保持在 overflow，且通过 wait 休眠不刷帧。
	off, wait := marqueeOffset(fwdDur+100*time.Millisecond, overflow)
	if off != overflow {
		t.Fatalf("end pause: offset = %.3f, want %.3f", off, overflow)
	}
	if wait != marqueeEndPause-100*time.Millisecond {
		t.Fatalf("end pause: wait = %v, want %v", wait, marqueeEndPause-100*time.Millisecond)
	}

	// 3. 回滚阶段单调递减回 0，且 wait == 0。
	prev = overflow + 1
	for i := 0; i <= 10; i++ {
		at := fwdDur + marqueeEndPause + time.Duration(int64(backDur)*int64(i)/10) - time.Nanosecond
		if i == 0 {
			at = fwdDur + marqueeEndPause
		}
		off, wait := marqueeOffset(at, overflow)
		if wait != 0 {
			t.Fatalf("back step %d: wait = %v, want 0", i, wait)
		}
		if off > prev+1e-4 {
			t.Fatalf("back step %d: offset %.3f > prev %.3f", i, off, prev)
		}
		prev = off
	}
	if prev > 0.5 {
		t.Fatalf("end of back: offset = %.3f, want ~0", prev)
	}

	// 4. 回到开头停顿期间保持在 0，且 wait > 0。
	off, wait = marqueeOffset(fwdDur+marqueeEndPause+backDur+200*time.Millisecond, overflow)
	if off != 0 {
		t.Fatalf("start pause: offset = %.3f, want 0", off)
	}
	if wait != marqueeStartPause-200*time.Millisecond {
		t.Fatalf("start pause: wait = %v, want %v", wait, marqueeStartPause-200*time.Millisecond)
	}
}

func TestMarqueeTextKeepsExactLineHeight(t *testing.T) {
	const longTitle = "冲破万里晴空之上 特别纪念完全典藏版 Premium Pack"
	active := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(136).Children(func() {
			MarqueeTextMargin(c, "title", longTitle, theme.TextSM, theme.WeightBold, theme.White, active, 8, 0, 0, 0)
			ui.Text(c, "after")
		})
	}, 200, 120)

	tt.Frame()
	idleRect, ok := tt.Find("after")
	if !ok {
		t.Fatalf("missing sibling element")
	}
	wantY := float32(8) + theme.TextSM.Line
	if math.Abs(float64(idleRect.Y-wantY)) > 0.5 {
		t.Fatalf("idle next sibling y = %.2f, want %.2f", idleRect.Y, wantY)
	}

	active = true
	tt.Frame()
	tt.Advance(marqueeStartDelay + 400*time.Millisecond)
	scrollingRect, ok := tt.Find("after")
	if !ok {
		t.Fatalf("missing sibling element while scrolling")
	}
	if math.Abs(float64(scrollingRect.Y-idleRect.Y)) > 0.5 {
		t.Fatalf("scrolling shifted layout: y = %.2f, idle was %.2f", scrollingRect.Y, idleRect.Y)
	}
}

func TestMarqueeTextScrollsInPaintLayerWithoutRebuilding(t *testing.T) {
	const longTitle = "冲破万里晴空之上 特别纪念完全典藏版 Premium Pack Extra Long Title"
	var builds int
	tt := ui.NewTester(func(c *ui.Context) {
		builds++
		card := ui.Column(c.Key("card")).Width(136).Padding(8).Background(theme.Black)
		hovered := card.Hovered()
		card.Children(func() {
			MarqueeText(c, "title", longTitle, theme.TextSM, theme.WeightBold, theme.White, hovered)
		})
	}, 200, 80)

	tt.Frame()
	idleImg := tt.Image()

	// 悬停但尚未超过初始停顿：画面与静止省略号一致。
	tt.Move(40, 16)
	tt.Advance(100 * time.Millisecond)
	if !imagesEqual(idleImg, tt.Image()) {
		t.Fatalf("expected title to stay unchanged during initial hover delay")
	}

	// 超过初始停顿后进入绘制层滚动；继续推进时间只重绘不重建视图树。
	tt.Advance(marqueeStartDelay)
	imgStart := tt.Image()
	buildsBeforeScroll := builds

	tt.Advance(600 * time.Millisecond)
	imgMid := tt.Image()
	if imagesEqual(imgStart, imgMid) {
		t.Fatalf("expected marquee pixels to advance over time while hovered")
	}
	if builds != buildsBeforeScroll {
		t.Fatalf("expected paint-only animation without view rebuilds: builds grew from %d to %d", buildsBeforeScroll, builds)
	}

	// 移出卡片后恢复静止省略号状态。
	tt.Move(190, 70)
	tt.Frame()
	if !imagesEqual(idleImg, tt.Image()) {
		t.Fatalf("expected title to restore idle ellipsis after pointer leaves")
	}
}

func TestMarqueeTextDoesNotScrollShortTitle(t *testing.T) {
	tt := ui.NewTester(func(c *ui.Context) {
		card := ui.Column(c.Key("card")).Width(200).Padding(8).Background(theme.Black)
		hovered := card.Hovered()
		card.Children(func() {
			MarqueeText(c, "title", "短标题", theme.TextSM, theme.WeightBold, theme.White, hovered)
		})
	}, 240, 80)

	tt.Frame()
	idleImg := tt.Image()

	tt.Move(40, 16)
	tt.Advance(marqueeStartDelay + 800*time.Millisecond)
	if !imagesEqual(idleImg, tt.Image()) {
		t.Fatalf("short non-overflowing title should not change pixels on hover")
	}
}

func TestMarqueeTextMatchesIdleVerticalAlignment(t *testing.T) {
	const longTitle = "冲破万里晴空之上 特别纪念完全典藏版 Premium Pack"
	active := false
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Width(136).Padding(8).Background(theme.Black).Children(func() {
			MarqueeText(c, "title", longTitle, theme.TextSM, theme.WeightBold, theme.White, active)
		})
	}, 200, 80)

	tt.Frame()
	idleTop, idleBot := inkYBounds(tt.Image(), 8, 90)
	if idleTop < 0 {
		t.Fatalf("no painted text pixels in idle state")
	}

	active = true
	tt.Frame()
	tt.Advance(marqueeStartDelay)
	scrollTop, scrollBot := inkYBounds(tt.Image(), 8, 90)
	if scrollTop < 0 {
		t.Fatalf("no painted text pixels in scrolling state")
	}
	if absInt(scrollTop-idleTop) > 1 || absInt(scrollBot-idleBot) > 1 {
		t.Fatalf("vertical alignment jumped on marquee start: idle=[%d..%d], scroll=[%d..%d]", idleTop, idleBot, scrollTop, scrollBot)
	}
}

func inkYBounds(img *image.RGBA, x0, x1 int) (top, bot int) {
	b := img.Bounds()
	top, bot = -1, -1
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := max(b.Min.X, x0); x < min(b.Max.X, x1); x++ {
			px := img.RGBAAt(x, y)
			if px.R > 20 || px.G > 20 || px.B > 20 {
				if top < 0 {
					top = y
				}
				bot = y
				break
			}
		}
	}
	return top, bot
}

func absInt(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

func imagesEqual(a, b *image.RGBA) bool {
	if a.Bounds() != b.Bounds() {
		return false
	}
	if len(a.Pix) != len(b.Pix) {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}
