package importer

import (
	"regexp"
	"slices"
	"strings"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

func remember(e *env.Env, path, q string, results []vo.GameMetadataFromWebVO) {
	if e == nil || path == "" || len(results) == 0 {
		return
	}
	const limit = 128
	e.RecentCandidates = slices.DeleteFunc(e.RecentCandidates, func(x env.CandidateSet) bool { return x.Path == path })
	if len(e.RecentCandidates) >= limit {
		e.RecentCandidates = slices.Delete(e.RecentCandidates, 0, 1)
	}
	e.RecentCandidates = append(e.RecentCandidates, env.CandidateSet{Path: path, Query: q, Results: slices.Clone(results)})
}

type Rematch struct {
	game        models.Game
	query, last string
	titles      []string
	hints       env.Request
	results     []vo.GameMetadataFromWebVO
	selected    *vo.GameMetadataFromWebVO
	cards       SearchResults
	search      env.Request
	saving      bool
}

func (m *Rematch) Open(e *env.Env, g models.Game) {
	if m.saving || g.MetadataLocked {
		return
	}
	m.search.Cancel()
	m.hints.Cancel()
	*m = Rematch{game: g, query: g.Name}
	if g.Path != "" && e.Svc != nil && e.Svc.Game != nil {
		ctx := m.hints.Start()
		e.Async(func() func() {
			titles := e.Svc.Game.LocalSearchTitles(g.Path)
			return func() {
				if m.hints.Finish(ctx) {
					m.titles = titles
				}
			}
		})
	}
	for _, recent := range e.RecentCandidates {
		if recent.Path == g.Path && g.Path != "" {
			m.query = strings.TrimSpace(recent.Query)
			if m.query == "" {
				m.query = g.Name
			}
			m.last, m.results = m.query, recent.Results
			break
		}
	}
}

var vnReference = regexp.MustCompile(`(?i)^(?:https?://vndb[.]org/)?(v[0-9]+)/?$`)

func (m *Rematch) find(c *ui.Context, e *env.Env) {
	q := strings.TrimSpace(m.query)
	if q == "" || m.saving {
		return
	}
	m.selected = nil
	path := m.game.Path
	ctx := m.search.Start()
	e.Async(func() func() {
		var results []vo.GameMetadataFromWebVO
		var err error
		if id := vnReference.FindStringSubmatch(q); id != nil {
			var item vo.GameMetadataFromWebVO
			item, err = e.Svc.Game.FetchMetadataFromWebContext(ctx, vo.MetadataRequest{Source: enums.VNDB, ID: strings.ToLower(id[1])})
			if err == nil {
				results = []vo.GameMetadataFromWebVO{item}
			}
		} else {
			results, err = e.Svc.Game.FetchMetadataByNameContext(ctx, q, path)
		}
		return func() {
			if !m.search.Finish(ctx) {
				return
			}
			if err != nil {
				e.Toast(c, env.Error(locales.GameEditMetadataSearchFailed(err.Error())))
				return
			}
			m.results, m.last = results, q
			m.cards.Reset()
			remember(e, m.game.Path, q, results)
		}
	})
}

func (m *Rematch) save(c *ui.Context, e *env.Env, reload func()) {
	if m.saving || m.selected == nil || m.search.Active() {
		return
	}
	g, item := m.game, *m.selected
	m.saving = true
	e.Async(func() func() {
		err := e.Svc.Game.RematchGame(g.ID, item)
		return func() {
			m.saving = false
			if err != nil {
				e.Toast(c, env.Error(locales.GameEditMetadataSearchApplyFailed(err.Error())))
				return
			}
			if e.Covers != nil {
				e.Covers.Forget(&g)
			}
			*m = Rematch{}
			reload()
			e.Toast(c, env.Success(locales.GameEditMetadataSearchApplySuccess()))
		}
	})
}

func (m *Rematch) View(c *ui.Context, t *theme.Theme, e *env.Env, reload func()) {
	components.Modal(c, t, "rematch", components.ModalProps{Open: m.game.ID != "", TopOffset: env.TopbarHeight, MaxWidth: 720}, func(p ui.Element) {
		p.Radius(12).Padding(22).Gap(12).Background(t.PanelBg).Children(func() {
			ui.Row(c).AlignItems(ui.Center).Justify(ui.SpaceBetween).Children(func() {
				components.Text(c, locales.LibraryRematch(), theme.TextXL, theme.WeightBold, t.TextStrong)
				if !m.saving {
					linkButton(c, t, "cancel", locales.CommonCancel(), false, func() { m.search.Cancel(); m.hints.Cancel(); *m = Rematch{} })
				}
			})
			components.Text(c, m.game.Name+"   "+m.game.Company+"   "+string(m.game.SourceType)+" "+m.game.SourceID, theme.TextSM, theme.WeightNormal, t.TextMuted).SingleLine()
			ui.Row(c).Gap(10).Children(func() {
				field(c, t, "keyword", &m.query, locales.AddGameModalGameName(), locales.AddGameModalGameName()).Grow(1).Basis(0).MinWidth(0)
				label := locales.CommonSearch()
				if m.search.Active() {
					label = locales.CommonSearching()
				}
				primary(c, t, "search", label, m.saving || m.search.Active() || strings.TrimSpace(m.query) == "", func() { m.find(c, e) })
			})
			if len(m.titles) > 0 && !m.saving && !m.search.Active() {
				ui.ScrollHorizontal(c.Key("suggestions")).FillWidth().Height(26).Scrollbars(false).Children(func() {
					ui.Row(c).Gap(14).Children(func() {
						for _, title := range m.titles {
							if !strings.EqualFold(title, m.query) {
								linkButton(c, t, "hint-"+title, title, true, func() { m.query = title; m.selected = nil; m.find(c, e) })
							}
						}
					})
				})
			}
			if m.last == "" || strings.TrimSpace(m.query) != m.last {
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					components.Text(c, locales.LibraryRematchHint(), theme.TextXS, theme.WeightNormal, t.TextMuted)

				})
				return
			}
			if len(m.results) == 0 {
				components.Text(c, locales.GameEditMetadataSearchEmpty(), theme.TextSM, theme.WeightNormal, t.TextMuted)
				return
			}
			m.cards.View(c, t, SearchResultsProps{Results: m.results, Covers: e.Covers, Disabled: m.saving || m.search.Active(), OnSelect: func(item vo.GameMetadataFromWebVO) { m.selected = &item }})
			if m.selected != nil {
				x := m.selected
				ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
					components.Text(c, x.Game.Name+"   "+x.Game.Company+"   "+string(x.Source)+" "+x.Game.SourceID, theme.TextSM, theme.WeightBold, t.TextStrong).Grow(1).Basis(0).MinWidth(0).SingleLine()
					primary(c, t, "confirm", locales.CommonConfirm(), m.saving, func() { m.save(c, e, reload) })
				})
			}
		})
	})
}
