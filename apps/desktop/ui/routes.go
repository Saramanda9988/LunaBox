package ui

import (
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/appconf"
	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/pluginui"
	"lunabox/desktop/ui/theme"
)

type pageSpec struct {
	slot  string
	title func() string
}

// 仅这里列出的内置页面允许插件整页接管。插件管理页和独立插件页仍由原路由处理。
var pageRoutes = map[string]pageSpec{
	env.PathHome:       {plugin.SlotPageHome, locales.HomeTitle},
	env.PathLibrary:    {plugin.SlotPageLibrary, locales.LibraryTitle},
	env.PathStats:      {plugin.SlotPageStats, locales.StatsTitle},
	env.PathCategories: {plugin.SlotPageCategories, locales.CategoriesTitle},
	env.PathCategory:   {plugin.SlotPageCategory, locales.CategoriesTitle},
	env.PathDownloads:  {plugin.SlotPageDownloads, locales.DownloadsTitle},
	env.PathSettings:   {plugin.SlotPageSettings, locales.SettingsTitle},
	env.PathGame:       {plugin.SlotPageGame, locales.NativeGameDetail},
}

type routeState struct {
	location string
	pattern  string
	page     pageSpec
	params   map[string]string
	query    url.Values
	native   bool // 当前原生页面是否执行过 Open

	wait       pluginui.FirstRender
	instance   *pluginui.Instance
	generation uint64
	safeTop    int
	fallback   bool
}

// 先按转义后的分段匹配，保证 ID 中的 %2F 仍属于同一个参数。
func newRouteState(location string) routeState {
	path, rawQuery, _ := strings.Cut(location, "?")
	r := routeState{location: location, pattern: path, params: map[string]string{}}
	if i := strings.LastIndexByte(path, '/'); i > 0 {
		if pattern := path[:i+1] + "{id}"; pageRoutes[pattern].slot != "" {
			r.pattern = pattern
			r.params["id"], _ = url.PathUnescape(path[i+1:])
		}
	}
	r.page = pageRoutes[r.pattern]
	r.query, _ = url.ParseQuery(rawQuery)
	return r
}

func (a *App) leaveNativeRoute() {
	if !a.route.native {
		return
	}
	a.route.native = false
	a.detail.Leave()
	a.pluginsPage.Leave()
	a.settings.Flush()
	if a.plugins != nil {
		a.plugins.UnmountBySlot(plugin.SlotSidebarPage)
		a.plugins.UnmountBySlot(plugin.SlotDownloadsHeader)
		a.plugins.UnmountBySlot(plugin.SlotSettingsSection)
		a.plugins.UnmountBySlot(plugin.SlotSettingsCloudProvider)
	}
}

func (a *App) unmountPage() {
	if inst := a.route.instance; inst != nil {
		a.plugins.Unmount(inst.ID)
		a.route.instance = nil
	}
}

func pluginsConfigured(cfg *appconf.AppConfig) bool {
	if cfg == nil {
		return false
	}
	if len(cfg.PluginDevPaths) > 0 {
		return true
	}
	for _, entry := range cfg.Plugins {
		if entry.Enabled {
			return true
		}
	}
	return false
}

// prepareRoute 在根布局计算顶栏占位前确定本帧的页面与顶栏。插件只提交描述树，界面线程读取缓存。
func (a *App) prepareRoute(c *ui.Context, cfg *appconf.AppConfig) bool {
	loc := a.router.Location()
	if loc != a.route.location {
		a.leaveNativeRoute()
		a.unmountPage()
		a.route = newRouteState(loc)
	}
	hidden := cfg != nil && cfg.HideTopBar
	r := &a.route
	if r.page.slot == "" || a.plugins == nil || a.env.Svc == nil || a.env.Svc.Plugin == nil {
		return hidden
	}

	svc := a.env.Svc.Plugin
	if !svc.Started() && pluginsConfigured(cfg) {
		// 注册期间暂缓构建顶栏，避免它在页面接管时短暂出现。
		waiting := r.wait.Wait(c, true)
		return waiting || hidden
	}
	slots := svc.Slots(r.page.slot)
	if len(slots) == 0 || !slots[0].HasRender {
		a.unmountPage()
		r.wait = pluginui.FirstRender{}
		r.generation, r.fallback = 0, false
		return hidden
	}
	slot := slots[0]
	if r.generation != slot.Generation {
		a.unmountPage()
		if r.generation != 0 {
			r.wait = pluginui.FirstRender{}
		}
		r.generation, r.fallback = slot.Generation, false
	}
	if r.fallback || r.wait.TimedOut {
		return hidden
	}
	a.leaveNativeRoute()
	hideTopBar := hidden || slot.HideTopBar
	if !slot.Ready() {
		if r.wait.Wait(c, true) {
			return hideTopBar
		}
		a.unmountPage()
		return hidden
	}
	safeTop := 0
	if hideTopBar {
		safeTop = env.TopbarHeight
	}
	if r.instance == nil || r.safeTop != safeTop {
		if r.instance == nil {
			a.pageMount++
		}
		r.safeTop = safeTop
		scope := strconv.FormatUint(a.pageMount, 10)
		r.instance = a.plugins.EnsureMounted(r.page.slot, slot.PluginID, slot.ID, scope, map[string]any{
			"path":    a.router.Path(),
			"params":  r.params,
			"query":   r.query,
			"safeTop": safeTop,
		})
	}
	inst := r.instance
	if !r.wait.Wait(c, inst.Pending()) && (inst.Tree == nil || inst.Error != "") {
		// 空内容、异常或超时均恢复原生页面，同次访问只尝试一次。
		r.fallback = true
		a.unmountPage()
		return hidden
	}
	return hideTopBar
}

// routes 是路由表，对应原版 frontend/src/routes/*.tsx。侧边栏用 Router.Push 切换页面；
// Alt+←/→ 与鼠标侧键前进后退由 ui.Router 处理。
func (a *App) routes(c *ui.Context) ui.Element {
	return a.router.View(c, func(r *ui.Route) {
		state := &a.route
		if state.location != a.router.Location() {
			// Router.View 处理前进后退快捷键后会重建本帧。
			return
		}
		if state.page.title != nil {
			r.Title(state.page.title())
		}
		if state.wait.Loading() || state.instance != nil {
			a.env.FullBleedTop = true
			if state.wait.Loading() {
				if wait := 300*time.Millisecond - state.wait.Elapsed(c); wait > 0 {
					c.After(wait)
				} else {
					ui.Box(c.Key("page-loading")).Fill().Center().Children(func() {
						components.Spinner(c, 30, theme.Brand500)
					})
				}
			} else if inst := state.instance; inst != nil {
				ui.Column(c.Key(inst.ID)).Fill().Children(func() {
					a.plugins.RenderInstance(c, a.env.Theme, inst)
				})
			}
			return
		}
		entered := !state.native
		state.native = true
		switch {
		case state.pattern == env.PathHome:
			if entered {
				a.home.Open()
			}
			a.home.View(c)
		case state.pattern == env.PathLibrary:
			a.library.View(c)
		case state.pattern == env.PathCategories:
			if entered {
				a.categories.Open(c.Now())
			}
			a.categories.View(c)
		case state.pattern == env.PathCategory:
			if entered {
				a.category.Open(state.params["id"], c.Now())
			}
			r.Title(a.category.Title())
			a.category.View(c)
		case r.Match(env.PathPlugins):
			if entered {
				a.pluginsPage.Open()
			}
			r.Title(locales.NativeSideBarPlugins())
			a.pluginsPage.View(c)
		case r.Match(env.PathMarketPlugin), r.Match(env.PathMarketCollection):
			if entered {
				a.pluginsPage.OpenMarketDetail(r.Param("id"), r.Match(env.PathMarketCollection))
			}
			r.Title(a.pluginsPage.MarketTitle())
			a.pluginsPage.ViewMarketDetail(c)
		case r.Match(env.PathPluginDetail):
			pid := r.Param("id")
			if entered {
				a.pluginsPage.OpenDetail(pid)
			}
			r.Title(a.pluginsPage.DetailTitle(pid))
			a.pluginsPage.ViewDetail(c, pid)
		case state.pattern == env.PathStats:
			if entered {
				a.stats.Open(c.Now())
			}
			a.stats.View(c)
		case state.pattern == env.PathDownloads:
			if entered {
				a.downloads.Open()
			}
			a.downloads.View(c)
		case state.pattern == env.PathSettings:
			if entered {
				a.settings.Open()
			}
			a.settings.View(c)
		case state.pattern == env.PathGame:
			if entered {
				a.detail.Open(state.params["id"], c.Now())
			}
			r.Title(a.detail.Title())
			a.detail.View(c)
		case r.Match(env.PathPluginPage):
			pid, regID := r.Param("pluginId"), r.Param("id")
			title := pid
			if a.env.Svc != nil && a.env.Svc.Plugin != nil {
				for _, s := range a.env.Svc.Plugin.Slots(plugin.SlotSidebarPage) {
					if s.PluginID == pid && s.ID == regID && s.Title != "" {
						title = s.Title
						break
					}
				}
			}
			r.Title(title)
			a.pluginPage(c, pid, regID, r.Path())
		default:
			r.Title(locales.NativeNotFound())
			a.notFoundPage(c, locales.NativeNotFoundPage(r.Path()))
		}
	})
}

func (a *App) notFoundPage(c *ui.Context, title string) {
	t := a.env.Theme
	ui.Column(c).Fill().Center().Children(func() {
		components.Text(c, title, theme.TextXL, theme.WeightBold, t.TextStrong)
	})
}

func (a *App) pluginPage(c *ui.Context, pluginID, regID, rawPath string) {
	t := a.env.Theme
	if a.plugins == nil {
		a.notFoundPage(c, locales.NativeNotFoundPage(rawPath))
		return
	}
	// 插件侧边栏整页全宽贴边铺满主内容区（不加外层 padding，避免把页面内部滚动条挤离窗口右边缘）；
	// 隐藏顶栏时声明 FullBleedTop 关闭顶部渐隐，并通过 safeTop 把顶部避让高度传给插件自行处理。
	if t.TopbarHidden {
		a.env.FullBleedTop = true
	}
	ui.Column(c.Key("plugin-page-" + pluginID + "-" + regID)).Fill().Children(func() {
		a.plugins.RenderSlot(c, t, plugin.SlotSidebarPage, pluginID, regID, rawPath, map[string]any{
			"params":  map[string]string{"pluginId": pluginID, "id": regID},
			"path":    rawPath,
			"safeTop": env.TopbarHeight - t.TopOffset(env.TopbarHeight),
		})
	})
}
