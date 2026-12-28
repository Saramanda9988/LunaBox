package edit

import (
	"log"
	"slices"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/components/importer"
	"lunabox/desktop/ui/components/panel"
	metadatapanel "lunabox/desktop/ui/components/panel/metadata"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

// deleteModal 是页面的删除确认（ConfirmModal type="danger"）。
func (e *editor) deleteModal(c *ui.Context) {
	components.ConfirmModal(c, e.t, "delete-game", components.ConfirmProps{
		Open:        &e.s.deleteOpen,
		Title:       locales.GameDeleteGame(),
		Message:     locales.GameDeleteConfirmMsg(e.g.Name),
		ConfirmText: locales.GameConfirmDelete(),
		Danger:      true,
		TopOffset:   panel.TopOffset,
		OnConfirm:   func() { e.deleteGame(c) },
	})
}

// fieldSelectModal 对应 MetadataFieldSelectModal（单个游戏）：标题“选择要更新的字段”，确认“开始更新”，
// 按勾选的字段从默认来源更新（handleUpdateFromRemote）。
func (e *editor) fieldSelectModal(c *ui.Context) {
	s := e.s
	better.MetadataFieldSelectModal(c, e.t, "metadata-fields", better.MetadataFieldSelectProps{
		FieldNotes:  metadatapanel.GameRefreshNotes(e.config(), e.defaultSourceType(), s.sourceIDs),
		StrategyOn:  e.config() != nil && e.config().MetadataRefreshUseStrategy,
		OnStrategy:  func() { s.strategy.OpenFor(e.p.Env.Config(), metadatapanel.FocusRefresh) },
		TagsReplace: e.config() != nil && e.config().ReplaceTagsOnMetadataUpdate,
		OnTagSettings: func() {
			s.fieldsOpen = false
			e.p.Env.Router.Push(env.SettingsPath("metadata", metadatapanel.FocusTags))
		},
		Open:        s.fieldsOpen,
		Title:       locales.MetadataUpdateFieldsModalSingleTitle(),
		Description: locales.MetadataUpdateFieldsModalSingleDescription(),
		ConfirmText: locales.MetadataUpdateFieldsModalUpdate(),
		Fields:      &s.fields,
		Submitting:  s.updating,
		TopOffset:   panel.TopOffset,
		OnClose:     func() { s.fieldsOpen = false },
		OnConfirm:   func(fields []enums.MetadataUpdateField) { e.updateFromRemote(c, fields) },
	})
}

// loadSourceIDs 在后台查出游戏在各来源可用的元数据 ID（含内置 ID 对照表查到的），弹窗据此标出没有 ID 的来源。
func (e *editor) loadSourceIDs() {
	s, svc, g := e.s, e.p.Env.Svc, e.g
	s.sourceIDs = nil
	e.p.Env.Async(func() func() {
		ids := svc.Game.ResolveMetadataSourceIDs(g)
		if ids == nil {
			ids = map[enums.SourceType]string{}
		}
		return func() {
			if s.gameID == g.ID {
				s.sourceIDs = ids
			}
		}
	})
}

// defaultSourceType 是游戏的默认来源。
func (e *editor) defaultSourceType() enums.SourceType {
	src, _ := defaultSource(&e.g)
	return src
}

// config 是当前配置；没有环境（测试）时为 nil。
func (e *editor) config() *appconf.AppConfig {
	if e.p.Env == nil {
		return nil
	}
	return e.p.Env.Config()
}

// strategyModal 是从更新字段弹窗与重新搜索的结果弹窗打开的高级组合策略弹窗，画在它们之上；保存后立即写进配置。
func (e *editor) strategyModal(c *ui.Context) {
	cfg := e.p.Env.Config()
	e.s.strategy.View(c, e.t, metadatapanel.StrategyModalProps{
		Enabled: metadatapanel.EnabledSources(cfg), TopOffset: panel.TopOffset,
		OnSave: func(apply func(cfg *appconf.AppConfig)) {
			if err := e.p.Env.PatchConfig(apply); err != nil {
				log.Printf("edit: save metadata strategy: %v", err)
			}
		},
	})
}

// searchModal 对应 MetadataSourceSearchModal：max-w-2xl rounded-xl bg-white p-6 shadow-2xl dark:bg-brand-800，
// text-4xl 的标题与关闭按钮，下面是 MetadataSearchResultsStep 或单源浏览全部结果面板。应用结果时（isApplying）按钮都禁用。
func (e *editor) searchModal(c *ui.Context) {
	t, s := e.t, e.s
	closeModal := func() {
		s.browser.Cancel()
		s.browseOpen = false
		s.searchOpen = false
		s.resultsUI.Reset()
	}
	width := float32(672)
	if s.browseOpen {
		width = importer.BrowseModalWidth
	}
	components.Modal(c, t, "metadata-search", components.ModalProps{Open: s.searchOpen, TopOffset: panel.TopOffset, MaxWidth: width},
		func(pnl ui.Element) {
			pnl.Radius(12).Padding(24).Background(t.PanelBg).Shadow(0, 25, 50, -12, ui.RGBA(0, 0, 0, 0.25)).Children(func() {
				// mb-2 flex items-center justify-between gap-4
				mb := float32(8)
				if s.browseOpen {
					mb = 16
				}
				ui.Row(c).Margin(0, 0, mb, 0).Gap(16).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
					components.Text(c, locales.GameEditMetadataSearchTitle(), theme.Text4XL, theme.WeightBold, t.TextStrong)
					// i-mdi-close rounded-lg p-1 text-2xl：按钮本身就是图标，悬停只变色。
					btn := ui.ButtonBase(c.Key("close")).Size(32, 32).Center().Shrink(0).FocusRing(false).Label(locales.CommonCancel())
					color := t.Pick(theme.Brand500, theme.Brand400)
					if s.applying {
						components.Disable(btn, 0.6)
					} else if btn.Hovered() {
						color = t.Pick(theme.Brand700, theme.Brand200)
					}
					btn.OnClick(closeModal).Children(func() { components.Icon(c, "close", 32, color) })
				})
				if s.browseOpen {
					e.browseSearchStep(c)
				} else {
					e.searchResultsStep(c, closeModal)
				}
			})
		})
}

func (e *editor) openBrowseSearch(c *ui.Context) {
	s := e.s
	preferred := importer.PreferredBrowseSource(e.config(), s.results, s.browser.Source())
	s.browseOpen = true
	s.browser.Open(c, e.p.Env, preferred, e.g.Name)
}

func (e *editor) browseSearchStep(c *ui.Context) {
	t, s := e.t, e.s
	var onCancelDirect func()
	if s.applying && s.apply.Active() {
		onCancelDirect = s.cancelApply
	}
	s.browser.View(c, t, importer.SourceBrowserProps{
		Env:            e.p.Env,
		Disabled:       s.applying,
		DirectBusy:     s.applying,
		OnCancelDirect: onCancelDirect,
		DirectLabel:    locales.NativeBrowseSearchResultsDirectApply(),
		DirectIcon:     "check",
		TopOffset:      panel.TopOffset,
		OnBack: func() {
			s.browseOpen = false
		},
		OnAddCandidate: func(meta vo.GameMetadataFromWebVO) {
			s.results = importer.UpsertMetadataCandidate(s.results, meta)
			s.leadBase = ""
			s.resultsUI.Reset()
			s.browseOpen = false
			e.toast(c, env.Success(locales.NativeBrowseSearchResultsToastAddedCandidate()))
		},
		OnDirectApply: func(meta vo.GameMetadataFromWebVO) {
			e.applySearchResult(c, meta, []vo.GameMetadataFromWebVO{meta}, false)
		},
	})
}

// searchResultsStep 是 MetadataSearchResultsStep（importer.SearchResults）：没有结果时 min-h-64 的空状态，
// 底部 border-t pt-4 的“← 返回”。“更新元数据”时（原版没有）：刮削时使用组合策略的话最前面是组合结果
// （默认基底是策略里指定字段最多的来源，一样多时依次优先游戏的默认来源、必选数据源），底部右边有打开高级组合策略的按钮。
func (e *editor) searchResultsStep(c *ui.Context, closeModal func()) {
	t, s := e.t, e.s
	update := s.searchMode == searchUpdateMetadata
	var lead *importer.LeadResult
	if cfg := e.config(); update && cfg != nil {
		lead = importer.StrategyLead(cfg, s.results, &s.leadBase, []enums.SourceType{e.defaultSourceType(), cfg.Strategy().Base},
			func(composed vo.GameMetadataFromWebVO) { e.selectSearchResult(c, composed, true) })
	}
	s.resultsUI.View(c, t, importer.SearchResultsProps{
		Results:  s.results,
		Covers:   e.p.Env.Covers,
		Disabled: s.applying,
		Lead:     lead,
		OnSelect: func(item vo.GameMetadataFromWebVO) { e.selectSearchResult(c, item, false) },
		OnRemove: func(i int) { s.results = slices.Delete(slices.Clone(s.results), i, i+1) },
		Empty: func() {
			// flex min-h-64 flex-col items-center justify-center gap-3 text-brand-500 dark:text-brand-400
			color := t.Pick(theme.Brand500, theme.Brand400)
			ui.Column(c.Key("empty")).MinHeight(256).Center().Gap(12).Children(func() {
				components.Icon(c, "database-search-outline", 36, color)
				components.Text(c, locales.GameEditMetadataSearchEmpty(), theme.TextSM, theme.WeightNormal, color)
			})
		},
		Footer: func() {
			// flex items-center justify-between border-t border-brand-200 pt-4 dark:border-brand-700；
			// 应用结果时从远端更新（“更新元数据”）进行中，右边是“取消”。
			ui.Row(c.Key("footer")).Padding(16, 0, 0, 0).AlignItems(ui.Center).Justify(ui.SpaceBetween).
				BorderWidth(t.HL, 0, 0, 0).BorderColor(t.Divider).Children(func() {
				back := ui.ButtonBase(c.Key("back")).FocusRing(false).Label(locales.AddGameModalGoBack())
				color := t.Pick(theme.Brand500, theme.Brand400)
				if s.applying {
					components.Disable(back, 0.6)
				} else if back.Hovered() {
					color = t.Pick(theme.Brand700, theme.Brand200)
				}
				back.OnClick(closeModal).Children(func() {
					components.Text(c, "←"+locales.AddGameModalGoBack(), theme.TextSM, theme.WeightNormal, color).NoWrap()
				})
				if s.applying && s.apply.Active() {
					cancel := ui.ButtonBase(c.Key("cancel-apply")).FocusRing(false).Label(locales.CommonCancel())
					color := t.Pick(theme.Error600, theme.Error400)
					if cancel.Hovered() {
						color = t.Pick(theme.Error700, theme.Error300)
					}
					cancel.OnClick(s.cancelApply).Children(func() {
						components.Text(c, locales.CommonCancel(), theme.TextSM, theme.WeightNormal, color).NoWrap()
					})
				} else {
					ui.Row(c.Key("footer-actions")).Gap(12).AlignItems(ui.Center).Children(func() {
						if update && e.config() != nil {
							better.Button(c, t, "strategy", better.ButtonProps{
								Variant: better.ButtonGhost, Size: better.ButtonSM, Icon: "layers-triple-outline",
								Label: metadatapanel.StrategyButtonLabel(e.config().Strategy().Enabled), Disabled: s.applying,
							}).Label(locales.NativeMetadataStrategySettingsLabel()).OnClick(func() { s.strategy.OpenFor(e.config(), metadatapanel.FocusScrape) })
						}
						browse := ui.ButtonBase(c.Key("browse-all")).FocusRing(false).Label(locales.NativeBrowseAllSearchResults())
						fg := t.Pick(theme.Neutral600, theme.Neutral400)
						if s.applying {
							components.Disable(browse, 0.6)
						} else {
							if browse.Hovered() {
								fg = t.Pick(theme.Neutral800, theme.Neutral300)
							}
							browse.OnClick(func() { e.openBrowseSearch(c) })
						}
						browse.Children(func() {
							components.Text(c, locales.NativeBrowseAllSearchResults(), theme.TextSM, theme.WeightNormal, fg).NoWrap()
						})
					})
				}
			})
		},
	})
}
