package pluginui

import (
	"bytes"
	"image"
	_ "image/gif"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	_ "github.com/gen2brain/avif"
	_ "golang.org/x/image/webp"

	"lunabox/backend/utils/httputils"
	"lunabox/backend/version"
	"lunabox/desktop/ui/assets"
)

const (
	pluginImageMaxDim     = 1600
	pluginImageMemBudget  = 160 << 20 // 内存中最多保留约 160MB 已解码位图（LRU 淘汰）
	pluginImageDiskBudget = 300 << 20 // 本地磁盘缓存上限 300MB（LRU 清理）
	pluginImageMaxBytes   = 24 << 20  // 单张远程图片最大 24MB
	pluginImageDecodeCap  = 4         // 并发图片解码上限，避免截图墙首次解码内存飙升
	pluginImageFailTTL    = 30 * time.Second
)

type imgCacheEntry struct {
	key   string
	bmp   *ui.Bitmap
	bytes int64
}

// enableImageDiskCache 为测试提供可控目录的磁盘缓存初始化。
func (m *Manager) enableImageDiskCache(dir string) {
	m.imgMu.Lock()
	m.imgDisk = openImageDiskCacheAt(dir)
	m.imgMu.Unlock()
}

func (m *Manager) getDiskCache() *imageDiskCache {
	m.imgMu.Lock()
	d := m.imgDisk
	m.imgMu.Unlock()
	return d
}

func (m *Manager) dataDir() string {
	if m.env == nil {
		return ""
	}
	if m.env.Svc != nil && m.env.Svc.DataDir != "" {
		return m.env.Svc.DataDir
	}
	if m.env.Backend != nil {
		return m.env.Backend.DataDir()
	}
	return ""
}

// stripLocalCacheQuery 去掉本地路径末尾用于缓存刷新的 ?query 或 #fragment；
// 若原路径本身存在（例如目录或文件名包含 #），则保留原路径不截断。
func stripLocalCacheQuery(src string) string {
	if strings.IndexAny(src, "?#") < 0 {
		return src
	}
	if _, err := os.Stat(src); err == nil {
		return src
	}
	lastSep := strings.LastIndexAny(src, `/\`)
	if q := strings.LastIndexByte(src, '?'); q > lastSep {
		return src[:q]
	}
	if h := strings.LastIndexByte(src, '#'); h > lastSep {
		return src[:h]
	}
	return src
}

// isSVGSource 判断图片来源是否为 SVG（仅做字符串判断，不触发磁盘 I/O）。
func isSVGSource(src string) bool {
	s := strings.ToLower(src)
	if strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://") {
		if j := strings.IndexAny(s, "?#"); j >= 0 {
			s = s[:j]
		}
		return strings.HasSuffix(s, ".svg")
	}
	lastSep := strings.LastIndexAny(s, `/\`)
	base := s[lastSep+1:]
	if j := strings.IndexAny(base, "?#"); j >= 0 {
		base = base[:j]
	}
	return strings.HasSuffix(base, ".svg")
}

// resolveLocalPath 解析图片路径：/local/... 映射到应用数据目录，http(s) 返回 isLocal=false，其余作为本地路径。
// 本地路径支持在末尾追加 ?v=... 或 #... 用于缓存刷新（若原路径本身存在则优先按原路径打开，避免误伤含 # 的目录名）。
func (m *Manager) resolveLocalPath(src string) (path string, isLocal bool) {
	if i := strings.Index(src, "/local/"); i >= 0 {
		rel := strings.TrimPrefix(src[i:], "/local/")
		if j := strings.IndexAny(rel, "?#"); j >= 0 {
			rel = rel[:j]
		}
		rel = filepath.Clean(filepath.FromSlash(rel))
		if rel == "" || rel == "." || strings.HasPrefix(rel, "..") || filepath.IsAbs(rel) {
			return "", true
		}
		if dir := m.dataDir(); dir != "" {
			return filepath.Join(dir, rel), true
		}
		return "", true
	}
	if strings.HasPrefix(src, "http://") || strings.HasPrefix(src, "https://") {
		return "", false
	}
	return stripLocalCacheQuery(src), true
}

func (m *Manager) peekCover(src string) *ui.Bitmap {
	if m.env == nil || m.env.Covers == nil {
		return nil
	}
	return m.env.Covers.Peek(src)
}

func (m *Manager) invalidateWindows() {
	if m.env == nil || m.env.Win == nil {
		return
	}
	m.env.Win.Update(func() {
		for _, w := range m.windows {
			if w.win != nil {
				w.win.Invalidate()
			}
		}
	})
}

func (m *Manager) getCachedBitmap(src string) *ui.Bitmap {
	m.imgMu.Lock()
	defer m.imgMu.Unlock()
	if el, ok := m.imgCache[src]; ok {
		m.imgLRU.MoveToFront(el)
		return el.Value.(*imgCacheEntry).bmp
	}
	return nil
}

func (m *Manager) putCachedBitmap(src string, bmp *ui.Bitmap) {
	w, h := bmp.Size()
	size := max(int64(1), int64(4)*int64(w)*int64(h))

	m.imgMu.Lock()
	defer m.imgMu.Unlock()

	if prev, ok := m.imgCache[src]; ok {
		pe := prev.Value.(*imgCacheEntry)
		m.imgBytes -= pe.bytes
		pe.bmp = bmp
		pe.bytes = size
		m.imgBytes += size
		m.imgLRU.MoveToFront(prev)
	} else {
		e := &imgCacheEntry{key: src, bmp: bmp, bytes: size}
		m.imgCache[src] = m.imgLRU.PushFront(e)
		m.imgBytes += size
	}
	delete(m.imgFailed, src)

	for m.imgBytes > pluginImageMemBudget && m.imgLRU.Len() > 1 {
		back := m.imgLRU.Back()
		if back == nil {
			break
		}
		be := m.imgLRU.Remove(back).(*imgCacheEntry)
		delete(m.imgCache, be.key)
		m.imgBytes -= be.bytes
	}
}

// isImageFailed 返回指定图片来源最近一次加载是否失败（用于 Image 的 onError 去重回调）。
func (m *Manager) isImageFailed(src string) bool {
	src = strings.TrimSpace(src)
	if src == "" {
		return false
	}
	m.imgMu.Lock()
	_, failed := m.imgFailed[src]
	m.imgMu.Unlock()
	return failed
}

// peekLoadedImage 仅查询已解码的内存缓存（含宿主封面缓存），绝不触发磁盘读取、网络请求或后台解码。
// 用于视口外的懒加载图片，避免离屏图片抢占解码队列和内存预算。
func (m *Manager) peekLoadedImage(src string) ui.ImageSource {
	src = strings.TrimSpace(src)
	if src == "" {
		return nil
	}
	if isSVGSource(src) {
		m.imgMu.Lock()
		svg := m.svgCache[src]
		m.imgMu.Unlock()
		if svg != nil {
			return svg
		}
		return nil
	}
	if bmp := m.getCachedBitmap(src); bmp != nil {
		return bmp
	}
	if peek := m.peekCover(src); peek != nil {
		return peek
	}
	return nil
}

// LoadImageSource 异步加载本地或远程图标/图片（支持 SVG、PNG、JPEG、GIF、WebP、AVIF）并缓存为 ui.ImageSource，绝不阻塞界面线程。
func (m *Manager) LoadImageSource(src string) ui.ImageSource {
	src = strings.TrimSpace(src)
	if src == "" {
		return nil
	}
	if isSVGSource(src) {
		m.imgMu.Lock()
		if svg, ok := m.svgCache[src]; ok {
			m.imgMu.Unlock()
			if svg != nil {
				return svg
			}
			return nil
		}
		if m.imgLoading[src] {
			m.imgMu.Unlock()
			return nil
		}
		if failedAt, ok := m.imgFailed[src]; ok && time.Since(failedAt) < pluginImageFailTTL {
			m.imgMu.Unlock()
			return nil
		}
		m.imgLoading[src] = true
		disk := m.imgDisk
		m.imgMu.Unlock()

		go func() {
			var data []byte
			var err error
			var saveToDisk func()

			localPath, isLocal := m.resolveLocalPath(src)
			if isLocal {
				if localPath == "" {
					err = os.ErrNotExist
				} else {
					data, err = os.ReadFile(localPath)
				}
			} else {
				if cached, hit := disk.loadBytes(src); hit {
					data = cached
				} else {
					data, err = m.fetchRemoteBytes(src)
					if err == nil && len(data) > 0 && disk != nil {
						raw := data
						saveToDisk = func() { disk.storeBytes(src, raw) }
					}
				}
			}

			var svg *ui.SVG
			if err == nil && len(data) > 0 {
				if parsed, perr := ui.ParseSVG(data); perr == nil {
					svg = parsed
				}
			}
			m.imgMu.Lock()
			delete(m.imgLoading, src)
			if svg != nil {
				if len(m.svgCache) >= 256 {
					clear(m.svgCache)
				}
				m.svgCache[src] = svg
				delete(m.imgFailed, src)
			} else {
				m.imgFailed[src] = time.Now()
			}
			m.imgMu.Unlock()

			m.invalidateWindows()
			if saveToDisk != nil && svg != nil {
				saveToDisk()
			}
		}()
		return nil
	}
	if bmp := m.loadBitmap(src); bmp != nil {
		return bmp
	}
	return nil
}

func (m *Manager) newHTTPClient() *http.Client {
	opts := httputils.ClientOptions{
		Timeout: 15 * time.Second,
	}
	if m.env != nil && (m.env.Svc != nil || m.env.Backend != nil) {
		opts.ProxyConfig = m.env.Config()
	}
	client, _, cerr := httputils.NewClient(opts)
	if cerr != nil || client == nil {
		return &http.Client{Timeout: 15 * time.Second}
	}
	return client
}

func (m *Manager) fetchRemoteBytes(src string) ([]byte, error) {
	client := m.newHTTPClient()
	req, err := http.NewRequest(http.MethodGet, src, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", version.UserAgent())
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, os.ErrNotExist
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, pluginImageMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > pluginImageMaxBytes {
		return nil, os.ErrInvalid
	}
	return data, nil
}

// loadBitmap 异步加载本地路径（含 /local/...）或 http(s) URL 图片并缓存为 *ui.Bitmap（内存 LRU + 磁盘持久化），
// 绝不阻塞界面线程。若封面缓存中已有同源位图，加载期间会先返回该位图避免首帧黑屏。
func (m *Manager) loadBitmap(src string) *ui.Bitmap {
	src = strings.TrimSpace(src)
	if src == "" {
		return nil
	}
	if bmp := m.getCachedBitmap(src); bmp != nil {
		return bmp
	}
	peek := m.peekCover(src)

	m.imgMu.Lock()
	if m.imgLoading[src] {
		m.imgMu.Unlock()
		return peek
	}
	if failedAt, ok := m.imgFailed[src]; ok && time.Since(failedAt) < pluginImageFailTTL {
		m.imgMu.Unlock()
		return peek
	}
	m.imgLoading[src] = true
	disk := m.imgDisk
	m.imgMu.Unlock()

	go func() {
		var scaled image.Image
		var err error
		var saveToDisk func()

		localPath, isLocal := m.resolveLocalPath(src)
		if isLocal {
			if localPath == "" {
				err = os.ErrNotExist
			} else {
				f, ferr := os.Open(localPath)
				if ferr != nil {
					err = ferr
				} else {
					m.decodeSlots <- struct{}{}
					img, _, derr := image.Decode(f)
					_ = f.Close()
					if derr == nil && img != nil {
						scaled = assets.Downscale(img, pluginImageMaxDim)
					} else {
						err = derr
					}
					<-m.decodeSlots
				}
			}
		} else {
			var cachedImg image.Image
			var hit bool
			if disk != nil {
				m.decodeSlots <- struct{}{}
				cachedImg, hit = disk.loadBitmap(src)
				<-m.decodeSlots
			}
			if hit {
				scaled = cachedImg
			} else {
				var data []byte
				data, err = m.fetchRemoteBytes(src)
				if err == nil && len(data) > 0 {
					m.decodeSlots <- struct{}{}
					img, _, derr := image.Decode(bytes.NewReader(data))
					if derr == nil && img != nil {
						scaled = assets.Downscale(img, pluginImageMaxDim)
						if disk != nil {
							toSave := scaled
							saveToDisk = func() { disk.storeBitmap(src, toSave) }
						}
					} else {
						err = derr
					}
					<-m.decodeSlots
				}
			}
		}

		var bmp *ui.Bitmap
		if err == nil && scaled != nil {
			bmp = ui.NewBitmap(scaled)
		}
		if bmp != nil {
			m.putCachedBitmap(src, bmp)
		}
		m.imgMu.Lock()
		delete(m.imgLoading, src)
		if bmp == nil {
			m.imgFailed[src] = time.Now()
		}
		m.imgMu.Unlock()

		// 先触发重绘让界面立刻上屏，再把缩放后的图片落盘，不阻塞显示
		m.invalidateWindows()
		if saveToDisk != nil && bmp != nil {
			saveToDisk()
		}
	}()
	return peek
}
