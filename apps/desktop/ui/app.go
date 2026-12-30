// Package ui 是 LunaBox 前端在 MyGo 原生 UI 上的一比一实现，目录结构对应原版 frontend/src：
//
//	ui/app.go、routes.go   routes/__root.tsx 与路由表（MyGo 的 ui.Router）
//	ui/pages/home          routes/index.tsx（首页）
//	ui/pages/library       routes/library.tsx
//	ui/pages/game          routes/game.tsx（游戏详情）
//	ui/pages/categories    routes/categories.tsx（收藏夹列表）
//	ui/pages/category      routes/category.tsx（收藏详情）
//	ui/pages/settings      routes/settings.tsx（设置）
//	ui/pages/downloads     routes/downloads.tsx（下载管理）
//	ui/pages/stats         routes/stats.tsx（统计）
//	ui/pages/startup       components/startup/StartupWindow.tsx（启动失败窗口）
//	ui/components          components/ui（Better* 系列等通用组件）
//	ui/components/bar      components/bar（TopBar、SideBar）
//	ui/components/card     components/card（GameCard、CategoryCard、DownloadCard）
//	ui/components/grid     components/grid（VirtualGameGrid）
//	ui/theme、ui/assets    uno.config.ts 的设计令牌、图标与图片
//	ui/env、covers、perf   页面共享的运行环境、封面缓存、性能统计
package ui

import (
	"encoding/json"
	"fmt"
	"log"
	"math"
	"os"
	"runtime"
	"strings"
	"sync/atomic"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/transfer"
	"github.com/egoist/mygo/ui"

	"lunabox/backend/appconf"
	"lunabox/backend/plugin"
	"lunabox/backend/service"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/assets"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/bar"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/components/importer"
	"lunabox/desktop/ui/components/modal"
	"lunabox/desktop/ui/components/panel/launch"
	"lunabox/desktop/ui/covers"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/pages/categories"
	"lunabox/desktop/ui/pages/category"
	"lunabox/desktop/ui/pages/downloads"
	"lunabox/desktop/ui/pages/game"
	"lunabox/desktop/ui/pages/home"
	"lunabox/desktop/ui/pages/library"
	"lunabox/desktop/ui/pages/plugins"
	"lunabox/desktop/ui/pages/settings"
	"lunabox/desktop/ui/pages/stats"
	"lunabox/desktop/ui/perf"
	"lunabox/desktop/ui/pluginui"
	"lunabox/desktop/ui/theme"
)

// Backend 是界面用到的后端能力。
type Backend = env.Backend

// Options 是界面的启动参数与调试开关。
type Options struct {
	Route     string // 启动时显示的页面，默认首页 /
	HUD       bool
	Bench     bool // 加载后自动滚动压测
	BenchExit bool
	// SkipUpdateCheck 不在启动时检查更新（截图与压测时，免得弹出更新对话框）。
	SkipUpdateCheck bool
	// ConfigSaved 在设置页保存配置、界面应用新的语言与主题之后（主线程）调用，app 包用它更新托盘菜单。
	ConfigSaved func(prev, next appconf.AppConfig)
	// PreloadedBackground 是启动阶段在后台预解码好的自定义背景，避免窗口首帧先露纯色底再出现背景图。
	PreloadedBackground *covers.PreloadedBackground
}

// App 是整个窗口的状态，View 由它构建。
type App struct {
	env   *env.Env
	opts  Options
	perf  *perf.Perf
	bench *perf.Bench

	router     *ui.Router
	sidebar    bar.Sidebar
	launcher   *launch.Launcher // 运行状态（store 的 gameRuntimes），与首页、详情页共用
	playing    bar.PlayingIsland
	home       *home.Page
	library    *library.Page
	detail     *game.Page
	categories  *categories.Page
	category    *category.Page
	pluginsPage *plugins.Page
	settings    *settings.Page
	downloads  *downloads.Page
	stats      *stats.Page
	dragDrop   *importer.DragDrop // 根布局的拖放导入（DragDropImportModal）
	route      routeState         // 当前路由、页面接管状态与首次渲染进度
	pageMount         uint64 // 每次挂载使用独立实例，隔离上一次访问的异步结果
	scale             float64
	maximised         bool
	mainOuterW        int
	mainOuterH        int
	lastPluginWinSize plugin.MainWindowSize
	lastPluginDarkSet bool
	lastPluginDark    bool
	lastPluginMode    string
	lastPluginRoute   string

	showHUD bool
	hudOn   atomic.Bool

	notices     []env.Notice // 事件回调里产生、下一帧显示的提示
	quitSyncing bool         // 正在退出前同步（只做一次）

	// App.tsx 的弹窗：lunabox:// 安装确认、没有时区时（第一次打开）的初始设置向导、启动时发现的新版本（useUpdateCheck）。
	install      modal.InstallConfirm
	setup        modal.SetupWizard
	setupPreview bool // 开发托盘菜单重新打开了向导（ShowSetupWizard），已有时区也显示
	updateInfo   *service.UpdateCheckResult
	updateDialog components.UpdateDialogState

	downloadStatus map[string]service.DownloadStatus // useDownloadNotifications 的 downloadStatusRef

	// 插件界面运行时与右侧常驻抽屉（workspace.drawer）
	plugins        *pluginui.Manager
	drawerOpen     bool
	drawerPluginID string
	drawerRegID    string
	drawerProps    json.RawMessage
	drawerWidth    float32

	// 主题插件请求的窗口材质（见 syncMaterial）：vibrancy 是主窗口当前的材质，materialSaved 是本次运行
	// 最后一次记进配置的 WindowMaterial（materialSaving 为 true 时有效）。
	vibrancy       mygo.Vibrancy
	materialSaved  string
	materialSaving bool
}

// New 创建应用；list 是游戏库的列表查询，svc 是其余页面用的后端服务。
func New(list Backend, svc *api.Services, opts Options) *App {
	route := opts.Route
	if route == "" {
		route = env.PathHome
	}
	router := ui.NewRouter(route)
	router.Transition = ui.TransitionNone // 原版切换页面没有过渡
	cc := covers.New()
	cc.SeedBackground(opts.PreloadedBackground)
	e := &env.Env{Backend: list, Svc: svc, Router: router, Covers: cc, Storage: env.NewStorage(list.DataDir()),
		Theme: theme.New(true, 1)}
	cfg := list.Config()
	p := perf.New()
	lib := library.New(e)
	cat := category.New(e)
	refreshLists := func() {
		lib.Reload()
		cat.Refresh()
	}
	a := &App{
		env:      e,
		opts:     opts,
		perf:     p,
		bench:    perf.NewBench(p, opts.BenchExit),
		router:   router,
		sidebar:  bar.NewSidebar(cfg == nil || cfg.SidebarOpen, sidebarWidth(cfg)),
		launcher: launch.For(e),
		home:     home.New(e),
		library:  lib,
		detail: game.New(e, game.Links{
			SearchLibrary:  func(q string) { lib.SearchFor(q); router.Push(env.PathLibrary) },
			FilterByTag:    func(tag string) { lib.FilterByTag(tag); router.Push(env.PathLibrary) },
			LibraryChanged: refreshLists,
		}),
		categories:  categories.New(e),
		category:    cat,
		pluginsPage: plugins.New(e),
		settings:    settings.New(e),
		downloads:  downloads.New(e, refreshLists),
		stats:      stats.New(e),
		dragDrop:   importer.NewDragDrop(e),
		scale:      1,
		showHUD:    opts.HUD,

		downloadStatus: map[string]service.DownloadStatus{},
	}
	e.SidebarState = func(cfg *appconf.AppConfig) {
		cfg.SidebarOpen, cfg.SidebarWidth = a.sidebar.Open, a.sidebar.OpenWidth()
	}
	e.ConfigSaved = func(prev, next appconf.AppConfig) {
		applyConfig(prev, next)
		if opts.ConfigSaved != nil {
			opts.ConfigSaved(prev, next)
		}
	}
	a.plugins = pluginui.New(e, pluginui.HostCallbacks{
		OnStateChanged: a.pluginsPage.Refresh,
		OnOpenDrawer: func(pluginID, drawerID string, props json.RawMessage) {
			a.openWorkspaceDrawer(pluginID, drawerID, props)
		},
		OnCloseDrawer: func() {
			a.closeWorkspaceDrawer()
		},
		OnOpenImportModal: func(props json.RawMessage) {
			var p struct {
				Path string `json:"path"`
			}
			_ = json.Unmarshal(props, &p)
			if strings.TrimSpace(p.Path) != "" {
				a.dragDrop.Drop(nil, []string{p.Path})
			} else {
				a.router.Push(env.PathLibrary)
			}
		},
	})
	a.pluginsPage.SetPluginUI(a.plugins)
	a.detail.SetPluginUI(a.plugins)
	a.downloads.SetPluginUI(a.plugins)
	a.settings.SetPluginUI(a.plugins)
	return a
}

// sidebarWidth 是配置里的 sidebar_width，没有配置时为 0（默认宽度）。
func sidebarWidth(cfg *appconf.AppConfig) int {
	if cfg == nil {
		return 0
	}
	return cfg.SidebarWidth
}

// applyConfig 让保存后的配置立即生效，对应原版 App.tsx 的 i18n.changeLanguage 与 useAppTheme。
// 缩放（window_zoom_factor）不用在这里处理：View 每帧按配置调用 SetZoom（见 zoom）。
func applyConfig(prev, next appconf.AppConfig) {
	if next.Language != prev.Language {
		env.ApplyLanguage(next.Language)
	}
	if next.Theme != prev.Theme {
		env.ApplyTheme(next.Theme)
	}
}

type appThemeModeBridge struct {
	app *App
}

func (b appThemeModeBridge) GetMode() string {
	if cfg := b.app.env.Config(); cfg != nil && strings.TrimSpace(cfg.Theme) != "" {
		return cfg.Theme
	}
	return "system"
}

func (b appThemeModeBridge) SetMode(mode string) error {
	switch mode {
	case "light", "dark", "system":
	default:
		return fmt.Errorf("invalid theme mode %q", mode)
	}
	apply := func() error {
		if err := b.app.env.PatchConfig(func(cfg *appconf.AppConfig) {
			cfg.Theme = mode
		}); err != nil {
			return err
		}
		env.ApplyTheme(mode)
		if b.app.env.Win != nil {
			b.app.env.Win.Invalidate()
		}
		if b.app.env.Svc != nil && b.app.env.Svc.Plugin != nil {
			b.app.env.Svc.Plugin.UpdateHostTheme(mygo.Theme.IsDark())
		}
		return nil
	}
	if b.app.env.Win == nil {
		return apply()
	}
	var err error
	mygo.RunOnMain(func() {
		err = apply()
	})
	return err
}

// Attach 在窗口创建后调用：开始加载数据与封面，订阅应用级事件，并跟踪最大化状态与缩放。
func (a *App) Attach(win *mygo.Window) {
	a.env.Win = win
	a.vibrancy = CreationVibrancy(a.env.Config()) // 与 newMainWindow 创建窗口时带上的材质一致
	if a.env.Svc != nil && a.env.Svc.Plugin != nil {
		a.env.Svc.Plugin.SetThemeModeBridge(appThemeModeBridge{app: a})
	}
	a.subscribe()
	a.startup()
	if a.plugins != nil {
		a.plugins.Attach(win)
	}
	a.env.Covers.Start(win, a.env.Backend.DataDir())
	a.syncScale()
	a.syncOuterWindowSize()
	a.trackMaximisation(win, func() { a.syncScale(); a.syncOuterWindowSize(); win.Invalidate() })
	win.OnMove(func() { a.syncScale(); win.Invalidate() })
	win.OnResize(func() { a.syncOuterWindowSize() })
	go a.perf.SampleMemory(a.hudOn.Load, win.Invalidate)
	a.library.Reload()
	if a.opts.Bench {
		a.bench.Arm()
	}
}

// maximisationEvents 是顶栏跟踪窗口状态用到的查询与事件，实际由 mygo.Window 提供。
type maximisationEvents interface {
	IsMaximized() bool
	OnMaximize(func()) func()
	OnUnmaximize(func()) func()
	OnRestore(func()) func()
}

func (a *App) trackMaximisation(win maximisationEvents, refresh func()) {
	a.maximised = win.IsMaximized()
	// GTK 的 window-state-event 回调可能早于 IsMaximized 属性更新。
	// 以事件表示的新状态为准，避免图标始终落后一次切换。
	win.OnMaximize(func() { a.maximised = true; refresh() })
	win.OnUnmaximize(func() { a.maximised = false; refresh() })
	// Restore 是从最小化恢复，不改变窗口原来的最大化状态。
	win.OnRestore(refresh)
}

func (a *App) syncScale() {
	d := mygo.Screen.DisplayMatching(a.env.Win.Bounds())
	if d.ScaleFactor > 0 {
		a.scale = d.ScaleFactor
	}
}

func (a *App) syncOuterWindowSize() {
	if a.env.Win == nil {
		return
	}
	b := a.env.Win.Bounds()
	cb := a.env.Win.ContentBounds()
	a.mainOuterW, a.mainOuterH = b.Width, b.Height
	// 若首帧尚未跑过 View，先上报初始尺寸让插件尽早读到有效值。
	if a.lastPluginWinSize.ContentWidth == 0 && cb.Width > 0 && cb.Height > 0 {
		a.reportMainWindowSize(plugin.MainWindowSize{
			Width:         b.Width,
			Height:        b.Height,
			ContentWidth:  cb.Width,
			ContentHeight: cb.Height,
			MainWidth:     cb.Width,
		})
	}
}

func (a *App) reportMainWindowSize(sz plugin.MainWindowSize) {
	if sz.Width <= 0 {
		sz.Width = sz.ContentWidth
	}
	if sz.Height <= 0 {
		sz.Height = sz.ContentHeight
	}
	if sz == a.lastPluginWinSize {
		return
	}
	a.lastPluginWinSize = sz
	if a.env.Svc != nil && a.env.Svc.Plugin != nil {
		a.env.Svc.Plugin.UpdateMainWindowSize(sz)
	}
}

// SetScale 供测试在没有窗口时指定缩放。
func (a *App) SetScale(scale float64) { a.scale = scale }

// View 构建整个窗口，对应 routes/__root.tsx：顶栏，下面是侧边栏与路由出口。
func (a *App) View(c *ui.Context) {
	start := time.Now()
	// 缩放后一个 DIP 占 a.scale × zoom 个物理像素：发丝线、吸附到设备像素的尺寸与背景图都按它计算。
	scale := a.scale * a.zoom(c)
	a.plugins.BeginDevelopmentFrame(a.env.Win, c.Zoom())
	t := theme.New(c.Theme().Dark, scale)
	var pluginGlassBg string
	var pluginGlassBlur int
	var pluginGlassOn *bool
	if a.env.Svc != nil && a.env.Svc.Plugin != nil {
		pluginGlassBg, pluginGlassBlur, pluginGlassOn = t.ApplyPluginOverrides(a.env.Svc.Plugin.ThemeOverrides())
	}
	a.env.Theme = t
	a.env.FullBleedTop = false // 页面构建时按需重新设置
	applyTheme(c, t)

	if c.Shortcut(0, ui.KeyF2) {
		a.showHUD = !a.showHUD
	}
	a.hudOn.Store(a.showHUD)
	if c.Shortcut(0, ui.KeyF5) {
		a.bench.Arm()
	}
	total, _ := a.library.Stats()
	a.bench.Step(c, perf.Target{Scroll: &a.library.Scroll().State, Ready: !a.library.Loading(), Items: total})

	winW, winH := c.Size()
	root := c.Root().Background(t.AppBg).TextColor(t.Text)
	// 背景层：absolute inset-0 bg-cover bg-center，filter: blur(background_blur px)，scale(1.1)。图在后台裁好、模糊好，
	// 画在根元素的底色之上、所有子元素之下；还没算好时先露出底色。
	cfg := a.env.Config()
	hideTopBar := a.prepareRoute(c, cfg)
	if a.env.Svc != nil && a.env.Svc.Plugin != nil {
		curMode := "system"
		if cfg != nil && strings.TrimSpace(cfg.Theme) != "" {
			curMode = cfg.Theme
		}
		if !a.lastPluginDarkSet || a.lastPluginDark != t.Dark || a.lastPluginMode != curMode {
			a.lastPluginDarkSet, a.lastPluginDark, a.lastPluginMode = true, t.Dark, curMode
			a.env.Svc.Plugin.UpdateHostTheme(t.Dark)
		}
		if a.lastPluginRoute != a.route.location {
			a.lastPluginRoute = a.route.location
			a.env.Svc.Plugin.UpdateHostRoute(a.route.location)
		}
	}
	hideWindowButtons := runtime.GOOS == "darwin"
	t.TopbarHidden = hideTopBar
	if hideTopBar && !hideWindowButtons {
		t.FloatingControlsHeight = env.TopbarHeight
	}
	topOffset := t.TopOffset(env.TopbarHeight)

	bgReq := covers.BackgroundRequest{W: winW, H: winH, Scale: scale}
	if cfg != nil && cfg.BackgroundEnabled && cfg.BackgroundImage != "" && !t.BgLocked {
		t.SetGlass(cfg.BackgroundOpacity)
		bgReq.Src, bgReq.Blur = cfg.BackgroundImage, float32(cfg.BackgroundBlur)
	}
	if pluginGlassBg != "" && (pluginGlassOn == nil || *pluginGlassOn) {
		bgReq.Src = pluginGlassBg
		if pluginGlassBlur > 0 {
			bgReq.Blur = float32(pluginGlassBlur)
		}
	}
	// 主题插件请求的窗口材质：显示出来时根布局不画底色，材质只从（画半透明着色的）侧边栏透出，
	// 顶栏、主内容区与抽屉仍是各自的不透明底色。
	a.syncMaterial(c, t, cfg, t.Glass || bgReq.Src != "")
	if t.MaterialOn {
		root.Background(ui.Transparent)
	}
	if bmp := a.env.Covers.Background(bgReq); bmp != nil {
		root.Draw(func(p *ui.Painter, r ui.Rect) { p.Image(bmp, r, ui.Cover) })
	}
	// 插件背景装饰层（背景图之上、主布局之下）
	if a.plugins != nil {
		a.plugins.RenderDecorations(c, t, "background", a.router.Path())
	}
	layout := ui.Column(c.Key("layout")).Fill()
	dragOver := a.fileDrop(c, layout)
	layout.Children(func() {
		if !hideTopBar {
			ui.Box(c.Key("topbar-space")).Height(env.TopbarHeight).Shrink(0) // 顶栏在灵动岛之后构建，这里占住它的位置
		}
		ui.Row(c).Grow(1).AlignItems(ui.Stretch).Children(func() {
			bar.SideBar(c, t, bar.SideBarProps{State: &a.sidebar, Router: a.router, Config: cfg, Env: a.env})
			drawerW := a.activeDrawerWidth()
			a.env.MainWidth = winW - a.sidebar.Width() - drawerW
			a.reportMainWindowSize(plugin.MainWindowSize{
				Width:         a.mainOuterW,
				Height:        a.mainOuterH,
				ContentWidth:  int(math.Round(float64(winW))),
				ContentHeight: int(math.Round(float64(winH))),
				MainWidth:     int(math.Round(float64(a.env.MainWidth))),
			})
			// <main>：flex-1 overflow-hidden，玻璃模式下 rgba(var(--main-bg-rgb), background_opacity)
			a.routes(c).Basis(0).Clip().Background(t.MainBg())
			if a.drawerOpen {
				a.workspaceDrawer(c, t, drawerW)
			}
		})
	})
	// 插件前景装饰层（主内容之上、顶栏与弹窗之下）
	if a.plugins != nil {
		a.plugins.RenderDecorations(c, t, "foreground", a.router.Path())
	}
	if dragOver {
		importer.DropOverlay(c, t, topOffset)
	}
	a.dragDrop.View(c, t, func() { // handleImportComplete
		a.library.Reload()
		a.category.Refresh()
		a.home.Refresh()
	})
	for _, n := range a.notices {
		if n.Type == toastDismiss {
			c.CloseToast(n.ID)
			continue
		}
		a.env.Toast(c, n)
	}
	a.notices = nil
	a.settings.Background(c) // 设置页的备份面板收起或离开设置页后，后台结果的提示与安排恢复后的退出照常进行
	a.env.FlushToasts(c)
	win := a.env.Win
	barProps := bar.TopBarProps{
		Maximised:         a.maximised,
		HideWindowButtons: hideWindowButtons,
		OnMinimise:        func() { win.Minimize() },
		OnMaximise:        func() { win.ToggleMaximize() },
		OnClose:           func() { win.Close() },
		PluginItems:       func() { a.topbarPluginItems(c, t) },
	}
	if hideTopBar {
		// 隐藏顶栏时：主内容区顶部叠加渐进式毛玻璃与同底色渐隐，页面声明 FullBleedTop（首页的全屏模糊封面、
		// 详情页贴顶的头图）时渐隐淡出；上方叠加 28px 可拖动区域（避开侧边栏与右上角窗口按钮/滚动条），
		// 放在灵动岛之前以免遮挡灵动岛的点击与拖动。
		// 渐隐动画仅跟随当前页面的滚动，切换页面时从新页面的初始状态开始。
		bar.TopBarFade(c.Key("topbar-fade-"+a.route.location), t, a.sidebar.Width(), !a.env.FullBleedTop)
		rightInset := t.Gutter()
		if !barProps.HideWindowButtons {
			rightInset = bar.WindowControlsWidth
		}
		ui.Box(c.Key("topbar-drag")).Absolute().Top(0).Left(a.sidebar.Width()).Right(rightInset).Height(env.TopbarHeight).DragWindow()
		a.playingIsland(c, t)
	} else {
		a.playingIsland(c, t)
		// TopBar 是 relative z-50，盖在灵动岛（z-45）之上：收起的岛藏在顶栏后面，只在顶栏下方露出 14px。
		ui.Column(c.Key("topbar")).Absolute().Top(0).Left(0).Right(0).Children(func() {
			bar.TopBar(c, t, barProps)
		})
	}
	a.appModals(c, t)
	// 隐藏顶栏时右上角的窗口按钮放在浮层顶层，打开弹窗/抽屉/大图预览时仍可最小化、最大化与关闭窗口。
	if hideTopBar && !barProps.HideWindowButtons {
		ui.Overlay(c, func() {
			ui.Row(c.Key("topbar-controls")).Absolute().Top(0).Right(0).Children(func() {
				bar.WindowControls(c, t, barProps)
			})
		})
	}
	// <AppToaster topOffset={(TOPBAR_HEIGHT + 12) * zoomFactor} />
	// 隐藏顶栏时，非 macOS 右上角仍有浮动的窗口控制按钮，提示仍留在按钮下方避免重叠。
	components.Toaster(c, t, max(topOffset, t.FloatingControlsHeight)+12)
	if a.showHUD {
		a.hud(c)
	}
	a.env.Covers.EndFrame()
	a.perf.ViewCalled(time.Now(), time.Since(start))
}

// appModals 是 App.tsx 在路由之后渲染的 UpdateDialog、TimezoneSelectModal（这里换成了初始设置向导）与
// InstallConfirmModal，都在 #app-modal-root（顶栏下方）里。
func (a *App) appModals(c *ui.Context, t *theme.Theme) {
	if a.env.Svc == nil {
		return
	}
	if info := a.updateInfo; info != nil && info.HasUpdate {
		components.UpdateDialog(c, t, "app-update-dialog", &a.updateDialog, components.UpdateDialogProps{
			Info:      info,
			TopOffset: env.TopbarHeight,
			OnClose:   func() { a.updateInfo = nil },
			OnSkip:    a.skipVersion,
			OnInAppUpdate: func(manifestURL string) {
				update := a.env.Svc.Update
				a.updateDialog.StartInAppUpdate(a.env.Async, func() (*service.UpdateApplyResult, error) {
					return update.DownloadAndApplyUpdate(manifestURL)
				})
			},
		})
	}
	cfg := a.env.Config()
	modal.SetupWizardView(c, t, &a.setup, modal.SetupWizardProps{
		Env:       a.env,
		Open:      a.setupPreview || (cfg != nil && strings.TrimSpace(cfg.TimeZone) == ""),
		Detected:  a.env.Svc.SystemTimeZone,
		TopOffset: env.TopbarHeight,
		OnDone:    func() { a.setupPreview = false },
	})
	modal.InstallConfirmView(c, t, &a.install, modal.InstallConfirmProps{Env: a.env, TopOffset: env.TopbarHeight})
	a.plugins.DialogView(c, t, env.TopbarHeight)
}

// playingIsland 对应根布局的 <PlayingIsland />：显示 activeGameRuntimeId 的运行状态。
func (a *App) playingIsland(c *ui.Context, t *theme.Theme) {
	l := a.launcher
	rt, count, ok := l.Current()
	p := bar.PlayingIslandProps{Env: a.env, Count: count, OnSwitch: l.SelectNext, OnEnd: l.EndSession}
	if ok {
		p.Runtime = &bar.IslandRuntime{Game: rt.Game, SessionID: rt.SessionID, StartTime: rt.StartTime, State: rt.State, ActiveSeconds: rt.ActiveSeconds}
	}
	a.playing.View(c, t, p)
}

// applyTheme 让 MyGo 自带控件（文本框光标、选区、提示等）跟随原版配色。
func applyTheme(c *ui.Context, t *theme.Theme) {
	mt := *c.Theme()
	// MyGo 用 Accent 画文本框光标（没有单独的光标颜色）。原版 caret-color 是 currentColor，
	// 跟输入框文字（TextStrong）一致；neutral-600 在暗色输入框底色上几乎看不见。
	// 应用里没用到其它靠 Accent 着色的 MyGo 自带控件（ui.Link 自己设了颜色）。
	mt.Accent = t.TextStrong
	// MyGo 0.8 起非活动窗口的 Accent 默认褪成灰色；这里的 Accent 只是光标色，保持原样。
	mt.InactiveAccent = mt.Accent
	mt.Text = t.Text
	mt.TextMuted = t.Placeholder
	mt.Background = t.AppBg
	// 所有滚动容器都用 MyGo 原生滚动条，样式还原 ::-webkit-scrollbar。components.ScrollArea 让它常显；
	// 直接用 ui.Scroll 的地方悬停时浮现。
	mt.ScrollbarStyle = t.ScrollbarStyle()
	mt.Scrollbar = mt.ScrollbarStyle.Thumb
	mt.ScrollbarWidth = mt.ScrollbarStyle.ThumbWidth
	mt.Inverse, mt.InverseText = t.TooltipBg, t.TooltipText
	mt.FontSize = theme.TextBase.Size
	if f := theme.ActiveUIFont(); f != "" {
		mt.Font = f
	}
	c.SetTheme(&mt)
}

func (a *App) openWorkspaceDrawer(pluginID, drawerID string, props json.RawMessage) {
	a.drawerOpen = true
	a.drawerPluginID = pluginID
	a.drawerRegID = drawerID
	a.drawerProps = props
	a.drawerWidth = 380
	if a.env.Svc != nil && a.env.Svc.Plugin != nil {
		for _, s := range a.env.Svc.Plugin.Slots(plugin.SlotWorkspaceDrawer) {
			if (pluginID == "" || s.PluginID == pluginID) && s.ID == drawerID {
				a.drawerPluginID = s.PluginID
				if s.DefaultWidth > 0 {
					a.drawerWidth = float32(s.DefaultWidth)
				}
				break
			}
		}
	}
}

func (a *App) closeWorkspaceDrawer() {
	if a.drawerOpen && a.plugins != nil {
		a.plugins.UnmountBySlot(plugin.SlotWorkspaceDrawer)
	}
	a.drawerOpen = false
	a.drawerPluginID = ""
	a.drawerRegID = ""
	a.drawerProps = nil
}

func (a *App) activeDrawerWidth() float32 {
	if !a.drawerOpen {
		return 0
	}
	if a.drawerWidth <= 0 {
		return 380
	}
	return a.drawerWidth
}

func (a *App) workspaceDrawer(c *ui.Context, t *theme.Theme, width float32) {
	if a.plugins == nil || a.env.Svc == nil || a.env.Svc.Plugin == nil {
		return
	}
	title := locales.NativePluginsDrawerTitle()
	for _, s := range a.env.Svc.Plugin.Slots(plugin.SlotWorkspaceDrawer) {
		if s.PluginID == a.drawerPluginID && s.ID == a.drawerRegID {
			if s.Title != "" {
				title = s.Title
			}
			break
		}
	}
	bg, border := t.GlassPanel(t.PanelBg, t.PanelBorder)
	ui.Column(c.Key("workspace-drawer")).Width(width).Shrink(0).Background(bg).
		BorderWidth(0, 0, 0, t.HL).BorderColor(border).Children(func() {
		ui.Row(c).FillWidth().Padding(10, 12).AlignItems(ui.Center).Justify(ui.SpaceBetween).
			BorderWidth(0, 0, t.HL, 0).BorderColor(t.Divider).Children(func() {
			components.Text(c, title, theme.TextSM, theme.WeightSemibold, t.TextStrong).SingleLine()
			btn := better.IconButton(c, t, "drawer-close", "close", 4, false, true)
			btn.Label(locales.NativePluginsClose()).OnClick(a.closeWorkspaceDrawer)
		})
		ui.Box(c).FillWidth().Grow(1).Basis(0).Padding(12).Clip().Children(func() {
			props := map[string]any{"route": a.router.Path()}
			if len(a.drawerProps) > 0 {
				var extra map[string]any
				if json.Unmarshal(a.drawerProps, &extra) == nil {
					for k, v := range extra {
						props[k] = v
					}
				}
			}
			a.plugins.RenderSlot(c, t, plugin.SlotWorkspaceDrawer, a.drawerPluginID, a.drawerRegID, "workspace", props)
		})
	})
}

func (a *App) topbarPluginItems(c *ui.Context, t *theme.Theme) {
	if a.env.Svc == nil || a.env.Svc.Plugin == nil {
		return
	}
	svc := a.env.Svc.Plugin
	for _, slot := range svc.Slots(plugin.SlotTopbarItem) {
		s := slot
		icon := assets.SafeIcon(s.Icon, "puzzle")
		btn := ui.ButtonBase(c.Key("tb-plugin-"+s.PluginID+"-"+s.ID)).Size(32, env.TopbarHeight).Center().FocusRing(false).Label(s.Title)
		col := t.ControlIcon
		if btn.Hovered() {
			btn.Background(t.ControlHover)
		}
		press := func() { svc.InvokeAction(s.PluginID, plugin.SlotTopbarItem, s.ID, nil) }
		a.plugins.DevelopmentButton(s.PluginID, "tb-plugin-"+s.PluginID+"-"+s.ID, s.Title, btn.Bounds(), press)
		btn.OnClick(press).Children(func() {
			components.Icon(c, icon, 15, col)
		})
		if s.Title != "" {
			better.Tooltip(c, t, btn, s.Title)
		}
	}
}

func (a *App) hud(c *ui.Context) {
	total, loaded := a.library.Stats()
	n, avg := a.env.Covers.Decoded()
	cached, cachedBytes := a.env.Covers.Cached()
	perf.HUD(c, a.perf, a.bench, []string{
		fmt.Sprintf("route %s   scale %.2f   zoom %.2f", a.router.Location(), a.scale, c.Zoom()),
		fmt.Sprintf("games %d   loaded %d   covers %d decoded, %d pending", total, loaded, n, a.env.Covers.Pending()),
		fmt.Sprintf("cover cache %d (%.1f MB)", cached, float64(cachedBytes)/(1<<20)),
		fmt.Sprintf("cover load avg %.1f ms", float64(avg.Microseconds())/1000),
	})
}

// Screenshot 等可见封面解码完成后截图并退出，用于和原版逐像素对比（wails-final 标签里的 tools/parity）。
func (a *App) Screenshot(path string) {
	time.Sleep(800 * time.Millisecond)
	for range 60 {
		pending := make(chan int, 1)
		a.env.Win.Update(func() {
			n := a.env.Covers.Pending()
			if a.route.wait.Loading() || a.home.Loading() || a.library.Loading() || a.detail.Loading() || a.categories.Loading() || a.category.Loading() || a.settings.Loading() {
				n++
			}
			pending <- n
		})
		if <-pending == 0 {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	time.Sleep(400 * time.Millisecond)
	data, err := a.env.Win.CapturePage()
	if err == nil {
		err = os.WriteFile(path, data, 0o644)
	}
	if err != nil {
		log.Printf("screenshot: %v", err)
	}
	mygo.App.Quit()
}

// ShowSetupWizard 从第一步重新打开初始设置向导（开发运行的托盘菜单用），已经设置过时区也显示。
// 走完会照常保存所选的设置。可以在任何线程调用。
func (a *App) ShowSetupWizard() {
	open := func() { a.setup, a.setupPreview = modal.SetupWizard{}, true }
	if a.env.Win == nil {
		open()
		return
	}
	a.env.Win.Update(open)
}

// SetDebugState 让截图直接进入某个界面状态：drawer、addmenu、batch、collapsed，picker（首页展开封面选择面板），setup（初始设置向导），
// tab:<key>（详情页的标签页：stats、edit、launch、backup、progress、review），
// 或 settings:<分区>（设置页只展开这个分区并滚到顶部，settings:collapsed 全部收起）。
func (a *App) SetDebugState(state string) {
	switch {
	case state == "picker":
		a.home.SetDebugState(state)
	case state == "setup":
		a.ShowSetupWizard()
	case strings.HasPrefix(state, "settings:"):
		a.settings.SetDebugState(strings.TrimPrefix(state, "settings:"))
	case strings.HasPrefix(state, "tab:"):
		a.detail.SetTab(strings.TrimPrefix(state, "tab:"))
	case state == "collapsed":
		a.sidebar.SetOpen(false)
	default:
		a.library.SetDebugState(state)
	}
}

// fileDrop 对应根布局 data-file-drop-target 与 files-dropped 事件：窗口接受拖进来的文件与文件夹，放下后打开
// DragDropImportModal。返回是否正在拖着文件经过窗口（isDragOver）；导入弹窗打开期间不显示提示，也不接受新的拖放。
func (a *App) fileDrop(c *ui.Context, target ui.Element) bool {
	if a.env.Svc == nil || a.env.Svc.Import == nil {
		return false
	}
	opts := transfer.DropOptions{Formats: []transfer.Format{transfer.FileList}, Operations: transfer.Copy}
	_, over := ui.DataDragOver(target, opts)
	if drop, ok := ui.DropData(target, opts); ok && !a.dragDrop.Active() {
		paths, err := drop.Data.Files()
		if err != nil {
			log.Printf("drop: read files: %v", err)
		} else {
			a.dragDrop.Drop(c, paths)
		}
	}
	return over && !a.dragDrop.Active()
}
