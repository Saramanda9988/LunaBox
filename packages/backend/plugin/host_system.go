package plugin

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"time"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"
	"github.com/PuerkitoBio/goquery"

	"lunabox/backend/utils/apputils"
)

// ─────────────────────────── ctx.html (goquery) ───────────────────────────

func (p *Plugin) buildHTMLAPI() map[string]any {
	var wrapSelection func(sel *goquery.Selection) map[string]any
	wrapSelection = func(sel *goquery.Selection) map[string]any {
		return map[string]any{
			"select": p.safeNative("html.select", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
				return p.rt.FromGo(wrapSelection(sel.Find(argString(args, 0))))
			}),
			"first": p.safeNative("html.first", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				return p.rt.FromGo(wrapSelection(sel.First()))
			}),
			"eq": p.safeNative("html.eq", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
				return p.rt.FromGo(wrapSelection(sel.Eq(int(argFloat(args, 0)))))
			}),
			"length": p.safeNative("html.length", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				return p.rt.FromGo(sel.Length())
			}),
			"text": p.safeNative("html.text", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				return moejs.String(sel.Text()), nil
			}),
			"attr": p.safeNative("html.attr", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
				v, ok := sel.Attr(argString(args, 0))
				if !ok {
					return moejs.Undefined(), nil
				}
				return moejs.String(v), nil
			}),
			"html": p.safeNative("html.html", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				h, _ := sel.Html()
				return moejs.String(h), nil
			}),
			"map": p.safeNative("html.map", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
				fn := moejs.Arg(args, 0)
				out := make([]moejs.Value, 0, sel.Length())
				var callErr error
				sel.EachWithBreak(func(idx int, s *goquery.Selection) bool {
					el, err := p.rt.FromGo(wrapSelection(s))
					if err != nil {
						callErr = err
						return false
					}
					idxVal, _ := p.rt.FromGo(idx)
					res, err := p.rt.CallFunction(fn, moejs.Undefined(), el, idxVal)
					if err != nil {
						callErr = err
						return false
					}
					out = append(out, res)
					return true
				})
				if callErr != nil {
					return moejs.Undefined(), callErr
				}
				return engine.ObjectValue(p.rt.Realm().NewArray(out...)), nil
			}),
		}
	}

	return map[string]any{
		"parse": p.safeNative("html.parse", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			doc, err := goquery.NewDocumentFromReader(strings.NewReader(argString(args, 0)))
			if err != nil {
				return moejs.Undefined(), throwJSError(r, err.Error())
			}
			return p.rt.FromGo(wrapSelection(doc.Selection))
		}),
	}
}

// ─────────────────────────── ctx.shell ───────────────────────────

func (p *Plugin) buildShellAPI() map[string]any {
	return map[string]any{
		"openURL": p.asyncNative("shell.openURL", func(_ context.Context, args []json.RawMessage) (any, error) {
			var u string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &u)
			}
			if strings.TrimSpace(u) == "" {
				return nil, fmt.Errorf("URL 不能为空")
			}
			return nil, p.manager.deps.Runtime.OpenURL(u)
		}),
		"openPath": p.asyncNative("shell.openPath", func(_ context.Context, args []json.RawMessage) (any, error) {
			var target string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &target)
			}
			if strings.TrimSpace(target) == "" {
				return nil, fmt.Errorf("路径不能为空")
			}
			return nil, apputils.OpenFileOrFolder(target)
		}),
	}
}

// ─────────────────────────── ctx.effect ───────────────────────────

func (p *Plugin) buildEffectFunc() moejs.NativeFunc {
	return p.safeNative("ctx.effect", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		setup := moejs.Arg(args, 0)
		if !setup.IsObject() {
			return moejs.Undefined(), throwJSError(r, "ctx.effect 需要函数参数")
		}
		res, err := p.rt.CallFunction(setup, moejs.Undefined())
		if err != nil {
			return moejs.Undefined(), err
		}
		var dispose Disposer = func() {}
		if res.IsObject() {
			cleanup := res
			dispose = p.scope.Effect(func() {
				p.Post(func(rt *moejs.Runtime) {
					_, _ = rt.CallFunction(cleanup, moejs.Undefined())
				})
			})
		}
		return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			dispose()
			return moejs.Undefined(), nil
		}), nil
	})
}

// ─────────────────────────── ctx.fs（完全信任文件访问） ───────────────────────────

func (p *Plugin) buildFSAPI() map[string]any {
	return map[string]any{
		"readBytes": p.safeNative("fs.readBytes", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			path := argString(args, 0)
			promise, settle := p.loop.NewPromise()
			go func() {
				data, err := os.ReadFile(path)
				settle(func(rt *moejs.Runtime) (moejs.Value, error) {
					if err != nil {
						return moejs.Undefined(), throwJSError(rt.Realm(), err.Error())
					}
					if err := rt.Realm().ChargeMemory(len(data)); err != nil {
						return moejs.Undefined(), err
					}
					arr, err := rt.Realm().NewUint8Array(data, nil)
					if err != nil {
						return moejs.Undefined(), err
					}
					return engine.ObjectValue(arr), nil
				})
			}()
			return promise, nil
		}),
		"writeBytes": p.safeNative("fs.writeBytes", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			path := argString(args, 0)
			data, err := fileBytes(r, moejs.Arg(args, 1))
			promise, settle := p.loop.NewPromise()
			go func() {
				if err == nil {
					err = os.MkdirAll(filepath.Dir(path), 0o755)
				}
				if err == nil {
					err = os.WriteFile(path, data, 0o644)
				}
				settle(func(rt *moejs.Runtime) (moejs.Value, error) {
					if err != nil {
						return moejs.Undefined(), throwJSError(rt.Realm(), err.Error())
					}
					return moejs.Undefined(), nil
				})
			}()
			return promise, nil
		}),
		"copy": p.fileOperation("fs.copy", func(src, dst string) (any, error) {
			return nil, copyPluginPath(src, dst)
		}),
		"rename": p.fileOperation("fs.rename", func(src, dst string) (any, error) {
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return nil, err
			}
			// Windows 的 ERROR_NOT_SAME_DEVICE 为 17。
			err := os.Rename(src, dst)
			if !errors.Is(err, syscall.EXDEV) && !(runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(17))) {
				return nil, err
			}
			if err := copyPluginPath(src, dst); err != nil {
				return nil, err
			}
			return nil, os.RemoveAll(src)
		}),
		"watch": p.safeNative("fs.watch", p.watchFiles),
		"readFile": p.asyncNative("fs.readFile", func(_ context.Context, args []json.RawMessage) (any, error) {
			var path string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &path)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				return nil, err
			}
			return string(data), nil
		}),
		"writeFile": p.asyncNative("fs.writeFile", func(_ context.Context, args []json.RawMessage) (any, error) {
			var path, content string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &path)
			}
			if len(args) > 1 {
				_ = json.Unmarshal(args[1], &content)
			}
			if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
				return nil, err
			}
			return nil, os.WriteFile(path, []byte(content), 0o644)
		}),
		"exists": p.asyncNative("fs.exists", func(_ context.Context, args []json.RawMessage) (any, error) {
			var path string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &path)
			}
			_, err := os.Stat(path)
			return err == nil, nil
		}),
		"readDir": p.asyncNative("fs.readDir", func(_ context.Context, args []json.RawMessage) (any, error) {
			var path string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &path)
			}
			entries, err := os.ReadDir(path)
			if err != nil {
				return nil, err
			}
			type dirItem struct {
				Name  string `json:"name"`
				IsDir bool   `json:"is_dir"`
			}
			out := make([]dirItem, 0, len(entries))
			for _, e := range entries {
				out = append(out, dirItem{Name: e.Name(), IsDir: e.IsDir()})
			}
			return out, nil
		}),
		"mkdir": p.asyncNative("fs.mkdir", func(_ context.Context, args []json.RawMessage) (any, error) {
			var path string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &path)
			}
			return nil, os.MkdirAll(path, 0o755)
		}),
		"remove": p.asyncNative("fs.remove", func(_ context.Context, args []json.RawMessage) (any, error) {
			var path string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &path)
			}
			return nil, os.RemoveAll(path)
		}),
		"stat": p.asyncNative("fs.stat", func(_ context.Context, args []json.RawMessage) (any, error) {
			var path string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &path)
			}
			fi, err := os.Stat(path)
			if err != nil {
				return nil, err
			}
			return map[string]any{
				"size":     fi.Size(),
				"is_dir":   fi.IsDir(),
				"mod_time": fi.ModTime().UTC().Format(time.RFC3339),
			}, nil
		}),
		"hashFile": p.asyncNative("fs.hashFile", func(_ context.Context, args []json.RawMessage) (any, error) {
			var path, algo string
			if len(args) > 0 {
				_ = json.Unmarshal(args[0], &path)
			}
			if len(args) > 1 {
				_ = json.Unmarshal(args[1], &algo)
			}
			var h hash.Hash
			switch strings.ToLower(strings.TrimSpace(algo)) {
			case "", "sha256":
				h = sha256.New()
			case "sha1":
				h = sha1.New()
			case "md5":
				h = md5.New()
			default:
				return nil, fmt.Errorf("不支持的哈希算法: %s", algo)
			}
			f, err := os.Open(path)
			if err != nil {
				return nil, err
			}
			defer f.Close()
			if _, err := io.Copy(h, f); err != nil {
				return nil, err
			}
			return hex.EncodeToString(h.Sum(nil)), nil
		}),
	}
}

// BufferData 借用 JS 内存，异步写入前需复制视图覆盖的字节。
func fileBytes(r *moejs.Realm, v moejs.Value) ([]byte, error) {
	if v.IsObject() {
		if data, ok := v.AsObject().BufferData(); ok {
			return slices.Clone(data), nil
		}
	}
	array, err := r.IsArray(v)
	if err != nil {
		return nil, err
	}
	if !array {
		return nil, fmt.Errorf("fs.writeBytes 需要 ArrayBuffer、视图或字节数组")
	}
	values, err := r.CreateListFromArrayLike(v)
	if err != nil {
		return nil, err
	}
	data := make([]byte, len(values))
	for i, value := range values {
		if !value.IsNumber() || float64(byte(value.AsNumber())) != value.AsNumber() {
			return nil, fmt.Errorf("data[%d] 必须是 0 到 255 之间的整数", i)
		}
		data[i] = byte(value.AsNumber())
	}
	return data, nil
}

func (p *Plugin) fileOperation(name string, work func(src, dst string) (any, error)) moejs.NativeFunc {
	return p.asyncNative(name, func(_ context.Context, args []json.RawMessage) (any, error) {
		src, err := jsonArg[string](args, 0)
		if err != nil {
			return nil, err
		}
		dst, err := jsonArg[string](args, 1)
		if err != nil {
			return nil, err
		}
		if src == "" || dst == "" {
			return nil, fmt.Errorf("%s 需要源文件名和目标文件名", name)
		}
		return work(src, dst)
	})
}

// 检查目标及其祖先目录的文件标识，覆盖符号链接和大小写别名。
func checkCopyTarget(src, dst string) error {
	source, err := os.Stat(src)
	if err != nil {
		return err
	}
	target, err := filepath.Abs(dst)
	if err != nil {
		return err
	}
	for {
		resolved, err := filepath.EvalSymlinks(target)
		if err == nil {
			target = resolved
			info, err := os.Stat(target)
			if err != nil {
				return err
			}
			if os.SameFile(source, info) {
				return fmt.Errorf("目标与源相同或位于源目录内: %s", dst)
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		parent := filepath.Dir(target)
		if !source.IsDir() || parent == target {
			return nil
		}
		target = parent
	}
}

func copyPluginPath(src, dst string) error {
	if err := checkCopyTarget(src, dst); err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	return filepath.Walk(src, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if existing, err := os.Lstat(target); err == nil {
			if os.SameFile(info, existing) || existing.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("目标与源相同或为符号链接: %s", target)
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		switch {
		case info.IsDir():
			return os.MkdirAll(target, info.Mode().Perm())
		case info.Mode()&os.ModeSymlink != 0:
			link, err := os.Readlink(path)
			if err != nil {
				return err
			}
			return os.Symlink(link, target)
		case info.Mode().IsRegular():
			if err := apputils.CopyFile(path, target); err != nil {
				return err
			}
			return os.Chmod(target, info.Mode().Perm())
		default:
			return fmt.Errorf("文件类型无法复制: %s", path)
		}
	})
}
