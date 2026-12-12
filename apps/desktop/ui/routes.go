package ui

import (
	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

// routes 是路由表，对应原版 frontend/src/routes/*.tsx。侧边栏用 Router.Push 切换页面；
// Alt+←/→ 与鼠标侧键前进后退由 ui.Router 处理。
func (a *App) routes(c *ui.Context) ui.Element {
	// 原版每次进入详情页都重新挂载组件、重新加载数据；一帧可能构建多次，只在位置变化时加载一次。
	loc := a.router.Location()
	entered := loc != a.location
	if entered {
		a.detail.Leave()   // 离开详情页前补存未保存的修改
		a.settings.Flush() // 离开设置页前补存还没保存的草稿
		if a.plugins != nil {
			a.plugins.UnmountBySlot(plugin.SlotSidebarPage)
			a.plugins.UnmountBySlot(plugin.SlotDownloadsHeader)
			a.plugins.UnmountBySlot(plugin.SlotSettingsSection)
			a.plugins.UnmountBySlot(plugin.SlotSettingsCloudProvider)
		}
	}
	a.location = loc
	return a.router.View(c, func(r *ui.Route) {
		switch {
		case r.Match(env.PathHome):
			if entered {
				a.home.Open()
			}
			r.Title(locales.HomeTitle())
			a.home.View(c)
		case r.Match(env.PathLibrary):
			r.Title(locales.LibraryTitle())
			a.library.View(c)
		case r.Match(env.PathCategories):
			if entered {
				a.categories.Open(c.Now())
			}
			r.Title(locales.CategoriesTitle())
			a.categories.View(c)
		case r.Match(env.PathCategory):
			if entered {
				a.category.Open(r.Param("id"), c.Now())
			}
			r.Title(a.category.Title())
			a.category.View(c)
		case r.Match(env.PathPlugins):
			if entered {
				a.pluginsPage.Open()
			}
			r.Title(locales.NativeSideBarPlugins())
			a.pluginsPage.View(c)
		case r.Match(env.PathPluginDetail):
			pid := r.Param("id")
			if entered {
				a.pluginsPage.OpenDetail(pid)
			}
			r.Title(a.pluginsPage.DetailTitle(pid))
			a.pluginsPage.ViewDetail(c, pid)
		case r.Match(env.PathStats):
			if entered {
				a.stats.Open(c.Now())
			}
			r.Title(locales.StatsTitle())
			a.stats.View(c)
		case r.Match(env.PathDownloads):
			if entered {
				a.downloads.Open()
			}
			r.Title(locales.DownloadsTitle())
			a.downloads.View(c)
		case r.Match(env.PathSettings):
			if entered {
				a.settings.Open()
			}
			r.Title(locales.SettingsTitle())
			a.settings.View(c)
		case r.Match(env.PathGame):
			if entered {
				a.detail.Open(r.Param("id"), c.Now())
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
	ui.Column(c.Key("plugin-page-"+pluginID+"-"+regID)).Fill().Children(func() {
		a.plugins.RenderSlot(c, t, plugin.SlotSidebarPage, pluginID, regID, rawPath, map[string]any{
			"params":  map[string]string{"pluginId": pluginID, "id": regID},
			"path":    rawPath,
			"safeTop": env.TopbarHeight - t.TopOffset(env.TopbarHeight),
		})
	})
}
