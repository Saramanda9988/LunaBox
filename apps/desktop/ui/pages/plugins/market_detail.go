package plugins

import (
	"context"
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
	location   *time.Location
	err        error
}

// OpenMarketDetail 单独加载市场详情。即使没有安装插件，也能查看全部发布记录。
func (p *Page) OpenMarketDetail(id string, collection bool) {
	p.enter()
	p.detailScroll = components.ScrollBar{}
	d := &marketDetailState{id: id, collection: collection}
	p.marketDetail = d
	if p.env.Svc == nil || p.env.Svc.Plugin == nil {
		return
	}
	svc := p.env.Svc.Plugin
	ctx, cancel := context.WithTimeout(p.ctx, marketTimeout)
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
					members = append(members, marketCard{id: member.PluginKey, icon: member.IconURL, author: member.Author, avatar: avatar,
						unavailable: !member.Available, manifest: plugin.Manifest{ID: member.PluginKey, Name: member.Name, Description: member.Description}})
				}
			}
		} else {
			item, err = svc.GetMarketPlugin(ctx, id)
		}
		loc := timefmt.Location(&cfg)
		return func() {
			if p.marketDetail != d || p.ctx == nil {
				return
			}
			d.item, d.pack, d.members, d.err, d.location = item, pack, members, err, loc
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
	width := min(detailMaxW, max(320, p.env.MainWidth-2*pagePadding))
	components.PageScroll(c, t, "market-detail", &p.detailScroll).Padding(pagePadding).Children(func() {
		ui.Column(c.Key("market-content")).Width(width).Margin(0, ui.Auto).Gap(24).Children(func() {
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
				p.marketHero(c, t, d.pack.IconURL, d.pack.Author, d.pack.AuthorAvatarURL, d.pack.Description)
				components.Text(c, locales.NativePluginsMarketMembers(), theme.TextXL, theme.WeightSemibold, t.TextStrong)
				if len(d.members) == 0 {
					components.Text(c, locales.NativePluginsMarketEmpty(), theme.TextSM, theme.WeightNormal, t.TextMuted)
				} else {
					p.marketGrid(c, t, width, d.members)
				}
			case d.item != nil:
				item := d.item
				desc := (plugin.Manifest{Description: item.Description}).DisplayDescription(i18n.Locale())
				p.marketHero(c, t, item.IconURL, item.Author, item.AuthorAvatarURL, desc)
				p.marketMetadata(c, t, item)
				p.marketHistory(c, t, item, d.location)
			default:
				ui.Row(c).FillWidth().MinHeight(160).Gap(8).Center().Children(func() {
					components.Spinner(c, 18, t.TextMuted)
					components.Text(c, locales.CommonLoading(), theme.TextSM, theme.WeightNormal, t.TextMuted)
				})
			}
		})
	})
	p.installConfirmModal(c, t)
}

func (p *Page) marketHero(c *ui.Context, t *theme.Theme, icon, author, avatar, desc string) {
	ui.Column(c.Key("hero")).FillWidth().Gap(16).Children(func() {
		ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Wrap().Children(func() {
			p.marketImage(c, t, icon, "puzzle-outline", 72, 24)
			ui.Column(c).Grow(1).Basis(200).MinWidth(0).Gap(6).Children(func() {
				components.Text(c, p.MarketTitle(), theme.Text3XL, theme.WeightBold, t.TextStrong)
				p.marketAuthor(c, t, author, avatar)
			})
			if item := p.marketDetail.item; item != nil {
				if info, installed := p.byID[item.ID]; installed {
					if item.HasUpdate(info) {
						p.marketButton(c, t, item.ID, locales.NativePluginsMarketUpdate()+" v"+item.Compatible)
					}
					better.Button(c, t, "manage", better.ButtonProps{Label: locales.NativePluginsMarketManage(), Icon: "cog-outline", OnClick: func() {
						p.env.Router.Push(env.PluginDetailPath(item.ID))
					}})
				} else if item.Compatible != "" {
					p.marketButton(c, t, item.ID, locales.NativePluginsMarketInstall())
				}
			}
		})
		if desc != "" {
			components.Text(c, desc, theme.TextBase, theme.WeightNormal, t.Text)
		}
	})
}

func (p *Page) marketMetadata(c *ui.Context, t *theme.Theme, item *plugin.MarketDetail) {
	svc := p.env.Svc.Plugin
	ui.Column(c.Key("meta")).FillWidth().Gap(12).Children(func() {
		fields := []string{item.ID}
		if item.License != "" {
			fields = append(fields, item.License)
		}
		numbers := message.NewPrinter(language.Make(timefmt.FormatLocale()))
		fields = append(fields, locales.NativePluginsMarketCount()+" "+numbers.Sprintf("%d", item.Installs))
		if local, ok := p.byID[item.ID]; ok {
			fields = append(fields, locales.NativePluginsDetailVersion()+" v"+local.Version)
		}
		components.Text(c, strings.Join(fields, "   ·   "), theme.TextSM, theme.WeightMedium, t.TextMuted)
		if len(item.Keywords) > 0 {
			components.Text(c, strings.Join(item.Keywords, "  ·  "), theme.TextSM, theme.WeightNormal, t.TextMuted)
		}
		if item.Homepage != "" || item.Repository != "" {
			ui.Row(c).FillWidth().Wrap().Gap(8).Children(func() {
				for _, link := range []struct{ key, icon, label, raw string }{
					{"homepage", "web", locales.NativePluginsDetailHomepage(), item.Homepage},
					{"repository", "open-in-new", locales.NativePluginsMarketRepository(), item.Repository},
				} {
					if link.raw == "" {
						continue
					}
					btn := better.Button(c, t, link.key, better.ButtonProps{Label: link.label, Icon: link.icon, Size: better.ButtonSM, OnClick: func() {
						p.runAction(c, func() error { return svc.OpenMarketLink(link.raw) })
					}})
					better.Tooltip(c, t, btn, link.raw)
				}
			})
		}
		switch {
		case item.CheckError != nil:
			ui.Row(c).Gap(8).AlignItems(ui.Center).Wrap().Children(func() {
				components.Text(c, locales.NativePluginsMarketCheckFailed(), theme.TextSM, theme.WeightMedium, t.TextMuted)
				better.Button(c, t, "retry-check", better.ButtonProps{Label: locales.HomeRetry(), Size: better.ButtonSM, OnClick: func() { p.OpenMarketDetail(item.ID, false) }})
			})
		case item.Compatible == "":
			components.Text(c, locales.NativePluginsMarketIncompatible(), theme.TextSM, theme.WeightMedium, t.TextMuted)
		case item.Warning != "":
			marketWarning(c, t, plugin.PluginInfo{MarketWarning: item.Warning})
		}
	})
}

func (p *Page) marketHistory(c *ui.Context, t *theme.Theme, item *plugin.MarketDetail, loc *time.Location) {
	bg, border := t.GlassCard(t.CardBg, t.CardBorder)
	ui.Column(c.Key("versions")).FillWidth().Gap(12).Children(func() {
		components.Text(c, locales.NativePluginsMarketVersions(), theme.TextXL, theme.WeightSemibold, t.TextStrong)
		for _, v := range item.Versions {
			ui.Column(c.Key("release-"+v.Version)).FillWidth().Gap(8).Padding(16).Radius(t.PanelRadius(12)).Background(bg).Border(t.HL, border).Children(func() {
				ui.Row(c).FillWidth().Wrap().Gap(12).AlignItems(ui.Center).Children(func() {
					components.Text(c, "v"+v.Version, theme.TextBase, theme.WeightSemibold, t.TextStrong)
					if v.Version == item.Compatible {
						ui.Box(c).Radius(12).Padding(2, 8).Background(t.ChipBg).Children(func() {
							components.Text(c, locales.NativePluginsMarketCompatible(), theme.TextXS, theme.WeightSemibold, t.ChipText)
						})
					}
					if v.PublishedAt != nil {
						if stamp, err := time.Parse(time.RFC3339, *v.PublishedAt); err == nil {
							components.Text(c, timefmt.Date(stamp, loc), theme.TextSM, theme.WeightNormal, t.TextMuted)
						}
					}
				})
				var meta []string
				for _, platform := range v.Platforms {
					meta = append(meta, string(platform))
				}
				if len(meta) == 0 {
					meta = append(meta, locales.NativePluginsMarketUniversal())
				}
				if expr := v.Engines["lunabox"]; expr != "" {
					meta = append(meta, "LunaBox "+expr)
				}
				if v.Size > 0 {
					meta = append(meta, components.FormatFileSize(float64(v.Size)))
				}
				components.Text(c, strings.Join(meta, "  ·  "), theme.TextXS, theme.WeightMedium, t.TextMuted)
				if v.Changelog != "" {
					components.Text(c, v.Changelog, theme.TextSM, theme.WeightNormal, t.Text)
				}
			})
		}
	})
}
