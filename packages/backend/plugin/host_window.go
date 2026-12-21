package plugin

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/MoeForge/moejs"
)

func windowInstanceID(pluginID, windowID string) string {
	return fmt.Sprintf("window:%s/%s", pluginID, windowID)
}

func (p *Plugin) buildWindowAPI() map[string]any {
	return map[string]any{
		"open": p.safeNative("window.open", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
			windowID := strings.TrimSpace(argString(args, 0))
			optsVal := moejs.Arg(args, 1)
			if windowID == "" || !optsVal.IsObject() {
				return moejs.Undefined(), throwJSError(r, "window.open 需要 windowId 和配置对象")
			}
			raw, err := p.rt.AppendJSON(nil, optsVal)
			if err != nil {
				return moejs.Undefined(), throwJSError(r, err.Error())
			}
			var opts struct {
				Title       string `json:"title"`
				Width       int    `json:"width"`
				Height      int    `json:"height"`
				X           *int   `json:"x"`
				Y           *int   `json:"y"`
				Frameless   bool   `json:"frameless"`
				Transparent bool   `json:"transparent"`
				AlwaysOnTop bool   `json:"alwaysOnTop"`
				SkipTaskbar bool   `json:"skipTaskbar"`
				Resizable   *bool  `json:"resizable"`
			}
			if err := json.Unmarshal(raw, &opts); err != nil {
				return moejs.Undefined(), throwJSError(r, err.Error())
			}
			if opts.Width <= 0 {
				opts.Width = 320
			}
			if opts.Height <= 0 {
				opts.Height = 240
			}
			resizable := true
			if opts.Resizable != nil {
				resizable = *opts.Resizable
			}
			renderFn, err := p.rt.Get(optsVal, "render")
			if err != nil || !renderFn.IsObject() {
				return moejs.Undefined(), throwJSError(r, "window.open 需要 render 组件函数")
			}

			instID := windowInstanceID(p.ID, windowID)
			key := slotCallbackKey("window", windowID)
			cbs := &windowCallbacks{
				size: WindowSize{
					Width:         opts.Width,
					Height:        opts.Height,
					ContentWidth:  opts.Width,
					ContentHeight: opts.Height,
				},
				onResize: make(map[uint64]moejs.Value),
			}
			p.mu.Lock()
			p.renderFns[key] = renderFn
			p.winHandlers[windowID] = cbs
			p.mu.Unlock()

			spec := PluginWindowSpec{
				PluginID:    p.ID,
				WindowID:    windowID,
				InstanceID:  instID,
				Title:       opts.Title,
				Width:       opts.Width,
				Height:      opts.Height,
				X:           opts.X,
				Y:           opts.Y,
				Frameless:   opts.Frameless,
				Transparent: opts.Transparent,
				AlwaysOnTop: opts.AlwaysOnTop,
				SkipTaskbar: opts.SkipTaskbar,
				Resizable:   resizable,
			}

			unreg := p.manager.ui.RegisterWindow(spec)
			// 立即挂载该独立窗口对应的 UI 实例
			p.mountInternal(instID, renderFn, "{}")

			dispose := p.scope.Effect(func() {
				p.unmountInternal(instID)
				unreg()
				p.mu.Lock()
				delete(p.renderFns, key)
				delete(p.winHandlers, windowID)
				p.mu.Unlock()
			})

			handle := map[string]any{
				"id": windowID,
				"getSize": p.safeNative("window.getSize", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
					p.mu.RLock()
					sz := cbs.size
					p.mu.RUnlock()
					return p.rt.FromGo(map[string]any{
						"width":         sz.Width,
						"height":        sz.Height,
						"contentWidth":  sz.ContentWidth,
						"contentHeight": sz.ContentHeight,
					})
				}),
				"setSize": p.safeNative("window.setSize", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					w := int(argFloat(args, 0))
					h := int(argFloat(args, 1))
					if w > 0 && h > 0 {
						p.mu.Lock()
						cbs.size.Width = w
						cbs.size.Height = h
						if cbs.size.ContentWidth <= 0 {
							cbs.size.ContentWidth = w
						}
						if cbs.size.ContentHeight <= 0 {
							cbs.size.ContentHeight = h
						}
						p.mu.Unlock()
					}
					p.manager.ui.EmitWindowCommand(WindowCommand{
						Action:   "setSize",
						PluginID: p.ID,
						WindowID: windowID,
						Width:    w,
						Height:   h,
					})
					return moejs.Undefined(), nil
				}),
				"setPosition": p.safeNative("window.setPosition", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					p.manager.ui.EmitWindowCommand(WindowCommand{
						Action:   "setPosition",
						PluginID: p.ID,
						WindowID: windowID,
						X:        int(argFloat(args, 0)),
						Y:        int(argFloat(args, 1)),
					})
					return moejs.Undefined(), nil
				}),
				"setAlwaysOnTop": p.safeNative("window.setAlwaysOnTop", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					p.manager.ui.EmitWindowCommand(WindowCommand{
						Action:      "setAlwaysOnTop",
						PluginID:    p.ID,
						WindowID:    windowID,
						AlwaysOnTop: argBool(args, 0),
					})
					return moejs.Undefined(), nil
				}),
				"show": p.safeNative("window.show", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
					p.manager.ui.EmitWindowCommand(WindowCommand{Action: "show", PluginID: p.ID, WindowID: windowID})
					return moejs.Undefined(), nil
				}),
				"hide": p.safeNative("window.hide", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
					p.manager.ui.EmitWindowCommand(WindowCommand{Action: "hide", PluginID: p.ID, WindowID: windowID})
					return moejs.Undefined(), nil
				}),
				"close": p.safeNative("window.close", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
					dispose()
					return moejs.Undefined(), nil
				}),
				"onMove": p.safeNative("window.onMove", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					fn := moejs.Arg(args, 0)
					if fn.IsObject() {
						p.mu.Lock()
						cbs.onMove = append(cbs.onMove, fn)
						p.mu.Unlock()
					}
					return moejs.Undefined(), nil
				}),
				"onResize": p.safeNative("window.onResize", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					fn := moejs.Arg(args, 0)
					if !fn.IsObject() {
						return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
							return moejs.Undefined(), nil
						}), nil
					}
					p.mu.Lock()
					cbs.nextID++
					id := cbs.nextID
					cbs.onResize[id] = fn
					p.mu.Unlock()
					return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
						p.mu.Lock()
						delete(cbs.onResize, id)
						p.mu.Unlock()
						return moejs.Undefined(), nil
					}), nil
				}),
				"onFocus": p.safeNative("window.onFocus", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					fn := moejs.Arg(args, 0)
					if fn.IsObject() {
						p.mu.Lock()
						cbs.onFocus = append(cbs.onFocus, fn)
						p.mu.Unlock()
					}
					return moejs.Undefined(), nil
				}),
				"onClose": p.safeNative("window.onClose", func(_ *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
					fn := moejs.Arg(args, 0)
					if fn.IsObject() {
						p.mu.Lock()
						cbs.onClose = append(cbs.onClose, fn)
						p.mu.Unlock()
					}
					return moejs.Undefined(), nil
				}),
			}
			return p.rt.FromGo(handle)
		}),
		"main": map[string]any{
			"show": p.safeNative("window.main.show", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				p.manager.ui.EmitWindowCommand(WindowCommand{Action: "main.show", PluginID: p.ID})
				return moejs.Undefined(), nil
			}),
			"focus": p.safeNative("window.main.focus", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				p.manager.ui.EmitWindowCommand(WindowCommand{Action: "main.focus", PluginID: p.ID})
				return moejs.Undefined(), nil
			}),
			"minimize": p.safeNative("window.main.minimize", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				p.manager.ui.EmitWindowCommand(WindowCommand{Action: "main.minimize", PluginID: p.ID})
				return moejs.Undefined(), nil
			}),
			"isVisible": p.safeNative("window.main.isVisible", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				if p.manager.mainWindowVisible != nil {
					return p.rt.FromGo(p.manager.mainWindowVisible())
				}
				return p.rt.FromGo(true)
			}),
			"getSize": p.safeNative("window.main.getSize", func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
				sz := p.manager.MainWindowSize()
				return p.rt.FromGo(map[string]any{
					"width":         sz.Width,
					"height":        sz.Height,
					"contentWidth":  sz.ContentWidth,
					"contentHeight": sz.ContentHeight,
					"mainWidth":     sz.MainWidth,
				})
			}),
			"onResize": p.safeNative("window.main.onResize", func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
				fn := moejs.Arg(args, 0)
				if !fn.IsObject() {
					return moejs.Undefined(), throwJSError(r, "window.main.onResize 需要函数参数")
				}
				unsub := p.scope.Effect(p.manager.SubscribeMainWindowResize(func(sz MainWindowSize) {
					p.Post(func(rt *moejs.Runtime) {
						arg, err := rt.FromGo(map[string]any{
							"width":         sz.Width,
							"height":        sz.Height,
							"contentWidth":  sz.ContentWidth,
							"contentHeight": sz.ContentHeight,
							"mainWidth":     sz.MainWidth,
						})
						if err != nil {
							return
						}
						if _, err := rt.CallFunction(fn, moejs.Undefined(), arg); err != nil {
							p.recordError(err)
						}
					})
				}))
				return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
					unsub()
					return moejs.Undefined(), nil
				}), nil
			}),
		},
	}
}

func payloadInt(payload map[string]any, key string) int {
	if payload == nil {
		return 0
	}
	switch v := payload[key].(type) {
	case int:
		return v
	case int64:
		return int(v)
	case float64:
		return int(v)
	case float32:
		return int(v)
	default:
		return 0
	}
}

// NotifyWindowEvent 由桌面端独立子窗口把 move/resize/focus/close 事件传回插件线程。
func (p *Plugin) NotifyWindowEvent(windowID, event string, payload map[string]any) {
	if event == "close" {
		p.unmountInternal(windowInstanceID(p.ID, windowID))
	}
	p.mu.Lock()
	cbs := p.winHandlers[windowID]
	if cbs == nil {
		p.mu.Unlock()
		return
	}
	var fns []moejs.Value
	switch event {
	case "move":
		fns = append([]moejs.Value(nil), cbs.onMove...)
	case "resize":
		if w := payloadInt(payload, "width"); w > 0 {
			cbs.size.Width = w
		}
		if h := payloadInt(payload, "height"); h > 0 {
			cbs.size.Height = h
		}
		if cw := payloadInt(payload, "contentWidth"); cw > 0 {
			cbs.size.ContentWidth = cw
		}
		if ch := payloadInt(payload, "contentHeight"); ch > 0 {
			cbs.size.ContentHeight = ch
		}
		for _, fn := range cbs.onResize {
			fns = append(fns, fn)
		}
	case "focus":
		fns = append([]moejs.Value(nil), cbs.onFocus...)
	case "close":
		fns = append([]moejs.Value(nil), cbs.onClose...)
		key := slotCallbackKey("window", windowID)
		delete(p.renderFns, key)
		delete(p.winHandlers, windowID)
	}
	p.mu.Unlock()
	if len(fns) == 0 {
		return
	}
	raw, _ := json.Marshal(payload)
	p.Post(func(rt *moejs.Runtime) {
		var arg moejs.Value = moejs.Undefined()
		if len(raw) > 0 && string(raw) != "null" {
			if v, err := rt.ParseJSON(raw); err == nil {
				arg = v
			}
		}
		for _, fn := range fns {
			if _, err := rt.CallFunction(fn, moejs.Undefined(), arg); err != nil {
				p.recordError(err)
			}
		}
	})
}
