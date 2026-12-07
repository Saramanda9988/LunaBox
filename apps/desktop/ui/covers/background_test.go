package covers

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
)

// 窗口看到的是 cover 裁剪后再放大 1.1 倍的中央部分；没有模糊时位图与窗口的设备像素一样宽。
func TestBackgroundImageCrop(t *testing.T) {
	// 4000×1000 的横图放进 1000×500 的窗口：cover 按高度缩放 s=0.5，看到的是中央 1000/0.55 × 500/0.55
	src := image.NewRGBA(image.Rect(0, 0, 4000, 1000))
	for x := range 4000 {
		for y := range 1000 {
			v := uint8(0)
			if x >= 2000 {
				v = 255 // 右半边白色：裁剪居中时，位图的中线正好是黑白分界
			}
			src.SetRGBA(x, y, color.RGBA{v, v, v, 255})
		}
	}
	out := backgroundImage(src, BackgroundRequest{W: 1000, H: 500, Scale: 1})
	if got := out.Bounds().Size(); got != image.Pt(1000, 500) {
		t.Fatalf("size %v, want 1000×500", got)
	}
	if l, r := out.RGBAAt(498, 250).R, out.RGBAAt(502, 250).R; l > 10 || r < 245 {
		t.Errorf("edge at the middle: left %d, right %d", l, r)
	}

	// 模糊 20 DIP（150% 下标准差 33 设备像素）时缩小到标准差约 3px：宽度约为设备像素的 1/8 以内
	blurred := backgroundImage(src, BackgroundRequest{W: 1000, H: 500, Scale: 1.5, Blur: 20})
	if w := blurred.Bounds().Dx(); w > 1500/8+1 || w < 1500/11 {
		t.Errorf("blurred width %d, want about 1500/%.1f", w, 20*1.1*1.5/3)
	}
}

// 纯色不变；一个白点模糊后的标准差接近 sigma。
func TestGaussianBlur(t *testing.T) {
	flat := image.NewRGBA(image.Rect(0, 0, 40, 30))
	for i := range flat.Pix {
		flat.Pix[i] = 200
	}
	gaussianBlur(flat, 4)
	for i, v := range flat.Pix {
		if v != 200 {
			t.Fatalf("flat image changed at %d: %d", i, v)
		}
	}

	// 一条竖线模糊后，中间那一行的分布就是一维的高斯
	const n, sigma = 201, 8.0
	line := image.NewRGBA(image.Rect(0, 0, n, n))
	for y := range n {
		line.SetRGBA(n/2, y, color.RGBA{255, 255, 255, 255})
	}
	gaussianBlur(line, sigma)
	var sum, m2 float64
	for x := range n {
		v := float64(line.RGBAAt(x, n/2).R)
		d := float64(x - n/2)
		sum += v
		m2 += v * d * d
	}
	if got := math.Sqrt(m2 / sum); math.Abs(got-sigma) > 1 {
		t.Errorf("blur spread %.2f, want %.1f", got, sigma)
	}
}

func testPNGBytes(t *testing.T, w, h int, c color.RGBA) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, c)
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestBackgroundPreservesBitmapOnZeroSize：Windows 最小化时客户端尺寸会临时变成 0×0，
// 此时必须保留已缓存的背景位图与请求状态，恢复时直接复用，只有关闭背景（Src 为空）时才释放。
func TestBackgroundPreservesBitmapOnZeroSize(t *testing.T) {
	cc := New()
	req := BackgroundRequest{Src: "/local/backgrounds/bg.png", Blur: 10, W: 1200, H: 800, Scale: 1.5}
	seeded := ui.NewBitmap(image.NewRGBA(image.Rect(0, 0, 16, 16)))
	cc.SeedBackground(&PreloadedBackground{req: req, bmp: seeded})

	if got := cc.Background(req); got != seeded {
		t.Fatalf("initial Background = %p, want seeded %p", got, seeded)
	}
	// 最小化期间 W=0, H=0 不清空缓存
	if got := cc.Background(BackgroundRequest{Src: req.Src, Blur: req.Blur, W: 0, H: 0, Scale: req.Scale}); got != seeded {
		t.Fatalf("zero-size Background = %p, want preserved %p", got, seeded)
	}
	if cc.bg.bmp != seeded || cc.bg.have != req {
		t.Fatalf("zero-size cleared cache: bmp=%p have=%+v", cc.bg.bmp, cc.bg.have)
	}
	// 恢复尺寸后直接命中缓存
	if got := cc.Background(req); got != seeded {
		t.Fatalf("restored Background = %p, want %p", got, seeded)
	}
	// 关闭背景后释放缓存并清空失败记录
	cc.bg.failed = req.Src
	if got := cc.Background(BackgroundRequest{W: 1200, H: 800, Scale: 1.5}); got != nil {
		t.Fatalf("disabled Background = %p, want nil", got)
	}
	if cc.bg.bmp != nil || cc.bg.have != (BackgroundRequest{}) || cc.bg.failed != "" {
		t.Fatalf("disabled did not clear state: %+v", cc.bg)
	}
}

// TestBackgroundDiskCacheAndPreload：背景图渲染结果写入磁盘缓存后，下次直接读缓存小图不再读原图；
// 原图文件变化或参数变化时缓存失效；PreloadBackground 跳过远程地址，本地地址预加载后首帧即可命中。
func TestBackgroundDiskCacheAndPreload(t *testing.T) {
	dataDir := t.TempDir()
	bgDir := filepath.Join(dataDir, "backgrounds")
	if err := os.MkdirAll(bgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	bgPath := filepath.Join(bgDir, "custom.png")
	if err := os.WriteFile(bgPath, testPNGBytes(t, 400, 300, color.RGBA{220, 40, 60, 255}), 0o644); err != nil {
		t.Fatal(err)
	}
	src := "/local/backgrounds/custom.png"
	req := BackgroundRequest{Src: src, Blur: 8, W: 1000, H: 600, Scale: 1}
	disk := &diskCache{dir: t.TempDir()}

	reads := 0
	read := func(string) ([]byte, error) {
		reads++
		return os.ReadFile(bgPath)
	}
	bmp1, save, err := loadBackground(dataDir, disk, read, req)
	if err != nil || bmp1 == nil || save == nil || reads != 1 {
		t.Fatalf("first load: bmp=%v save=%v err=%v reads=%d", bmp1 != nil, save != nil, err, reads)
	}
	save()

	bmp2, save2, err := loadBackground(dataDir, disk, read, req)
	if err != nil || bmp2 == nil || save2 != nil || reads != 1 {
		t.Fatalf("cached load: bmp=%v save=%v err=%v reads=%d", bmp2 != nil, save2 != nil, err, reads)
	}

	// 模糊度变化不命中旧缓存
	reqBlur := req
	reqBlur.Blur = 16
	if _, save3, err := loadBackground(dataDir, disk, read, reqBlur); err != nil || save3 == nil || reads != 2 {
		t.Fatalf("blur changed load: save=%v err=%v reads=%d", save3 != nil, err, reads)
	}

	// 替换文件内容与修改时间后缓存失效
	if err := os.WriteFile(bgPath, testPNGBytes(t, 300, 300, color.RGBA{40, 200, 80, 255}), 0o644); err != nil {
		t.Fatal(err)
	}
	later := time.Now().Add(time.Minute)
	_ = os.Chtimes(bgPath, later, later)
	if _, save4, err := loadBackground(dataDir, disk, read, req); err != nil || save4 == nil || reads != 3 {
		t.Fatalf("modified file load: save=%v err=%v reads=%d", save4 != nil, err, reads)
	}

	// PreloadBackground：远程地址不预加载，本地地址预加载后 SeedBackground 首帧直接返回位图
	if p := PreloadBackground(dataDir, BackgroundRequest{Src: "https://example.com/bg.png", W: 1000, H: 600, Scale: 1}); p != nil {
		t.Fatalf("remote background should not preload, got %+v", p)
	}
	p := PreloadBackground(dataDir, req)
	if p == nil || p.bmp == nil {
		t.Fatal("local background preload returned nil")
	}
	cc := New()
	cc.SeedBackground(p)
	if got := cc.Background(req); got != p.bmp {
		t.Fatalf("seeded Background = %p, want %p", got, p.bmp)
	}
}

// TestBackgroundDoesNotWaitForCoverSlots：封面解码名额全部占满时，背景图解码不被阻塞。
func TestBackgroundDoesNotWaitForCoverSlots(t *testing.T) {
	dataDir := t.TempDir()
	bgDir := filepath.Join(dataDir, "backgrounds")
	if err := os.MkdirAll(bgDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(bgDir, "bg.png"), testPNGBytes(t, 200, 200, color.RGBA{10, 20, 30, 255}), 0o644); err != nil {
		t.Fatal(err)
	}
	cc := New()
	cc.dataDir = dataDir
	for range decodeSlots {
		cc.slots <- struct{}{}
	}
	defer func() {
		for range decodeSlots {
			<-cc.slots
		}
	}()

	done := make(chan error, 1)
	go func() {
		bmp, _, err := cc.renderBackground(BackgroundRequest{Src: "/local/backgrounds/bg.png", W: 800, H: 600, Scale: 1})
		if err == nil && bmp == nil {
			err = os.ErrInvalid
		}
		done <- err
	}()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("renderBackground failed: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("renderBackground blocked on cover decode slots")
	}
}
