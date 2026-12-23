package plugins

import (
	"context"
	"math"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"lunabox/backend/appconf"
	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
	"lunabox/desktop/ui/timefmt"
)

type marketDetailState struct {
	id         string
	collection bool
	item       *plugin.MarketDetail
	pack       *plugin.MarketCollection
	members    []marketCard
	summary    releaseSummary
	err        error
}

// OpenMarketDetail 加载市场插件或插件包的公开资料。
func (p *Page) OpenMarketDetail(id string, collection bool) {
	p.enter()
	p.detailScroll = components.ScrollBar{}
	d := &marketDetailState{id: id, collection: collection}
	p.marketDetail = d
	if p.env.Svc == nil || p.env.Svc.Plugin == nil {
		return
	}
	if !collection && len(p.market.categories) == 0 {
		p.loadCategories()
	}
	svc := p.env.Svc.Plugin
	ctx, cancel := context.WithTimeout(p.ctx, marketTimeout)
	target := p.currentPlatform()
	var cfg appconf.AppConfig
	if p.env.Svc.Config != nil {
		cfg.TimeZone = p.env.Svc.Config.TimeZone
	}
	p.env.Async(func() func() {
		defer cancel()
		var item *plugin.MarketDetail
		var pack *plugin.MarketCollection
		var members []marketCard
		var err error
		if collection {
			pack, err = svc.GetMarketCollection(ctx, id)
			if pack != nil {
				for _, member := range pack.Plugins {
					avatar := ""
					if member.Author == pack.Author {
						avatar = pack.AuthorAvatarURL
					}
					members = append(members, marketCard{
						id: member.PluginKey, icon: member.IconURL, author: member.Author, avatar: avatar,
						unavailable:         !member.Available,
						platformUnsupported: member.Available && !plugin.SupportsMarketPlatform(member.Platforms, target),
						platforms:           formatMarketPlatforms(member.Platforms),
						manifest:            plugin.Manifest{ID: member.PluginKey, Name: member.Name, Description: member.Description},
					})
				}
			}
		} else {
			item, err = svc.GetMarketPlugin(ctx, id)
		}
		summary := summarizeRelease(item, timefmt.Location(&cfg), target)
		return func() {
			if p.marketDetail != d || p.ctx == nil {
				return
			}
			d.item, d.pack, d.members, d.err, d.summary = item, pack, members, err, summary
		}
	})
}

func (p *Page) MarketTitle() string {
	d := p.marketDetail
	if d != nil {
		if d.pack != nil {
			return d.pack.Name
		}
		if item := d.item; item != nil {
			return (plugin.Manifest{ID: item.ID, Name: item.Name}).DisplayName(i18n.Locale())
		}
	}
	return locales.NativePluginsMarket()
}

func (p *Page) ViewMarketDetail(c *ui.Context) {
	t := p.env.Theme
	d := p.marketDetail
	width := p.pageWidth()
	gap := float32(24)
	if !d.collection {
		gap = 32
	}
	components.PageScroll(c, t, "market-detail", &p.detailScroll).Padding(pagePadding).Children(func() {
		ui.Column(c.Key("market-content")).Width(width).Margin(0, ui.Auto).Gap(gap).Children(func() {
			p.detailBackButton(c, t, true)
			switch {
			case p.env.Svc == nil || p.env.Svc.Plugin == nil:
				p.detailNotFound(c, t)
			case d.err != nil:
				ui.Column(c).FillWidth().Gap(12).Center().Children(func() {
					components.Text(c, locales.NativePluginsMarketDetailsFailed(), theme.TextBase, theme.WeightSemibold, t.TextStrong)
					components.Text(c, d.err.Error(), theme.TextSM, theme.WeightNormal, t.TextMuted)
					better.Button(c, t, "retry", better.ButtonProps{Label: locales.HomeRetry(), Icon: "refresh", OnClick: func() { p.OpenMarketDetail(d.id, d.collection) }})
				})
			case d.pack != nil:
				p.marketHero(c, t, width, d.pack.IconURL, d.pack.Author, d.pack.AuthorAvatarURL)
				if d.pack.Description != "" {
					components.Text(c, d.pack.Description, theme.TextBase, theme.WeightNormal, t.Text)
				}
				components.Text(c, locales.NativePluginsMarketMembers(), theme.TextXL, theme.WeightSemibold, t.TextStrong)
				if len(d.members) == 0 {
					components.Text(c, locales.NativePluginsMarketEmpty(), theme.TextSM, theme.WeightNormal, t.TextMuted)
				} else {
					p.marketGrid(c, t, width, d.members)
				}
			case d.item != nil:
				p.marketPluginView(c, t, width, d.item, d.summary)
			default:
				marketDetailSkeleton(c, t, width, d.collection)
			}
		})
	})
	p.installConfirmModal(c, t)
}

func marketDetailSkeleton(c *ui.Context, t *theme.Theme, width float32, collection bool) {
	block := func(w, h float32) ui.Element { return skeletonBlock(c, t).Size(w, h) }
	skeleton(c).Gap(24).Children(func() {
		size, font := marketHeroSize(width)
		ui.Row(c).FillWidth().Wrap().Gap(20).AlignItems(ui.Start).Children(func() {
			ui.Row(c).Basis(min(340, width)).Grow(1).Gap(16).Children(func() {
				block(size, size).Radius(24)
				ui.Column(c).Grow(1).Basis(0).Gap(12).Children(func() {
					skeletonBlock(c, t).WidthPercent(72).MaxWidth(320).Height(font.Size)
					skeletonBlock(c, t).WidthPercent(90).MaxWidth(240).Height(18)
				})
			})
			block(136, 40).Radius(999)
		})
		if collection {
			block(min(480, width), 24)
			block(120, 28)
			marketGridSkeleton(c, t, width, 1)
			return
		}
		statWidth := float32(124)
		if width < 640 {
			statWidth = width / 2
		}
		ui.Row(c).FillWidth().Wrap().GapY(12).Children(func() {
			for range 4 {
				ui.Column(c).Width(statWidth).Gap(10).Children(func() {
					block(76, 22)
					block(56, 16)
				})
			}
		})
		block(112, 30).Radius(12)
		ui.Row(c).Gap(8).Children(func() {
			for range 3 {
				block(72, 22).Radius(999)
			}
		})
		ui.Box(c).FillWidth().Height(t.HL).Background(t.Divider)
		ui.Column(c).Gap(14).Children(func() {
			block(72, 28)
			block(min(width, 540), 20)
		})
		ui.Box(c).FillWidth().Height(t.HL).Background(t.Divider)
		block(72, 28)
		cols := marketMetadataColumns(width)
		ui.Grid(c).FillWidth().Columns(cols).GapX(32).GapY(24).Children(func() {
			for range cols * 3 {
				ui.Column(c).Gap(10).Children(func() {
					block(60, 16)
					block(100, 16)
				})
			}
		})
	})
}

// 详情展示市场最新发布的数据。安装按钮使用 SDK 选出的最高兼容版本。
type releaseSummary struct {
	version, hash, engines, platforms string
	api                               int
	size                              uint64
	updated                           time.Time
	keywords                          []string
	platformUnsupported               bool
}

func summarizeRelease(item *plugin.MarketDetail, loc *time.Location, target plugin.MarketPlatform) releaseSummary {
	if item == nil {
		return releaseSummary{}
	}
	s := releaseSummary{version: item.LatestVersion}
	stamp := item.UpdatedAt
	platforms := item.Platforms
	for _, v := range item.Versions {
		if s.version != "" && v.Version != s.version {
			continue
		}
		s.version, s.hash, s.engines = v.Version, v.SHA256, v.Engines["lunabox"]
		s.api, s.size = v.APIVersion, v.Size
		if v.Platforms != nil {
			platforms = v.Platforms
		}
		if stamp == "" && v.PublishedAt != nil {
			stamp = *v.PublishedAt
		}
		break
	}
	if date, err := time.Parse(time.RFC3339, stamp); err == nil && date.Year() > 1 {
		s.updated = date.In(loc)
	}
	s.platforms = formatMarketPlatforms(platforms)
	s.platformUnsupported = !plugin.SupportsMarketPlatform(platforms, target)
	seen := make(map[string]bool)
	for _, raw := range item.Keywords {
		word := strings.TrimSpace(raw)
		if word != "" && !seen[word] {
			seen[word] = true
			s.keywords = append(s.keywords, word)
		}
	}
	return s
}

func formatMarketPlatforms(platforms []plugin.MarketPlatform) string {
	var names []string
	for _, platform := range platforms {
		names = append(names, marketPlatformName(string(platform)))
	}
	return strings.Join(names, ", ")
}

func marketPlatformName(key string) string {
	switch key {
	case "darwin-arm64":
		return "macOS · Apple Silicon"
	case "darwin-amd64":
		return "macOS · Intel"
	case "windows-amd64":
		return "Windows x64"
	case "windows-arm64":
		return "Windows ARM64"
	case "linux-amd64":
		return "Linux x64"
	case "linux-arm64":
		return "Linux ARM64"
	}
	return key
}

func (p *Page) marketPluginView(c *ui.Context, t *theme.Theme, width float32, item *plugin.MarketDetail, s releaseSummary) {
	numbers := message.NewPrinter(language.Make(timefmt.FormatLocale()))
	count := numbers.Sprintf("%d", item.Installs)
	version, date, size := "—", "—", ""
	if s.version != "" {
		version = "v" + s.version
	}
	if !s.updated.IsZero() {
		date = timefmt.Date(s.updated, s.updated.Location())
	}
	if s.size > 0 {
		// 市场包最大为 32 MB，三位数的 KB 按整单位展示。
		if s.size >= 100*1024 && s.size < 1024*1024 {
			size = numbers.Sprintf("%d KB", int(math.Round(float64(s.size)/1024)))
		} else {
			size = components.FormatFileSize(float64(s.size))
		}
	}
	ui.Column(c.Key("summary")).FillWidth().Gap(24).Children(func() {
		p.marketHero(c, t, width, item.IconURL, item.Author, item.AuthorAvatarURL)
		p.marketStatus(c, t, item, s)
		stats := []marketField{
			{"count", locales.NativePluginsMarketCount(), count},
			{"latest", locales.UpdateDialogLatestVersion(), version},
			{"recent", locales.NativePluginsMarketRecent(), date},
		}
		if size != "" {
			stats = append(stats, marketField{"size", locales.NativePluginsMarketPackageSize(), size})
		}
		marketStats(c, t, width, stats)
		if len(item.Categories) > 0 {
			p.marketTags(c, t, "categories", locales.NativePluginsMarketCategory(), item.Categories, true)
		}
		if len(s.keywords) > 0 {
			p.marketTags(c, t, "keywords", locales.NativePluginsMarketKeywords(), s.keywords, false)
		}
	})
	ui.Box(c).FillWidth().Height(t.HL).Background(t.Divider)
	ui.Column(c.Key("overview")).FillWidth().Gap(14).Children(func() {
		components.Text(c, locales.NativePluginsMarketOverview(), theme.Text2XL, theme.WeightSemibold, t.TextStrong)
		desc := (plugin.Manifest{Description: item.Description}).DisplayDescription(i18n.Locale())
		if desc == "" {
			desc = locales.NativePluginsMarketNoDescription()
		}
		components.Text(c, desc, theme.TextBase, theme.WeightNormal, t.Text).MaxWidth(768).FixedLineHeight(theme.TextLG.Line)
	})
	ui.Box(c).FillWidth().Height(t.HL).Background(t.Divider)
	fields := []marketField{{"version", locales.NativePluginsMarketVersion(), version}, {"date", locales.NativePluginsMarketDate(), date}}
	if size != "" {
		fields = append(fields, marketField{"size", locales.InstallModalSize(), size})
	}
	fields = append(fields, marketField{"count", locales.NativePluginsMarketCount(), count})
	if item.Author != "" {
		fields = append(fields, marketField{"author", locales.NativePluginsDetailAuthor(), item.Author})
	}
	if s.api > 0 {
		fields = append(fields, marketField{"api", locales.NativePluginsMarketApi(), "v" + strconv.Itoa(s.api)})
	}
	if s.engines != "" {
		fields = append(fields, marketField{"engines", locales.NativePluginsDetailEngines(), "LunaBox " + s.engines})
	}
	license := item.License
	if license == "" {
		license = locales.NativePluginsMarketNoLicense()
	}
	fields = append(fields, marketField{"license", locales.NativePluginsDetailLicense(), license})
	if item.Homepage != "" {
		fields = append(fields, marketField{"homepage", locales.NativePluginsDetailHomepage(), item.Homepage})
	}
	if item.Repository != "" {
		fields = append(fields, marketField{"repository", locales.NativePluginsMarketRepository(), item.Repository})
	}
	if s.hash != "" {
		fields = append(fields, marketField{"hash", "SHA-256", s.hash})
	}
	if local, ok := p.byID[item.ID]; ok {
		fields = append(fields, marketField{"installed", locales.NativePluginsDetailVersion(), "v" + local.Version})
	}
	p.marketMetadata(c, t, width, item, fields)
}

func marketHeroSize(width float32) (float32, theme.FontStep) {
	if width < 640 {
		return 64, theme.Text3XL
	}
	return 80, theme.Text4XL
}

func (p *Page) marketHero(c *ui.Context, t *theme.Theme, width float32, icon, author, avatar string) {
	d := p.marketDetail
	size, font := marketHeroSize(width)
	ui.Row(c.Key("hero")).FillWidth().Wrap().Gap(20).AlignItems(ui.Start).Children(func() {
		ui.Row(c.Key("identity")).Basis(min(340, width)).Grow(1).MinWidth(0).Gap(16).AlignItems(ui.Start).Children(func() {
			p.marketImage(c, t, icon, "puzzle-outline", size, 24)
			ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(6).Children(func() {
				components.Text(c, p.MarketTitle(), font, theme.WeightSemibold, t.TextStrong)
				ui.Row(c.Key("byline")).FillWidth().Wrap().GapX(8).GapY(4).AlignItems(ui.Center).Children(func() {
					if author != "" {
						p.marketImage(c, t, avatar, "account", 20, 10)
						components.Text(c, author, theme.TextBase, theme.WeightNormal, t.TextMuted).SingleLine().MinWidth(0).Shrink(1)
						components.Text(c, "·", theme.TextBase, theme.WeightNormal, t.TextMuted)
					}
					p.marketCopy(c, t, "id", d.id, d.id, locales.NativePluginsMarketCopyId(), theme.TextBase)
				})
			})
		})
		if d.pack != nil {
			better.Button(c, t, "download-collection", better.ButtonProps{
				Label: locales.NativePluginsMarketDownloadCollection(), Icon: "download", Variant: better.ButtonPrimary,
				Size: better.ButtonMD, Loading: p.market.resolving == d.id,
				Disabled: p.busy || p.installing || len(d.members) == 0,
				OnClick:  func() { p.previewCollection(c, d) },
			}).Radius(999).Padding(0, 24).Margin(4, 0, 0, 0)
		} else if item := d.item; item != nil {
			alignment := ui.End
			if width < 640 {
				alignment = ui.Start
			}
			ui.Column(c.Key("actions")).MaxWidth(min(340, width)).Gap(8).AlignItems(alignment).Padding(4, 0, 0, 0).Children(func() {
				local, installed := p.byID[item.ID]
				ui.Row(c).Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
					if item.Compatible != "" && (!installed || item.HasUpdate(local)) {
						label := locales.NativePluginsMarketDownload(item.Compatible)
						if installed {
							label = locales.NativePluginsMarketUpdate() + " v" + item.Compatible
						}
						props := p.marketButtonProps(c, item.ID, label)
						props.Size, props.Icon = better.ButtonMD, "download"
						better.Button(c, t, "install-"+item.ID, props).Radius(999).Padding(0, 24)
					} else if item.CheckError == nil && item.Compatible == "" && !installed && (item.PlatformUnsupported || d.summary.platformUnsupported) {
						better.Button(c, t, "install-"+item.ID, better.ButtonProps{
							Label:    locales.NativePluginsMarketPlatformUnsupportedBadge(),
							Icon:     "download-off",
							Size:     better.ButtonMD,
							Variant:  better.ButtonSecondary,
							Disabled: true,
						}).Radius(999).Padding(0, 24)
					}
					if installed {
						better.Button(c, t, "manage", better.ButtonProps{Label: locales.NativePluginsMarketManage(), Icon: "cog-outline", OnClick: func() {
							p.env.Router.Push(env.PluginDetailPath(item.ID))
						}}).Radius(999)
					}
				})
				if d.summary.platforms != "" {
					components.Text(c, locales.NativePluginsMarketPlatforms(d.summary.platforms), theme.TextSM, theme.WeightNormal, t.TextMuted)
				}
			})
		}
	})
}

func (p *Page) marketStatus(c *ui.Context, t *theme.Theme, item *plugin.MarketDetail, s releaseSummary) {
	switch {
	case item.CheckError != nil:
		ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
			components.Text(c, locales.NativePluginsMarketCheckFailed(), theme.TextSM, theme.WeightMedium, t.TextMuted)
			better.Button(c, t, "retry-check", better.ButtonProps{Label: locales.HomeRetry(), Size: better.ButtonSM, OnClick: func() { p.OpenMarketDetail(item.ID, false) }})
		})
	case item.Compatible == "" && (item.PlatformUnsupported || s.platformUnsupported):
		// 已在顶部操作区通过禁用态按钮与支持平台说明提示不适配。
	case item.Compatible == "":
		components.Text(c, locales.NativePluginsMarketIncompatible(), theme.TextSM, theme.WeightMedium, t.TextMuted)
	case item.Warning != "":
		marketWarning(c, t, plugin.PluginInfo{MarketWarning: item.Warning})
	}
}

type marketField struct{ key, label, value string }

func marketStats(c *ui.Context, t *theme.Theme, width float32, stats []marketField) {
	ui.Row(c.Key("stats")).FillWidth().Wrap().GapY(12).Children(func() {
		for i, field := range stats {
			col := ui.Column(c.Key(field.key)).Gap(2)
			if width < 640 {
				col.Width(width / 2)
			} else if i > 0 {
				col.Margin(0, 0, 0, 28).Padding(0, 0, 0, 28).BorderWidth(0, 0, 0, t.HL).BorderColor(t.Divider)
			}
			col.Children(func() {
				components.Text(c, field.value, theme.TextLG, theme.WeightSemibold, t.TextStrong)
				components.Text(c, field.label, theme.TextSM, theme.WeightNormal, t.TextMuted)
			})
		}
	})
}

func (p *Page) marketTags(c *ui.Context, t *theme.Theme, key, label string, values []string, category bool) {
	ui.Row(c.Key(key)).FillWidth().Wrap().Gap(8).AlignItems(ui.Center).Children(func() {
		components.Text(c, label, theme.TextSM, theme.WeightNormal, t.TextMuted)
		for _, value := range values {
			name := value
			btn := ui.ButtonBase(c.Key(value)).Radius(999).FocusRing(false).MinWidth(0).Shrink(1)
			fg, border := t.TextStrong, t.Divider
			font := theme.TextXS
			btn.Padding(2, 8)
			if category {
				for _, cat := range p.market.categories {
					if cat.Key == value && cat.Label != "" {
						name = cat.Label
						break
					}
				}
				fg, border, font = t.AccentSoftText, t.Accent.Alpha(0.3), theme.TextSM
				btn.Padding(4, 10).Radius(12).Background(t.Accent.Alpha(0.1))
			}
			if btn.Hovered() {
				btn.Background(t.Accent.Alpha(0.16))
				border = t.Accent
			}
			btn.Border(t.HL, border).Label(name).OnClick(func() {
				p.market.search, p.market.category = "", ""
				if category {
					p.market.category = value
				} else {
					p.market.search = value
				}
				p.market.page, p.market.result = 1, nil
				p.env.Router.Push(marketPath)
			}).Children(func() {
				components.Text(c, name, font, theme.WeightMedium, fg).SingleLine().Shrink(1).MinWidth(0)
			})
		}
	})
}

func (p *Page) marketCopy(c *ui.Context, t *theme.Theme, key, visible, value, label string, font theme.FontStep) {
	services := c.Services()
	btn := ui.ButtonBase(c.Key("copy-" + key)).Gap(6).Justify(ui.Start).AlignItems(ui.Center).Shrink(1).MinWidth(0).Label(label)
	fg := t.TextMuted
	if btn.Hovered() {
		fg = t.AccentText
	}
	btn.OnClick(func() {
		services.WriteClipboard(value)
		p.env.Toast(c, env.Success(locales.NativePluginsCopied()))
	}).Children(func() {
		components.Text(c, visible, font, theme.WeightNormal, fg).SingleLine().MinWidth(0).Shrink(1)
		components.Icon(c, "content-copy", 16, fg).Shrink(0)
	})
	better.Tooltip(c, t, btn, label)
}

func marketMetadataColumns(width float32) int {
	if width >= 920 {
		return 4
	}
	if width >= 640 {
		return 3
	}
	return 2
}

func (p *Page) marketMetadata(c *ui.Context, t *theme.Theme, width float32, item *plugin.MarketDetail, fields []marketField) {
	cols := marketMetadataColumns(width)
	const gap = 32
	// 三列平分后产生的小数可能让最后一列超出容器，提前换行。
	w := float32(math.Floor(float64(width-float32(cols-1)*gap) / float64(cols)))
	ui.Column(c.Key("details")).FillWidth().Gap(20).Children(func() {
		components.Text(c, locales.NativeViewDetails(), theme.Text2XL, theme.WeightSemibold, t.TextStrong)
		ui.Row(c).FillWidth().Wrap().GapX(gap).GapY(24).Children(func() {
			for _, field := range fields {
				ui.Column(c.Key(field.key)).Width(w).Gap(6).Children(func() {
					components.Text(c, field.label, theme.TextSM, theme.WeightMedium, t.TextStrong)
					switch field.key {
					case "author":
						p.marketAuthor(c, t, item.Author, item.AuthorAvatarURL)
					case "hash":
						p.marketCopy(c, t, "hash", field.value[:min(7, len(field.value))], field.value, locales.NativePluginsMarketCopyHash(), theme.TextSM)
					case "homepage", "repository":
						label := locales.NativePluginsMarketVisit()
						if field.key == "repository" {
							label = locales.NativePluginsMarketViewRepo()
						}
						svc := p.env.Svc.Plugin
						btn := ui.ButtonBase(c.Key("link")).Gap(4).AlignSelf(ui.Start).AlignItems(ui.Center).Label(label)
						fg := t.AccentSoftText
						if btn.Hovered() {
							fg = t.AccentText
						}
						btn.OnClick(func() { p.runAction(c, func() error { return svc.OpenMarketLink(field.value) }) }).Children(func() {
							components.Text(c, label, theme.TextSM, theme.WeightNormal, fg)
							components.Icon(c, "open-in-new", 14, fg)
						})
						better.Tooltip(c, t, btn, field.value)
					default:
						components.Text(c, field.value, theme.TextSM, theme.WeightNormal, t.TextMuted)
					}
				})
			}
		})
	})
}
