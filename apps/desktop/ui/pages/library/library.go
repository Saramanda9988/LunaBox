// Package library 是游戏库页面，对应原版 routes/library.tsx。FilterBar（含 TagFilterMenu、GameFilterPresetMenu）
// 在 components/bar。页面状态在 Page 里，路由切走再回来时保持不变。
package library

import (
	"strings"

	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/bar"
	"lunabox/desktop/ui/components/grid"
	"lunabox/desktop/ui/components/importer"
	"lunabox/desktop/ui/env"
)

// Page 是游戏库页面的状态。
type Page struct {
	env *env.Env

	filters bar.Filters
	pages   *grid.Pages

	// 界面
	scroll        components.ScrollBar
	addMenuOpen   bool
	selected      map[string]bool
	drag          grid.DragSelection // 批量模式下按住右键拖过卡片选择（useDragSelection）
	randomLoading bool
	grid          grid.Geometry
	batch         batchState
	missing       missingPaths // 批量模式下“检查失效路径”后只显示扫描结果

	// 添加与导入游戏的弹窗（AddGameModal、BatchImportModal、GameImportModal）
	addGame     *importer.AddGame
	batchImport *importer.BatchImport
	gameImport  *importer.GameImport
}

// New 创建页面并按配置初始化“封面展示排序字段”。数据在 Reload 时加载。
func New(e *env.Env) *Page {
	l := &Page{
		env: e,
		filters: bar.Filters{
			SortBy:             string(enums.GameListSortByCreatedAt),
			SortOrder:          enums.SortOrderDesc,
			SecondarySortOrder: enums.SortOrderAsc,
		},
		pages:       grid.NewPages(e),
		selected:    map[string]bool{},
		addGame:     importer.NewAddGame(e),
		batchImport: importer.NewBatchImport(e),
		gameImport:  importer.NewGameImport(e),
	}
	if cfg := e.Config(); cfg != nil {
		l.filters.ShowSortField = cfg.ShowSortFieldOnCover
	}
	l.filters.Restore(e.Storage, "library", bar.GameSortOptions())
	return l
}

// blurNSFW 对应 config.blur_nsfw_game_covers !== false：每帧从生效配置读取，设置页修改后立即生效。
func (l *Page) blurNSFW() bool {
	cfg := l.env.Config()
	return cfg == nil || cfg.BlurNSFWGameCovers
}

// showInstallStatus 对应 config.show_game_install_status：每帧从生效配置读取，设置页修改后立即生效。
func (l *Page) showInstallStatus() bool {
	cfg := l.env.Config()
	return cfg == nil || cfg.ShowGameInstallStatus
}

// landscape 对应 config.game_card_layout === "landscape"：每帧从生效配置读取，设置页修改后立即生效。
func (l *Page) landscape() bool {
	cfg := l.env.Config()
	return cfg != nil && cfg.GameCardLayout == "landscape"
}

// Scroll 是页面的滚动状态（压测用）。
func (l *Page) Scroll() *components.ScrollBar { return &l.scroll }

// Loading 报告第一页是否还在加载。
func (l *Page) Loading() bool { return l.pages.Loading }

// Stats 返回总数与已加载条数（HUD 用）。
func (l *Page) Stats() (total, loaded int) { return l.pages.Total, len(l.pages.Games) }

// SetDebugState 让截图直接进入某个界面状态：drawer、addmenu、batch，以及添加与导入游戏的弹窗
// addgame、batchimport、import:<来源>（potatovn、playnite、yukihub、vnite、reinamanager、steam）。
func (l *Page) SetDebugState(state string) {
	switch state {
	case "drawer":
		l.filters.DrawerOpen = true
	case "addmenu":
		l.addMenuOpen = true
	case "batch":
		l.filters.Batch = true
	case "addgame":
		l.addGame.Open()
	case "batchimport":
		l.batchImport.Open()
	}
	if src, ok := strings.CutPrefix(state, "import:"); ok {
		l.gameImport.Open(importer.Source(src))
	}
}

// Reload 在查询条件变化后重新请求第一页；旧数据保留到新结果返回（期间显示“加载中”）。
func (l *Page) Reload() {
	req := l.filters.GameListRequest()
	req.IDs = l.missing.ids
	l.pages.Reload(l.filters.Key()+l.missing.listKey(), func(offset, limit int) ([]models.Game, int, error) {
		r := req
		r.Offset, r.Limit = offset, limit
		resp, err := l.env.Backend.GetGames(r)
		return resp.Games, resp.Total, err
	})
	l.filters.LoadPresets(l.env)
}

func (l *Page) toggleSelected(id string) {
	if l.selected[id] {
		delete(l.selected, id)
	} else {
		l.selected[id] = true
	}
}

// setSelected 对应 setGameSelection：拖动选择把经过的游戏设成同一个状态。
func (l *Page) setSelected(id string, selected bool) {
	if selected {
		l.selected[id] = true
	} else {
		delete(l.selected, id)
	}
}

// SearchFor 对应以 search.searchQuery 进入游戏库：按名称搜索（详情页点击开发商）。
func (l *Page) SearchFor(query string) {
	l.filters.SearchFor(query)
	l.Reload()
}

// FilterByTag 对应以 search.tagFilter 进入游戏库：只按这个标签筛选（详情页点击标签）。
func (l *Page) FilterByTag(tag string) {
	l.filters.FilterByTag(tag)
	l.Reload()
}
