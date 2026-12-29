package api

import (
	"context"

	"lunabox/backend/plugin"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/launcher"
)

// PluginService 是界面调用插件系统的后端接口（不暴露 moejs）。
type PluginService interface {
	List() []plugin.PluginInfo
	// Enable 启用插件，返回因声明了相同 exclusive 类别而被自动停用的插件名称。
	Enable(id string) ([]string, error)
	Disable(id string) error
	Reload(id string) error
	Reorder(ids []string) error
	OpenPluginDir(id string) error

	OpenMarketAuthor() error
	OpenMarketLink(string) error
	GetMarketPlugin(context.Context, string) (*plugin.MarketDetail, error)
	GetMarketCollection(context.Context, string) (*plugin.MarketCollection, error)
	ListMarket(context.Context, plugin.MarketQuery) (*plugin.MarketPage, error)
	MarketCategories(context.Context) ([]plugin.MarketCategory, error)
	PreviewMarketCollection(context.Context, plugin.MarketCollection) ([]plugin.ZipInstallPreview, error)
	PreviewMarket(context.Context, string) (plugin.ZipInstallPreview, error)
	InstallMarket(plugin.MarketRelease) (plugin.PluginInfo, error)
	CheckMarketUpdates(context.Context) error

	InspectZip(zipPath string) (plugin.ZipInstallPreview, error)
	InstallFromZip(zipPath string) (plugin.PluginInfo, error)
	Uninstall(id string, deleteData bool) error
	SelectPluginZip() (string, error)
	SelectDevDir() (string, error)
	OpenConfigFileDialog(title, currentPath string, filters []plugin.ConfigFileFilter) (string, error)
	OpenConfigDirectoryDialog(title, currentPath string) (string, error)
	AddDevPath(dir string) error
	RemoveDevPath(dir string) error
	DevPaths() []string

	// Started 报告启动时启用的插件是否已全部加载（之前读到的主题覆盖还不完整）。
	Started() bool
	LaunchRunners(goos string) []launcher.RunnerMeta
	LaunchModes(goos string) []launcher.LaunchModeMeta
	CheckLaunchModeWhen(modeID string, game any) bool
	CloudProviders() []cloudprovider.ExternalProviderMeta
	Slots(slotName string) []plugin.SlotRegistration
	ThemeOverrides() []plugin.ThemeOverride
	Fonts() []plugin.FontRegistration
	Decorations() []plugin.DecorationRegistration

	GetConfigValues(pluginID string) map[string]any
	SetConfigValues(pluginID string, values map[string]any) error

	MountSlot(instanceID, pluginID, slotName, regID string, props any)
	// UpdateSlot 把变化后的 props 交给已挂载的插槽实例重渲染，插件内的 hook 状态保留。
	UpdateSlot(instanceID, pluginID, slotName, regID string, props any)
	UnmountSlot(instanceID, pluginID string)
	DispatchEvent(ev plugin.UIEvent)
	InvokeAction(pluginID, slotName, regID string, payload any)
	CheckActionWhen(pluginID, slotName, regID string, payload any) bool
	NotifyWindowEvent(pluginID, windowID, event string, payload map[string]any)
	UpdateMainWindowSize(size plugin.MainWindowSize)
	UpdateHostTheme(dark bool)
	SetThemeModeBridge(bridge plugin.ThemeModeBridge)
	UpdateHostRoute(route string)
	// ResolveDialog 把用户对插件对话框的回答交还插件；result 为 nil 表示取消。
	ResolveDialog(pluginID, dialogID string, result any)

	SubscribeState(fn func()) func()
	SubscribeUIChanges(fn func()) func()
	SubscribeTreeUpdates(fn func(plugin.UITreeUpdate)) func()
	SubscribeActions(fn func(plugin.UIAction)) func()
	SubscribeWindowCommands(fn func(plugin.WindowCommand)) func()
}
