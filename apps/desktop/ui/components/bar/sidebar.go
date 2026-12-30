package bar

import (
	"log"
	"math"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/appconf"
	"lunabox/backend/plugin"
	"lunabox/desktop/ui/assets"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
	"lunabox/desktop/ui/timefmt"
)

const (
	sidebarOpenWidth   = 256 // 16rem，也是拖动调整时的最小宽度
	sidebarClosedWidth = 64  // 4rem
	sidebarMaxWidth    = 360 // 拖动调整的最大宽度
	sidebarMainMin     = 600 // 拖宽侧边栏时给主内容区留的最小宽度
	sidebarGrip        = 6   // 右边缘拖动条的宽度
	pluginNavFadeH     = 28  // 插件侧边栏区域上下边缘渐隐高度
)

// Sidebar 是侧边栏的展开状态。
type Sidebar struct {
	Open        bool
	delayedOpen bool      // 底部按钮的布局，在淡出一半时才切换
	fadeAt      time.Time // 切换开始的时间
	toggled     bool      // 刚切换，下一次构建时以 c.Now() 作为 fadeAt
	width       float32   // 当前动画中的宽度

	openWidth   float32 // 展开时的宽度（sidebar_width），用户拖动右边缘调整
	closedWidth float32 // 收起时的宽度：默认 sidebarClosedWidth，macOS 隐藏顶栏时按红绿灯宽度对称撑开
	maxWidth    float32 // 当前窗口下展开宽度的上限
	resizing  bool    // 正在拖动右边缘
	dragWidth float32 // 拖动中指针所在的宽度，不受上下限约束，拖出范围再拖回来时边缘仍跟着指针

	pluginScroll ui.ScrollState // 插件导航区域的纵向滚动状态
	Cloud        CloudSync      // 底部云同步按钮的状态
}

// NewSidebar 按配置的 sidebar_open、sidebar_width 创建状态；width 为 0 时用默认宽度。
func NewSidebar(open bool, width int) Sidebar {
	s := Sidebar{Open: open, delayedOpen: open, openWidth: float32(width), maxWidth: sidebarMaxWidth}
	s.openWidth = s.clampWidth(s.openWidth)
	s.width = s.target()
	return s
}

// OpenWidth 是展开时的宽度，保存配置时写进 sidebar_width。
func (s *Sidebar) OpenWidth() int {
	return int(s.openWidth + 0.5)
}

// Toggle 展开或收起。
func (s *Sidebar) Toggle() {
	s.Open = !s.Open
	s.toggled = true
}

// SetOpen 立即切换到目标状态，不播放动画（截图调试用）。
func (s *Sidebar) SetOpen(open bool) {
	s.Open, s.delayedOpen, s.fadeAt, s.toggled = open, open, time.Time{}, false
	s.width = s.target()
}

// Width 是当前帧（动画中）的宽度，主内容区据此计算网格列数。
func (s *Sidebar) Width() float32 {
	if s.width == 0 {
		return s.target()
	}
	return s.width
}

// target 是当前状态下侧边栏应有的宽度：收起时取 closedWidth（默认 64，macOS 隐藏顶栏时按红绿灯对称撑开），
// 展开时取用户调整的宽度（受当前窗口的上限约束）。
func (s *Sidebar) target() float32 {
	if !s.Open {
		if s.closedWidth > sidebarClosedWidth {
			return s.closedWidth
		}
		return sidebarClosedWidth
	}
	return s.clampWidth(s.openWidth)
}

// clampWidth 把展开宽度限制在 [sidebarOpenWidth, maxWidth]，0 视为默认宽度。
func (s *Sidebar) clampWidth(w float32) float32 {
	if w == 0 {
		return sidebarOpenWidth
	}
	return min(max(w, sidebarOpenWidth), max(s.maxWidth, sidebarOpenWidth))
}

type navItem struct {
	path  string
	label func() string // 每帧按当前语言取
	icon  string
}

var navItems = []navItem{
	{env.PathHome, locales.SideBarHome, "home"},
	{env.PathLibrary, locales.SideBarLibrary, "gamepad-variant"},
	{env.PathStats, locales.SideBarStats, "chart-bar"},
	{env.PathCategories, locales.SideBarCategories, "format-list-bulleted"},
	{env.PathPlugins, locales.NativeSideBarPlugins, "puzzle"},
}

// SideBarProps 是侧边栏的输入。导航用 Router：当前路径决定高亮，点击 Push 对应路径。
type SideBarProps struct {
	State  *Sidebar
	Router *ui.Router
	Config *appconf.AppConfig // 云同步状态，可为 nil
	Env    *env.Env           // 立即同步用的服务与提示；测试里可为 nil
}

// SideBar 对应 SideBar.tsx。开启自定义背景时底色是 rgba(var(--sidebar-bg-rgb), bgOpacity)，
// 右边框 border-white/20 dark:border-white/10（没有 backdrop-blur）。主题插件请求的窗口材质显示出来时
// （t.MaterialOn），底色换成插件的有色半透明着色，透出后面的系统磨砂材质。
func SideBar(c *ui.Context, t *theme.Theme, p SideBarProps) {
	s := p.State
	now := c.Now()

	bg, border := t.SidebarBg, t.SidebarBorder
	switch {
	case t.MaterialOn:
		bg = t.SidebarTint
	case t.Glass:
		bg, border = t.SidebarBg.Alpha(t.BgOpacity), t.Pick(theme.White.Alpha(0.2), theme.White.Alpha(0.1))
	}
	aside := ui.Column(c).Shrink(0).Background(bg).BorderWidth(0, t.HL, 0, 0).BorderColor(border)
	// 拖宽侧边栏时给主内容区留出 sidebarMainMin；窗口太小时退回最小宽度。
	winW, _ := c.Size()
	s.maxWidth = min(sidebarMaxWidth, winW-sidebarMainMin)

	// transition-all duration-300 的标签/标题，展开程度 0..1
	reveal := aside.AnimateWith("reveal", theme.Bool(s.Open), 300*time.Millisecond, theme.EaseTailwind)

	// 底部按钮：先淡出 150ms，再切换布局并淡入（SideBar.tsx 的 isFading/delayedOpen）。
	fadeOpacity := float32(1)
	if s.toggled {
		s.fadeAt, s.toggled = now, false
	}
	if !s.fadeAt.IsZero() {
		since := now.Sub(s.fadeAt)
		if since < 150*time.Millisecond {
			fadeOpacity = 0
			c.After(150*time.Millisecond - since)
		} else {
			s.delayedOpen = s.Open
			s.fadeAt = time.Time{}
		}
	}

	var tb ui.TitleBar
	if t.TopbarHidden {
		tb = c.TitleBar()
	}
	macInset := tb.Bottom > 0
	if macInset {
		s.closedWidth = trafficLightClosedWidth(tb)
	} else {
		s.closedWidth = sidebarClosedWidth
	}

	aside.Children(func() {
		if macInset {
			ui.Box(c.Key("traffic-light-space")).Height(max(tb.Height, tb.Bottom)).Shrink(0).DragWindow()
		}
		headerH := float32(64)
		navPadTop := float32(16)
		if macInset {
			headerH, navPadTop = 48, 12
		}
		sidebarHeader(c, t, s, reveal, headerH)
		// 收起态宽度大于 64px（macOS 隐藏顶栏）时增大导航列左右内边距，使 48px 图标按钮在收起栏内水平居中。
		navPadX := float32(8) + max(0, s.closedWidth-sidebarClosedWidth)/2*(1-reveal)
		pluginSlots := mainPluginSlots(p.Env)
		ui.Column(c).Grow(1).MinHeight(0).Children(func() {
			navPadBottom := float32(16)
			if len(pluginSlots) > 0 {
				navPadBottom = 10
			}
			ui.Column(c.Key("nav-main")).Shrink(0).Padding(navPadTop, navPadX, navPadBottom, navPadX).Gap(8).Children(func() {
				for _, item := range navItems {
					navLink(c, t, p.Router, item, reveal, !s.Open, nil)
				}
			})
			if len(pluginSlots) > 0 {
				sidebarPluginNav(c, t, p, pluginSlots, navPadX, border, reveal)
			} else {
				s.pluginScroll = ui.ScrollState{}
			}
		})
		sidebarFooter(c, t, p, fadeOpacity)
		if s.Open {
			sidebarResizer(c, p)
		} else if s.resizing {
			endResize(p) // 拖动中收起了侧边栏
		}
	})
	if s.resizing {
		// 拖动时宽度直接跟着指针，不走展开/收起的过渡。
		s.width = aside.Jump("width", s.target())
	} else {
		// style={{ transition: "width 300ms ease" }}
		s.width = aside.AnimateWith("width", s.target(), 300*time.Millisecond, theme.EaseCSS)
	}
	aside.Width(s.width)
}

// endResize 结束拖动并保存 sidebar_width（PatchConfig 通过 env.SidebarState 写入当前的宽度）。
func endResize(p SideBarProps) {
	p.State.resizing = false
	if p.Env == nil {
		return
	}
	if err := p.Env.PatchConfig(func(*appconf.AppConfig) {}); err != nil {
		log.Printf("sidebar: failed to save width: %v", err)
	}
}

// sidebarResizer 是展开时右边缘的拖动条：拖动调整展开宽度（sidebarOpenWidth 到 maxWidth），
// 松开时保存到 sidebar_width。
func sidebarResizer(c *ui.Context, p SideBarProps) {
	s := p.State
	grip := ui.Box(c.Key("resizer")).Absolute().Top(0).Bottom(0).Right(0).Width(sidebarGrip).Cursor(ui.CursorResizeEW)
	dx, _, pressed := grip.Dragged()
	switch {
	case pressed:
		if !s.resizing {
			s.resizing, s.dragWidth = true, s.target()
		}
		s.dragWidth += dx
		s.openWidth = s.clampWidth(s.dragWidth)
	case s.resizing:
		endResize(p)
	}
}

// trafficLightClosedWidth 计算 macOS 隐藏顶栏时侧边栏收起态的最小宽度：
// 红绿灯左上边距相等（tb.Height - tb.Bottom，已由框架按 zoom 换算），右侧留同等宽度让三枚圆点水平居中、不戳出侧边栏边界。
func trafficLightClosedWidth(tb ui.TitleBar) float32 {
	if tb.Left <= 0 {
		return sidebarClosedWidth
	}
	symPad := max(float32(0), tb.Height-tb.Bottom)
	return max(float32(sidebarClosedWidth), float32(math.Ceil(float64(tb.Left+symPad))))
}

func sidebarHeader(c *ui.Context, t *theme.Theme, s *Sidebar, reveal, height float32) {
	header := ui.Row(c).Height(height).PaddingX(12).Shrink(0)
	if t.TopbarHidden {
		header.DragWindow()
	}
	header.Children(func() {
		// 品牌标志可由主题插件替换或隐藏（brand），两者都隐藏时只留展开/收起按钮。
		icon, wordmark := brandIcon(t), brandWordmark(t)
		// opacity-100 max-w-[200px] pl-1 ↔ opacity-0 max-w-0 pl-0
		if icon != nil || wordmark != nil {
			ui.Row(c).Gap(4).Clip().MaxWidth(200*reveal).Padding(0, 0, 0, 4*reveal).Opacity(reveal).Shrink(1).Children(func() {
				if icon != nil {
					brandImage(c, icon, 32).Shrink(0)
				}
				if wordmark != nil {
					brandImage(c, wordmark, 24).Shrink(0)
				}
			})
		}
		justify := ui.Center
		if s.Open {
			justify = ui.End
		}
		ui.Row(c).Grow(1).MinWidth(40).Justify(justify).Children(func() {
			btn := better.IconButton(c, t, "toggle", "menu", 8, false, true)
			btn.Label(locales.SideBarToggle()).OnClick(s.Toggle)
		})
	})
}

// active 与 TanStack Router 的 activeProps 一致：完整匹配，或在其下的子路径（首页只完整匹配）。
func active(r *ui.Router, path string) bool {
	cur := r.Path()
	if path == env.PathHome {
		return cur == path
	}
	return cur == path || len(cur) > len(path) && cur[:len(path)] == path && cur[len(path)] == '/'
}

// mainPluginSlots 返回显示在侧边栏主导航下方的插件页面插槽（排除 group == "bottom"）。
func mainPluginSlots(e *env.Env) []plugin.SlotRegistration {
	if e == nil || e.Svc == nil || e.Svc.Plugin == nil {
		return nil
	}
	var out []plugin.SlotRegistration
	for _, slot := range e.Svc.Plugin.Slots(plugin.SlotSidebarPage) {
		if slot.Group == "bottom" {
			continue
		}
		out = append(out, slot)
	}
	return out
}

// sidebarPluginNav 渲染固定导航下方的分隔线与可纵向滚动的插件导航区：
// 隐藏滚动条，仅在对应方向还能继续滚动时给边缘叠加透明渐隐遮罩；点到边缘渐隐里的条目时平滑滚入视野。
func sidebarPluginNav(c *ui.Context, t *theme.Theme, p SideBarProps, slots []plugin.SlotRegistration, navPadX float32, border ui.Color, reveal float32) {
	ui.Box(c.Key("plugin-nav-divider")).Height(t.HL).Shrink(0).
		Margin(0, navPadX+4, 0, navPadX+4).Background(border)

	st := &p.State.pluginScroll
	sc := ui.Scroll(c.Key("plugin-nav")).Grow(1).MinHeight(0).
		Padding(10, navPadX, 8, navPadX).Gap(8).
		TrackScroll(st).Scrollbars(false)

	view := sc.LayoutBounds()
	canUp := st.Y > 1
	canDown := st.Y < st.MaxY-1
	fadeH := min(pluginNavFadeH, view.H*0.35)
	if view.H > 0 && (canUp || canDown) {
		solid := ui.RGB(0, 0, 0)
		top, bottom := solid, solid
		if canUp {
			top = ui.Transparent
		}
		if canDown {
			bottom = ui.Transparent
		}
		f := fadeH / view.H
		sc.MaskLinearGradient(ui.LinearGradient{Angle: 180, Stops: []ui.GradientStop{
			{Color: top, At: 0},
			{Color: solid, At: f},
			{Color: solid, At: 1 - f},
			{Color: bottom, At: 1},
		}})
	}
	// 首帧布局或尺寸/溢出变化后立即重绘一帧，让渐隐遮罩与当前可滚动状态对齐。
	sc.Draw(func(_ *ui.Painter, r ui.Rect) {
		nowUp := st.Y > 1
		nowDown := st.Y < st.MaxY-1
		if nowUp != canUp || nowDown != canDown || (r.H != view.H && (nowUp || nowDown)) {
			c.Invalidate()
		}
	})

	revealItem := func(b ui.Rect) {
		if view.H <= 0 || b.H <= 0 {
			return
		}
		lo, hi := view.Y+fadeH, view.Y+view.H-fadeH
		switch {
		case b.Y < lo && canUp:
			st.ScrollTo(0, max(st.Y-(lo-b.Y), 0), ui.Smooth)
		case b.Y+b.H > hi && canDown:
			st.ScrollTo(0, min(st.Y+(b.Y+b.H-hi), st.MaxY), ui.Smooth)
		}
	}

	sc.Children(func() {
		for _, slot := range slots {
			title := slot.Title
			if title == "" {
				title = slot.ID
			}
			icon := assets.SafeIcon(slot.Icon, "puzzle")
			navLink(c, t, p.Router, navItem{
				path:  env.PluginPagePath(slot.PluginID, slot.ID),
				label: func() string { return title },
				icon:  icon,
			}, reveal, !p.State.Open, revealItem)
		}
	})
}

func navLink(c *ui.Context, t *theme.Theme, r *ui.Router, item navItem, reveal float32, showTooltip bool, onSelect func(ui.Rect)) {
	on := active(r, item.path)
	label := item.label()
	link := ui.ButtonBase(c.Key(item.path)).Padding(8).Radius(t.ControlRadius(12)).AlignItems(ui.Center).
		Justify(ui.Start).Shrink(0).FocusRing(false).Label(label)
	color := t.NavText
	switch {
	case on:
		link.Background(t.IfGlass(t.NavActiveBg, theme.White.Alpha(0.2), theme.Black.Alpha(0.2)))
		color = t.NavActive
	case link.Hovered():
		link.Background(t.IfGlass(t.NavHover, theme.White.Alpha(0.1), theme.Black.Alpha(0.1)))
	}
	link.Transition(theme.ColorsTransition(150 * time.Millisecond))
	color = link.AnimateColor("text", color, theme.Tween(150*time.Millisecond))
	bounds := link.LayoutBounds()
	link.OnClick(func() {
		r.Push(item.path)
		if onSelect != nil {
			onSelect(bounds)
		}
	}).Children(func() {
		ui.Box(c).Size(32, 32).Center().Shrink(0).Children(func() {
			components.Icon(c, item.icon, 20, color)
		})
		// w-[120px] ml-2 opacity-100 ↔ w-0 ml-0 opacity-0
		ui.Row(c).Width(120*reveal).Margin(0, 0, 0, 8*reveal).Opacity(reveal).Clip().Shrink(0).Children(func() {
			components.Text(c, label, theme.TextBase, theme.WeightNormal, color).NoWrap().Shrink(0)
		})
	})
	if showTooltip && label != "" {
		better.TooltipRight(c, t, link, label)
	}
}

func sidebarTooltip(c *ui.Context, t *theme.Theme, open bool, anchor ui.Element, content string) {
	if content == "" {
		return
	}
	if open {
		better.Tooltip(c, t, anchor, content)
	} else {
		better.TooltipRight(c, t, anchor, content)
	}
}

func sidebarFooter(c *ui.Context, t *theme.Theme, p SideBarProps, opacity float32) {
	ui.Box(c).Padding(16).Shrink(0).Children(func() {
		var row ui.Element
		if p.State.delayedOpen {
			row = ui.Row(c).Justify(ui.End).Gap(4)
		} else {
			row = ui.Column(c).AlignItems(ui.Center).Gap(8)
		}
		op := row.AnimateWith("fade", opacity, 150*time.Millisecond, theme.EaseTailwind)
		row.Opacity(op).Children(func() {
			if p.Env != nil && p.Env.Svc != nil && p.Env.Svc.Plugin != nil {
				for _, slot := range p.Env.Svc.Plugin.Slots(plugin.SlotSidebarPage) {
					if slot.Group != "bottom" {
						continue
					}
					s := slot
					title := s.Title
					if title == "" {
						title = s.ID
					}
					path := env.PluginPagePath(s.PluginID, s.ID)
					icon := assets.SafeIcon(s.Icon, "puzzle")
					pb := better.IconButton(c, t, "plugin-nav-"+s.PluginID+"-"+s.ID, icon, 10, active(p.Router, path), true)
					pb.Label(title).OnClick(func() { p.Router.Push(path) })
					sidebarTooltip(c, t, p.State.Open, pb, title)
				}
			}
			cloudSyncButton(c, t, p)

			dl := better.IconButton(c, t, "downloads", "download", 10, active(p.Router, env.PathDownloads), true)
			dl.Label(locales.DownloadsTitle()).OnClick(func() { p.Router.Push(env.PathDownloads) })
			sidebarTooltip(c, t, p.State.Open, dl, locales.DownloadsTitle())

			st := better.IconButton(c, t, "settings", "cog", 10, active(p.Router, env.PathSettings), true)
			st.Label(locales.SettingsTitle()).OnClick(func() { p.Router.Push(env.PathSettings) })
			sidebarTooltip(c, t, p.State.Open, st, locales.SettingsTitle())
		})
	})
}

// cloudSyncButton 对应侧边栏的云同步按钮（点击立即同步，useCloudSync 的 handleSyncNow）与悬停面板。
func cloudSyncButton(c *ui.Context, t *theme.Theme, p SideBarProps) {
	cfg := p.Config
	s := &p.State.Cloud
	serviceOn := cfg != nil && cfg.CloudBackupEnabled
	syncOn := serviceOn && cfg.CloudSyncEnabled

	btn := ui.ButtonBase(c.Key("cloud")).Padding(10).Radius(t.ControlRadius(12)).Center().FocusRing(false).Label(locales.SideBarCloudSync())
	s.track(p.Env, cfg, syncOn && btn.Hovered())
	st := s.effective(cfg)
	busy := s.busy(st)
	configured := s.configured(cfg, st)

	name, color := "cloud-sync-outline", t.NavText
	switch {
	case !serviceOn:
		name, color = "cloud-off-outline", t.TextFaint
	case !syncOn:
		name, color = "cloud-outline", t.TextFaint
	case busy:
		name = "loading"
	case st.LastSyncStatus == "success":
		name, color = "cloud-check-outline", theme.Success500
	case st.LastSyncStatus == "failed":
		name, color = "cloud-alert-outline", theme.Error500
	}

	if syncOn && btn.Hovered() {
		btn.Background(t.IfGlass(t.NavHover, theme.White.Alpha(0.1), theme.Black.Alpha(0.1)))
	}
	if !s.canSyncNow(cfg) {
		btn.Opacity(0.75) // canSyncNow 为假时 opacity-75
	}
	if syncOn {
		btn.OnClick(func() { s.syncNow(c, p.Env, cfg) })
	}
	btn.Transition(theme.ColorsTransition(150 * time.Millisecond)).Children(func() {
		if name == "loading" {
			components.Spinner(c, 20, color)
		} else {
			components.Icon(c, name, 20, color)
		}
	})
	if !syncOn {
		sidebarTooltip(c, t, p.State.Open, btn, locales.SideBarCloudSync())
		return
	}
	show := btn.AnimateWith("panel", theme.Bool(btn.Hovered()), 200*time.Millisecond, theme.EaseTailwind)
	if show == 0 {
		return
	}
	ui.Overlay(c, func() {
		// glass-panel，data-glass:bg-white/78 data-glass:dark:bg-black/42
		_, border := t.GlassPanel(ui.Transparent, t.Pick(theme.Brand200.Alpha(0.8), theme.Brand700.Alpha(0.8)))
		panel := ui.Column(c).Width(176).Padding(10).Gap(8).Radius(t.PanelRadius(8)).
			Background(t.IfGlass(t.Pick(theme.White.Alpha(0.92), theme.Brand900.Alpha(0.88)), theme.White.Alpha(0.78), theme.Black.Alpha(0.42))).
			Border(t.HL, border).Opacity(show).PassThrough()
		if !t.Glass {
			panel.Shadow(0, 10, 15, -3, ui.RGBA(0, 0, 0, 0.1)).Shadow(0, 4, 6, -4, ui.RGBA(0, 0, 0, 0.1))
		}
		if p.State.Open {
			// bottom-full left-1/2 mb-3 -translate-x-1/2，悬停时 translate-y-2 → 0
			panel.AttachTo(btn, ui.AnchorTop, ui.AnchorBottom).Translate(0, -12+8*(1-show))
		} else {
			panel.AttachTo(btn, ui.AnchorBottomRight, ui.AnchorBottomLeft).Translate(12+8*(1-show), 0)
		}
		small := theme.FontStep{Size: 10, Line: 15}
		tiny := theme.FontStep{Size: 9, Line: 13.5}
		panel.Children(func() {
			// flex flex-col items-start gap-1.5
			ui.Column(c).Gap(6).AlignItems(ui.Start).Children(func() {
				components.Text(c, locales.SideBarCloudSync(), small, theme.WeightMedium, t.TextMuted).NoWrap()
				ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
					if !configured {
						components.Text(c, locales.SettingsCloudBackupSyncNotConfigured(), tiny, theme.WeightMedium, t.Pick(theme.Warning600, theme.Warning400)).Shrink(1)
					}
					label, bg, fg, ring := cloudStatus(st.LastSyncStatus, t)
					components.Text(c, label, tiny, theme.WeightSemibold, fg).Padding(2, 6).Radius(999).Background(bg).Border(1, ring)
				})
			})
			if busy {
				// m-0 text-[10px] font-medium leading-4 text-brand-600 dark:text-brand-300
				components.Text(c, cloudSyncDetail(st), theme.FontStep{Size: 10, Line: 16}, theme.WeightMedium, t.Pick(theme.Brand600, theme.Brand300))
			}
			ui.Column(c).Gap(4).Children(func() {
				components.Text(c, locales.SettingsCloudBackupSyncLastTimeLabel(), small, theme.WeightNormal, t.TextFaint).NoWrap()
				when := formatCloudTime(st.LastSyncTime, timefmt.Location(cfg))
				components.Text(c, when, small, theme.WeightMedium, t.Text).NoWrap()
			})
			if st.LastSyncError != "" {
				// mt-0.5 max-w-[12rem] text-[9px] leading-3 text-error-600 dark:text-error-400
				components.Text(c, st.LastSyncError, theme.FontStep{Size: 9, Line: 12}, theme.WeightNormal, t.Pick(theme.Error600, theme.Error400)).
					Margin(2, 0, 0, 0).MaxWidth(192)
			}
		})
	})
}

// cloudStatus 对应 utils/cloudSync.ts 的 getCloudSyncStatusLabel 与 getCloudSyncStatusClass（ring-1 画成 1px 边框）。
func cloudStatus(status string, t *theme.Theme) (label string, bg, fg, ring ui.Color) {
	switch status {
	case "success":
		return locales.SettingsCloudBackupSyncStatusSuccess(), t.Pick(theme.Success100, theme.Success900.Alpha(0.4)), t.Pick(theme.Success700, theme.Success300), t.Pick(theme.Success200, theme.Success800.Alpha(0.6))
	case "failed":
		return locales.SettingsCloudBackupSyncStatusFailed(), t.Pick(theme.Error100, theme.Error900.Alpha(0.4)), t.Pick(theme.Error700, theme.Error300), t.Pick(theme.Error200, theme.Error800.Alpha(0.6))
	case "syncing":
		return locales.SettingsCloudBackupSyncStatusSyncing(), t.Pick(theme.Warning100, theme.Warning900.Alpha(0.4)), t.Pick(theme.Warning700, theme.Warning300), t.Pick(theme.Warning200, theme.Warning800.Alpha(0.6))
	}
	return locales.SettingsCloudBackupSyncStatusIdle(), t.Pick(theme.Brand100, theme.Brand700.Alpha(0.7)), t.Pick(theme.Brand700, theme.Brand200), t.Pick(theme.Brand200, theme.Brand600.Alpha(0.7))
}

// formatCloudTime 对应 formatCloudSyncTime：没有同步过时是 syncNever，否则是不带秒的本地日期时间。
func formatCloudTime(s string, loc *time.Location) string {
	if s == "" {
		return locales.SettingsCloudBackupSyncNever()
	}
	ts, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return s
	}
	return timefmt.DateTimeMinutes(ts, loc)
}
