package plugin

import (
	"context"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"os"
	"path/filepath"
	"strings"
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
