package downloads

import (
	"strconv"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/card"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
	"lunabox/desktop/ui/timefmt"
)

const (
	pagePadding = 32   // p-8
	listMaxW    = 1200 // 与设置、插件、游戏详情页统一内容区最大宽度
)

// View 构建页面：h-full w-full overflow-y-auto scrollbar-stable p-8，标题与任务列表共享最大宽度并水平居中。
func (p *Page) View(c *ui.Context) {
	t := p.env.Theme
	for _, n := range p.toasts {
		p.env.Toast(c, n())
	}
	p.toasts = nil

	_, winH := c.Size()
	gutter := t.Gutter()
	contentW := max(0, min(p.env.MainWidth-2*pagePadding-gutter, listMaxW))
	minPageH := max(0, winH-t.TopOffset(env.TopbarHeight)-2*pagePadding)
	services := c.Services()
	components.ScrollArea(c, t, "downloads-scroll", &p.scroll, func(w ui.Element) { w.Fill() }, func(sc ui.Element) {
		sc.Padding(pagePadding, pagePadding+gutter, pagePadding, pagePadding)
		sc.Children(func() {
			ui.Column(c).Width(contentW).Margin(0, ui.Auto).MinHeight(minPageH).Gap(24).Children(func() {
				p.header(c, t)
				gs := groups(p.tasks, c.Now(), timefmt.Location(p.env.Config()))
				if len(gs) == 0 {
					emptyState(c, t, contentW)
					return
				}
				ui.Column(c.Key("groups")).FillWidth().Gap(32).Children(func() {
					for _, g := range gs {
						p.section(c, t, g, services)
					}
				})
			})
		})
	})
}

// header：h1 text-4xl font-bold text-brand-900 dark:text-white，下面 mt-1 text-sm text-brand-500 dark:text-brand-400
// 的进行中任务数。
func (p *Page) header(c *ui.Context, t *theme.Theme) {
	ui.Row(c.Key("header")).FillWidth().AlignItems(ui.End).Justify(ui.SpaceBetween).Wrap().GapX(16).GapY(12).Children(func() {
		ui.Column(c).Children(func() {
			components.Text(c, locales.DownloadsTitle(), theme.Text4XL, theme.WeightBold, t.TextStrong)
			sub := locales.DownloadsNoActive()
			if n := p.activeCount(); n > 0 {
				sub = locales.DownloadsActiveCount(strconv.Itoa(n))
			}
			components.TextMargin(c, sub, theme.TextSM, theme.WeightNormal, t.TextMuted, 4, 0, 0, 0)
		})
		if p.plugins != nil && p.env != nil && p.env.Svc != nil && p.env.Svc.Plugin != nil {
			slots := p.env.Svc.Plugin.Slots(plugin.SlotDownloadsHeader)
			if len(slots) > 0 {
				ui.Row(c.Key("plugin-downloads-header")).Gap(8).AlignItems(ui.Center).Children(func() {
					for _, slot := range slots {
						p.plugins.RenderSlot(c, t, plugin.SlotDownloadsHeader, slot.PluginID, slot.ID, "downloads", nil)
					}
				})
			}
		}
	})
}

// emptyState：自然占满剩余高度（过矮窗口下保留最小高度），图标与提示文案在虚线面板内居中。
func emptyState(c *ui.Context, t *theme.Theme, width float32) {
	fg := t.Pick(theme.Brand400, theme.Brand500)
	bg, border := t.GlassPanel(ui.Transparent, t.Themed("panelBorder", t.PanelBorder, t.Pick(theme.Brand300, theme.Brand700)))
	ui.Column(c.Key("empty")).Width(width).Margin(0, ui.Auto).Grow(1).MinHeight(240).Padding(32, 24).Gap(12).Center().Radius(16).Background(bg).
		Border(t.HL, border).BorderStyle(ui.BorderDashed).Children(func() {
		components.Icon(c, "download-off", 48, fg)
		components.Text(c, locales.DownloadsEmpty(), theme.TextSM, theme.WeightNormal, fg).TextAlign(ui.Center)
	})
}

// section 是一天的任务：h2 mb-3 px-1 text-base font-medium text-brand-600 dark:text-brand-300
// （data-glass:text-brand-700 dark:text-brand-200），下面 grid grid-cols-1 gap-3 的 DownloadCard。
func (p *Page) section(c *ui.Context, t *theme.Theme, g group, services ui.Services) {
	ui.Column(c.Key(g.key)).Label(g.label).Children(func() {
		heading := t.IfGlass(t.Pick(theme.Brand600, theme.Brand300), theme.Brand700, theme.Brand200)
		components.TextMargin(c, g.label, theme.TextBase, theme.WeightMedium, heading, 0, 4, 12, 4)
		ui.Column(c).Gap(12).Children(func() {
			for _, task := range g.tasks {
				card.DownloadCard(c, t, card.DownloadCardProps{
					Task:     task,
					OnCancel: p.cancel,
					OnPause:  p.pause,
					OnResume: p.resume,
					OnRetry:  p.retry,
					OnDelete: p.remove,
					OnCopyURL: func(url string) {
						if url == "" {
							return
						}
						services.WriteClipboard(url)
						p.toast(successCopied)
					},
					OnOpenFolder: p.openFolder,
					OnImport:     p.importAsGame,
					Importing:    p.importing == task.ID,
					Imported:     p.imported[task.ID],
				})
			}
		})
	})
}
