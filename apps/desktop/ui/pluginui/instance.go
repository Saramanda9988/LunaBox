// Package pluginui 在界面线程上管理插件插槽实例、描述树缓存、输入框状态、白名单组件渲染、
// 全局装饰层与插件独立悬浮窗。
// 遵循线程规则：界面线程从不同步等待 JS，只读缓存树、只投递事件消息。
package pluginui

import (
	"container/list"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/env"
)

const inputDebounce = 150 * time.Millisecond

// InputState 为每个 (实例, key) 保存一份 Go 侧持有的 *string，避免输入法候选与光标受插件往返影响。
type InputState struct {
	Value        string
	LastSent     string
	Dirty        bool
	DirtyAt      time.Time
	PendingEvent string
}

// scrollAutoState 记录带 autoScrollBottom 的 ScrollArea 的贴底跟踪状态，
// 让用户在底部时随新内容自动贴底、向上滚动后立刻解除贴底而不再被强行拉回。
type scrollAutoState struct {
	pinned      bool
	initialized bool
	lastVersion uint64
	lastMaxY    float32
}

// Instance 表示一个正在挂载的插件插槽或独立窗口实例，只在界面线程上读写。
type Instance struct {
	ID       string
	PluginID string
	SlotName string
	RegID    string
	PropsKey string

	Tree    *plugin.UINode
	Version uint64
	Error   string

	Inputs        map[string]*InputState
	Scrolls       map[string]*components.ScrollBar
	ScrollAuto    map[string]*scrollAutoState
	Splits        map[string]*splitState
	Popovers      map[string]*popoverState
	Collapsibles  map[string]*bool
	Menus         map[string]*bool
	Sliders       map[string]*sliderState
	RangeSliders  map[string]*rangeSliderState
	DatePickers   map[string]*datePickerState
	ColorPickers  map[string]*colorPickerState
	Comboboxes    map[string]*comboboxState
	Markdowns     map[string]*markdownState
	ImageNotified map[string]string
	PreviewSrc    string
	PreviewOpen   bool
}

// Pending 表示插件尚未提交首帧。空内容也会递增版本，首次渲染抛出异常时版本可能仍为零。
func (inst *Instance) Pending() bool {
	return inst.Version == 0 && inst.Tree == nil && inst.Error == ""
}

// FirstRender 限制页面等待插件首次响应的时间，超时后本次访问保留原生布局。
type FirstRender struct {
	since    time.Time
	TimedOut bool
}

func (w *FirstRender) Loading() bool { return !w.since.IsZero() }

func (w *FirstRender) Elapsed(c *ui.Context) time.Duration { return c.Now().Sub(w.since) }

func (w *FirstRender) Wait(c *ui.Context, pending bool) bool {
	if !pending || w.TimedOut {
		w.since = time.Time{}
		return false
	}
	if w.since.IsZero() {
		w.since = c.Now()
	}
	const timeout = 10 * time.Second
	if wait := timeout - c.Now().Sub(w.since); wait > 0 {
		c.After(wait)
		return true
	}
	w.since, w.TimedOut = time.Time{}, true
	return false
}

// HostCallbacks 由 ui.App 注入，处理插件发起的全局 UI 动作（抽屉、导入弹窗、导航等）。
type HostCallbacks struct {
	OnStateChanged    func()
	OnOpenDrawer      func(pluginID, drawerID string, props json.RawMessage)
	OnCloseDrawer     func()
	OnOpenImportModal func(props json.RawMessage)
	OnMainWindowCmd   func(action string)
}

// activeViewport 记录当前正在渲染的 ScrollArea 视口坐标范围（含缓冲），
// 用于让视口外的图片跳过磁盘/网络解码，直到滚动靠近视口再按需加载。
type activeViewport struct {
	active    bool
	measuring bool
	hasY      bool
	top       float32
	bottom    float32
	hasX      bool
	left      float32
	right     float32
}

// Manager 持有所有插件 UI 实例、独立子窗口与图片缓存，随 ui.App 存活。
type Manager struct {
	env       *env.Env
	callbacks HostCallbacks

	frames      map[int]*devFrame
	recording   *devFrame
	viewport    activeViewport
	generations map[[3]string]uint64 // (slot, plugin, registration) -> active generation
	instances   map[string]*Instance // instanceID -> *Instance
	windows     map[string]*pluginWindow
	dialogs     []*pendingDialog // ctx.ui.confirm / select，按请求顺序逐个显示

	unsubTree   func()
	unsubUI     func()
	unsubState  func()
	unsubAction func()
	unsubWinCmd func()

	imgMu       sync.Mutex
	imgCache    map[string]*list.Element
	imgLRU      *list.List
	imgBytes    int64
	svgCache    map[string]*ui.SVG
	imgLoading  map[string]bool
	imgFailed   map[string]time.Time
	imgDisk     *imageDiskCache
	decodeSlots chan struct{}

	// 开发模式判断（决定未知组件与错误边界是否展示详细错误信息）
	DevMode bool
}

// New 创建插件界面管理器。
func New(e *env.Env, cb HostCallbacks) *Manager {
	return &Manager{
		env:         e,
		callbacks:   cb,
		instances:   make(map[string]*Instance),
		windows:     make(map[string]*pluginWindow),
		imgCache:    make(map[string]*list.Element),
		imgLRU:      list.New(),
		svgCache:    make(map[string]*ui.SVG),
		imgLoading:  make(map[string]bool),
		imgFailed:   make(map[string]time.Time),
		decodeSlots: make(chan struct{}, pluginImageDecodeCap),
		DevMode:     mygo.IsDev(),
	}
}

// Attach 订阅后端插件服务推送的描述树、UI 注册变更、动作与窗口指令，全部通过 Win.Update 切回界面线程。
func (m *Manager) Attach(win *mygo.Window) {
	m.imgMu.Lock()
	if m.imgDisk == nil {
		m.imgDisk = openImageDiskCache()
		if d := m.imgDisk; d != nil {
			go d.prune(pluginImageDiskBudget)
		}
	}
	m.imgMu.Unlock()

	if m.env == nil || m.env.Svc == nil || m.env.Svc.Plugin == nil {
		return
	}
	svc := m.env.Svc.Plugin
	runOnUI := func(fn func()) {
		if win == nil {
			fn()
			return
		}
		win.Update(fn)
	}

	m.unsubTree = svc.SubscribeTreeUpdates(func(u plugin.UITreeUpdate) {
		runOnUI(func() {
			m.applyTreeUpdate(u)
		})
	})
	registrationsChanged := func() {
		runOnUI(func() {
			m.syncRegistrations()
			m.syncFonts()
			if m.callbacks.OnStateChanged != nil {
				m.callbacks.OnStateChanged()
			}
			if win != nil {
				win.Invalidate()
			}
		})
	}
	m.unsubUI = svc.SubscribeUIChanges(registrationsChanged)
	m.unsubState = svc.SubscribeState(registrationsChanged)
	m.syncRegistrations()
	m.unsubAction = svc.SubscribeActions(func(a plugin.UIAction) {
		runOnUI(func() {
			m.handleAction(a)
		})
	})
	m.unsubWinCmd = svc.SubscribeWindowCommands(func(cmd plugin.WindowCommand) {
		runOnUI(func() {
			m.handleWindowCommand(cmd)
		})
	})
	m.syncFonts()
}

// 只在注册或插件状态变化时读取注册表。热重载可能在两帧之间完成，同名注册也要重新挂载。
// 整页接管由路由持有实例并检查 Generation，独立窗口由窗口指令管理。
func (m *Manager) syncRegistrations() {
	svc := m.env.Svc.Plugin
	next := make(map[[3]string]uint64)
	for _, s := range svc.Slots("") {
		if s.Ready() && s.HasRender {
			next[[3]string{s.SlotName, s.PluginID, s.ID}] = s.Generation
		}
	}
	for _, d := range svc.Decorations() {
		if d.Ready() && d.HasRender {
			next[[3]string{plugin.SlotAppDecoration, d.PluginID, d.ID}] = d.Generation
		}
	}
	for id, inst := range m.instances {
		if strings.HasPrefix(inst.SlotName, "page.") || strings.HasPrefix(id, "window:") {
			continue
		}
		key := [3]string{inst.SlotName, inst.PluginID, inst.RegID}
		if gen, ok := next[key]; !ok || gen != m.generations[key] {
			m.Unmount(id)
		}
	}
	m.generations = next
}

// Close 取消全部订阅并关闭所有插件子窗口。
func (m *Manager) Close() {
	if m.unsubTree != nil {
		m.unsubTree()
	}
	if m.unsubUI != nil {
		m.unsubUI()
	}
	if m.unsubState != nil {
		m.unsubState()
	}
	if m.unsubAction != nil {
		m.unsubAction()
	}
	if m.unsubWinCmd != nil {
		m.unsubWinCmd()
	}
	for k, w := range m.windows {
		w.close()
		delete(m.windows, k)
	}
}

func (m *Manager) applyTreeUpdate(u plugin.UITreeUpdate) {
	inst, ok := m.instances[u.InstanceID]
	if !ok {
		if !strings.HasPrefix(u.InstanceID, "window:") {
			return // 插槽卸载后到达的提交
		}
		// 独立窗口可能在 open 之前就产生了第一棵树，提前建实例缓存
		inst = newInstance(u.InstanceID, u.PluginID, "", "", "")
		m.instances[u.InstanceID] = inst
	}
	inst.Tree = u.Tree
	inst.Version = u.Version
	inst.Error = u.Error

	// 如果该实例属于独立子窗口，同时刷新那个子窗口
	for _, w := range m.windows {
		if w.spec.InstanceID == u.InstanceID && w.win != nil {
			w.win.Invalidate()
		}
	}
}

func (m *Manager) handleAction(a plugin.UIAction) {
	switch a.Type {
	case "toast":
		var n env.Notice
		switch a.Level {
		case "success":
			n = env.Success(a.Message)
		case "error":
			n = env.Error(a.Message)
		case "loading":
			n = env.Loading(a.Message)
		default:
			n = env.Info(a.Message)
		}
		m.env.Notify(n)
	case "navigate":
		if m.env.Router != nil && strings.TrimSpace(a.Path) != "" {
			m.env.Router.Push(a.Path)
		}
	case "openDrawer":
		if m.callbacks.OnOpenDrawer != nil {
			m.callbacks.OnOpenDrawer(a.PluginID, a.DrawerID, a.Props)
		}
	case "closeDrawer":
		if m.callbacks.OnCloseDrawer != nil {
			m.callbacks.OnCloseDrawer()
		}
	case "openImportModal":
		if m.callbacks.OnOpenImportModal != nil {
			m.callbacks.OnOpenImportModal(a.Props)
		}
	case "dialog":
		m.openDialog(a)
	case "closeDialog":
		m.removeDialog(a.PluginID, a.DialogID)
	}
}

func newInstance(id, pluginID, slotName, regID, propsKey string) *Instance {
	return &Instance{
		ID:            id,
		PluginID:      pluginID,
		SlotName:      slotName,
		RegID:         regID,
		PropsKey:      propsKey,
		Inputs:        make(map[string]*InputState),
		Scrolls:       make(map[string]*components.ScrollBar),
		ScrollAuto:    make(map[string]*scrollAutoState),
		Splits:        make(map[string]*splitState),
		Popovers:      make(map[string]*popoverState),
		Collapsibles:  make(map[string]*bool),
		Menus:         make(map[string]*bool),
		Sliders:       make(map[string]*sliderState),
		RangeSliders:  make(map[string]*rangeSliderState),
		DatePickers:   make(map[string]*datePickerState),
		ColorPickers:  make(map[string]*colorPickerState),
		Comboboxes:    make(map[string]*comboboxState),
		ImageNotified: make(map[string]string),
	}
}

// InstanceID 为一个插槽挂载点生成稳定唯一的实例 ID。
func InstanceID(slotName, pluginID, regID, scopeKey string) string {
	return slotName + "::" + pluginID + "::" + regID + "::" + scopeKey
}

func propsHash(props any) string {
	if props == nil {
		return ""
	}
	b, err := json.Marshal(props)
	if err != nil {
		return ""
	}
	h := sha1.Sum(b)
	return hex.EncodeToString(h[:8])
}

// EnsureMounted 挂载激活的插槽，参数变化时保留实例并更新视图。
func (m *Manager) EnsureMounted(slotName, pluginID, regID, scopeKey string, props any) *Instance {
	id := InstanceID(slotName, pluginID, regID, scopeKey)
	pk := propsHash(props)
	if inst, ok := m.instances[id]; ok {
		if inst.PropsKey != pk {
			// props 变化（如详情页切换游玩状态后 game 更新）时原地重渲染：保留上一棵树直到插件提交新树，
			// 避免实例重建期间没有内容、页面闪回宿主的回退布局，同时保留插件内的 hook 状态。
			inst.PropsKey = pk
			if m.env != nil && m.env.Svc != nil && m.env.Svc.Plugin != nil {
				m.env.Svc.Plugin.UpdateSlot(id, pluginID, slotName, regID, props)
			}
		}
		return inst
	}
	inst := newInstance(id, pluginID, slotName, regID, pk)
	if m.generations != nil && !strings.HasPrefix(slotName, "page.") {
		if _, ready := m.generations[[3]string{slotName, pluginID, regID}]; !ready {
			return inst // apply 尚未结束，等激活通知后再挂载
		}
	}
	m.instances[id] = inst
	if m.env != nil && m.env.Svc != nil && m.env.Svc.Plugin != nil {
		m.env.Svc.Plugin.MountSlot(id, pluginID, slotName, regID, props)
	}
	return inst
}

// Unmount 卸载单个插槽实例，丢弃树缓存与输入框状态。
func (m *Manager) Unmount(instanceID string) {
	inst, ok := m.instances[instanceID]
	if !ok {
		return
	}
	delete(m.instances, instanceID)
	if m.env != nil && m.env.Svc != nil && m.env.Svc.Plugin != nil {
		m.env.Svc.Plugin.UnmountSlot(instanceID, inst.PluginID)
	}
}

// UnmountBySlot 卸载指定插槽名（与可选前缀）下的全部实例，供页面 Leave 时调用。
func (m *Manager) UnmountBySlot(slotName string) {
	prefix := slotName + "::"
	for id := range m.instances {
		if strings.HasPrefix(id, prefix) {
			m.Unmount(id)
		}
	}
}

func (m *Manager) dispatch(inst *Instance, handlerID string, payload any) {
	if inst == nil || handlerID == "" || m.env == nil || m.env.Svc == nil || m.env.Svc.Plugin == nil {
		return
	}
	m.env.Svc.Plugin.DispatchEvent(plugin.UIEvent{
		InstanceID: inst.ID,
		PluginID:   inst.PluginID,
		HandlerID:  handlerID,
		Version:    inst.Version,
		Payload:    payload,
	})
}

func (m *Manager) pluginName(pluginID string) string {
	if m.env != nil && m.env.Svc != nil && m.env.Svc.Plugin != nil {
		for _, info := range m.env.Svc.Plugin.List() {
			if info.ID == pluginID {
				return info.Name
			}
		}
	}
	return pluginID
}

func (m *Manager) syncFonts() {
	if m.env == nil || m.env.Svc == nil || m.env.Svc.Plugin == nil {
		return
	}
	// 由 ui/theme 包统一注册并记录全局字体覆盖
	syncThemeFonts(m.env.Svc.Plugin.Fonts())
}
