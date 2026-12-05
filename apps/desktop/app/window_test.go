package app

import (
	"testing"

	"github.com/egoist/mygo"

	"lunabox/backend/appconf"
	"lunabox/desktop/ui/covers"
)

func TestFitWorkArea(t *testing.T) {
	wa := mygo.Rectangle{Width: 1707, Height: 1067}
	for _, c := range []struct {
		w, h         int
		wa           mygo.Rectangle
		wantW, wantH int
	}{
		{2560, 1440, wa, 1707, 1067},                                              // 别的屏幕上存的大窗口：缩到工作区
		{1230, 800, wa, 1230, 800},                                                // 放得下：不变
		{0, 0, wa, minWidth, minHeight},                                           // 没有配置：最小尺寸
		{2560, 1440, mygo.Rectangle{}, 2560, 1440},                                // 拿不到显示器：不限制
		{1230, 800, mygo.Rectangle{Width: 800, Height: 500}, minWidth, minHeight}, // 工作区比最小尺寸还小
	} {
		if w, h := fitWorkArea(c.w, c.h, c.wa); w != c.wantW || h != c.wantH {
			t.Errorf("fitWorkArea(%d, %d, %v) = %d×%d, want %d×%d", c.w, c.h, c.wa, w, h, c.wantW, c.wantH)
		}
	}
}

func TestInitialBackgroundRequest(t *testing.T) {
	disp := mygo.Display{
		WorkArea:    mygo.Rectangle{Width: 1920, Height: 1040},
		ScaleFactor: 1.5,
	}
	// 未启用自定义背景返回空请求
	if got := initialBackgroundRequest(&appconf.AppConfig{BackgroundEnabled: false, BackgroundImage: "/local/backgrounds/a.jpg"}, Options{}, disp); got != (covers.BackgroundRequest{}) {
		t.Fatalf("disabled bg = %+v, want zero", got)
	}
	// 普通窗口带缩放：DIP 尺寸按 zoom 折算，Scale 为显示器缩放 × zoom
	cfg := &appconf.AppConfig{
		BackgroundEnabled: true,
		BackgroundImage:   "/local/backgrounds/a.jpg",
		BackgroundBlur:    12,
		WindowWidth:       1200,
		WindowHeight:      800,
		WindowZoomFactor:  1.25,
	}
	got := initialBackgroundRequest(cfg, Options{}, disp)
	want := covers.BackgroundRequest{Src: "/local/backgrounds/a.jpg", Blur: 12, W: 960, H: 640, Scale: 1.875}
	if got != want {
		t.Fatalf("restored bg req = %+v, want %+v", got, want)
	}
	// 最大化窗口使用工作区尺寸
	cfg.WindowMaximised = true
	cfg.WindowZoomFactor = 1
	gotMax := initialBackgroundRequest(cfg, Options{}, disp)
	wantMax := covers.BackgroundRequest{Src: "/local/backgrounds/a.jpg", Blur: 12, W: 1920, H: 1040, Scale: 1.5}
	if gotMax != wantMax {
		t.Fatalf("maximized bg req = %+v, want %+v", gotMax, wantMax)
	}
}
