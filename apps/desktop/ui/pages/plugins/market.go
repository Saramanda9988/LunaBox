package plugins

import (
	"context"
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/i18n"
	"github.com/egoist/mygo/ui"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
	"lunabox/desktop/ui/timefmt"
)

type marketState struct {
	search, category  string
	page              int
	loading, checking bool
	resolving         string
	err               error
	result            *plugin.MarketPage
	cards             []marketCard
	categories        []plugin.MarketCategory
	cancel            context.CancelFunc
	request           uint64
}

const marketTimeout = 20 * time.Second

func (p *Page) loadCategories() {
	ctx, cancel := context.WithTimeout(p.ctx, marketTimeout)
	svc := p.env.Svc.Plugin
	p.env.Async(func() func() {
		categories, err := svc.MarketCategories(ctx)
		return func() {
			defer cancel()
			if ctx.Err() == nil && err == nil {
				p.market.categories = categories
			}
		}
	})
}

func (p *Page) loadMarket(page int) {
	m := &p.market
	if m.cancel != nil {
		m.cancel()
	}
	ctx, cancel := context.WithTimeout(p.ctx, marketTimeout)
	m.request++
	request := m.request
	m.cancel, m.page, m.loading, m.err = cancel, page, true, nil
	p.scroll = components.ScrollBar{}
	query := plugin.MarketQuery{Query: strings.TrimSpace(m.search), Category: m.category, Sort: "updated", Page: page, PageSize: 12}
	svc := p.env.Svc.Plugin
	target := p.currentPlatform()
	p.env.Async(func() func() {
		result, err := svc.ListMarket(ctx, query)
		cards := catalogCards(result, target)
		return func() {
			defer cancel()
			if request != m.request || ctx.Err() == context.Canceled {
				return
			}
			m.loading, m.result, m.err, m.cards = false, result, err, cards
		}
	})
}

func (p *Page) checkUpdates(c *ui.Context) {
	if p.market.checking {
		return
	}
	p.market.checking = true
	ctx, cancel := context.WithTimeout(p.ctx, marketTimeout)
	svc := p.env.Svc.Plugin
	p.env.Async(func() func() {
		err := svc.CheckMarketUpdates(ctx)
		return func() {
			defer cancel()
			if ctx.Err() == context.Canceled {
				return
			}
			p.market.checking = false
			if c != nil {
				if err != nil {
					p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(err.Error())))
				} else {
					p.env.Toast(c, env.Success(locales.NativePluginsMarketChecked()))
				}
			}
		}
	})
}

func (p *Page) previewCollection(c *ui.Context, d *marketDetailState) {
	if p.market.resolving != "" || p.installing || d.pack == nil {
		return
	}
	p.market.resolving = d.id
	ctx, cancel := context.WithTimeout(p.ctx, 2*time.Minute)
	svc, pack := p.env.Svc.Plugin, *d.pack
	p.env.Async(func() func() {
		members, err := svc.PreviewMarketCollection(ctx, pack)
		return func() {
			defer cancel()
			if p.marketDetail != d || ctx.Err() == context.Canceled {
				return
			}
			p.market.resolving = ""
			if err != nil {
				p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(err.Error())))
				return
			}
			p.installPreview = members
		}
	})
}

func (p *Page) previewMarket(c *ui.Context, id string) {
	if p.market.resolving != "" || p.installing {
		return
	}
	p.market.resolving = id
	ctx, cancel := context.WithTimeout(p.ctx, marketTimeout)
	svc := p.env.Svc.Plugin
	p.env.Async(func() func() {
		preview, err := svc.PreviewMarket(ctx, id)
		return func() {
			defer cancel()
			if ctx.Err() == context.Canceled {
				return
			}
			p.market.resolving = ""
			switch {
			case errors.Is(err, plugin.ErrMarketPlatformUnsupported):
				p.env.Toast(c, env.Error(locales.NativePluginsMarketPlatformUnsupported()))
			case errors.Is(err, plugin.ErrNoMarketVersion):
				p.env.Toast(c, env.Error(locales.NativePluginsMarketIncompatible()))
			case errors.Is(err, plugin.ErrMarketCurrent):
				p.env.Toast(c, env.Info(locales.NativePluginsMarketCurrent()))
			case err != nil:
				p.env.Toast(c, env.Error(locales.NativePluginsActionFailed(err.Error())))
			default:
				p.installPreview = []plugin.ZipInstallPreview{preview}
			}
		}
	})
}

func (p *Page) marketView(c *ui.Context, t *theme.Theme, width float32) {
	m := &p.market
	if p.env.Svc == nil || p.env.Svc.Plugin == nil {
		components.Text(c, locales.NativePluginsMarketFailed(), theme.TextSM, theme.WeightNormal, t.TextMuted)
		return
	}
	search := func() { p.loadMarket(1) }
	ui.Row(c.Key("search")).FillWidth().AlignItems(ui.Center).Wrap().Gap(8).Children(func() {
		ui.Box(c).Grow(1).Basis(160).MinWidth(130).Children(func() {
			better.Input(c, t, "query", &m.search, better.InputProps{Placeholder: locales.NativePluginsMarketSearch()}).OnSubmit(search)
		})
		if len(m.categories) > 0 {
			opts := []better.SelectOption{{Label: locales.NativePluginsMarketAll()}}
			for _, cat := range m.categories {
				if cat.Enabled {
					opts = append(opts, better.SelectOption{Label: cat.Label, Value: cat.Key})
				}
			}
			ui.Box(c).Width(168).Children(func() {
				better.Select(c, t, "category", better.SelectProps{Value: m.category, Options: opts, OnChange: func(v string) { m.category = v; search() }})
			})
		}
		better.Button(c, t, "submit", better.ButtonProps{Label: locales.CommonSearch(), Icon: "magnify", OnClick: search})
	})
	switch {
	case m.loading:
		skeleton(c).Children(func() { marketGridSkeleton(c, t, width, 3) })
	case m.err != nil:
		ui.Column(c.Key("error")).FillWidth().MinHeight(180).Center().Gap(12).Children(func() {
			components.Text(c, locales.NativePluginsMarketFailed(), theme.TextBase, theme.WeightSemibold, t.TextStrong)
			components.Text(c, m.err.Error(), theme.TextSM, theme.WeightNormal, t.TextMuted).TextAlign(ui.Center)
			better.Button(c, t, "retry", better.ButtonProps{Label: locales.HomeRetry(), Icon: "refresh", OnClick: func() { p.loadCategories(); p.loadMarket(m.page) }})
		})
	case len(m.cards) == 0:
		components.Text(c, locales.NativePluginsMarketEmpty(), theme.TextBase, theme.WeightMedium, t.TextMuted).TextAlign(ui.Center)
	default:
		p.marketList(c, t, width, m.result)
	}
}

type marketCard struct {
	id, icon, author, avatar, updated string
	manifest                          plugin.Manifest
	packName, packDescription         string
	collection, unavailable           bool
	platformUnsupported               bool
	platforms                         string
	count                             int
}

func catalogCards(result *plugin.MarketPage, target plugin.MarketPlatform) []marketCard {
	if result == nil {
		return nil
	}
	cards := make([]marketCard, 0, len(result.Items)+len(result.Collections))
	for _, item := range result.Items {
		cards = append(cards, marketCard{
			id: item.ID, icon: item.IconURL, author: item.Author, avatar: item.AuthorAvatarURL, updated: item.UpdatedAt,
			platformUnsupported: !plugin.SupportsMarketPlatform(item.Platforms, target),
			platforms:           formatMarketPlatforms(item.Platforms),
			manifest:            plugin.Manifest{ID: item.ID, Name: item.Name, Description: item.Description},
		})
	}
	for _, item := range result.Collections {
		cards = append(cards, marketCard{id: item.ID, icon: item.IconURL, author: item.Author, avatar: item.AuthorAvatarURL, updated: item.UpdatedAt,
			collection: true, count: item.PluginCount, packName: item.Name, packDescription: item.Description})
	}
	slices.SortStableFunc(cards, func(a, b marketCard) int { return plugin.CompareMarketUpdated(a.updated, b.updated) })
	return cards
}

func (p *Page) marketList(c *ui.Context, t *theme.Theme, width float32, result *plugin.MarketPage) {
	p.marketGrid(c, t, width, p.market.cards)
	numbers := message.NewPrinter(language.Make(timefmt.FormatLocale()))
	total := result.Total + result.CollectionTotal
	if result.PageSize > 0 && total > int64(result.PageSize) {
		ui.Row(c.Key("pagination")).FillWidth().Gap(12).Center().Children(func() {
			page := p.market.page
			better.Button(c, t, "prev", better.ButtonProps{Label: locales.NativePluginsMarketPrev(), Disabled: page <= 1, OnClick: func() { p.loadMarket(page - 1) }})
			components.Text(c, numbers.Sprintf("%d", page), theme.TextSM, theme.WeightMedium, t.TextStrong)
			better.Button(c, t, "next", better.ButtonProps{Label: locales.NativePluginsMarketNext(), Disabled: int64(page*result.PageSize) >= total, OnClick: func() { p.loadMarket(page + 1) }})
		})
	}
}

func (p *Page) marketButtonProps(c *ui.Context, id, label string) better.ButtonProps {
	return better.ButtonProps{Label: label, Size: better.ButtonSM, Variant: better.ButtonPrimary,
		Disabled: p.market.resolving != "" || p.busy || p.installing, Loading: p.market.resolving == id, OnClick: func() { p.previewMarket(c, id) }}
}

func (p *Page) updateButton(c *ui.Context, t *theme.Theme, info plugin.PluginInfo) {
	better.Button(c, t, "install-"+info.ID, p.marketButtonProps(c, info.ID, locales.NativePluginsMarketUpdate()+" v"+info.MarketUpdate))
}

func marketWarning(c *ui.Context, t *theme.Theme, info plugin.PluginInfo) {
	if info.MarketWarning == "" {
		return
	}
	label := locales.NativePluginsMarketWarning()
	if info.MarketBlocked {
		label = locales.NativePluginsMarketBlocked()
	}
	components.Text(c, label+" · "+info.MarketWarning, theme.TextSM, theme.WeightMedium, t.Pick(theme.Warning800, theme.Warning300))
}

const (
	marketGridGap    = 16
	marketCardHeight = 134
)

// 市场卡片和骨架屏共用列数与卡片宽度。
func marketGridLayout(width float32) (int, float32) {
	cols := min(3, max(1, int((width+marketGridGap)/(300+marketGridGap))))
	return cols, (width - marketGridGap*float32(cols-1)) / float32(cols)
}

func marketGridSkeleton(c *ui.Context, t *theme.Theme, width float32, rows int) {
	cols, w := marketGridLayout(width)
	bg, border := t.GlassCard(t.CardBg, t.CardBorder)
	ui.Row(c).FillWidth().Wrap().Gap(marketGridGap).Children(func() {
		for range cols * rows {
			ui.Row(c).Width(w).Height(marketCardHeight).Padding(16).Gap(16).AlignItems(ui.Start).Radius(t.PanelRadius(24)).
				Background(bg).Border(t.HL, border).Children(func() {
				skeletonBlock(c, t).Size(56, 56).Radius(24)
				ui.Column(c).Grow(1).Basis(0).Gap(12).Children(func() {
					skeletonBlock(c, t).WidthPercent(65).Height(20)
					skeletonBlock(c, t).WidthPercent(42).Height(14)
					skeletonBlock(c, t).FillWidth().Height(14)
					skeletonBlock(c, t).WidthPercent(80).Height(14)
				})
			})
		}
	})
}

func (p *Page) marketGrid(c *ui.Context, t *theme.Theme, width float32, cards []marketCard) {
	_, w := marketGridLayout(width)
	lang := i18n.Locale()
	numbers := message.NewPrinter(language.Make(timefmt.FormatLocale()))
	ui.Row(c.Key("market-grid")).FillWidth().Wrap().Gap(marketGridGap).Children(func() {
		for _, item := range cards {
			path := env.MarketPluginPath(item.id)
			if item.collection {
				path = env.MarketCollectionPath(item.id)
			}
			name, desc := item.manifest.DisplayName(lang), item.manifest.DisplayDescription(lang)
			if item.collection {
				name, desc = item.packName, item.packDescription
			}
			card := ui.ButtonBase(c.Key(path)).Width(w).Height(marketCardHeight).Padding(16).Gap(16).Radius(t.PanelRadius(24)).
				AlignItems(ui.Start).Justify(ui.Start).Label(name)
			bg, border := t.GlassCard(t.CardBg, t.CardBorder)
			fg := t.TextStrong
			if item.unavailable {
				components.Disable(card, 0.6)
			} else {
				if card.Hovered() || card.Focused() {
					bg, border, fg = bg.Mix(t.Accent, 0.1), t.Accent, t.AccentSoftText
				}
				card.OnClick(func() { p.env.Router.Push(path) })
			}
			card.Background(bg).Border(t.HL, border).Transition(theme.ColorsTransition(150 * time.Millisecond)).Children(func() {
				ui.Box(c).Size(56, 56).Shrink(0).Children(func() {
					p.marketImage(c, t, item.icon, "puzzle-outline", 56, 24)
					if item.collection {
						ui.Box(c).Absolute().Left(-6).Bottom(-6).MinWidth(24).Height(24).Padding(0, 5).Center().
							Radius(12).Background(t.PrimaryBtn).Border(2, t.CardBg).Children(func() {
							count := numbers.Sprintf("%d", item.count)
							components.Text(c, count, theme.TextXS, theme.WeightSemibold, t.PrimaryBtnText).NoWrap()
						})
					}
				})
				ui.Column(c).Grow(1).Basis(0).MinWidth(0).Gap(6).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
						components.Text(c, name, theme.TextBase, theme.WeightSemibold, fg).SingleLine().Shrink(1).MinWidth(0)
						if item.platformUnsupported && !item.unavailable {
							platformUnsupportedBadge(c, t, item.id, item.platforms)
						}
					})
					p.marketAuthor(c, t, item.author, item.avatar)
					if item.unavailable {
						desc = locales.NativePluginsMarketUnavailable()
					}
					components.Text(c, desc, theme.TextSM, theme.WeightNormal, t.TextMuted).MaxLines(2)
				})
			})
		}
	})
}

func platformUnsupportedBadge(c *ui.Context, t *theme.Theme, id, platforms string) {
	tip := locales.NativePluginsMarketPlatformUnsupported()
	if platforms != "" {
		tip = locales.NativePluginsMarketPlatformUnsupportedWithList(platforms)
	}
	fg := t.Pick(theme.Warning600, theme.Warning400)
	badge := ui.Box(c.Key("platform-unsupported-"+id)).Size(20, 20).Center().Shrink(0).Label(tip)
	badge.Children(func() {
		// alert-outline 在 24×24 画布内偏上（y=2..21），向下微调与 TextBase 文字视觉基线对齐。
		components.Icon(c, "alert-outline", 17, fg).Translate(0, 1.5)
	})
	better.TooltipWrap(c, t, badge, tip)
}

func (p *Page) marketImage(c *ui.Context, t *theme.Theme, src, fallback string, size, radius float32) {
	bg, border := t.GlassCard(t.ChipBg, t.CardBorder)
	ui.Box(c).Size(size, size).Shrink(0).Radius(radius).Clip().Center().Background(bg).Border(t.HL, border).Children(func() {
		if src != "" && p.plugins != nil {
			if img := p.plugins.LoadImageSource(src); img != nil {
				ui.Image(c, img).Size(size, size).Fit(ui.Cover).TextColor(t.TextStrong)
				return
			}
		}
		components.Icon(c, fallback, size*0.6, t.TextMuted)
	})
}

func (p *Page) marketAuthor(c *ui.Context, t *theme.Theme, name, avatar string) {
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
		p.marketImage(c, t, avatar, "account", 20, 10)
		components.Text(c, name, theme.TextSM, theme.WeightNormal, t.TextMuted).SingleLine().MinWidth(0).Shrink(1)
	})
}
