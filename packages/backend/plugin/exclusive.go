package plugin

import (
	"fmt"
	"slices"
)

// ExclusiveCategory 是插件在 plugin.json 的 exclusive 里声明的独占类别：同一类别的插件同时只能启用一个，
// 启用其中一个时宿主自动停用同类别里已启用的其他插件。
//
// theme 表示完整主题（重新配色整个宿主）；其余类别以宿主路由命名，表示插件会改写该页面的大部分内容。
// 只微调几项颜色、注册字体或装饰的插件不必声明 theme，可以和完整主题叠加。
type ExclusiveCategory string

const (
	ExclusiveTheme      ExclusiveCategory = "theme"      // 完整主题
	ExclusiveHome       ExclusiveCategory = "home"       // 首页 /
	ExclusiveLibrary    ExclusiveCategory = "library"    // 游戏库 /library
	ExclusiveStats      ExclusiveCategory = "stats"      // 统计 /stats
	ExclusiveCategories ExclusiveCategory = "categories" // 收藏 /categories 与 /categories/{id}
	ExclusiveDownloads  ExclusiveCategory = "downloads"  // 下载 /downloads
	ExclusiveSettings   ExclusiveCategory = "settings"   // 设置 /settings
	ExclusiveGame       ExclusiveCategory = "game"       // 游戏详情页 /game/{id}
)

// AllExclusiveCategories 是全部合法的独占类别，顺序即界面上的展示顺序。
var AllExclusiveCategories = []ExclusiveCategory{
	ExclusiveTheme, ExclusiveHome, ExclusiveLibrary, ExclusiveStats,
	ExclusiveCategories, ExclusiveDownloads, ExclusiveSettings, ExclusiveGame,
}

// slotRequiredExclusive 列出会接管页面大部分内容的插槽：注册它们的插件必须在 exclusive 里声明对应的路由类别。
var slotRequiredExclusive = map[string]ExclusiveCategory{
	SlotPageHome:       ExclusiveHome,
	SlotPageLibrary:    ExclusiveLibrary,
	SlotPageStats:      ExclusiveStats,
	SlotPageCategories: ExclusiveCategories,
	SlotPageCategory:   ExclusiveCategories,
	SlotPageDownloads:  ExclusiveDownloads,
	SlotPageSettings:   ExclusiveSettings,
	SlotPageGame:       ExclusiveGame,
	SlotGameDetailHero: ExclusiveGame,
}

// validateExclusive 检查 exclusive 里的类别都合法且不重复。
func validateExclusive(list []ExclusiveCategory) error {
	seen := make(map[ExclusiveCategory]bool, len(list))
	for _, c := range list {
		if !slices.Contains(AllExclusiveCategories, c) {
			return fmt.Errorf("无效的 exclusive 类别 %q（可选值：%v）", c, AllExclusiveCategories)
		}
		if seen[c] {
			return fmt.Errorf("exclusive 类别 %q 重复", c)
		}
		seen[c] = true
	}
	return nil
}

// HasExclusive 报告清单是否声明了独占类别 c。
func (m Manifest) HasExclusive(c ExclusiveCategory) bool {
	return slices.Contains(m.Exclusive, c)
}

// sharesExclusive 报告两份清单是否声明了相同的独占类别。
func (m Manifest) sharesExclusive(other Manifest) bool {
	for _, c := range m.Exclusive {
		if other.HasExclusive(c) {
			return true
		}
	}
	return false
}

// requireSlotExclusive 在插件注册接管页面的插槽却没有声明对应类别时返回错误。
func (m Manifest) requireSlotExclusive(slotName string) error {
	need, ok := slotRequiredExclusive[slotName]
	if !ok || m.HasExclusive(need) {
		return nil
	}
	return fmt.Errorf("插槽 %s 会接管页面的大部分内容，plugin.json 需要在 exclusive 里声明 %q（同类插件同时只能启用一个）", slotName, need)
}

// resolveExclusiveLocked 按执行顺序处理同类插件同时启用的情况（旧配置、新加的开发目录默认启用）：
// 每个类别保留顺序最靠前的已启用插件，停用其余的。返回被停用插件的 ID。调用方持有 m.mu 写锁。
func (m *Manager) resolveExclusiveLocked() []string {
	var kept []*managedPlugin
	var losers []string
	for _, id := range m.order {
		mp := m.plugins[id]
		if mp == nil || !mp.enabled || len(mp.manifest.Exclusive) == 0 {
			continue
		}
		if slices.ContainsFunc(kept, func(k *managedPlugin) bool { return k.manifest.sharesExclusive(mp.manifest) }) {
			mp.enabled = false
			if mp.runtime == nil && mp.status != StatusError {
				mp.status = StatusDisabled
			}
			losers = append(losers, id)
			continue
		}
		kept = append(kept, mp)
	}
	return losers
}
