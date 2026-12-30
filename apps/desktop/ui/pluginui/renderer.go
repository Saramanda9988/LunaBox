package pluginui

import (
	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/better"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

// NativeSlots 允许宿主页面把原生交互区域（如启动栏、封面、返回按钮）嵌入插件描述树的 NativeSlot 节点中。
// props 为插件在 <NativeSlot name="..." ... /> 上附带的可选提示参数（例如 width、maxWidth）。
type NativeSlots map[string]func(c *ui.Context, t *theme.Theme, props map[string]any)

// RenderSlot 挂载并渲染一个插件插槽实例。
func (m *Manager) RenderSlot(c *ui.Context, t *theme.Theme, slotName, pluginID, regID, scopeKey string, props any) {
	m.RenderSlotWithNatives(c, t, slotName, pluginID, regID, scopeKey, props, nil)
}

// RenderSlotWithNatives 挂载并渲染一个插件插槽实例，并向其提供可嵌入的宿主原生槽位；返回实例是否已有可渲染内容（树或错误）。
func (m *Manager) RenderSlotWithNatives(c *ui.Context, t *theme.Theme, slotName, pluginID, regID, scopeKey string, props any, natives NativeSlots) bool {
	if m == nil {
		return false
	}
	inst := m.EnsureMounted(slotName, pluginID, regID, scopeKey, props)
	m.RenderInstanceWithNatives(c, t, inst, natives)
	return inst != nil && (inst.Tree != nil || inst.Error != "")
}

// RenderInstance 渲染一个插槽实例当前缓存的描述树，并在出错时展示统一的错误边界占位。
func (m *Manager) RenderInstance(c *ui.Context, t *theme.Theme, inst *Instance) {
	m.RenderInstanceWithNatives(c, t, inst, nil)
}

// RenderInstanceWithNatives 渲染插件实例描述树并解析其中的 NativeSlot 宿主回调。
func (m *Manager) RenderInstanceWithNatives(c *ui.Context, t *theme.Theme, inst *Instance, natives NativeSlots) {
	if m == nil || inst == nil {
		return
	}
	// 处理输入框防抖派发（全部使用帧时钟 c.Now() 与 c.After()，符合 frontend.md）
	m.flushDebouncedInputs(c, inst)

	if inst.Error != "" {
		m.renderErrorBoundary(c, t, inst)
		return
	}
	if inst.Tree == nil {
		return
	}
	m.renderNode(c, t, inst, inst.Tree, "root", natives)

	if inst.PreviewOpen && inst.PreviewSrc != "" {
		if bmp := m.loadBitmap(inst.PreviewSrc); bmp != nil {
			better.ImageViewer(c, t, "plugin-img-preview-"+inst.ID, better.ImageViewerProps{
				Open:      &inst.PreviewOpen,
				Image:     bmp,
				TopOffset: env.TopbarHeight,
			})
		}
	}
}

func (m *Manager) renderErrorBoundary(c *ui.Context, t *theme.Theme, inst *Instance) {
	name := m.pluginName(inst.PluginID)
	bg := t.Pick(theme.Error50, theme.Error900.Alpha(0.25))
	border := t.Pick(theme.Error200, theme.Error700)
	fg := t.Pick(theme.Error600, theme.Error400)
	ui.Column(c.Key("plugin-err-"+inst.ID)).FillWidth().Padding(12).Gap(6).Radius(10).
		Background(bg).Border(t.HL, border).Children(func() {
		ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
			components.Icon(c, "alert-circle-outline", 18, fg)
			components.Text(c, locales.NativePluginsUiError(name), theme.TextSM, theme.WeightSemibold, fg)
		})
		if m.DevMode && inst.Error != "" {
			components.Text(c, inst.Error, theme.TextXS, theme.WeightNormal, t.TextMuted)
		}
	})
}

func (m *Manager) getScrollBar(inst *Instance, key string) *components.ScrollBar {
	sb, ok := inst.Scrolls[key]
	if !ok {
		sb = &components.ScrollBar{}
		inst.Scrolls[key] = sb
	}
	return sb
}

func (m *Manager) getScrollAuto(inst *Instance, key string) *scrollAutoState {
	if inst.ScrollAuto == nil {
		inst.ScrollAuto = make(map[string]*scrollAutoState)
	}
	st, ok := inst.ScrollAuto[key]
	if !ok {
		st = &scrollAutoState{pinned: true}
		inst.ScrollAuto[key] = st
	}
	return st
}

func (m *Manager) getCollapsibleState(inst *Instance, key string, defaultOpen bool) *bool {
	open, ok := inst.Collapsibles[key]
	if !ok {
		v := defaultOpen
		open = &v
		inst.Collapsibles[key] = open
	}
	return open
}

func (m *Manager) getMenuState(inst *Instance, key string) *bool {
	if inst.Menus == nil {
		inst.Menus = make(map[string]*bool)
	}
	open, ok := inst.Menus[key]
	if !ok {
		v := false
		open = &v
		inst.Menus[key] = open
	}
	return open
}

func (m *Manager) renderNode(c *ui.Context, t *theme.Theme, inst *Instance, n *plugin.UINode, fallbackKey string, natives NativeSlots) ui.Element {
	return m.renderNodeWithHover(c, t, inst, n, fallbackKey, natives, false)
}

func (m *Manager) renderNodeWithHover(c *ui.Context, t *theme.Theme, inst *Instance, n *plugin.UINode, fallbackKey string, natives NativeSlots, parentHovered bool) (result ui.Element) {
	if n == nil {
		return ui.Element{}
	}
	key := n.Key
	if key == "" {
		key = fallbackKey
	}
	if m.recording != nil && m.recording.pluginID == inst.PluginID {
		defer func() { m.recordNode(inst, n, key, fallbackKey, result) }()
	}
	p := n.Props

	switch n.Type {
	case "Column":
		el := ui.Column(c.Key(key))
		m.applyLayoutPropsWithHover(c, el, t, p, n.Events, inst, parentHovered)
		el.Children(func() { m.renderContainerChildren(c, t, inst, el, n, key, natives) })
		return el

	case "Row":
		el := ui.Row(c.Key(key))
		m.applyLayoutPropsWithHover(c, el, t, p, n.Events, inst, parentHovered)
		el.Children(func() { m.renderContainerChildren(c, t, inst, el, n, key, natives) })
		return el

	case "Box":
		if propBool(p, "modal") && eventID(n, "close") != "" {
			m.renderModal(c, t, inst, n, key, natives)
			return ui.Element{}
		}
		if propBool(p, "springPress") {
			return m.renderSpringPressBox(c, t, inst, key, p, n.Events, n.Children, natives, parentHovered)
		}
		el := ui.Box(c.Key(key))
		m.applyLayoutPropsWithHover(c, el, t, p, n.Events, inst, parentHovered)
		el.Children(func() { m.renderContainerChildren(c, t, inst, el, n, key, natives) })
		return el

	case "Stack":
		el := ui.Box(c.Key(key))
		m.applyLayoutPropsWithHover(c, el, t, p, n.Events, inst, parentHovered)
		el.Children(func() { m.renderContainerChildren(c, t, inst, el, n, key, natives) })
		return el

	case "Split":
		return m.renderSplit(c, t, inst, key, n, natives, parentHovered)
	case "Popover":
		return m.renderPopover(c, t, inst, key, n, natives, parentHovered)
	case "ScrollArea":
		return m.renderScrollArea(c, t, inst, key, n, natives)
	case "Marquee":
		return m.renderMarquee(c, t, inst, key, n, natives, parentHovered)
	case "Grid":
		return m.renderGrid(c, t, inst, key, n, natives, parentHovered)
	case "Text":
		return m.renderText(c, t, inst, key, n, parentHovered)
	case "RichText":
		return m.renderRichText(c, t, inst, key, n)
	case "Link":
		return m.renderLink(c, t, inst, key, n)
	case "Chart":
		return m.renderChart(c, t, key, p)
	case "SVG":
		return m.renderSVG(c, t, key, p)
	case "Markdown":
		return m.renderMarkdown(c, t, inst, key, p, eventID(n, "linkPress"))
	case "CodeBlock":
		return m.renderCodeBlock(c, t, key, p)
	case "Button":
		return m.renderButton(c, t, inst, key, n)
	case "IconButton":
		return m.renderIconButton(c, t, inst, key, n)
	case "DropdownMenu":
		return m.renderDropdownMenu(c, t, inst, key, n)
	case "Input":
		return m.renderInput(c, t, inst, key, n)
	case "Textarea":
		return m.renderTextarea(c, t, inst, key, n)
	case "Switch":
		return m.renderSwitch(c, t, inst, key, n)
	case "Checkbox":
		return m.renderCheckbox(c, t, inst, key, n)
	case "Select":
		return m.renderSelect(c, t, inst, key, n)
	case "NumberInput":
		return m.renderNumberInput(c, t, inst, key, n)
	case "Slider":
		return m.renderSlider(c, t, inst, key, n)
	case "RangeSlider":
		return m.renderRangeSlider(c, t, inst, key, n)
	case "Segmented":
		return m.renderSegmented(c, t, inst, key, n)
	case "RadioGroup":
		return m.renderRadioGroup(c, t, inst, key, n)
	case "DateInput":
		return m.renderDateInput(c, t, inst, key, n)
	case "ColorPicker":
		return m.renderColorPicker(c, t, inst, key, n)
	case "Combobox":
		return m.renderCombobox(c, t, inst, key, n)
	case "Modal":
		if !propBoolDefault(p, "open", true) {
			return ui.Element{}
		}
		m.renderModal(c, t, inst, n, key, natives)
		return ui.Element{}
	case "Tabs":
		return m.renderTabs(c, t, inst, key, n)
	case "Badge":
		return m.renderBadge(c, t, inst, key, n, parentHovered)
	case "Card":
		return m.renderCard(c, t, inst, key, n, natives, parentHovered)
	case "Collapsible":
		return m.renderCollapsible(c, t, inst, key, n, natives)
	case "Progress":
		return m.renderProgress(c, t, key, p)
	case "Image":
		return m.renderImageWithHover(c, t, inst, key, n, parentHovered)
	case "Avatar":
		return m.renderAvatar(c, t, key, p)
	case "Empty":
		return m.renderEmpty(c, t, key, p)
	case "Skeleton":
		return m.renderSkeleton(c, t, key, p)
	case "Tooltip":
		return m.renderTooltip(c, t, inst, key, n, natives)
	case "Table":
		return m.renderTable(c, t, inst, key, n, natives)
	case "Divider":
		return m.renderDivider(c, t, key, p)
	case "Spacer":
		var el ui.Element
		size := propSpacing(p, "size")
		if p["size"] != nil && p["grow"] == nil {
			el = ui.Box(c.Key(key)).Size(size, size).Shrink(0)
		} else {
			el = ui.Spacer(c.Key(key))
			if size > 0 {
				el.MinWidth(size).MinHeight(size)
			}
			if p["grow"] != nil && propFloat(p, "grow") == 0 {
				el.Grow(0)
			}
		}
		applyFlexItemProps(el, p)
		return el
	case "Icon":
		return m.renderIcon(c, t, key, p, parentHovered)
	case "NativeSlot":
		name := propStr(p, "name")
		if natives != nil {
			if fn, ok := natives[name]; ok && fn != nil {
				fn(c, t, p)
			}
		}
		return ui.Element{}
	default:
		// 未知组件：开发模式下画红色占位并写明类型，正式版跳过（见 §9.6）
		if !m.DevMode {
			return ui.Element{}
		}
		return ui.Box(c.Key(key)).Padding(6, 10).Radius(6).
			Background(theme.Error500.Alpha(0.15)).Border(t.HL, theme.Error500).Children(func() {
			components.Text(c, locales.NativePluginsUnknownComponent(n.Type), theme.TextXS, theme.WeightMedium, theme.Error500)
		})
	}
}
