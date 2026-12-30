package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/MoeForge/moejs"
)

// ThemeModeBridge 由桌面宿主提供主题模式（light / dark / system）的读取与实时切换能力。
type ThemeModeBridge interface {
	GetMode() string
	SetMode(mode string) error
}

// ThemeModeEvent 描述宿主主题或模式变化事件。
type ThemeModeEvent struct {
	Dark bool   `json:"dark"`
	Mode string `json:"mode"`
}

func normalizeThemeMode(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "light":
		return "light", true
	case "dark":
		return "dark", true
	case "system":
		return "system", true
	default:
		return "", false
	}
}

func (p *Plugin) resolvePluginAssetPath(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if strings.HasPrefix(raw, "http://") || strings.HasPrefix(raw, "https://") || filepath.IsAbs(raw) {
		return raw
	}
	return filepath.Join(p.Dir, filepath.FromSlash(raw))
}

func (p *Plugin) buildThemeAPI() map[string]any {
	seq := 0
	return map[string]any{
		"isDark": p.safeNative("theme.isDark", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			return p.rt.FromGo(p.manager.IsDarkTheme())
		}),
		"getMode": p.safeNative("theme.getMode", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			return p.rt.FromGo(p.manager.ThemeMode())
		}),
		"setMode": p.asyncNative("theme.setMode", func(_ context.Context, args []json.RawMessage) (any, error) {
			mode, err := jsonArg[*string](args, 0)
			if err != nil {
				return nil, err
			}
			if mode == nil {
				return nil, fmt.Errorf("theme.setMode 需要主题模式参数（light / dark / system）")
			}
			return nil, p.manager.SetThemeMode(*mode)
		}),
		"onChange": p.onHostChange("theme.onChange", func(emit func(any)) func() {
			return p.manager.SubscribeThemeMode(func(ev ThemeModeEvent) {
				emit(map[string]any{"dark": ev.Dark, "mode": ev.Mode})
			})
		}),
		"extend": p.safeNative("theme.extend", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			arg := moejs.Arg(args, 0)
			if !arg.IsObject() {
				return moejs.Undefined(), throwJSError(r, "theme.extend 需要令牌对象")
			}
			raw, err := p.rt.AppendJSON(nil, arg)
			if err != nil {
				return moejs.Undefined(), throwJSError(r, err.Error())
			}
			var input struct {
				ID       string            `json:"id"`
				Light    map[string]string `json:"light"`
				Dark     map[string]string `json:"dark"`
				Glass    *GlassOverride    `json:"glass"`
				Shape    *ShapeOverride    `json:"shape"`
				Brand    *BrandOverride    `json:"brand"`
				Material *MaterialOverride `json:"material"`
			}
			if err := json.Unmarshal(raw, &input); err != nil {
				return moejs.Undefined(), throwJSError(r, err.Error())
			}
			if input.Glass != nil && input.Glass.BackgroundImage != "" {
				input.Glass.BackgroundImage = p.resolvePluginAssetPath(input.Glass.BackgroundImage)
			}
			if b := input.Brand; b != nil {
				b.Wordmark = p.resolvePluginAssetPath(b.Wordmark)
				b.WordmarkDark = p.resolvePluginAssetPath(b.WordmarkDark)
				b.Icon = p.resolvePluginAssetPath(b.Icon)
				b.IconDark = p.resolvePluginAssetPath(b.IconDark)
			}
			seq++
			id := strings.TrimSpace(input.ID)
			if id == "" {
				id = fmt.Sprintf("theme-%d", seq)
			}
			dispose := p.scope.Effect(p.manager.ui.RegisterTheme(ThemeOverride{
				PluginID:  p.ID,
				FullTheme: p.Manifest.HasExclusive(ExclusiveTheme),
				ID:        id,
				Light:     input.Light,
				Dark:      input.Dark,
				Glass:     input.Glass,
				Shape:     input.Shape,
				Brand:     input.Brand,
				Material:  input.Material,
			}))
			return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				dispose()
				return moejs.Undefined(), nil
			}), nil
		}),
		"registerFont": p.safeNative("theme.registerFont", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			arg := moejs.Arg(args, 0)
			if !arg.IsObject() {
				return moejs.Undefined(), throwJSError(r, "theme.registerFont 需要字体配置对象")
			}
			raw, err := p.rt.AppendJSON(nil, arg)
			if err != nil {
				return moejs.Undefined(), throwJSError(r, err.Error())
			}
			var input struct {
				Family string `json:"family"`
				File   string `json:"file"`
				Target string `json:"target"`
			}
			if err := json.Unmarshal(raw, &input); err != nil {
				return moejs.Undefined(), throwJSError(r, err.Error())
			}
			if strings.TrimSpace(input.Family) == "" || strings.TrimSpace(input.File) == "" {
				return moejs.Undefined(), throwJSError(r, "theme.registerFont 需要 family 和 file")
			}
			dispose := p.scope.Effect(p.manager.ui.RegisterFont(FontRegistration{
				PluginID: p.ID,
				Family:   strings.TrimSpace(input.Family),
				FilePath: p.resolvePluginAssetPath(input.File),
				Target:   strings.ToLower(strings.TrimSpace(input.Target)),
			}))
			return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				dispose()
				return moejs.Undefined(), nil
			}), nil
		}),
		"registerDecoration": p.safeNative("theme.registerDecoration", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			arg := moejs.Arg(args, 0)
			if !arg.IsObject() {
				return moejs.Undefined(), throwJSError(r, "theme.registerDecoration 需要装饰配置对象")
			}
			return p.registerDecorationFromValue(r, arg)
		}),
	}
}

func (p *Plugin) registerDecorationFromValue(r *moejs.Realm, arg moejs.Value) (moejs.Value, error) {
	raw, err := p.rt.AppendJSON(nil, arg)
	if err != nil {
		return moejs.Undefined(), throwJSError(r, err.Error())
	}
	var input struct {
		ID     string `json:"id"`
		Layer  string `json:"layer"`
		Anchor string `json:"anchor"`
		Offset struct {
			X float32 `json:"x"`
			Y float32 `json:"y"`
		} `json:"offset"`
		Size struct {
			Width  float32 `json:"width"`
			Height float32 `json:"height"`
		} `json:"size"`
		Opacity       *float32 `json:"opacity"`
		PointerEvents string   `json:"pointerEvents"`
		Routes        []string `json:"routes"`
		Image         string   `json:"image"`
	}
	if err := json.Unmarshal(raw, &input); err != nil {
		return moejs.Undefined(), throwJSError(r, err.Error())
	}
	id := strings.TrimSpace(input.ID)
	if id == "" {
		return moejs.Undefined(), throwJSError(r, "decoration 缺少 id")
	}
	layer := strings.ToLower(strings.TrimSpace(input.Layer))
	if layer != "background" && layer != "foreground" {
		layer = "foreground"
	}
	anchor := strings.ToLower(strings.TrimSpace(input.Anchor))
	if anchor == "" {
		anchor = "bottom-right"
	}
	opacity := float32(1.0)
	if input.Opacity != nil {
		opacity = *input.Opacity
		if opacity < 0 {
			opacity = 0
		}
		if opacity > 1 {
			opacity = 1
		}
	}
	pe := strings.ToLower(strings.TrimSpace(input.PointerEvents))
	if pe == "" {
		pe = "none"
	}

	renderFn, _ := p.rt.Get(arg, "render")
	hasRender := renderFn.IsObject()
	slotKey := slotCallbackKey(SlotAppDecoration, id)
	if hasRender {
		p.mu.Lock()
		p.renderFns[slotKey] = renderFn
		p.mu.Unlock()
	}

	unreg := p.manager.ui.RegisterDecoration(DecorationRegistration{
		active:        &p.active,
		PluginID:      p.ID,
		ID:            id,
		Layer:         layer,
		Anchor:        anchor,
		OffsetX:       input.Offset.X,
		OffsetY:       input.Offset.Y,
		Width:         input.Size.Width,
		Height:        input.Size.Height,
		Opacity:       opacity,
		PointerEvents: pe,
		Routes:        input.Routes,
		ImagePath:     p.resolvePluginAssetPath(input.Image),
		HasRender:     hasRender,
	})
	dispose := p.scope.Effect(func() {
		unreg()
		if hasRender {
			p.mu.Lock()
			delete(p.renderFns, slotKey)
			p.mu.Unlock()
		}
	})
	return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
		dispose()
		return moejs.Undefined(), nil
	}), nil
}
