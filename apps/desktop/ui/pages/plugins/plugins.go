// Package plugins 是独立的插件管理页面（路由 /plugins 与 /plugins/{id}），位于侧边栏「收藏」下方（见 docs/plugin-system.md §11）。
package plugins

import (
	"context"
	"slices"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/pluginui"
)

const (
	tabMine             = "installed"
	tabMarket           = "market"
	minePath            = env.PathPlugins + "?tab=" + tabMine
	marketPath          = env.PathPlugins + "?tab=" + tabMarket
	pluginAgentSetupURL = "https://box.lunarain.top/integration/agent-setup/"
)

// Page 是插件列表与插件详情页的状态。
type Page struct {
	env     *env.Env
	plugins *pluginui.Manager

	scroll       components.ScrollBar
	detailScroll components.ScrollBar

	tab          string
	ctx          context.Context
	cancel       context.CancelFunc
	list         []plugin.PluginInfo
	byID         map[string]plugin.PluginInfo
	sections     map[string][]plugin.SlotRegistration
	listSeq      uint64
	listLoading  bool
	market         marketState
	marketDetail   *marketDetailState
	marketPlatform func() plugin.MarketPlatform
	busy           bool

	// zip 安装确认弹窗
	installPreview []plugin.ZipInstallPreview
	installing     bool

	// 卸载确认弹窗
	uninstallTarget     *plugin.PluginInfo
	deleteData          bool
	uninstallBackToList bool

	// 开发自己的插件指引弹窗
	developGuideOpen bool
}

// New 创建插件管理页。
func New(e *env.Env) *Page {
	return &Page{env: e}
}

func (p *Page) currentPlatform() plugin.MarketPlatform {
	if p.marketPlatform != nil {
		return p.marketPlatform()
	}
	return plugin.CurrentMarketPlatform()
}

// SetPluginUI 注入插件界面渲染器（用于详情页渲染插件设置表单/插槽与图标异步解码）。
func (p *Page) SetPluginUI(mgr *pluginui.Manager) {
	p.plugins = mgr
}

// Leave 取消查询，避免旧页面的结果覆盖新页面。
func (p *Page) Leave() {
	if p.cancel != nil {
		p.cancel()
	}
	p.ctx, p.cancel = nil, nil
	p.listLoading = false
	p.installPreview, p.uninstallTarget = nil, nil
	p.developGuideOpen = false
	p.market.request++
	p.market.resolving = ""
	p.market.checking = false
}

func (p *Page) enter() {
	p.Leave()
	p.ctx, p.cancel = context.WithCancel(context.Background())
	p.Refresh()
}

// Refresh 由插件状态通知触发。List 需要检查本地图标文件。
func (p *Page) Refresh() {
	if p.ctx == nil || p.env.Svc == nil || p.env.Svc.Plugin == nil {
		return
	}
	p.listSeq++
	p.listLoading = true
	ctx, seq, svc := p.ctx, p.listSeq, p.env.Svc.Plugin
	p.env.Async(func() func() {
		list := svc.List()
		index := make(map[string]plugin.PluginInfo, len(list))
		for _, info := range list {
			index[info.ID] = info
		}
		sections := make(map[string][]plugin.SlotRegistration)
		for _, slot := range svc.Slots(plugin.SlotSettingsSection) {
			sections[slot.PluginID] = append(sections[slot.PluginID], slot)
		}
		return func() {
			if ctx.Err() == nil && seq == p.listSeq {
				p.listLoading = false
				p.list, p.byID, p.sections = list, index, sections
			}
		}
	})
}

func (p *Page) Open() {
	p.enter()
	returning := p.marketDetail != nil && p.market.result != nil
	p.marketDetail = nil
	p.tab = tabMine
	if r := p.env.Router; r != nil && r.Query("tab") == tabMarket {
		p.tab = tabMarket
	}
	if !returning || p.tab == tabMine {
		p.scroll = components.ScrollBar{}
	}
	if p.env.Svc == nil || p.env.Svc.Plugin == nil {
		return
	}
	if p.tab == tabMarket && !returning {
		p.loadCategories()
		p.loadMarket(max(1, p.market.page))
	}
	p.checkUpdates(nil)
}

func (p *Page) OpenDetail(_ string) {
	p.marketDetail = nil
	p.enter()
	p.detailScroll = components.ScrollBar{}
}

// DetailTitle 返回插件详情页的窗口标题。
func (p *Page) DetailTitle(id string) string {
	if info, ok := p.byID[id]; ok && info.Name != "" {
		return info.Name
	}
	return locales.NativeSideBarPlugins()
}

func (p *Page) findPlugin(id string) ([]plugin.PluginInfo, int, plugin.PluginInfo, bool) {
	if p.env == nil || p.env.Svc == nil || p.env.Svc.Plugin == nil {
		return nil, -1, plugin.PluginInfo{}, false
	}
	list := p.list
	for i, info := range list {
		if info.ID == id {
			return list, i, info, true
		}
	}
	return list, -1, plugin.PluginInfo{}, false
}

func extractIDs(list []plugin.PluginInfo) []string {
	ids := make([]string, len(list))
	for i, it := range list {
		ids[i] = it.ID
	}
	return slices.Clone(ids)
}
