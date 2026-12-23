package plugins

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/assets"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/pluginui"
	"lunabox/desktop/ui/theme"
)

// ViewDetail 构建插件详情页（路由 /plugins/{id}）：
// 返回按钮、插件图标与基础信息、启用开关与操作、插件设置以及来源信息。
func (p *Page) ViewDetail(c *ui.Context, id string) {
	t := p.env.Theme
	pageW := p.pageWidth()

	all, idx, info, found := p.findPlugin(id)

	components.PageScroll(c, t, "plugin-detail-scroll", &p.detailScroll).
		Padding(pagePadding).
		Children(func() {
			ui.Column(c.Key("detail-page-"+id)).Width(pageW).Margin(0, ui.Auto).Gap(24).Children(func() {
				p.detailBackButton(c, t, false)

				ui.Column(c.Key("detail-body-" + id)).FillWidth().Gap(24).Children(func() {
					if !found && p.listLoading {
						skeleton(c).Gap(16).Children(func() {
							ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
								skeletonBlock(c, t).Size(56, 56).Radius(14)
								skeletonBlock(c, t).Size(160, 32)
							})
							skeletonBlock(c, t).Size(200, 32)
							skeletonBlock(c, t).WidthPercent(65).Height(16)
							skeletonBlock(c, t).FillWidth().Height(160).Radius(t.PanelRadius(12))
						})
						return
					}
					if !found {
						p.detailNotFound(c, t)
						return
					}

					p.detailHeader(c, t, info)
					ui.Box(c).FillWidth().Height(t.HL).Background(t.Divider)
					p.settingsSection(c, t, info)
					p.detailSourceInfoSection(c, t, all, idx, info)
				})
			})
		})

	p.uninstallConfirmModal(c, t)
}

// detailBackButton 与游戏详情页（ui/pages/game/view.go）的返回按钮样式完全一致。
func (p *Page) detailBackButton(c *ui.Context, t *theme.Theme, market bool) {
	btn := ui.ButtonBase(c.Key("back")).AlignSelf(ui.Start).AlignItems(ui.Center).Radius(t.ControlRadius(6)).FocusRing(false)
	color := t.Pick(theme.Brand750, theme.Brand400)
	if btn.Hovered() {
		color = t.Pick(theme.Brand900, theme.Brand200)
	}
	color = btn.AnimateColor("text", color, theme.Tween(150*time.Millisecond))
	btn.OnClick(func() {
		r := p.env.Router
		if r == nil {
			return
		}
		if !market {
			r.Push(minePath)
		} else if r.CanGoBack() {
			r.Back()
		} else {
			r.Push(marketPath)
		}
	}).Children(func() {
		components.Icon(c, "arrow-left", 24, color).Margin(0, 4, 0, 0)
		components.Text(c, locales.CommonBack(), theme.TextBase, theme.WeightNormal, color).NoWrap()
	})
}

func (p *Page) detailNotFound(c *ui.Context, t *theme.Theme) {
	fg := t.Pick(theme.Brand400, theme.Brand500)
	ui.Column(c.Key("detail-not-found")).FillWidth().MinHeight(240).Center().Gap(10).Children(func() {
		components.Icon(c, "puzzle-outline", 44, fg)
		components.Text(c, locales.NativePluginsDetailNotFound(), theme.TextBase, theme.WeightMedium, fg)
	})
}

func (p *Page) detailHeader(c *ui.Context, t *theme.Theme, info plugin.PluginInfo) {
	svc := p.env.Svc.Plugin
	ui.Column(c.Key("detail-hero")).FillWidth().Gap(14).Children(func() {
		// 顶行：左侧图标块 + 右侧操作按钮与总开关
		ui.Row(c).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Gap(12).Children(func() {
			p.pluginIcon(c, t, info, 56, 14)

			ui.Row(c).Gap(6).AlignItems(ui.Center).Shrink(0).Children(func() {
				rl := better.IconButton(c, t, "detail-reload-"+info.ID, "refresh", 8, false, true)
				rl.Label(locales.NativePluginsReload()).OnClick(func() {
					pid := info.ID
					p.env.Async(func() func() {
						err := svc.Reload(pid)
						return func() {
							if err != nil {
								p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(err.Error())))
							} else {
								p.env.Toast(c, env.Success(locales.NativePluginsReloadSuccess()))
							}
						}
					})
				})
				better.Tooltip(c, t, rl, locales.NativePluginsReload())

				od := better.IconButton(c, t, "detail-dir-"+info.ID, "folder-open-outline", 8, false, true)
				od.Label(locales.NativePluginsOpenDir()).OnClick(func() {
					pid := info.ID
					p.env.Async(func() func() {
						_ = svc.OpenPluginDir(pid)
						return func() {}
					})
				})
				better.Tooltip(c, t, od, locales.NativePluginsOpenDir())

				un := better.IconButton(c, t, "detail-uninstall-"+info.ID, "delete-outline", 8, false, true)
				un.Label(locales.NativePluginsUninstall()).OnClick(func() {
					cp := info
					p.uninstallTarget = &cp
					p.deleteData = false
					p.uninstallBackToList = true
				})
				better.Tooltip(c, t, un, locales.NativePluginsUninstall())

				ui.Box(c).Width(4)
				pid := info.ID
				better.Switch(c, t, "detail-enable-"+info.ID, info.Enabled, info.MarketBlocked || info.Status == plugin.StatusLoading, func(next bool) {
					p.setEnabled(c, pid, next)
				})
			})
		})

		// 名称与简介
		ui.Column(c).FillWidth().Gap(8).Children(func() {
			ui.Row(c).FillWidth().Wrap().AlignItems(ui.Center).GapX(10).GapY(6).Children(func() {
				components.Text(c, info.Name, theme.Text3XL, theme.WeightBold, t.TextStrong)
				if info.IsDev {
					localBadge(c, t)
				}
				exclusiveBadges(c, t, info)
			})
			if info.Description != "" {
				components.Text(c, info.Description, theme.TextSM, theme.WeightNormal, t.TextMuted)
			}
		})

		marketWarning(c, t, info)
		if info.LastError != "" {
			errBg := t.Pick(theme.Error50, theme.Error900.Alpha(0.25))
			errBorder := t.Pick(theme.Error200, theme.Error700)
			errFg := t.Pick(theme.Error600, theme.Error400)
			ui.Box(c).FillWidth().Padding(10, 12).Radius(8).Background(errBg).Border(t.HL, errBorder).Children(func() {
				components.Text(c, info.LastError, theme.TextXS, theme.WeightNormal, errFg)
			})
		}
	})
}

func (p *Page) settingsSection(c *ui.Context, t *theme.Theme, info plugin.PluginInfo) {
	sections := p.sections[info.ID]
	if len(sections) == 0 {
		return
	}

	ui.Column(c.Key("detail-settings-" + info.ID)).FillWidth().Gap(12).Children(func() {
		components.Text(c, locales.NativePluginsDetailSettings(), theme.TextBase, theme.WeightSemibold, t.TextStrong)
		for _, slot := range sections {
			s := slot
			bg, border := t.GlassCard(t.CardBg, t.CardBorder)
			ui.Column(c.Key("detail-sec-"+s.PluginID+"-"+s.ID)).FillWidth().Padding(20).Gap(14).Radius(12).
				Background(bg).Border(t.HL, border).Children(func() {
				if len(sections) > 1 && s.Title != "" {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						components.Icon(c, assets.SafeIcon(s.Icon, "puzzle-outline"), 18, t.TextMuted)
						components.Text(c, s.Title, theme.TextSM, theme.WeightSemibold, t.TextStrong)
					})
				}
				if s.ConfigSchema != nil {
					pluginui.RenderConfigSchemaForm(c, t, p.env, s.PluginID, s.ConfigSchema)
				} else if p.plugins != nil {
					p.plugins.RenderSlot(c, t, plugin.SlotSettingsSection, s.PluginID, s.ID, "plugin-detail-"+info.ID, nil)
				}
			})
		}
	})
}

func (p *Page) detailSourceInfoSection(c *ui.Context, t *theme.Theme, all []plugin.PluginInfo, idx int, info plugin.PluginInfo) {
	svc := p.env.Svc.Plugin
	sourceLabel := locales.NativePluginsDetailSourceInstalled()
	if info.IsDev {
		sourceLabel = locales.NativePluginsDetailSourceDev()
	} else if info.FromMarket {
		sourceLabel = locales.NativePluginsMarket()
	}

	ui.Column(c.Key("detail-source-" + info.ID)).FillWidth().Gap(8).Children(func() {
		components.Text(c, locales.NativePluginsDetailSourceInfo(), theme.TextBase, theme.WeightSemibold, t.TextStrong)

		ui.Column(c).FillWidth().Children(func() {
			p.infoRow(c, t, locales.NativePluginsDetailSourceType(), sourceLabel, nil)
			if info.Version != "" {
				p.infoRow(c, t, locales.NativePluginsDetailVersion(), info.Version, nil)
			}
			p.infoRow(c, t, locales.NativePluginsDetailPluginId(), info.ID, nil)
			if info.Author != "" {
				p.infoRow(c, t, locales.NativePluginsDetailAuthor(), info.Author, nil)
			}
			if info.Engines != "" {
				p.infoRow(c, t, locales.NativePluginsDetailEngines(), info.Engines, nil)
			}
			if info.License != "" {
				p.infoRow(c, t, locales.NativePluginsDetailLicense(), info.License, nil)
			}
			if info.Homepage != "" {
				url := info.Homepage
				p.infoRow(c, t, locales.NativePluginsDetailHomepage(), url, func() {
					c.OpenURL(url)
				})
			}
			if info.Dir != "" {
				pid := info.ID
				p.infoRow(c, t, locales.NativePluginsDetailDirectory(), info.Dir, func() {
					p.env.Async(func() func() {
						_ = svc.OpenPluginDir(pid)
						return func() {}
					})
				})
			}
			if len(all) > 1 && idx >= 0 {
				p.orderInfoRow(c, t, all, idx, info)
			}
		})
	})
}

func (p *Page) infoRow(c *ui.Context, t *theme.Theme, label, value string, onClick func()) {
	ui.Row(c.Key("info-"+label)).FillWidth().Padding(12, 0).Gap(16).AlignItems(ui.Center).
		Justify(ui.SpaceBetween).BorderWidth(0, 0, t.HL, 0).BorderColor(t.Divider).Children(func() {
		components.Text(c, label, theme.TextSM, theme.WeightNormal, t.TextMuted).NoWrap().Shrink(0)
		if onClick != nil {
			btn := ui.ButtonBase(c.Key("info-link-" + label)).FocusRing(false).Label(value).OnClick(onClick)
			fg := t.TextStrong
			if btn.Hovered() {
				fg = t.AccentText
			}
			btn.Children(func() {
				components.Text(c, value, theme.TextSM, theme.WeightNormal, fg).SingleLine()
			})
		} else {
			components.Text(c, value, theme.TextSM, theme.WeightNormal, t.TextStrong).SingleLine()
		}
	})
}

func (p *Page) orderInfoRow(c *ui.Context, t *theme.Theme, all []plugin.PluginInfo, idx int, info plugin.PluginInfo) {
	svc := p.env.Svc.Plugin
	ui.Row(c.Key("info-order")).FillWidth().Padding(10, 0).Gap(16).AlignItems(ui.Center).
		Justify(ui.SpaceBetween).BorderWidth(0, 0, t.HL, 0).BorderColor(t.Divider).Children(func() {
		components.Text(c, locales.NativePluginsDetailOrder(), theme.TextSM, theme.WeightNormal, t.TextMuted).NoWrap().Shrink(0)
		ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
			components.Text(c, fmt.Sprintf("#%d / %d", idx+1, len(all)), theme.TextSM, theme.WeightNormal, t.TextStrong).NoWrap()
			if idx > 0 {
				up := better.IconButton(c, t, "detail-up-"+info.ID, "chevron-up", 4, false, true)
				up.Label(locales.NativePluginsMoveUp()).OnClick(func() {
					ids := extractIDs(all)
					ids[idx-1], ids[idx] = ids[idx], ids[idx-1]
					p.env.Async(func() func() {
						_ = svc.Reorder(ids)
						return func() {}
					})
				})
				better.Tooltip(c, t, up, locales.NativePluginsMoveUp())
			}
			if idx < len(all)-1 {
				dn := better.IconButton(c, t, "detail-dn-"+info.ID, "chevron-down", 4, false, true)
				dn.Label(locales.NativePluginsMoveDown()).OnClick(func() {
					ids := extractIDs(all)
					ids[idx+1], ids[idx] = ids[idx], ids[idx+1]
					p.env.Async(func() func() {
						_ = svc.Reorder(ids)
						return func() {}
					})
				})
				better.Tooltip(c, t, dn, locales.NativePluginsMoveDown())
			}
		})
	})
}
