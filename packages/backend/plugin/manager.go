package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"

	"lunabox/backend/appconf"
	"lunabox/backend/applog"
	"lunabox/backend/appruntime"
	"lunabox/backend/common/hooks"
	"lunabox/backend/service"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/launcher"
	"lunabox/backend/utils/apputils"
	"lunabox/backend/version"
)

// Dependencies 是插件管理器依赖的宿主服务集合。
type Dependencies struct {
	Config        *appconf.AppConfig
	ConfigService *service.ConfigService
	Game          *service.GameService
	Tag           *service.TagService
	Category      *service.CategoryService
	Start         *service.StartService
	Download      *service.DownloadService
	Import        *service.ImportService
	AI            *service.AiService
	Bangumi       *service.BangumiService
	Hikarinagi    *service.HikarinagiService
	Kungal        *service.KungalService
	Session       *service.SessionService
	Progress      *service.GameProgressService
	Review        *service.GameReviewService
	Runtime       appruntime.Runtime
	// DataDir 为空时默认使用 apputils.GetDataDir()。
	DataDir string
	// HostVersion 为空时默认使用 version.GetVersion()。
	HostVersion string
}

type managedPlugin struct {
	id         string
	dir        string
	dataDir    string
	isDev      bool
	fromMarket bool
	temporary  bool
	devLang    string
	manifest   Manifest
	status     PluginStatus
	lastError  string
	enabled    bool
	runtime    *Plugin
	market     marketStatus
}

// Manager 负责插件的发现、生命周期（加载/卸载/热重载）、状态查询、排序、安装与卸载，
// 并持有 HookBus 与 UIRegistry。
type Manager struct {
	ctx         context.Context
	deps        Dependencies
	dataDir     string
	hostVersion string
	market      marketState

	runners *RunnerStore
	clouds  *CloudStore
	hooks   *HookBus
	ui      *UIRegistry

	reloadMu sync.Mutex
	mu       sync.RWMutex
	plugins  map[string]*managedPlugin
	order    []string

	mainWindowVisible func() bool
	mainWindowMu      sync.RWMutex
	mainWindowSize    MainWindowSize
	hostDarkSet       bool
	hostDark          bool
	hostThemeMode     string
	hostRoute         string
	clipboard         ClipboardBridge
	notifications     NotificationBridge
	themeModeBridge   ThemeModeBridge
	audioPlayer       AudioPlayer
	fileWatcher       FileWatcherBridge

	started atomic.Bool // StartAsync 已加载完启动时启用的插件

	subMu          sync.RWMutex
	nextSubID      uint64
	stateSubs      map[uint64]func()
	devDirSubs     map[uint64]func([]string)
	mainResizeSubs map[uint64]func(MainWindowSize)
	themeModeSubs  map[uint64]func(ThemeModeEvent)
	routeSubs      map[uint64]func(string)
}

// NewManager 构造插件管理器，必须在 bootstrap 中调用 Init 注入服务。
func NewManager() *Manager {
	m := &Manager{
		ctx:            context.Background(),
		plugins:        make(map[string]*managedPlugin),
		stateSubs:      make(map[uint64]func()),
		devDirSubs:     make(map[uint64]func([]string)),
		mainResizeSubs: make(map[uint64]func(MainWindowSize)),
		themeModeSubs:  make(map[uint64]func(ThemeModeEvent)),
		routeSubs:      make(map[uint64]func(string)),
	}
	m.hooks = newHookBus(m)
	m.ui = newUIRegistry()
	m.runners = &RunnerStore{manager: m}
	m.clouds = &CloudStore{manager: m}
	return m
}

// Init 注入宿主依赖与运行上下文。
func (m *Manager) Init(ctx context.Context, deps Dependencies) {
	if ctx != nil {
		m.ctx = ctx
	}
	if deps.Runtime == nil {
		deps.Runtime = appruntime.Unavailable()
	}
	m.deps = deps
	if strings.TrimSpace(deps.DataDir) != "" {
		m.dataDir = deps.DataDir
	} else if dir, err := apputils.GetDataDir(); err == nil {
		m.dataDir = dir
	}
	if strings.TrimSpace(deps.HostVersion) != "" {
		m.hostVersion = deps.HostVersion
	} else {
		m.hostVersion = version.GetVersion()
	}
}

// SetRuntime 更新桌面运行时接口（在 bootstrap.Attach 时调用）。
func (m *Manager) SetRuntime(rt appruntime.Runtime) {
	if rt != nil {
		m.deps.Runtime = rt
	}
}

// SetMainWindowVisibleProvider 注入主窗口可见性查询（供 ctx.window.main.isVisible 使用）。
func (m *Manager) SetMainWindowVisibleProvider(fn func() bool) {
	m.mainWindowVisible = fn
}

// MainWindowSize 返回最近一次上报的主窗口尺寸快照（DIP）。
func (m *Manager) MainWindowSize() MainWindowSize {
	m.mainWindowMu.RLock()
	defer m.mainWindowMu.RUnlock()
	return m.mainWindowSize
}

// UpdateMainWindowSize 更新主窗口尺寸快照，并在尺寸变化时异步通知订阅的插件。
func (m *Manager) UpdateMainWindowSize(size MainWindowSize) {
	m.mainWindowMu.Lock()
	if m.mainWindowSize == size {
		m.mainWindowMu.Unlock()
		return
	}
	m.mainWindowSize = size
	m.mainWindowMu.Unlock()

	notifyHostChange(m, m.mainResizeSubs, size)
}

// SubscribeMainWindowResize 订阅主窗口尺寸变化事件，返回取消订阅函数。
func (m *Manager) SubscribeMainWindowResize(fn func(MainWindowSize)) func() {
	return subscribeHostChange(m, m.mainResizeSubs, fn)
}

// SetThemeModeBridge 注入桌面宿主的主题模式读写与实时切换能力。
func (m *Manager) SetThemeModeBridge(bridge ThemeModeBridge) {
	m.mu.Lock()
	m.themeModeBridge = bridge
	m.mu.Unlock()
}

// ThemeMode 返回当前应用主题模式（light / dark / system）。
func (m *Manager) ThemeMode() string {
	m.mu.RLock()
	bridge := m.themeModeBridge
	m.mu.RUnlock()
	if bridge != nil {
		if mode, ok := normalizeThemeMode(bridge.GetMode()); ok {
			return mode
		}
		return "system"
	}
	if m.deps.ConfigService != nil {
		if cfg, err := m.deps.ConfigService.GetAppConfig(); err == nil {
			if mode, ok := normalizeThemeMode(cfg.Theme); ok {
				return mode
			}
		}
	}
	if m.deps.Config != nil {
		if mode, ok := normalizeThemeMode(m.deps.Config.Theme); ok {
			return mode
		}
	}
	return "system"
}

// SetThemeMode 切换应用主题模式（light / dark / system），优先走桌面桥接，无 GUI 时回退到配置服务。
func (m *Manager) SetThemeMode(raw string) error {
	mode, ok := normalizeThemeMode(raw)
	if !ok {
		return fmt.Errorf("无效的主题模式 %q，仅支持 light / dark / system", raw)
	}
	m.mu.RLock()
	bridge := m.themeModeBridge
	m.mu.RUnlock()
	if bridge != nil {
		return bridge.SetMode(mode)
	}
	if m.deps.ConfigService != nil {
		cfg, err := m.deps.ConfigService.GetAppConfig()
		if err != nil {
			return err
		}
		if strings.TrimSpace(cfg.Language) == "" {
			cfg.Language = m.currentLanguage()
		}
		cfg.Theme = mode
		if err := m.deps.ConfigService.UpdateAppConfig(cfg); err != nil {
			return err
		}
	} else if m.deps.Config != nil {
		m.deps.Config.Theme = mode
	} else {
		return appruntime.ErrUnavailable
	}
	switch mode {
	case "dark":
		m.UpdateHostTheme(true)
	case "light":
		m.UpdateHostTheme(false)
	default:
		m.UpdateHostTheme(m.IsDarkTheme())
	}
	return nil
}

// UpdateHostTheme 首次报告主题或明暗模式/主题模式变化时通知插件。
func (m *Manager) UpdateHostTheme(dark bool) {
	mode := m.ThemeMode()
	m.mainWindowMu.Lock()
	if m.hostDarkSet && m.hostDark == dark && m.hostThemeMode == mode {
		m.mainWindowMu.Unlock()
		return
	}
	m.hostDarkSet, m.hostDark, m.hostThemeMode = true, dark, mode
	m.mainWindowMu.Unlock()
	notifyHostChange(m, m.themeModeSubs, ThemeModeEvent{Dark: dark, Mode: mode})
}

func (m *Manager) IsDarkTheme() bool {
	m.mainWindowMu.RLock()
	defer m.mainWindowMu.RUnlock()
	return m.hostDark
}

func (m *Manager) SubscribeThemeMode(fn func(ThemeModeEvent)) func() {
	return subscribeHostChange(m, m.themeModeSubs, fn)
}

func (m *Manager) UpdateHostRoute(route string) {
	m.mainWindowMu.Lock()
	if m.hostRoute == route {
		m.mainWindowMu.Unlock()
		return
	}
	m.hostRoute = route
	m.mainWindowMu.Unlock()
	notifyHostChange(m, m.routeSubs, route)
}

func (m *Manager) CurrentRoute() string {
	m.mainWindowMu.RLock()
	defer m.mainWindowMu.RUnlock()
	return m.hostRoute
}

func (m *Manager) SubscribeRoute(fn func(string)) func() {
	return subscribeHostChange(m, m.routeSubs, fn)
}

// 在锁外调用订阅函数，允许回调自行取消订阅。
func notifyHostChange[T any](m *Manager, listeners map[uint64]func(T), value T) {
	m.subMu.RLock()
	subs := make([]func(T), 0, len(listeners))
	for _, fn := range listeners {
		subs = append(subs, fn)
	}
	m.subMu.RUnlock()
	for _, fn := range subs {
		fn(value)
	}
}

func subscribeHostChange[T any](m *Manager, listeners map[uint64]func(T), fn func(T)) func() {
	if fn == nil {
		return func() {}
	}
	m.subMu.Lock()
	m.nextSubID++
	id := m.nextSubID
	listeners[id] = fn
	m.subMu.Unlock()

	return sync.OnceFunc(func() {
		m.subMu.Lock()
		delete(listeners, id)
		m.subMu.Unlock()
	})
}

// SetAudioPlayer 注入桌面宿主音频播放器实现（由 apps/desktop/host 基于 mygo/audio 提供）。
func (m *Manager) SetAudioPlayer(player AudioPlayer) {
	m.mu.Lock()
	m.audioPlayer = player
	m.mu.Unlock()
}

// HookBus 返回供业务 service 注入的 hooks.Bus 实例。
func (m *Manager) HookBus() hooks.Bus { return m.hooks }

func (m *Manager) LaunchRunnersRegistry() launcher.RunnerRegistry { return m.runners }

func (m *Manager) LaunchRunners(goos string) []launcher.RunnerMeta { return m.runners.List(goos) }

func (m *Manager) LaunchModes(goos string) []launcher.LaunchModeMeta {
	return m.runners.ListModes(goos)
}

func (m *Manager) CheckLaunchModeWhen(modeID string, game any) bool {
	return m.runners.CheckModeWhen(modeID, game)
}

// CloudProviders 返回已加载插件注册的云存储提供商列表（按插件执行顺序排序）。
func (m *Manager) CloudProviders() []cloudprovider.ExternalProviderMeta { return m.clouds.List() }

// UI 返回插槽/主题/装饰/子窗口注册表。
func (m *Manager) UI() *UIRegistry { return m.ui }

func (m *Manager) PluginsDir() string {
	return filepath.Join(m.dataDir, "plugins")
}

func (m *Manager) PluginsDataDir() string {
	return filepath.Join(m.dataDir, "plugins-data")
}

func (m *Manager) currentLanguage() string {
	if m.deps.Config != nil && strings.TrimSpace(m.deps.Config.Language) != "" {
		return m.deps.Config.Language
	}
	return "zh-CN"
}

// List 返回全部插件的状态快照（按当前顺序）。
func (m *Manager) List() []PluginInfo {
	lang := m.currentLanguage()
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]PluginInfo, 0, len(m.order))
	for _, id := range m.order {
		mp := m.plugins[id]
		if mp == nil {
			continue
		}
		lastErr := mp.lastError
		if mp.runtime != nil && lastErr == "" {
			lastErr = mp.runtime.LastError()
		}
		iconRaw := strings.TrimSpace(mp.manifest.Icon)
		iconPath := ""
		if iconRaw != "" && !strings.Contains(iconRaw, "..") && !filepath.IsAbs(iconRaw) {
			cand := filepath.Join(mp.dir, filepath.FromSlash(iconRaw))
			if st, err := os.Stat(cand); err == nil && !st.IsDir() {
				iconPath = cand
			}
		}
		market := mp.marketStatus()
		out = append(out, PluginInfo{
			FromMarket:    mp.fromMarket && !mp.isDev,
			MarketUpdate:  market.update,
			MarketWarning: market.reason,
			MarketBlocked: market.blocked,

			ID:          mp.id,
			Version:     mp.manifest.Version,
			APIVersion:  mp.manifest.APIVersion,
			Engines:     strings.TrimSpace(mp.manifest.Engines.LunaBox),
			Name:        mp.manifest.DisplayName(lang),
			Names:       mp.manifest.Name,
			Description: mp.manifest.DisplayDescription(lang),
			Author:      strings.TrimSpace(mp.manifest.Author),
			Homepage:    strings.TrimSpace(mp.manifest.Homepage),
			Repository:  strings.TrimSpace(mp.manifest.Repository),
			License:     strings.TrimSpace(mp.manifest.License),
			Icon:        iconRaw,
			IconBg:      strings.TrimSpace(mp.manifest.IconBg),
			IconPath:    iconPath,
			Keywords:    slices.Clone(mp.manifest.Keywords),
			Exclusive:   slices.Clone(mp.manifest.Exclusive),
			Dir:         mp.dir,
			DataDir:     mp.dataDir,
			IsDev:       mp.isDev,
			Enabled:     mp.enabled,
			Status:      mp.status,
			LastError:   lastErr,
		})
	}
	return out
}

// GetConfigValues 获取指定插件的 ctx.config 当前配置值（供设置页自动表单渲染）。
func (m *Manager) GetConfigValues(pluginID string) map[string]any {
	p := m.activePlugin(pluginID)
	if p == nil || p.configMgr == nil {
		return map[string]any{}
	}
	return p.configMgr.GetValues()
}

// SetConfigValues 更新指定插件的 ctx.config 配置值并触发插件 onChange 回调。
func (m *Manager) SetConfigValues(pluginID string, values map[string]any) error {
	p := m.activePlugin(pluginID)
	if p == nil || p.configMgr == nil {
		return fmt.Errorf("插件 %s 未运行", pluginID)
	}
	return p.configMgr.SetValues(values)
}

// MountSlot 挂载一个插槽实例。
func (m *Manager) MountSlot(instanceID, pluginID, slotName, regID string, props any) {
	if p := m.activePlugin(pluginID); p != nil {
		p.MountSlotInstance(instanceID, slotName, regID, props)
	}
}

// UpdateSlot 以新的 props 重渲染已挂载的插槽实例（保留插件内的 hook 状态）。
func (m *Manager) UpdateSlot(instanceID, pluginID, slotName, regID string, props any) {
	if p := m.activePlugin(pluginID); p != nil {
		p.UpdateSlotInstance(instanceID, slotName, regID, props)
	}
}

// UnmountSlot 卸载一个插槽实例。
func (m *Manager) UnmountSlot(instanceID, pluginID string) {
	if p := m.activePlugin(pluginID); p != nil {
		p.UnmountSlotInstance(instanceID)
	}
}

// DispatchEvent 投递界面事件给对应插件。
func (m *Manager) DispatchEvent(ev UIEvent) {
	if p := m.activePlugin(ev.PluginID); p != nil {
		p.DispatchUIEvent(ev)
	}
}

// ResolveDialog 把用户对 ctx.ui.confirm / select 对话框的回答交还插件（result 为 JSON；取消时传 nil）。
func (m *Manager) ResolveDialog(pluginID, dialogID string, result json.RawMessage) {
	if p := m.activePlugin(pluginID); p != nil {
		p.resolveDialog(dialogID, result)
	}
}

// InvokeAction 触发非描述树插槽的点击回调（topbar.item、library.add_menu、library.toolbar、game.actions）。
func (m *Manager) InvokeAction(pluginID, slotName, regID string, payload any) {
	if p := m.activePlugin(pluginID); p != nil {
		p.InvokeSlotAction(slotName, regID, payload)
	}
}

// CheckActionWhen 检查 game.actions 的 when(game) 条件。
func (m *Manager) CheckActionWhen(pluginID, slotName, regID string, payload any) bool {
	if p := m.activePlugin(pluginID); p != nil {
		return p.CheckSlotWhen(slotName, regID, payload)
	}
	return false
}

// NotifyWindowEvent 把独立悬浮窗的原生事件转发回插件。
func (m *Manager) NotifyWindowEvent(pluginID, windowID, event string, payload map[string]any) {
	if p := m.activePlugin(pluginID); p != nil {
		p.NotifyWindowEvent(windowID, event, payload)
	}
}

// NotifyLanguageChanged 在宿主语言切换时通知所有运行中的插件。
func (m *Manager) NotifyLanguageChanged(lang string) {
	m.mu.RLock()
	actives := make([]*Plugin, 0, len(m.plugins))
	for _, mp := range m.plugins {
		if mp.runtime != nil {
			actives = append(actives, mp.runtime)
		}
	}
	m.mu.RUnlock()
	for _, p := range actives {
		if p.i18n != nil {
			p.i18n.notifyLanguageChange(lang)
		}
	}
}

// OpenPluginDir 在系统文件管理器中打开插件目录（空 ID 时打开 plugins 根目录）。
func (m *Manager) OpenPluginDir(pluginID string) error {
	target := m.PluginsDir()
	if strings.TrimSpace(pluginID) != "" {
		m.mu.RLock()
		if mp, ok := m.plugins[pluginID]; ok && mp.dir != "" {
			target = mp.dir
		}
		m.mu.RUnlock()
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	return apputils.OpenDirectory(target)
}

// SelectPluginZip 打开系统文件选择器选择 .zip 插件包。
func (m *Manager) SelectPluginZip() (string, error) {
	return m.deps.Runtime.OpenFile(appruntime.OpenDialogOptions{
		Title: "选择插件安装包 (.zip)",
		Filters: []appruntime.FileFilter{
			{DisplayName: "LunaBox 插件包 (*.zip)", Pattern: "*.zip"},
		},
	})
}

// SelectDevDir 打开系统目录选择器添加开发插件目录。
func (m *Manager) SelectDevDir() (string, error) {
	return m.deps.Runtime.OpenDirectory(appruntime.OpenDialogOptions{
		Title: "选择插件开发目录",
	})
}

// OpenConfigFileDialog 为插件配置表单中的 file 字段打开系统文件选择器。
func (m *Manager) OpenConfigFileDialog(title, currentPath string, filters []ConfigFileFilter) (string, error) {
	dir := ""
	if p := strings.TrimSpace(currentPath); p != "" {
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			dir = p
		} else {
			dir = filepath.Dir(p)
		}
	}
	return m.deps.Runtime.OpenFile(appruntime.OpenDialogOptions{
		Title:     strings.TrimSpace(title),
		Directory: dir,
		Filters:   normalizeConfigFileFilters(filters),
	})
}

// OpenConfigDirectoryDialog 为插件配置表单中的 directory 字段打开系统目录选择器。
func (m *Manager) OpenConfigDirectoryDialog(title, currentPath string) (string, error) {
	dir := strings.TrimSpace(currentPath)
	if dir != "" {
		if st, err := os.Stat(dir); err == nil && !st.IsDir() {
			dir = filepath.Dir(dir)
		}
	}
	return m.deps.Runtime.OpenDirectory(appruntime.OpenDialogOptions{
		Title:     strings.TrimSpace(title),
		Directory: dir,
	})
}

// SubscribeState 订阅插件列表与状态变化，返回取消订阅函数。
func (m *Manager) SubscribeState(fn func()) func() {
	if fn == nil {
		return func() {}
	}
	m.subMu.Lock()
	m.nextSubID++
	id := m.nextSubID
	m.stateSubs[id] = fn
	m.subMu.Unlock()
	return func() {
		m.subMu.Lock()
		delete(m.stateSubs, id)
		m.subMu.Unlock()
	}
}

// SubscribeDevDirs 订阅开发插件目录变更（供 host 维护 mygo.WatchFiles）。
func (m *Manager) SubscribeDevDirs(fn func([]string)) func() {
	if fn == nil {
		return func() {}
	}
	m.subMu.Lock()
	m.nextSubID++
	id := m.nextSubID
	m.devDirSubs[id] = fn
	m.subMu.Unlock()
	return func() {
		m.subMu.Lock()
		delete(m.devDirSubs, id)
		m.subMu.Unlock()
	}
}

func (m *Manager) notifyState() {
	m.subMu.RLock()
	cbs := make([]func(), 0, len(m.stateSubs))
	for _, fn := range m.stateSubs {
		cbs = append(cbs, fn)
	}
	m.subMu.RUnlock()
	for _, fn := range cbs {
		fn()
	}
}

func (m *Manager) notifyDevDirs() {
	dirs := m.DevPaths()
	m.subMu.RLock()
	cbs := make([]func([]string), 0, len(m.devDirSubs))
	for _, fn := range m.devDirSubs {
		cbs = append(cbs, fn)
	}
	m.subMu.RUnlock()
	for _, fn := range cbs {
		fn(dirs)
	}
}

func (m *Manager) activePlugin(id string) *Plugin {
	m.mu.RLock()
	defer m.mu.RUnlock()
	mp := m.plugins[id]
	if mp == nil {
		return nil
	}
	return mp.runtime
}

func (m *Manager) pluginOrderMap() map[string]int {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make(map[string]int, len(m.order))
	for i, id := range m.order {
		out[id] = i
	}
	return out
}

func (mp *managedPlugin) configEntry() appconf.PluginEntry {
	entry := appconf.PluginEntry{ID: mp.id, Enabled: mp.enabled}
	if mp.fromMarket && !mp.isDev {
		entry.Source = appconf.PluginSourceMarket
	}
	return entry
}

func (m *Manager) persistPluginConfig() {
	if m.deps.ConfigService == nil {
		return
	}
	cfg, err := m.deps.ConfigService.GetAppConfig()
	if err != nil {
		return
	}
	m.mu.RLock()
	entries := make([]appconf.PluginEntry, 0, len(m.order))
	for _, id := range m.order {
		if mp := m.plugins[id]; mp != nil && !mp.temporary {
			entries = append(entries, mp.configEntry())
		}
	}
	m.mu.RUnlock()
	cfg.Plugins = entries
	if m.deps.Config != nil {
		cfg.PluginDevPaths = slices.Clone(m.deps.Config.PluginDevPaths)
	}
	if err := m.deps.ConfigService.UpdateAppConfig(cfg); err != nil {
		applog.LogWarningf(m.ctx, "failed to persist plugin config: %v", err)
	}
}

// MarshalJSONProps 辅助函数：把任意 Go 结构转成 json.RawMessage。
func MarshalJSONProps(v any) json.RawMessage {
	if v == nil {
		return nil
	}
	b, _ := json.Marshal(v)
	return b
}
