package plugins

import (
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/assets"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

const (
	pagePadding = 32   // p-8
	pageMaxW    = 1200 // 与设置、下载管理、游戏详情页统一内容区最大宽度
)

func (p *Page) pageWidth() float32 {
	return min(pageMaxW, max(320, p.env.MainWidth-2*pagePadding))
}

func skeleton(c *ui.Context) ui.Element {
	wrap := ui.Column(c.Key("skeleton")).FillWidth().PassThrough().Role(ui.RoleStatus).Label(locales.CommonLoading())
	return wrap.Opacity(components.Pulse(wrap))
}

func skeletonBlock(c *ui.Context, t *theme.Theme) ui.Element {
	bg := t.IfGlass(t.Divider, theme.Black.Alpha(0.08), theme.White.Alpha(0.14))
	return ui.Box(c).Radius(t.ControlRadius(6)).Background(bg)
}

// View 构建插件列表页：页头标题与操作栏、插件条目（图标 + 名称/简介 + 开关，点击进入详情页）与确认弹窗。
func (p *Page) View(c *ui.Context) {
	t := p.env.Theme
	_, winH := c.Size()
	pageW := p.pageWidth()
	minPageH := max(0, winH-t.TopOffset(env.TopbarHeight)-2*pagePadding)

	components.PageScroll(c, t, "plugins-scroll", &p.scroll).
		Padding(pagePadding).
		Children(func() {
			ui.Column(c.Key("page")).Width(pageW).Margin(0, ui.Auto).MinHeight(minPageH).Gap(24).Children(func() {
				p.header(c, t)

				ui.Column(c.Key("body")).FillWidth().Grow(1).Gap(16).Children(func() {
					if p.tab == tabMarket {
						p.marketView(c, t, pageW)
						return
					}
					list := p.list
					if len(list) == 0 {
						p.emptyState(c, t, pageW)
					} else {
						ui.Column(c.Key("list")).FillWidth().Gap(10).Children(func() {
							for _, info := range list {
								p.pluginRow(c, t, info)
							}
						})
					}
				})
			})
		})

	p.installConfirmModal(c, t)
	p.uninstallConfirmModal(c, t)
	p.developGuideModal(c, t)
}

func (p *Page) header(c *ui.Context, t *theme.Theme) {
	ui.Column(c.Key("header")).FillWidth().Gap(16).Children(func() {
		components.Text(c, locales.NativeSideBarPlugins(), theme.Text4XL, theme.WeightBold, t.TextStrong)
		ui.Row(c.Key("tabs")).FillWidth().AlignItems(ui.Center).Justify(ui.SpaceBetween).Wrap().Gap(12).Children(func() {
			components.SlideButton(c, t, "view", components.SlideButtonProps{
				Options: []components.SlideButtonOption{
					{Value: tabMarket, Label: locales.NativePluginsMarket(), Icon: "cloud-download"},
					{Value: tabMine, Label: locales.NativePluginsMine(), Icon: "puzzle-outline"},
				},
				Value: p.tab,
				OnChange: func(tab string) {
					if p.tab == tab || p.env.Router == nil {
						return
					}
					if tab == tabMine {
						p.env.Router.Push(minePath)
					} else {
						p.env.Router.Push(marketPath)
					}
				},
			})
			if p.env.Svc != nil && p.env.Svc.Plugin != nil {
				if p.tab == tabMine {
					p.toolbar(c, t)
				} else if p.tab == tabMarket {
					p.developPluginButton(c, t)
				}
			}
		})
	})
}

// 系统操作与单个插件的设置分开，开发者授权提示随开关一起展示。
func (p *Page) toolbar(c *ui.Context, t *theme.Theme) {
	svc := p.env.Svc.Plugin
	ui.Row(c.Key("toolbar")).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		better.Button(c, t, "install-zip", better.ButtonProps{
			Label:    locales.NativePluginsInstallZip(),
			Icon:     "package-variant",
			Variant:  better.ButtonPrimary,
			Size:     better.ButtonSM,
			Disabled: p.busy || p.installing || p.market.resolving != "",
			OnClick: func() {
				p.busy = true
				ctx := p.ctx
				p.env.Async(func() func() {
					zipPath, err := svc.SelectPluginZip()
					if err != nil || zipPath == "" {
						return func() {
							p.busy = false
							if err != nil {
								p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(err.Error())))
							}
						}
					}
					preview, perr := svc.InspectZip(zipPath)
					return func() {
						p.busy = false
						if ctx.Err() != nil {
							return
						}
						if perr != nil {
							p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(perr.Error())))
							return
						}
						p.installPreview = []plugin.ZipInstallPreview{preview}
					}
				})
			},
		})
		p.developPluginButton(c, t)
		better.Button(c, t, "check-updates", better.ButtonProps{
			Label: locales.NativePluginsMarketCheck(), Icon: "refresh", Size: better.ButtonSM,
			Loading: p.market.checking, Disabled: p.busy || len(p.list) == 0, OnClick: func() { p.checkUpdates(c) },
		})

		more := better.Button(c, t, "more", better.ButtonProps{
			Label: locales.NativePluginsMore(), Icon: "dots-horizontal", Size: better.ButtonSM,
		})
		better.DropdownMenu(c, t, more, better.MenuProps{
			Width: 336,
			Items: []better.MenuItem{
				{Key: "open-dir", Label: locales.NativePluginsOpenDir(), Icon: "folder-open-outline", OnClick: func() {
					p.runAction(c, func() error { return svc.OpenPluginDir("") })
				}},
				{Key: "add-dev", Label: locales.NativePluginsAddDevDir(), Icon: "folder-plus-outline", Disabled: p.busy, OnClick: func() {
					p.addDevDir(c)
				}},
				{Key: "author", Label: locales.NativePluginsMarketAuthor(), Icon: "open-in-new", OnClick: func() { p.runAction(c, svc.OpenMarketAuthor) }},
			},
			Footer: func() {
				dev := p.env.Svc.PluginDev
				if dev == nil {
					return
				}
				components.Divider(c, t)
				ui.Column(c.Key("development")).FillWidth().Padding(10, 12).Children(func() {
					better.SettingSwitchRow(c, t, "plugin-development", better.SettingSwitchRowProps{
						Label: locales.NativePluginsDeveloperMode(), Hint: locales.NativePluginsDeveloperModeHint(),
						Checked: dev.Enabled(), Disabled: p.busy, OnChange: func(enabled bool) {
							p.runAction(c, func() error { return dev.SetEnabled(enabled) })
						},
					})
				})
			},
		})
	})
}

func (p *Page) developPluginButton(c *ui.Context, t *theme.Theme) {
	better.Button(c, t, "develop-plugin", better.ButtonProps{
		Label: locales.NativePluginsDevelop(), Icon: "console", Size: better.ButtonSM,
		OnClick: func() { p.developGuideOpen = true },
	})
}

func (p *Page) addDevDir(c *ui.Context) {
	if p.env == nil || p.env.Svc == nil || p.env.Svc.Plugin == nil {
		return
	}
	svc := p.env.Svc.Plugin
	p.runAction(c, func() error {
		dir, err := svc.SelectDevDir()
		if err != nil || dir == "" {
			return err
		}
		return svc.AddDevPath(dir)
	})
}

func (p *Page) runAction(c *ui.Context, action func() error) {
	if p.busy {
		return
	}
	p.busy = true
	p.env.Async(func() func() {
		err := action()
		return func() {
			p.busy = false
			if err != nil {
				p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(err.Error())))
			}
		}
	})
}

func (p *Page) emptyState(c *ui.Context, t *theme.Theme, width float32) {
	fg := t.Pick(theme.Brand400, theme.Brand500)
	bg, border := t.GlassPanel(ui.Transparent, t.Themed("panelBorder", t.PanelBorder, t.Pick(theme.Brand300, theme.Brand700)))
	ui.Column(c.Key("empty")).Width(width).Grow(1).MinHeight(240).Padding(32, 24).Gap(10).Center().Radius(16).Background(bg).
		Border(t.HL, border).BorderStyle(ui.BorderDashed).Children(func() {
		components.Icon(c, "puzzle-outline", 48, fg)
		components.Text(c, locales.NativePluginsEmpty(), theme.TextBase, theme.WeightMedium, fg).TextAlign(ui.Center)
		components.Text(c, locales.NativePluginsEmptyHint(), theme.TextSM, theme.WeightNormal, t.TextFaint).TextAlign(ui.Center)
	})
}

func (p *Page) pluginRow(c *ui.Context, t *theme.Theme, info plugin.PluginInfo) {
	bg, border := t.GlassCard(t.CardBg, t.CardBorder)

	card := ui.Row(c.Key("plugin-"+info.ID)).FillWidth().Padding(12, 16).Gap(14).
		AlignItems(ui.Center).Justify(ui.SpaceBetween).Radius(12).
		Border(t.HL, border).Transition(theme.ColorsTransition(150 * time.Millisecond))

	if card.Hovered() {
		hoverBg, hoverBorder := t.GlassCard(
			t.Pick(theme.Brand50, theme.Brand800.Alpha(0.75)),
			t.CardBorderHover,
		)
		card.Background(hoverBg).Border(t.HL, hoverBorder)
	} else {
		card.Background(bg)
	}

	card.Children(func() {
		// 左侧可点击区域：图标块 + 标题 + 简介（点击进入插件详情页）
		openBtn := ui.ButtonBase(c.Key("open-" + info.ID)).Grow(1).Basis(0).MinWidth(0).
			AlignItems(ui.Center).Justify(ui.Start).Gap(14).FocusRing(false).Label(info.Name)
		openBtn.OnClick(func() {
			if p.env != nil && p.env.Router != nil {
				p.env.Router.Push(env.PluginDetailPath(info.ID))
			}
		}).Children(func() {
			p.pluginIcon(c, t, info, 44, 12)

			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(3).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					components.Text(c, info.Name, theme.TextBase, theme.WeightSemibold, t.TextStrong).SingleLine().Shrink(1).MinWidth(0)
					if info.Version != "" {
						components.Text(c, "v"+info.Version, theme.TextXS, theme.WeightMedium, t.TextMuted).NoWrap()
					}
					if info.IsDev {
						localBadge(c, t)
					}
					exclusiveBadges(c, t, info)
				})
				desc := info.Description
				if desc == "" {
					desc = info.ID
				}
				components.Text(c, desc, theme.TextXS, theme.WeightNormal, t.TextMuted).SingleLine()
				marketWarning(c, t, info)
				if info.LastError != "" {
					errFg := t.Pick(theme.Error600, theme.Error400)
					components.Text(c, info.LastError, theme.TextXS, theme.WeightNormal, errFg).SingleLine()
				}
			})
		})

		// 右侧启用开关（与左侧点击区并列，避免冒泡误入详情页）
		pid := info.ID
		if info.MarketUpdate != "" {
			p.updateButton(c, t, info)
		}
		better.Switch(c, t, "enable-"+info.ID, info.Enabled, info.MarketBlocked || info.Status == plugin.StatusLoading, func(next bool) {
			p.setEnabled(c, pid, next)
		})
	})
}

// setEnabled 启用或停用插件；启用时若自动停用了同 exclusive 类别的插件，用 toast 告知被停用的插件名。
func (p *Page) setEnabled(c *ui.Context, id string, enable bool) {
	svc := p.env.Svc.Plugin
	p.env.Async(func() func() {
		var displaced []string
		var err error
		if enable {
			displaced, err = svc.Enable(id)
		} else {
			err = svc.Disable(id)
		}
		return func() {
			switch {
			case err != nil:
				p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(err.Error())))
			case len(displaced) > 0:
				p.env.Toast(c, env.Info(locales.NativePluginsExclusiveDisabled(strings.Join(displaced, ", "))))
			}
		}
	})
}

// exclusiveLabel 返回独占类别在界面上的名称；未知类别原样显示。
func exclusiveLabel(cat plugin.ExclusiveCategory) string {
	switch cat {
	case plugin.ExclusiveTheme:
		return locales.NativePluginsExclusiveTheme()
	case plugin.ExclusiveHome:
		return locales.NativePluginsExclusiveHome()
	case plugin.ExclusiveLibrary:
		return locales.NativePluginsExclusiveLibrary()
	case plugin.ExclusiveStats:
		return locales.NativePluginsExclusiveStats()
	case plugin.ExclusiveCategories:
		return locales.NativePluginsExclusiveCategories()
	case plugin.ExclusiveDownloads:
		return locales.NativePluginsExclusiveDownloads()
	case plugin.ExclusiveSettings:
		return locales.NativePluginsExclusiveSettings()
	case plugin.ExclusiveGame:
		return locales.NativePluginsExclusiveGame()
	}
	return string(cat)
}

// exclusiveBadges 为插件声明的每个独占类别渲染一个胶囊标签，悬停提示同类插件只能启用一个。
func exclusiveBadges(c *ui.Context, t *theme.Theme, info plugin.PluginInfo) {
	if len(info.Exclusive) == 0 {
		return
	}
	bg := t.Themed("chipBg", t.ChipBg, t.Pick(theme.Brand100, theme.Brand700.Alpha(0.6)))
	fg := t.Themed("chipText", t.ChipText, t.Pick(theme.Brand700, theme.Brand200))
	for _, cat := range info.Exclusive {
		badge := ui.Row(c.Key("exclusive-"+info.ID+"-"+string(cat))).Padding(2, 8).Gap(4).Radius(999).
			AlignItems(ui.Center).Shrink(0).Background(bg)
		badge.Children(func() {
			components.Icon(c, "swap-horizontal", 12, fg)
			components.Text(c, exclusiveLabel(cat), theme.TextXS, theme.WeightMedium, fg).NoWrap()
		})
		better.Tooltip(c, t, badge, locales.NativePluginsExclusiveHint())
	}
}

// pluginIcon 渲染插件左侧圆角图标块：支持清单中的本地图片/SVG 文件、内置 MDI 图标名与默认回退图标。
func (p *Page) pluginIcon(c *ui.Context, t *theme.Theme, info plugin.PluginInfo, size, radius float32) {
	tileBg := t.Pick(theme.Brand100.Alpha(0.75), theme.Brand800.Alpha(0.85))
	if t.Glass {
		tileBg = t.Pick(theme.White.Alpha(0.55), theme.Black.Alpha(0.32))
	}
	if raw := strings.TrimSpace(info.IconBg); len(raw) == 7 && raw[0] == '#' {
		tileBg = ui.Hex(raw)
	}
	tileBorder := t.Pick(theme.Brand200.Alpha(0.9), theme.Brand700.Alpha(0.8))
	if t.Glass {
		tileBorder = t.Pick(theme.White.Alpha(0.35), theme.White.Alpha(0.14))
	}

	ui.Box(c.Key("icon-"+info.ID)).Size(size, size).Radius(radius).Center().Shrink(0).Clip().
		Background(tileBg).Border(t.HL, tileBorder).Children(func() {
		if info.IconPath != "" && p.plugins != nil {
			if src := p.plugins.LoadImageSource(info.IconPath); src != nil {
				imgSize := size * 0.62
				ui.Image(c, src).Size(imgSize, imgSize).Fit(ui.Contain)
				return
			}
		}
		iconName := assets.SafeIcon(info.Icon, "puzzle")
		iconSize := size * 0.52
		components.Icon(c, iconName, iconSize, t.TextStrong)
	})
}

// localBadge 渲染本地加载插件的「本地」胶囊标签。
func localBadge(c *ui.Context, t *theme.Theme) {
	bg := t.IfGlass(
		t.Pick(theme.Primary100, theme.Primary900.Alpha(0.6)),
		theme.Primary100.Alpha(0.75),
		theme.Primary900.Alpha(0.5),
	)
	border := t.IfGlass(
		t.Pick(theme.Primary200, theme.Primary700.Alpha(0.6)),
		theme.Primary200.Alpha(0.8),
		theme.Primary700.Alpha(0.5),
	)
	fg := t.Pick(theme.Primary700, theme.Primary300)
	ui.Box(c).Padding(2, 8).Radius(999).Shrink(0).Background(bg).Border(t.HL, border).Children(func() {
		components.Text(c, locales.NativePluginsLocalBadge(), theme.TextXS, theme.WeightMedium, fg).NoWrap()
	})
}

func (p *Page) installConfirmModal(c *ui.Context, t *theme.Theme) {
	previews := p.installPreview
	if len(previews) == 0 {
		return
	}
	prev := &previews[0]
	collection := p.marketDetail != nil && p.marketDetail.pack != nil
	canInstall := !collection
	title := locales.NativePluginsInstallTitle()
	if collection {
		title = p.marketDetail.pack.Name
		for _, member := range previews {
			if member.Market != nil {
				canInstall = true
				break
			}
		}
	} else if prev.IsUpgrade {
		title = locales.NativePluginsUpgradeTitle()
	}
	components.Modal(c, t, "plugin-install-confirm", components.ModalProps{
		Open:      true,
		MaxWidth:  480,
		TopOffset: env.TopbarHeight,
		OnClose: func() {
			if !p.installing {
				p.installPreview = nil
			}
		},
	}, func(panel ui.Element) {
		components.ModalPanel(t, panel).Children(func() {
			ui.Column(c).FillWidth().Gap(14).Children(func() {
				components.Text(c, title, theme.TextXL, theme.WeightBold, t.TextStrong)
				_, height := c.Size()
				ui.Scroll(c.Key("package-info")).FillWidth().MaxHeight(max(100, height-360)).Children(func() {
					ui.Column(c).FillWidth().Gap(4).Children(func() {
						if collection {
							collectionInstallList(c, t, previews)
							return
						}
						components.Text(c, prev.DisplayName+" (v"+prev.Manifest.Version+")", theme.TextBase, theme.WeightSemibold, t.TextStrong)
						if release := prev.Market; release != nil {
							fields := []string{prev.Manifest.ID}
							if prev.Manifest.Author != "" {
								fields = append(fields, prev.Manifest.Author)
							}
							if prev.Manifest.License != "" {
								fields = append(fields, prev.Manifest.License)
							}
							components.Text(c, strings.Join(fields, "  ·  "), theme.TextXS, theme.WeightMedium, t.TextMuted)
							if release.Warning != "" {
								components.Text(c, locales.NativePluginsMarketWarning()+" · "+release.Warning, theme.TextSM, theme.WeightSemibold, t.Pick(theme.Warning800, theme.Warning300))
							}
						}
						if prev.Description != "" {
							components.Text(c, prev.Description, theme.TextSM, theme.WeightNormal, t.TextMuted)
						}
						if prev.IsUpgrade {
							components.Text(c, locales.NativePluginsUpgradeFrom(prev.ExistingVersion, prev.Manifest.Version), theme.TextXS, theme.WeightMedium, t.AccentText)
						}
						if release := prev.Market; release != nil {
							if release.Changelog != "" {
								components.Text(c, locales.NativePluginsMarketNotes(), theme.TextSM, theme.WeightMedium, t.TextStrong)
								components.Text(c, release.Changelog, theme.TextSM, theme.WeightNormal, t.TextMuted)
							}
							components.Text(c, locales.NativePluginsMarketPrivacy(), theme.TextXS, theme.WeightNormal, t.TextMuted)
						}
					})
				})
				// 明确的安全风险提示（docs/plugin-system.md §11 MUST）
				warnBg := t.Pick(theme.Warning50, theme.Warning900.Alpha(0.3))
				warnBorder := t.Pick(theme.Warning300, theme.Warning700)
				warnFg := t.Pick(theme.Warning800, theme.Warning300)
				ui.Row(c).FillWidth().Padding(10, 12).Gap(8).Radius(8).Background(warnBg).Border(t.HL, warnBorder).Children(func() {
					components.Icon(c, "alert-outline", 20, warnFg).Shrink(0)
					components.Text(c, locales.NativePluginsTrustWarning(), theme.TextXS, theme.WeightMedium, warnFg).Grow(1)
				})
				ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
					better.Button(c, t, "cancel-install", better.ButtonProps{
						Label:    locales.CommonCancel(),
						Variant:  better.ButtonSecondary,
						Disabled: p.installing,
						OnClick:  func() { p.installPreview = nil },
					})
					better.Button(c, t, "confirm-install", better.ButtonProps{
						Label:    locales.NativePluginsConfirmInstall(),
						Variant:  better.ButtonPrimary,
						Disabled: !canInstall,
						Loading:  p.installing,
						OnClick:  func() { p.confirmInstall(c, previews, collection) },
					})
				})
			})
		})
	})
}

func collectionInstallList(c *ui.Context, t *theme.Theme, members []plugin.ZipInstallPreview) {
	for _, member := range members {
		ui.Column(c.Key("member-"+member.Manifest.ID)).FillWidth().Gap(4).Padding(8, 0).
			BorderWidth(0, 0, t.HL, 0).BorderColor(t.Divider).Children(func() {
			name := member.DisplayName
			if member.Manifest.Version != "" {
				name += "  v" + member.Manifest.Version
			}
			components.Text(c, name, theme.TextBase, theme.WeightSemibold, t.TextStrong)
			identity := member.Manifest.ID
			if member.Manifest.Author != "" {
				identity += " · " + member.Manifest.Author
			}
			components.Text(c, identity, theme.TextXS, theme.WeightNormal, t.TextMuted)
			status, color := locales.NativePluginsCollectionInstall(), t.AccentText
			switch {
			case member.IsUpgrade:
				status = locales.NativePluginsUpgradeFrom(member.ExistingVersion, member.Manifest.Version)
			case member.Market == nil && member.ExistingVersion != "":
				status, color = locales.NativePluginsCollectionKeep()+" v"+member.ExistingVersion, t.TextMuted
			case member.Market == nil && member.PlatformUnsupported:
				status, color = locales.NativePluginsCollectionSkipPlatform(), t.Pick(theme.Warning800, theme.Warning300)
			case member.Market == nil:
				status, color = locales.NativePluginsCollectionSkip(), t.TextMuted
			}
			components.Text(c, status, theme.TextSM, theme.WeightMedium, color)
			if release := member.Market; release != nil && release.Warning != "" {
				components.Text(c, locales.NativePluginsMarketWarning()+" · "+release.Warning, theme.TextSM, theme.WeightSemibold, t.Pick(theme.Warning800, theme.Warning300))
			}
		})
	}
	components.Text(c, locales.NativePluginsMarketPrivacy(), theme.TextXS, theme.WeightNormal, t.TextMuted)
}

func (p *Page) confirmInstall(c *ui.Context, previews []plugin.ZipInstallPreview, collection bool) {
	if p.installing {
		return
	}
	svc, ctx := p.env.Svc.Plugin, p.ctx
	p.installing = true
	p.env.Async(func() func() {
		var failed []string
		installed := 0
		for _, prev := range previews {
			var err error
			switch {
			case prev.Market != nil:
				_, err = svc.InstallMarket(*prev.Market)
			case collection:
				continue
			default:
				_, err = svc.InstallFromZip(prev.ZipPath)
			}
			if err != nil {
				failed = append(failed, prev.DisplayName+" · "+err.Error())
			} else {
				installed++
			}
		}
		return func() {
			p.installing = false
			p.Refresh()
			if ctx != p.ctx {
				return
			}
			p.installPreview = nil
			if installed > 0 {
				msg := locales.NativePluginsInstallSuccess(previews[0].DisplayName)
				if collection {
					msg = locales.NativePluginsCollectionDone(strconv.Itoa(installed))
				}
				p.env.Toast(c, env.Success(msg))
			}
			if len(failed) > 0 {
				p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(strings.Join(failed, "\n"))))
			}
		}
	})
}

func (p *Page) uninstallConfirmModal(c *ui.Context, t *theme.Theme) {
	if p.uninstallTarget == nil {
		return
	}
	target := p.uninstallTarget
	components.Modal(c, t, "plugin-uninstall-confirm", components.ModalProps{
		Open:      true,
		MaxWidth:  440,
		TopOffset: env.TopbarHeight,
		OnClose: func() {
			p.uninstallTarget = nil
			p.uninstallBackToList = false
		},
	}, func(panel ui.Element) {
		components.ModalPanel(t, panel).Children(func() {
			ui.Column(c).FillWidth().Gap(14).Children(func() {
				components.Text(c, locales.NativePluginsUninstallTitle(), theme.TextXL, theme.WeightBold, t.TextStrong)
				components.Text(c, locales.NativePluginsUninstallMessage(target.Name), theme.TextSM, theme.WeightNormal, t.Text)
				if !target.IsDev {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						components.Checkbox(c, "delete-plugin-data", components.CheckboxProps{
							Checked:  p.deleteData,
							Label:    locales.NativePluginsUninstallDeleteData(),
							OnChange: func(v bool) { p.deleteData = v },
						})
						components.Text(c, locales.NativePluginsUninstallDeleteData(), theme.TextXS, theme.WeightNormal, t.TextMuted)
					})
				}
				ui.Row(c).FillWidth().Justify(ui.End).Gap(8).Children(func() {
					better.Button(c, t, "cancel-uninstall", better.ButtonProps{
						Label:   locales.CommonCancel(),
						Variant: better.ButtonSecondary,
						OnClick: func() {
							p.uninstallTarget = nil
							p.uninstallBackToList = false
						},
					})
					better.Button(c, t, "confirm-uninstall", better.ButtonProps{
						Label:   locales.NativePluginsUninstall(),
						Variant: better.ButtonDanger,
						OnClick: func() {
							pid := target.ID
							delData := p.deleteData
							ctx := p.ctx
							goBack := p.uninstallBackToList
							p.uninstallTarget = nil
							p.uninstallBackToList = false
							p.env.Async(func() func() {
								err := p.env.Svc.Plugin.Uninstall(pid, delData)
								return func() {
									if err != nil {
										p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(err.Error())))
									} else {
										p.env.Toast(c, env.Success(locales.NativePluginsUninstallSuccess()))
										if goBack && ctx.Err() == nil && p.env != nil && p.env.Router != nil {
											p.env.Router.Push(minePath)
										}
									}
								}
							})
						},
					})
				})
			})
		})
	})
}

func (p *Page) developGuideModal(c *ui.Context, t *theme.Theme) {
	if !p.developGuideOpen {
		return
	}
	cardBg := t.Pick(theme.Brand50, theme.Brand800.Alpha(0.55))
	promptBg := t.Pick(theme.White, theme.Brand900)
	prompt := locales.NativePluginsDevelopPrompt()

	components.Modal(c, t, "plugin-develop-guide", components.ModalProps{
		Open:      true,
		MaxWidth:  560,
		TopOffset: env.TopbarHeight,
		OnClose:   func() { p.developGuideOpen = false },
	}, func(panel ui.Element) {
		components.ModalPanel(t, panel).Children(func() {
			ui.Column(c).FillWidth().Gap(16).Children(func() {
				ui.Column(c.Key("head")).FillWidth().Gap(4).Children(func() {
					components.Text(c, locales.NativePluginsDevelopTitle(), theme.TextXL, theme.WeightBold, t.TextStrong)
					components.Text(c, locales.NativePluginsDevelopIntro(), theme.TextSM, theme.WeightNormal, t.TextMuted)
				})

				_, height := c.Size()
				ui.Scroll(c.Key("develop-steps")).FillWidth().MaxHeight(max(180, height-250)).Children(func() {
					ui.Column(c).FillWidth().Gap(12).Children(func() {
						// 步骤 1：开启开发者模式（直接内嵌开关，与更多操作菜单同步）
						ui.Column(c.Key("step-1")).FillWidth().Padding(12, 14).Gap(8).Radius(10).
							Background(cardBg).Border(t.HL, t.CardBorder).Children(func() {
							components.Text(c, locales.NativePluginsDevelopStep1Title(), theme.TextSM, theme.WeightSemibold, t.TextStrong)
							if p.env != nil && p.env.Svc != nil && p.env.Svc.PluginDev != nil {
								dev := p.env.Svc.PluginDev
								better.SettingSwitchRow(c, t, "guide-plugin-development", better.SettingSwitchRowProps{
									Label:   locales.NativePluginsDeveloperMode(),
									Hint:    locales.NativePluginsDeveloperModeHint(),
									Checked: dev.Enabled(),
									Disabled: p.busy,
									OnChange: func(enabled bool) {
										p.runAction(c, func() error { return dev.SetEnabled(enabled) })
									},
								})
							} else {
								components.Text(c, locales.NativePluginsDeveloperModeHint(), theme.TextXS, theme.WeightNormal, t.TextMuted)
							}
						})

						// 步骤 2：复制提示词发给 AI 编程助手，或打开配置文档
						ui.Column(c.Key("step-2")).FillWidth().Padding(12, 14).Gap(10).Radius(10).
							Background(cardBg).Border(t.HL, t.CardBorder).Children(func() {
							components.Text(c, locales.NativePluginsDevelopStep2Title(), theme.TextSM, theme.WeightSemibold, t.TextStrong)
							components.Text(c, locales.NativePluginsDevelopStep2Desc(), theme.TextXS, theme.WeightNormal, t.TextMuted)
							ui.Column(c.Key("prompt-box")).FillWidth().Padding(10, 12).Radius(8).
								Background(promptBg).Border(t.HL, t.Divider).Children(func() {
								components.Text(c, prompt, theme.TextXS, theme.WeightNormal, t.Text)
							})
							ui.Row(c.Key("step-2-actions")).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
								services := c.Services()
								better.Button(c, t, "copy-agent-prompt", better.ButtonProps{
									Label:   locales.NativePluginsDevelopCopyPrompt(),
									Icon:    "content-copy",
									Variant: better.ButtonPrimary,
									Size:    better.ButtonSM,
									OnClick: func() {
										services.WriteClipboard(prompt)
										p.env.Toast(c, env.Success(locales.NativePluginsCopied()))
									},
								})
								better.Button(c, t, "open-agent-guide", better.ButtonProps{
									Label: locales.NativePluginsDevelopOpenGuide(),
									Icon:  "open-in-new",
									Size:  better.ButtonSM,
									OnClick: func() {
										c.OpenURL(pluginAgentSetupURL)
									},
								})
							})
						})

						// 步骤 3：开始开发与预览
						ui.Column(c.Key("step-3")).FillWidth().Padding(12, 14).Gap(6).Radius(10).
							Background(cardBg).Border(t.HL, t.CardBorder).Children(func() {
							components.Text(c, locales.NativePluginsDevelopStep3Title(), theme.TextSM, theme.WeightSemibold, t.TextStrong)
							components.Text(c, locales.NativePluginsDevelopStep3Desc(), theme.TextXS, theme.WeightNormal, t.TextMuted)
						})
					})
				})

				ui.Row(c.Key("footer")).FillWidth().Justify(ui.SpaceBetween).AlignItems(ui.Center).Gap(8).Children(func() {
					better.Button(c, t, "guide-add-dev-dir", better.ButtonProps{
						Label:    locales.NativePluginsAddDevDir(),
						Icon:     "folder-plus-outline",
						Size:     better.ButtonSM,
						Disabled: p.busy || p.env == nil || p.env.Svc == nil || p.env.Svc.Plugin == nil,
						OnClick: func() {
							p.developGuideOpen = false
							p.addDevDir(c)
						},
					})
					better.Button(c, t, "close-develop-guide", better.ButtonProps{
						Label:   locales.CommonClose(),
						Variant: better.ButtonSecondary,
						Size:    better.ButtonSM,
						OnClick: func() { p.developGuideOpen = false },
					})
				})
			})
		})
	})
}
