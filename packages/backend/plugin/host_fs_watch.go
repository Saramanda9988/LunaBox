package plugin

import (
	"context"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/MoeForge/moejs"
)

// FileWatchEvent 使用相对文件名，"." 表示监听对象本身。
type FileWatchEvent struct {
	Path  string `json:"path"`
	Kind  string `json:"kind"`
	IsDir bool   `json:"is_dir,omitempty"`
}

type FileWatchOptions struct {
	Recursive  bool     `json:"recursive"`
	DebounceMs int      `json:"debounceMs"`
	Ignore     []string `json:"ignore"`
}

// Ignores 供桌面和轮询监听器共用。多段名称匹配相对目录前缀。
func (o FileWatchOptions) Ignores(name string, _ bool) bool {
	for _, pattern := range o.Ignore {
		pattern = strings.TrimSuffix(filepath.ToSlash(pattern), "/")
		if pattern == "" {
			continue
		}
		if name == pattern || strings.HasPrefix(name, pattern+"/") {
			return true
		}
		for part := range strings.SplitSeq(name, "/") {
			if match, _ := path.Match(pattern, part); match {
				return true
			}
		}
	}
	return false
}

// FileWatcherBridge 由桌面宿主注入。取消 ctx 时停止监听并关闭通道。
type FileWatcherBridge interface {
	Watch(ctx context.Context, path string, opts FileWatchOptions) (<-chan []FileWatchEvent, error)
}

func (m *Manager) SetFileWatcher(watcher FileWatcherBridge) {
	m.mu.Lock()
	m.fileWatcher = watcher
	m.mu.Unlock()
}

func (m *Manager) getFileWatcher() FileWatcherBridge {
	m.mu.RLock()
	watcher := m.fileWatcher
	m.mu.RUnlock()
	if watcher == nil {
		return pollingFileWatcher{}
	}
	return watcher
}

func (p *Plugin) watchFiles(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
	root, listener := argString(args, 0), moejs.Arg(args, 1)
	if root == "" || !listener.IsObject() || !listener.AsObject().IsCallable() {
		return moejs.Undefined(), throwJSError(r, "fs.watch 需要文件名或目录名和监听函数")
	}
	var opts FileWatchOptions
	if v := moejs.Arg(args, 2); !v.IsUndefined() {
		if err := p.rt.Unmarshal(v, &opts); err != nil {
			return moejs.Undefined(), throwJSError(r, err.Error())
		}
	}
	ctx, cancel := context.WithCancel(p.scope.Context())
	batches, err := p.manager.getFileWatcher().Watch(ctx, root, opts)
	if err != nil {
		cancel()
		return moejs.Undefined(), throwJSError(r, err.Error())
	}
	dispose := p.scope.Effect(cancel)
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case events, ok := <-batches:
				if !ok {
					// 让队列中的最后一批事件先执行。
					p.Post(func(*moejs.Runtime) { dispose() })
					return
				}
				p.Post(func(rt *moejs.Runtime) {
					if ctx.Err() != nil {
						return
					}
					value, err := toJSValue(rt, events)
					if err == nil {
						_, err = rt.CallFunction(listener, moejs.Undefined(), value)
					}
					if err != nil {
						p.recordError(err)
					}
				})
			}
		}
	}()
	return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
		dispose()
		return moejs.Undefined(), nil
	}), nil
}

type pollingFileWatcher struct{}

type fileSnapshot map[string]os.FileInfo

func snapshotFiles(ctx context.Context, root string, opts FileWatchOptions) (fileSnapshot, error) {
	files := make(fileSnapshot)
	err := filepath.WalkDir(root, func(name string, entry os.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}
		rel, err := filepath.Rel(root, name)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if rel != "." && opts.Ignores(rel, entry.IsDir()) {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		files[rel] = info
		if rel != "." && entry.IsDir() && !opts.Recursive {
			return filepath.SkipDir
		}
		return nil
	})
	return files, err
}

func (prev fileSnapshot) changes(next fileSnapshot) []FileWatchEvent {
	var events []FileWatchEvent
	for name, info := range prev {
		if cur := next[name]; cur == nil || cur.IsDir() != info.IsDir() {
			events = append(events, FileWatchEvent{Path: name, Kind: "remove", IsDir: info.IsDir()})
		}
	}
	for name, info := range next {
		old := prev[name]
		var kind string
		switch {
		case old == nil || old.IsDir() != info.IsDir():
			kind = "create"
		case !info.IsDir() && (old.Size() != info.Size() || !old.ModTime().Equal(info.ModTime()) || !os.SameFile(old, info)):
			kind = "write"
		case old.Mode() != info.Mode():
			kind = "chmod"
		default:
			continue
		}
		events = append(events, FileWatchEvent{Path: name, Kind: kind, IsDir: info.IsDir()})
	}
	return events
}

func (pollingFileWatcher) Watch(ctx context.Context, root string, opts FileWatchOptions) (<-chan []FileWatchEvent, error) {
	prev, err := snapshotFiles(ctx, root, opts)
	if err != nil {
		return nil, err
	}
	out := make(chan []FileWatchEvent)
	go func() {
		defer close(out)
		ticker := time.NewTicker(100 * time.Millisecond)
		defer ticker.Stop()
		debounce := time.Duration(opts.DebounceMs) * time.Millisecond
		var baseline fileSnapshot
		var first, last time.Time
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				next, err := snapshotFiles(ctx, root, opts)
				if err != nil {
					continue
				}
				events := prev.changes(next)
				if debounce > 0 && len(events) > 0 {
					if baseline == nil {
						baseline, first = prev, now
					}
					last = now
				}
				prev = next
				// 对照首批变化前的快照合并连续写入，最长等待时间与桌面端一致。
				if baseline != nil {
					if now.Sub(last) < debounce && now.Sub(first) < max(500*time.Millisecond, debounce) {
						continue
					}
					events = baseline.changes(next)
					baseline = nil
				}
				if len(events) > 0 {
					select {
					case <-ctx.Done():
						return
					case out <- events:
					}
				}
			}
		}
	}()
	return out, nil
}
