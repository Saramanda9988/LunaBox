package importer

import (
	"log"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	metadatapanel "lunabox/desktop/ui/components/panel/metadata"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

// BrowseModalWidth 是打开单源“浏览全部结果 / ID 查找”面板时弹窗的最大宽度。
const BrowseModalWidth float32 = 800

const (
	sourceBrowserSearchLimit = 25
	sourceBrowserMonoFont    = "Consolas"
)

// SourceBrowser 是单数据源“浏览全部搜索结果 + 手动输入 ID”的可复用面板状态，
// 供添加游戏弹窗与详情页重新搜索弹窗共用。
// 会话内缓存首次搜索继承的结果与手动搜索过的结果，切换数据源直接读取缓存，不自动重复请求。
type SourceBrowser struct {
	source   enums.SourceType
	query    string
	manualID string

	items    []vo.MetadataSearchListItem
	searched bool
	cache    map[string][]vo.MetadataSearchListItem

	searching bool
	searchReq env.Request

	resolving  bool
	resolveReq env.Request

	scroll components.ScrollBar
	gen    int
}

// SourceBrowserProps 是 SourceBrowser.View 的属性。
type SourceBrowserProps struct {
	Env *env.Env
	// Candidates 是上一页当前的候选卡片列表，用于在列表里标记“已在候选”并防重复点击。
	Candidates []vo.GameMetadataFromWebVO
	// Disabled 在外部正在保存或应用结果时禁用交互。
	Disabled bool
	// TopOffset 用于按窗口高度计算结果列表高度（传 env.TopbarHeight 或 panel.TopOffset）。
	TopOffset float32

	OnBack         func()
	OnAddCandidate func(meta vo.GameMetadataFromWebVO)
}

// EnabledSourceOptions 返回启用的元数据来源下拉选项与规范化后的当前选中来源。
func EnabledSourceOptions(cfg *appconf.AppConfig, current enums.SourceType) ([]better.SelectOption, enums.SourceType) {
	enabled := metadatapanel.EnabledSources(cfg)
	opts := make([]better.SelectOption, 0, max(len(enabled), 1))
	for _, s := range enabled {
		opts = append(opts, better.SelectOption{Label: SourceLabel(s), Value: string(s)})
	}
	if len(opts) == 0 {
		opts = []better.SelectOption{{Label: locales.FilterBarNoMetadataSource(), Value: string(enums.Local)}}
	}
	selected := current
	if !slices.Contains(enabled, selected) {
		selected = enums.Local
		if len(enabled) > 0 {
			selected = enabled[0]
		}
	}
	return opts, selected
}

// PreferredBrowseSource 选出打开单源浏览器时的默认数据源：
// 若当前已选来源仍启用则沿用；否则优先选启用列表里当前候选卡片尚未命中的第一个来源，再回退到首个启用来源。
func PreferredBrowseSource(cfg *appconf.AppConfig, results []vo.GameMetadataFromWebVO, current enums.SourceType) enums.SourceType {
	enabled := metadatapanel.EnabledSources(cfg)
	if len(enabled) == 0 {
		return enums.Local
	}
	if current != "" && current != enums.Local && slices.Contains(enabled, current) {
		return current
	}
	present := make(map[enums.SourceType]bool, len(results))
	for _, r := range results {
		if r.Game.Name != "" || r.Game.SourceID != "" {
			present[r.Source] = true
		}
	}
	for _, s := range enabled {
		if !present[s] {
			return s
		}
	}
	return enabled[0]
}

// UpsertMetadataCandidate 将单源选出的结果合并进多源候选列表：
// 若该来源已有候选，则原地替换为最新结果（并清理该来源其余重复项），否则追加到末尾。
func UpsertMetadataCandidate(results []vo.GameMetadataFromWebVO, item vo.GameMetadataFromWebVO) []vo.GameMetadataFromWebVO {
	out := make([]vo.GameMetadataFromWebVO, 0, len(results)+1)
	replaced := false
	for _, existing := range results {
		if existing.Source == item.Source {
			if !replaced {
				out = append(out, item)
				replaced = true
			}
			continue
		}
		out = append(out, existing)
	}
	if !replaced {
		out = append(out, item)
	}
	return out
}

func hasCandidate(candidates []vo.GameMetadataFromWebVO, source enums.SourceType, sourceID string) bool {
	id := strings.TrimSpace(sourceID)
	if source == "" || id == "" {
		return false
	}
	for _, item := range candidates {
		if item.Source == source && strings.EqualFold(strings.TrimSpace(item.Game.SourceID), id) {
			return true
		}
	}
	return false
}

func sourceCacheKey(source enums.SourceType, query string) string {
	return string(source) + "\x00" + strings.TrimSpace(query)
}

// Source 返回当前选中的数据源。
func (b *SourceBrowser) Source() enums.SourceType { return b.source }

// ManualID 返回当前游戏 ID 输入框的值。
func (b *SourceBrowser) ManualID() string { return b.manualID }

// SetManualID 设置游戏 ID 输入框的值（供外部同步或测试使用）。
func (b *SourceBrowser) SetManualID(id string) { b.manualID = id }

// Cancel 取消进行中的搜索与按 ID 拉取详情请求。
func (b *SourceBrowser) Cancel() {
	if b.searchReq.Cancel() {
		b.searching = false
	}
	if b.resolveReq.Cancel() {
		b.resolving = false
	}
}

// Reset 取消进行中的请求并清空面板状态与缓存（新一轮按名称搜索或关闭弹窗时调用）。
func (b *SourceBrowser) Reset() {
	b.Cancel()
	*b = SourceBrowser{gen: b.gen + 1}
}

// Seed 写入首次按名称搜索继承下来的各数据源结果列表，供打开与切换数据源时直接读取。
func (b *SourceBrowser) Seed(query string, lists map[enums.SourceType][]vo.MetadataSearchListItem) {
	keyword := strings.TrimSpace(query)
	if keyword == "" || len(lists) == 0 {
		return
	}
	if b.cache == nil {
		b.cache = make(map[string][]vo.MetadataSearchListItem, len(lists))
	}
	for src, items := range lists {
		if src == "" || src == enums.Local {
			continue
		}
		b.cache[sourceCacheKey(src, keyword)] = dedupeSearchListItems(items)
	}
}

// Open 打开面板：只读取已继承/已缓存的列表，不自动发起网络请求。
func (b *SourceBrowser) Open(source enums.SourceType, query string) {
	b.Cancel()
	b.gen++
	b.source = source
	if strings.TrimSpace(b.query) == "" {
		b.query = strings.TrimSpace(query)
	}
	b.manualID = ""
	b.scroll.State.Y = 0
	b.syncFromCache()
}

func (b *SourceBrowser) syncFromCache() {
	if b.cache != nil {
		if cached, ok := b.cache[sourceCacheKey(b.source, b.query)]; ok {
			b.items = cached
			b.searched = true
			return
		}
	}
	b.items = nil
	b.searched = false
}

// Search 按当前选中的数据源与关键词发起一次列表搜索，并将结果写入会话缓存。
func (b *SourceBrowser) Search(c *ui.Context, e *env.Env) {
	keyword := strings.TrimSpace(b.query)
	if e == nil || e.Svc == nil || e.Svc.Game == nil || keyword == "" || b.source == "" || b.source == enums.Local {
		return
	}
	b.searchReq.Cancel()
	b.searching = true
	b.items = nil
	b.searched = false
	b.scroll.State.Y = 0

	svc, source, gen, ctx := e.Svc.Game, b.source, b.gen, b.searchReq.Start()
	e.Async(func() func() {
		items, err := svc.SearchMetadataListBySourceContext(ctx, source, keyword, sourceBrowserSearchLimit)
		return func() {
			if gen != b.gen || !b.searchReq.Finish(ctx) {
				return
			}
			b.searching = false
			if err != nil {
				log.Printf("source browser: search %s %q: %v", source, keyword, err)
				e.Toast(c, env.Error(locales.NativeBrowseSearchResultsToastSearchFailed()))
				return
			}
			deduped := dedupeSearchListItems(items)
			if b.cache == nil {
				b.cache = make(map[string][]vo.MetadataSearchListItem)
			}
			b.cache[sourceCacheKey(source, keyword)] = deduped
			b.searched = true
			b.items = deduped
		}
	})
}

func (b *SourceBrowser) cancelSearch() {
	if b.searchReq.Cancel() {
		b.searching = false
	}
}

func (b *SourceBrowser) cancelResolve() {
	if b.resolveReq.Cancel() {
		b.resolving = false
	}
}

func (b *SourceBrowser) switchSource(next enums.SourceType) {
	if next == b.source {
		return
	}
	b.cancelSearch()
	b.cancelResolve()
	b.source = next
	b.manualID = ""
	b.scroll.State.Y = 0
	b.syncFromCache()
}

func (b *SourceBrowser) findCachedFull(source enums.SourceType, id string) (vo.GameMetadataFromWebVO, bool) {
	id = strings.TrimSpace(id)
	for _, item := range b.items {
		if item.Source == source && strings.EqualFold(strings.TrimSpace(item.SourceID), id) && item.Full != nil {
			if item.Full.Game.Name != "" || item.Full.Game.SourceID != "" {
				return *item.Full, true
			}
		}
	}
	return vo.GameMetadataFromWebVO{}, false
}

func (b *SourceBrowser) resolve(c *ui.Context, e *env.Env, onResolved func(vo.GameMetadataFromWebVO)) {
	id := strings.TrimSpace(b.manualID)
	if e == nil || e.Svc == nil || e.Svc.Game == nil || id == "" || b.source == "" || b.source == enums.Local || b.resolving {
		return
	}
	if cached, ok := b.findCachedFull(b.source, id); ok {
		if onResolved != nil {
			onResolved(cached)
		}
		return
	}

	b.resolving = true
	svc, source, gen, ctx := e.Svc.Game, b.source, b.gen, b.resolveReq.Start()
	e.Async(func() func() {
		meta, err := svc.FetchMetadataFromWebContext(ctx, vo.MetadataRequest{Source: source, ID: id})
		return func() {
			if gen != b.gen || !b.resolveReq.Finish(ctx) {
				return
			}
			b.resolving = false
			if err != nil {
				log.Printf("source browser: fetch %s/%s: %v", source, id, err)
				e.Toast(c, env.Error(locales.AddGameModalToastFetchMetaByIdFailed()))
				return
			}
			if meta.Game.Name == "" && meta.Game.SourceID == "" {
				e.Toast(c, env.Error(locales.AddGameModalToastFetchMetaByIdFailed()))
				return
			}
			if onResolved != nil {
				onResolved(meta)
			}
		}
	})
}

func dedupeSearchListItems(items []vo.MetadataSearchListItem) []vo.MetadataSearchListItem {
	if len(items) <= 1 {
		return items
	}
	out := make([]vo.MetadataSearchListItem, 0, len(items))
	seen := make(map[string]struct{}, len(items))
	for _, item := range items {
		key := string(item.Source) + "\x00" + strings.ToLower(strings.TrimSpace(item.SourceID))
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		out = append(out, item)
	}
	return out
}

// View 构建单数据源浏览全部结果与手动 ID 查找面板。
func (b *SourceBrowser) View(c *ui.Context, t *theme.Theme, p SourceBrowserProps) {
	var cfg *appconf.AppConfig
	if p.Env != nil {
		cfg = p.Env.Config()
	}
	opts, source := EnabledSourceOptions(cfg, b.source)
	if source != b.source {
		b.source = source
		b.syncFromCache()
	}

	_, winH := c.Size()
	tableH := clampBrowseTableHeight(winH - t.TopOffset(p.TopOffset) - 340)
	busy := p.Disabled || b.resolving
	noSource := source == "" || source == enums.Local

	ui.Column(c.Key("source-browser")).Gap(16).Children(func() {
		// 顶部控制栏：数据源选择 + 关键词输入框 + 搜索按钮（回车亦可搜索）
		ui.Row(c.Key("controls")).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Box(c.Key("source-wrap")).Width(168).Shrink(0).Children(func() {
				better.Select(c, t, "source", better.SelectProps{
					Value:    string(source),
					Options:  opts,
					Disabled: busy,
					OnChange: func(v string) {
						b.switchSource(enums.SourceType(v))
					},
				})
			})
			ui.Box(c.Key("query-wrap")).Grow(1).Basis(0).MinWidth(0).Children(func() {
				in := better.Input(c, t, "query", &b.query, better.InputProps{
					Placeholder: locales.NativeBrowseSearchResultsPlaceholder(),
					Label:       locales.AddGameModalGameName(),
					Disabled:    busy,
				})
				if in.Submitted() && !busy && !noSource && strings.TrimSpace(b.query) != "" {
					b.Search(c, p.Env)
				}
			})
			searchBtn := better.ButtonProps{
				Variant:  better.ButtonPrimary,
				Icon:     "magnify",
				Label:    locales.CommonSearch(),
				Disabled: busy || noSource || strings.TrimSpace(b.query) == "",
				Loading:  b.searching,
				OnClick:  func() { b.Search(c, p.Env) },
			}
			if b.searching && b.searchReq.Active() {
				searchBtn.OnCancel = b.cancelSearch
				searchBtn.CancelLabel = locales.NativeClickToCancel()
			}
			better.Button(c, t, "search", searchBtn)
		})

		// 中间结果列表卡片（外层高度固定、内部滚动）
		b.resultsTable(c, t, tableH, p.Candidates, busy)

		// 下方游戏 ID 输入框：点击列表行自动填入，也支持直接手填/粘贴
		ui.Column(c.Key("id-section")).Gap(6).Children(func() {
			components.Text(c, locales.AddGameModalGameId(), theme.TextSM, theme.WeightMedium, t.TextStrong).NoWrap()
			better.Input(c, t, "manual-id", &b.manualID, better.InputProps{
				Placeholder: locales.AddGameModalGameIdPlaceholder(),
				Label:       locales.AddGameModalGameId(),
				Disabled:    busy,
			})
		})

		// 底部栏：左侧返回候选卡片页，右侧“加入候选”
		b.footer(c, t, p, noSource)
	})
}

func (b *SourceBrowser) resultsTable(c *ui.Context, t *theme.Theme, tableH float32, candidates []vo.GameMetadataFromWebVO, busy bool) {
	border := t.Pick(theme.Brand200, theme.Brand700)
	headerBg := t.Pick(theme.Brand100.Alpha(0.75), theme.Brand900.Alpha(0.55))
	bodyBg := t.Pick(theme.Brand50.Alpha(0.45), theme.Brand800.Alpha(0.35))
	muted := t.Pick(theme.Brand500, theme.Brand400)

	ui.Column(c.Key("table-card")).FillWidth().Height(tableH).Radius(10).Clip().Border(t.HL, border).Background(bodyBg).Children(func() {
		// 表头
		ui.Row(c.Key("header")).FillWidth().Shrink(0).Padding(10, 14).Gap(12).AlignItems(ui.Center).
			Background(headerBg).BorderWidth(0, 0, t.HL, 0).BorderColor(border).Children(func() {
			components.Text(c, locales.NativeBrowseSearchResultsColName(), theme.TextXS, theme.WeightSemibold, muted).Grow(5).Basis(0).MinWidth(0).SingleLine()
			components.Text(c, locales.GameEditReleaseDate(), theme.TextXS, theme.WeightSemibold, muted).Width(96).Shrink(0).SingleLine()
			components.Text(c, locales.AddGameModalDeveloper(), theme.TextXS, theme.WeightSemibold, muted).Grow(3).Basis(0).MinWidth(0).SingleLine()
			components.Text(c, "ID", theme.TextXS, theme.WeightSemibold, muted).Width(84).Shrink(0).SingleLine()
		})

		// 内容区：所有状态下占满 table-card 剩余高度，超出时内部滚动
		ui.Box(c.Key("body")).FillWidth().Grow(1).Basis(0).MinHeight(0).Children(func() {
			switch {
			case b.searching:
				ui.Column(c.Key("loading")).Fill().Center().Gap(10).Children(func() {
					components.Spinner(c, 24, t.Pick(theme.Brand500, theme.Brand400))
					components.Text(c, locales.CommonSearching(), theme.TextSM, theme.WeightNormal, muted)
				})
			case len(b.items) > 0:
				components.ScrollArea(c, t, "list-scroll", &b.scroll, func(w ui.Element) {
					w.Fill()
				}, func(sc ui.Element) {
					gutter := float32(0)
					if b.scroll.Overflowing() {
						gutter = t.Gutter()
					}
					sc.Children(func() {
						ui.Column(c).FillWidth().Padding(0, gutter, 0, 0).Children(func() {
							selectedID := strings.TrimSpace(b.manualID)
							for i, item := range b.items {
								inCand := hasCandidate(candidates, item.Source, item.SourceID)
								b.resultRow(c, t, item, i == len(b.items)-1, selectedID, inCand, busy)
							}
						})
					})
				})
			case b.searched:
				ui.Column(c.Key("empty")).Fill().Padding(24).Center().Gap(10).Children(func() {
					components.Icon(c, "database-search-outline", 32, muted)
					components.Text(c, locales.NativeBrowseSearchResultsEmpty(), theme.TextSM, theme.WeightNormal, muted).TextAlign(ui.Center)
				})
			default:
				ui.Column(c.Key("idle")).Fill().Padding(24).Center().Gap(10).Children(func() {
					components.Icon(c, "magnify", 32, muted)
					components.Text(c, locales.NativeBrowseSearchResultsIdle(), theme.TextSM, theme.WeightNormal, muted).TextAlign(ui.Center)
				})
			}
		})
	})
}

func (b *SourceBrowser) resultRow(c *ui.Context, t *theme.Theme, item vo.MetadataSearchListItem, last bool, selectedID string, inCandidates bool, busy bool) {
	selected := selectedID != "" && strings.EqualFold(selectedID, strings.TrimSpace(item.SourceID))
	rowKey := string(item.Source) + ":" + item.SourceID
	btn := ui.ButtonBase(c.Key(rowKey)).FillWidth().Padding(10, 14).Gap(12).AlignItems(ui.Center).Justify(ui.Start).
		FocusRing(false).Cursor(ui.CursorPointer).Label(item.Name)
	if !last {
		btn.BorderWidth(0, 0, t.HL, 0).BorderColor(t.Pick(theme.Brand200.Alpha(0.7), theme.Brand700.Alpha(0.7)))
	}
	switch {
	case selected:
		btn.Background(t.Pick(theme.Sky100.Alpha(0.9), theme.Sky900.Alpha(0.55)))
	case btn.Hovered() && !busy:
		btn.Background(t.Pick(theme.Brand100.Alpha(0.85), theme.Brand700.Alpha(0.55)))
	}
	btn.Transition(theme.ColorsTransition(120 * time.Millisecond))
	if busy {
		components.Disable(btn, 0.6)
	} else {
		btn.OnClick(func() {
			b.manualID = item.SourceID
		})
	}

	muted := t.Pick(theme.Brand500, theme.Brand400)
	titleColor := t.TextStrong
	if selected {
		titleColor = t.Pick(theme.Sky700, theme.Sky300)
	}
	release := item.ReleaseDate
	if release == "" {
		release = "-"
	}
	company := item.Company
	if company == "" {
		company = "-"
	}

	btn.Children(func() {
		if selected {
			ui.Box(c.Key("indicator")).Absolute().Top(0).Bottom(0).Left(0).Width(3).
				Background(t.Pick(theme.Sky500, theme.Sky400)).PassThrough()
		}
		ui.Column(c.Key("name")).Grow(5).Basis(0).MinWidth(0).Gap(2).Children(func() {
			ui.Row(c.Key("title-row")).Gap(6).AlignItems(ui.Center).MinWidth(0).Children(func() {
				components.Text(c, item.Name, theme.TextSM, theme.WeightMedium, titleColor).SingleLine().Shrink(1).MinWidth(0)
				if inCandidates {
					ui.Row(c.Key("in-cand")).Gap(3).Padding(1, 6).Radius(999).AlignItems(ui.Center).Shrink(0).
						Background(t.Pick(theme.Success100, theme.Success900.Alpha(0.5))).Children(func() {
						fg := t.Pick(theme.Success700, theme.Success300)
						components.Icon(c, "check", 12, fg)
						components.Text(c, locales.NativeBrowseSearchResultsInCandidates(), theme.TextXS, theme.WeightMedium, fg).NoWrap()
					})
				}
			})
			if item.SubName != "" {
				components.Text(c, item.SubName, theme.TextXS, theme.WeightNormal, muted).SingleLine()
			}
		})
		components.Text(c, release, theme.TextXS, theme.WeightNormal, muted).Width(96).Shrink(0).SingleLine()
		components.Text(c, company, theme.TextXS, theme.WeightNormal, muted).Grow(3).Basis(0).MinWidth(0).SingleLine()
		components.Text(c, item.SourceID, theme.TextXS, theme.WeightNormal, muted).Font(sourceBrowserMonoFont).Width(84).Shrink(0).SingleLine()
	})
}

func (b *SourceBrowser) footer(c *ui.Context, t *theme.Theme, p SourceBrowserProps, noSource bool) {
	hasID := strings.TrimSpace(b.manualID) != ""
	inCand := hasID && hasCandidate(p.Candidates, b.source, b.manualID)

	ui.Row(c.Key("footer")).Padding(14, 0, 0, 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).
		BorderWidth(t.HL, 0, 0, 0).BorderColor(t.Pick(theme.Brand200, theme.Brand700)).Children(func() {
		back := ui.ButtonBase(c.Key("back")).FocusRing(false).Label(locales.AddGameModalGoBack())
		fg := t.Pick(theme.Brand500, theme.Brand400)
		if p.Disabled {
			components.Disable(back, 0.6)
		} else {
			if back.Hovered() {
				fg = t.Pick(theme.Brand700, theme.Brand200)
			}
			back.OnClick(func() {
				b.Cancel()
				if p.OnBack != nil {
					p.OnBack()
				}
			})
		}
		back.Children(func() {
			components.Text(c, "←"+locales.AddGameModalGoBack(), theme.TextSM, theme.WeightNormal, fg).NoWrap()
		})

		btnIcon, btnLabel := "plus", locales.NativeBrowseSearchResultsAddToCandidates()
		if inCand {
			btnIcon, btnLabel = "check", locales.NativeBrowseSearchResultsInCandidates()
		}
		addProps := better.ButtonProps{
			Variant:  better.ButtonPrimary,
			Icon:     btnIcon,
			Label:    btnLabel,
			Disabled: !hasID || noSource || p.Disabled || inCand,
			Loading:  b.resolving,
			OnClick: func() {
				b.resolve(c, p.Env, func(meta vo.GameMetadataFromWebVO) {
					if p.OnAddCandidate != nil {
						p.OnAddCandidate(meta)
					}
				})
			},
		}
		if b.resolving && b.resolveReq.Active() {
			addProps.OnCancel = b.cancelResolve
			addProps.CancelLabel = locales.NativeClickToCancel()
		}
		better.Button(c, t, "add-candidate", addProps)
	})
}

func clampBrowseTableHeight(h float32) float32 {
	if h < 240 {
		return 240
	}
	if h > 380 {
		return 380
	}
	return h
}
