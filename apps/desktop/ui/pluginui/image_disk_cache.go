package pluginui

import (
	"crypto/sha256"
	"encoding/hex"
	"image"
	_ "image/gif"
	"image/jpeg"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	_ "github.com/gen2brain/avif"
	_ "golang.org/x/image/webp"
)

// imageDiskCache 把插件加载的远程图片（缩放后的位图与原始 SVG）缓存在系统缓存目录
// （Windows: %LOCALAPPDATA%\LunaBox\plugin-images，Linux: ~/.cache/LunaBox/plugin-images），
// 跨会话复用，避免每次重启或打开游戏详情页时重新走网络下载导致先黑再显示。
type imageDiskCache struct {
	dir     string
	writes  atomic.Int32
	pruneMu sync.Mutex
}

func openImageDiskCache() *imageDiskCache {
	base, err := os.UserCacheDir()
	if err != nil {
		return nil
	}
	return openImageDiskCacheAt(filepath.Join(base, "LunaBox", "plugin-images"))
}

func openImageDiskCacheAt(dir string) *imageDiskCache {
	if strings.TrimSpace(dir) == "" {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		log.Printf("pluginui: image disk cache: %v", err)
		return nil
	}
	return &imageDiskCache{dir: dir}
}

func (d *imageDiskCache) path(kind, src, ext string) string {
	sum := sha256.Sum256([]byte(kind + "\x00" + src))
	return filepath.Join(d.dir, hex.EncodeToString(sum[:16])+ext)
}

func (d *imageDiskCache) loadBitmap(src string) (image.Image, bool) {
	if d == nil {
		return nil, false
	}
	p := d.path("bmp", src, ".img")
	f, err := os.Open(p)
	if err != nil {
		return nil, false
	}
	img, _, derr := image.Decode(f)
	_ = f.Close()
	if derr != nil || img == nil {
		_ = os.Remove(p)
		return nil, false
	}
	now := time.Now()
	_ = os.Chtimes(p, now, now)
	return img, true
}

func (d *imageDiskCache) storeBitmap(src string, img image.Image) {
	if d == nil || img == nil {
		return
	}
	p := d.path("bmp", src, ".img")
	f, err := os.CreateTemp(d.dir, filepath.Base(p)+".*.tmp")
	if err != nil {
		return
	}
	if o, ok := img.(interface{ Opaque() bool }); ok && o.Opaque() {
		err = jpeg.Encode(f, img, &jpeg.Options{Quality: 90})
	} else {
		err = (&png.Encoder{CompressionLevel: png.BestSpeed}).Encode(f, img)
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), p)
	}
	if err != nil {
		_ = os.Remove(f.Name())
		log.Printf("pluginui: image disk cache store: %v", err)
		return
	}
	if d.writes.Add(1)%32 == 0 {
		d.prune(pluginImageDiskBudget)
	}
}

func (d *imageDiskCache) loadBytes(src string) ([]byte, bool) {
	if d == nil {
		return nil, false
	}
	p := d.path("svg", src, ".svg")
	data, err := os.ReadFile(p)
	if err != nil || len(data) == 0 {
		return nil, false
	}
	now := time.Now()
	_ = os.Chtimes(p, now, now)
	return data, true
}

func (d *imageDiskCache) storeBytes(src string, data []byte) {
	if d == nil || len(data) == 0 {
		return
	}
	p := d.path("svg", src, ".svg")
	f, err := os.CreateTemp(d.dir, filepath.Base(p)+".*.tmp")
	if err != nil {
		return
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Rename(f.Name(), p)
	}
	if err != nil {
		_ = os.Remove(f.Name())
		return
	}
	if d.writes.Add(1)%32 == 0 {
		d.prune(pluginImageDiskBudget)
	}
}

func (d *imageDiskCache) prune(budget int64) {
	if d == nil || budget <= 0 {
		return
	}
	if !d.pruneMu.TryLock() {
		return
	}
	defer d.pruneMu.Unlock()

	entries, err := os.ReadDir(d.dir)
	if err != nil {
		return
	}
	type fileInfo struct {
		path string
		size int64
		used time.Time
	}
	var files []fileInfo
	var total int64
	for _, e := range entries {
		info, ierr := e.Info()
		if ierr != nil || !info.Mode().IsRegular() {
			continue
		}
		p := filepath.Join(d.dir, e.Name())
		if filepath.Ext(e.Name()) == ".tmp" {
			if time.Since(info.ModTime()) > time.Hour {
				_ = os.Remove(p)
			}
			continue
		}
		files = append(files, fileInfo{path: p, size: info.Size(), used: info.ModTime()})
		total += info.Size()
	}
	if total <= budget {
		return
	}
	slices.SortFunc(files, func(a, b fileInfo) int { return a.used.Compare(b.used) })
	target := budget * 8 / 10
	for _, f := range files {
		if total <= target {
			break
		}
		if os.Remove(f.path) == nil {
			total -= f.size
		}
	}
}
