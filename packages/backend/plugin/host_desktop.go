package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"sync/atomic"

	"github.com/MoeForge/moejs"
	"github.com/MoeForge/moejs/engine"

	"lunabox/backend/appruntime"
)

// ClipboardBridge 由桌面宿主提供系统剪贴板的文本读写能力。
type ClipboardBridge interface {
	ReadText() string
	WriteText(text string)
}

// NotificationSpec 描述桌面通知，ImagePath 指向本地图片。
type NotificationSpec struct {
	ID        string `json:"id"`
	Title     string `json:"title"`
	Subtitle  string `json:"subtitle"`
	Body      string `json:"body"`
	Group     string `json:"group"`
	ImagePath string `json:"image"`
	Silent    bool   `json:"silent"`
}

type NotificationBridge interface {
	Send(spec NotificationSpec) error
}

func (m *Manager) SetClipboard(clipboard ClipboardBridge) {
	m.mu.Lock()
	m.clipboard = clipboard
	m.mu.Unlock()
}

func (m *Manager) getClipboard() ClipboardBridge {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.clipboard
}

func (m *Manager) SetNotifications(notifications NotificationBridge) {
	m.mu.Lock()
	m.notifications = notifications
	m.mu.Unlock()
}

func (p *Plugin) buildClipboardAPI() map[string]any {
	return map[string]any{
		"readText": p.asyncNative("clipboard.readText", func(_ context.Context, _ []json.RawMessage) (any, error) {
			clipboard := p.manager.getClipboard()
			if clipboard == nil {
				return nil, appruntime.ErrUnavailable
			}
			return clipboard.ReadText(), nil
		}),
		"writeText": p.asyncNative("clipboard.writeText", func(_ context.Context, args []json.RawMessage) (any, error) {
			text, err := jsonArg[*string](args, 0)
			if err != nil {
				return nil, err
			}
			if text == nil {
				return nil, fmt.Errorf("clipboard.writeText 需要字符串参数")
			}
			clipboard := p.manager.getClipboard()
			if clipboard == nil {
				return nil, appruntime.ErrUnavailable
			}
			clipboard.WriteText(*text)
			return nil, nil
		}),
	}
}

func (p *Plugin) buildNotificationsAPI() map[string]any {
	return map[string]any{
		"send": p.asyncNative("notifications.send", func(_ context.Context, args []json.RawMessage) (any, error) {
			spec, err := jsonArg[NotificationSpec](args, 0)
			if err != nil {
				return nil, err
			}
			if strings.TrimSpace(spec.Title) == "" {
				return nil, fmt.Errorf("notifications.send 需要非空 title")
			}
			spec.ImagePath = p.resolvePluginAssetPath(spec.ImagePath)
			p.manager.mu.RLock()
			notifications := p.manager.notifications
			p.manager.mu.RUnlock()
			if notifications == nil {
				return nil, appruntime.ErrUnavailable
			}
			return nil, notifications.Send(spec)
		}),
	}
}

// onHostChange 把界面事件投递到插件线程，插件卸载时自动取消订阅。
func (p *Plugin) onHostChange(name string, subscribe func(emit func(any)) func()) moejs.NativeFunc {
	return p.safeNative(name, func(r *moejs.Realm, _ moejs.Value, args []moejs.Value) (moejs.Value, error) {
		fn := moejs.Arg(args, 0)
		if !engine.IsCallable(fn) {
			return moejs.Undefined(), throwJSError(r, name+" 需要函数参数")
		}
		var disposed atomic.Bool
		unsubscribe := subscribe(func(event any) {
			p.Post(func(rt *moejs.Runtime) {
				// 取消订阅时，事件可能仍在插件线程的队列中。
				if disposed.Load() {
					return
				}
				arg, err := rt.FromGo(event)
				if err == nil {
					_, err = rt.CallFunction(fn, moejs.Undefined(), arg)
				}
				if err != nil {
					p.recordError(err)
				}
			})
		})
		dispose := p.scope.Effect(func() {
			disposed.Store(true)
			unsubscribe()
		})
		return p.rt.Function("dispose", 0, func(_ *moejs.Realm, _ moejs.Value, _ []moejs.Value) (moejs.Value, error) {
			dispose()
			return moejs.Undefined(), nil
		}), nil
	})
}
