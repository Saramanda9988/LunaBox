package plugin

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"lunabox/backend/appconf"
	"lunabox/backend/applog"
	"lunabox/backend/common/hooks"
)

// StartAsync 在后台发现并加载所有已启用的插件（不阻塞首帧），加载完毕后触发 app/ready 钩子。
func (m *Manager) StartAsync() {
	ctx, cancel := context.WithCancel(m.ctx)
	m.market.cancel = cancel
	go func() {
		m.Discover()
		m.loadEnabledPlugins()
		m.started.Store(true)
		m.ui.notifyChange() // 让界面在插件加载完后重新读取主题覆盖与 Started
		m.hooks.Emit(hooks.EventAppReady, nil)
		m.notifyDevDirs()
		m.watchRevocations(ctx)
	}()
}

// Started 报告启动时启用的插件是否已全部加载：之前读到的主题覆盖等注册还不完整。
func (m *Manager) Started() bool { return m.started.Load() }

// Discover 扫描 <DataDir>/plugins/* 与 AppConfig.PluginDevPaths 中的插件。
func (m *Manager) Discover() {
	type found struct {
		dir   string
		isDev bool
	}
	var candidates []found

	if pluginsDir := m.PluginsDir(); pluginsDir != "" {
		if entries, err := os.ReadDir(pluginsDir); err == nil {
			for _, e := range entries {
				if e.IsDir() {
					candidates = append(candidates, found{dir: filepath.Join(pluginsDir, e.Name()), isDev: false})
				}
			}
		}
	}
	if m.deps.Config != nil {
		for _, devPath := range m.deps.Config.PluginDevPaths {
			p := strings.TrimSpace(devPath)
			if p != "" {
				candidates = append(candidates, found{dir: p, isDev: true})
			}
		}
	}

	cfgEntries := map[string]appconf.PluginEntry{}
	cfgOrder := map[string]int{}
	if m.deps.Config != nil {
		for i, entry := range m.deps.Config.Plugins {
			id := strings.ToLower(strings.TrimSpace(entry.ID))
			cfgEntries[id] = entry
			cfgOrder[id] = i
		}
	}

	m.mu.Lock()
	discoveredIDs := make(map[string]struct{})
	for _, cand := range candidates {
		manifest, err := LoadManifest(cand.dir)
		if err != nil {
			// 目录无效但仍是开发目录时保留错误占位
			if cand.isDev {
				fallbackID := strings.ToLower(filepath.Base(cand.dir))
				if fallbackID == "" {
					continue
				}
				discoveredIDs[fallbackID] = struct{}{}
				m.plugins[fallbackID] = &managedPlugin{
					id:        fallbackID,
					dir:       cand.dir,
					dataDir:   filepath.Join(m.PluginsDataDir(), fallbackID),
					isDev:     true,
					manifest:  Manifest{ID: fallbackID, Name: map[string]string{"en-US": fallbackID}},
					status:    StatusError,
					lastError: err.Error(),
				}
			}
			continue
		}
		id := manifest.ID
		discoveredIDs[id] = struct{}{}
		entry, hasCfg := cfgEntries[id]
		enabled := entry.Enabled
		if !hasCfg && cand.isDev {
			// 开发目录新增插件默认启用，方便开发体验
			enabled = true
		}

		if existing, ok := m.plugins[id]; ok {
			existing.dir = cand.dir
			existing.isDev = cand.isDev
			existing.manifest = manifest
			existing.enabled = enabled
		} else {
			mp := &managedPlugin{
				id:         id,
				dir:        cand.dir,
				dataDir:    filepath.Join(m.PluginsDataDir(), id),
				isDev:      cand.isDev,
				fromMarket: !cand.isDev && entry.Source == appconf.PluginSourceMarket,
				manifest:   manifest,
				status:     StatusDiscovered,
				enabled:    enabled,
			}
			if verr := manifest.Validate(m.hostVersion); verr != nil {
				mp.status = StatusError
				mp.lastError = verr.Error()
			} else if !enabled {
				mp.status = StatusDisabled
			}
			m.plugins[id] = mp
		}
	}

	// 按配置顺序重排 m.order
	order := make([]string, 0, len(m.plugins))
	for id := range m.plugins {
		order = append(order, id)
	}
	slices.SortFunc(order, func(a, b string) int {
		oa, oka := cfgOrder[a]
		ob, okb := cfgOrder[b]
		if oka && okb {
			if oa < ob {
				return -1
			}
			if oa > ob {
				return 1
			}
		}
		if oka != okb {
			if oka {
				return -1
			}
			return 1
		}
		return strings.Compare(a, b)
	})
	m.order = order
	losers := m.resolveExclusiveLocked()
	var running []string
	for _, id := range losers {
		if m.plugins[id].runtime != nil {
			running = append(running, id)
		}
	}
	m.mu.Unlock()
	for _, id := range running {
		m.unloadPlugin(id)
	}
	if len(losers) > 0 {
		applog.LogWarningf(m.ctx, "plugins %v disabled: another enabled plugin declares the same exclusive category", losers)
		m.persistPluginConfig()
	}
	m.notifyState()
}

func (m *Manager) loadEnabledPlugins() {
	m.mu.RLock()
	var ids []string
	for _, id := range m.order {
		if mp := m.plugins[id]; mp != nil && mp.enabled && mp.runtime == nil {
			ids = append(ids, id)
		}
	}
	m.mu.RUnlock()

	for _, id := range ids {
		if err := m.loadPlugin(id); err != nil {
			applog.LogErrorf(m.ctx, "[plugin:%s] failed to load: %v", id, err)
		}
	}
}

func (m *Manager) loadPlugin(id string) error {
	m.mu.Lock()
	mp, ok := m.plugins[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("未找到插件 %s", id)
	}
	if mp.runtime != nil {
		m.mu.Unlock()
		return nil
	}
	manifest, err := LoadManifest(mp.dir)
	if err != nil {
		mp.status = StatusError
		mp.lastError = err.Error()
		m.mu.Unlock()
		m.notifyState()
		return err
	}
	if mp.isDev && manifest.ID != id {
		mp.status, mp.lastError = StatusError, "Plugin ID changed. Reconnect the development directory."
		m.mu.Unlock()
		m.notifyState()
		return fmt.Errorf("plugin ID changed from %s to %s", id, manifest.ID)
	}
	if mp.temporary {
		for _, other := range m.plugins {
			if other != mp && other.enabled && manifest.sharesExclusive(other.manifest) {
				err := fmt.Errorf("exclusive slot in use by %s", other.id)
				mp.status, mp.lastError = StatusError, err.Error()
				m.mu.Unlock()
				m.notifyState()
				return err
			}
		}
	}
	mp.manifest = manifest
	if status := mp.marketStatus(); status.blocked {
		m.mu.Unlock()
		return fmt.Errorf("plugin %s revoked: %s", id, status.reason)
	}
	if err := manifest.Validate(m.hostVersion); err != nil {
		mp.status = StatusError
		mp.lastError = err.Error()
		m.mu.Unlock()
		m.notifyState()
		return err
	}
	mp.status = StatusLoading
	mp.lastError = ""
	dir, dataDir, isDev, devLang := mp.dir, mp.dataDir, mp.isDev, mp.devLang
	m.mu.Unlock()
	m.notifyState()

	rtPlugin, err := startPluginRuntime(m, manifest, dir, dataDir, isDev, devLang)
	m.mu.Lock()
	if cur, exists := m.plugins[id]; exists {
		if cur.marketStatus().blocked && rtPlugin != nil {
			cur.status = StatusDisabled
			m.mu.Unlock()
			rtPlugin.Dispose()
			m.notifyState()
			return fmt.Errorf("plugin %s revoked during startup", id)
		}
		if err != nil {
			cur.status = StatusError
			cur.lastError = err.Error()
			cur.runtime = nil
		} else {
			cur.status = StatusActive
			cur.lastError = ""
			cur.runtime = rtPlugin
			rtPlugin.active.Store(true)
		}
	} else if rtPlugin != nil {
		rtPlugin.Dispose()
	}
	m.mu.Unlock()
	m.notifyState()
	return err
}

func (m *Manager) unloadPlugin(id string) {
	m.mu.Lock()
	mp, ok := m.plugins[id]
	if !ok || mp.runtime == nil {
		if ok && mp.status != StatusError {
			mp.status = StatusDisabled
		}
		m.mu.Unlock()
		m.notifyState()
		return
	}
	rt := mp.runtime
	rt.active.Store(false)
	mp.runtime = nil
	mp.status = StatusDisposing
	m.mu.Unlock()
	m.notifyState()

	rt.Dispose()

	m.mu.Lock()
	if cur, exists := m.plugins[id]; exists {
		cur.status = StatusDisabled
	}
	m.mu.Unlock()
	m.notifyState()
}

// Enable 启用并加载指定插件。插件声明了独占类别时，先停用同类别里已启用的其他插件，
// 返回被停用插件的显示名称（供界面提示）。
func (m *Manager) Enable(id string) ([]string, error) {
	lang := m.currentLanguage()
	m.mu.Lock()
	mp, ok := m.plugins[id]
	if !ok {
		m.mu.Unlock()
		return nil, fmt.Errorf("未找到插件 %s", id)
	}
	if status := mp.marketStatus(); status.blocked {
		m.mu.Unlock()
		return nil, fmt.Errorf("plugin %s revoked: %s", id, status.reason)
	}
	mp.enabled = true
	var displacedIDs, displaced []string
	if len(mp.manifest.Exclusive) > 0 {
		for _, otherID := range m.order {
			other := m.plugins[otherID]
			if otherID == id || other == nil || !other.enabled || !mp.manifest.sharesExclusive(other.manifest) {
				continue
			}
			other.enabled = false
			displacedIDs = append(displacedIDs, otherID)
			displaced = append(displaced, other.manifest.DisplayName(lang))
		}
	}
	m.mu.Unlock()
	for _, otherID := range displacedIDs {
		m.unloadPlugin(otherID)
	}
	m.persistPluginConfig()
	return displaced, m.loadPlugin(id)
}

// Disable 停用并卸载指定插件。
func (m *Manager) Disable(id string) error {
	m.mu.Lock()
	mp, ok := m.plugins[id]
	if !ok {
		m.mu.Unlock()
		return fmt.Errorf("未找到插件 %s", id)
	}
	mp.enabled = false
	m.mu.Unlock()
	m.unloadPlugin(id)
	m.persistPluginConfig()
	return nil
}

// Reload 热重载插件（卸载 + 重新加载）；失败时进入 error 状态，不回退旧版。
func (m *Manager) Reload(id string) error {
	m.reloadMu.Lock()
	defer m.reloadMu.Unlock()
	return m.reload(id)
}

func (m *Manager) reload(id string) error {
	m.unloadPlugin(id)
	m.mu.RLock()
	mp := m.plugins[id]
	enabled := mp != nil && mp.enabled
	m.mu.RUnlock()
	if !enabled {
		return nil
	}
	return m.loadPlugin(id)
}

// ReloadByDir 按开发目录路径触发热重载（供 host 文件监听防抖回调使用）。
func (m *Manager) ReloadByDir(dir string) {
	clean := filepath.Clean(dir)
	m.mu.RLock()
	var targetID string
	for id, mp := range m.plugins {
		if strings.EqualFold(filepath.Clean(mp.dir), clean) {
			targetID = id
			break
		}
	}
	m.mu.RUnlock()
	if targetID != "" {
		if err := m.Reload(targetID); err != nil {
			applog.LogErrorf(m.ctx, "[plugin:%s] hot reload failed: %v", targetID, err)
		}
	}
}

// Reorder 更新插件执行顺序并持久化到 AppConfig。
func (m *Manager) Reorder(ids []string) error {
	m.mu.Lock()
	seen := make(map[string]struct{}, len(ids))
	nextOrder := make([]string, 0, len(m.order))
	for _, id := range ids {
		if _, exists := m.plugins[id]; exists {
			if _, dup := seen[id]; !dup {
				seen[id] = struct{}{}
				nextOrder = append(nextOrder, id)
			}
		}
	}
	for _, id := range m.order {
		if _, dup := seen[id]; !dup {
			nextOrder = append(nextOrder, id)
		}
	}
	m.order = nextOrder
	m.mu.Unlock()
	m.persistPluginConfig()
	m.notifyState()
	return nil
}

// AddDevPath 添加开发插件目录并立即发现与加载。
func (m *Manager) AddDevPath(dir string) error {
	dir = strings.TrimSpace(dir)
	if dir == "" {
		return fmt.Errorf("开发目录不能为空")
	}
	if _, err := LoadManifest(dir); err != nil {
		return err
	}
	if m.deps.Config != nil {
		if !slices.Contains(m.deps.Config.PluginDevPaths, dir) {
			m.deps.Config.PluginDevPaths = append(m.deps.Config.PluginDevPaths, dir)
		}
	}
	m.Discover()
	m.persistPluginConfig()
	m.loadEnabledPlugins()
	m.notifyDevDirs()
	return nil
}

// RemoveDevPath 移除开发插件目录并卸载对应插件。
func (m *Manager) RemoveDevPath(dir string) error {
	clean := filepath.Clean(strings.TrimSpace(dir))
	if m.deps.Config != nil {
		m.deps.Config.PluginDevPaths = slices.DeleteFunc(m.deps.Config.PluginDevPaths, func(p string) bool {
			return strings.EqualFold(filepath.Clean(p), clean)
		})
	}
	var removeIDs []string
	m.mu.RLock()
	for id, mp := range m.plugins {
		if mp.isDev && strings.EqualFold(filepath.Clean(mp.dir), clean) {
			removeIDs = append(removeIDs, id)
		}
	}
	m.mu.RUnlock()
	for _, id := range removeIDs {
		m.unloadPlugin(id)
		m.mu.Lock()
		delete(m.plugins, id)
		m.order = slices.DeleteFunc(m.order, func(x string) bool { return x == id })
		m.mu.Unlock()
	}
	m.persistPluginConfig()
	m.notifyState()
	m.notifyDevDirs()
	return nil
}

// DevPaths 返回当前配置的所有开发插件目录。
func (m *Manager) DevPaths() []string {
	var dirs []string
	if m.deps.Config != nil {
		dirs = slices.Clone(m.deps.Config.PluginDevPaths)
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	for _, mp := range m.plugins {
		if mp.temporary {
			dirs = append(dirs, mp.dir)
		}
	}
	return dirs
}

// Shutdown 在应用退出时卸载所有插件，整体限时 2s（见 docs/plugin-system.md §4）。
func (m *Manager) Shutdown() {
	if m.market.cancel != nil {
		m.market.cancel()
	}
	done := make(chan struct{})
	go func() {
		defer close(done)
		m.mu.RLock()
		ids := slices.Clone(m.order)
		m.mu.RUnlock()
		for i := len(ids) - 1; i >= 0; i-- {
			m.unloadPlugin(ids[i])
		}
	}()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		applog.LogWarningf(m.ctx, "plugin manager shutdown timed out after 2s; abandoning remaining runtimes")
	}
}
