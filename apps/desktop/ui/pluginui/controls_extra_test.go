package pluginui

import (
	"math"
	"reflect"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/theme"
)

func testControl(tree *plugin.UINode, dark bool) (*ui.Tester, *Instance, *formStub) {
	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 800, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("ctrl-extra", "demo", plugin.SlotSidebarPage, "page", "")
	inst.Tree, inst.Version = tree, 1
	th := theme.New(dark, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Padding(24).AlignItems(ui.Start).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 800, 600)
	tt.Frame()
	return tt, inst, stub
}

func TestSliderRenderDragStepAndDisabled(t *testing.T) {
	tree := &plugin.UINode{
		Type: "Slider",
		Key:  "vol",
		Props: map[string]any{
			"value":     20.0,
			"min":       0.0,
			"max":       100.0,
			"step":      10.0,
			"label":     "Volume",
			"showValue": true,
			"width":     216.0, // 200px 有效行程 + 16px 拇指留白
		},
		Events: map[string]string{"change": "h-slider"},
	}
	tt, inst, stub := testControl(tree, false)

	if !tt.HasText("Volume") || !tt.HasText("20") {
		t.Fatalf("expected label and formatted value, got texts: %v", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleSlider, "Volume")
	if !ok {
		t.Fatalf("expected slider role with label Volume, got: %v", tt.AccessAll())
	}
	r := info.Bounds
	// 点击轨道中点（50%）
	cx, cy := r.X+r.W/2, r.Y+r.H/2
	tt.ClickAt(cx, cy)

	if len(stub.events) == 0 {
		t.Fatalf("expected slider change event after click")
	}
	last := stub.events[len(stub.events)-1]
	if last.HandlerID != "h-slider" {
		t.Fatalf("unexpected handler: %q", last.HandlerID)
	}
	got, ok := last.Payload.(float64)
	if !ok || math.Abs(got-50) > 0.01 {
		t.Fatalf("expected snapped value 50, got %#v", last.Payload)
	}

	// 外部属性变化时同步本地状态
	tree.Props["value"] = 80.0
	tt.Frame()
	if st := inst.Sliders["vol"]; st == nil || st.Value != 80 {
		t.Fatalf("expected prop sync to 80, got %+v", st)
	}

	// 禁用状态下不派发事件
	stub.events = nil
	tree.Props["disabled"] = true
	tt.Frame()
	tt.ClickAt(r.X+r.W*0.2, cy)
	if len(stub.events) != 0 {
		t.Fatalf("disabled slider should not dispatch events, got %+v", stub.events)
	}

	// 深色主题渲染不报错
	ttDark, _, _ := testControl(tree, true)
	ttDark.Advance(20 * time.Millisecond)
}

func TestRangeSliderRenderInteractAndLowHighProps(t *testing.T) {
	// 同时支持 value: [low, high] 与 low/high 属性
	tree := &plugin.UINode{
		Type: "RangeSlider",
		Key:  "price",
		Props: map[string]any{
			"value":     []any{20.0, 80.0},
			"min":       0.0,
			"max":       100.0,
			"step":      10.0,
			"label":     "Price",
			"showValue": true,
			"width":     220.0,
		},
		Events: map[string]string{"change": "h-range"},
	}
	tt, inst, stub := testControl(tree, false)

	if !tt.HasText("Price") || !tt.HasText("20 – 80") {
		t.Fatalf("expected label and range value text, got: %v", tt.Texts())
	}
	info, ok := tt.AccessByRole(ui.RoleGroup, "Price")
	if !ok {
		t.Fatalf("expected range slider group role, got: %v", tt.AccessAll())
	}
	r := info.Bounds
	// 点击靠近左端（10%）以移动低端滑块
	tt.ClickAt(r.X+10+(r.W-20)*0.1, r.Y+r.H/2)

	if len(stub.events) == 0 {
		t.Fatalf("expected range slider change event")
	}
	last := stub.events[len(stub.events)-1]
	rng, ok := last.Payload.([]float64)
	if !ok || len(rng) != 2 || math.Abs(rng[0]-10) > 0.01 || math.Abs(rng[1]-80) > 0.01 {
		t.Fatalf("expected [10, 80], got %#v", last.Payload)
	}

	// 验证 low/high 独立属性回退
	tree2 := &plugin.UINode{
		Type: "RangeSlider",
		Key:  "hours",
		Props: map[string]any{
			"low":       15.0,
			"high":      65.0,
			"min":       0.0,
			"max":       100.0,
			"showValue": true,
			"width":     220.0,
		},
	}
	tt2, inst2, _ := testControl(tree2, true)
	if !tt2.HasText("15 – 65") {
		t.Fatalf("expected '15 – 65' from low/high props, got: %v", tt2.Texts())
	}
	if st := inst2.RangeSliders["hours"]; st == nil || st.Low != 15 || st.High != 65 {
		t.Fatalf("unexpected state: %+v", st)
	}

	// 禁用状态不派发事件
	stub.events = nil
	tree.Props["disabled"] = true
	tt.Frame()
	tt.ClickAt(r.X+10+(r.W-20)*0.9, r.Y+r.H/2)
	if len(stub.events) != 0 {
		t.Fatalf("disabled range slider should not dispatch events, got %+v", stub.events)
	}
	_ = inst
}

func TestSegmentedRenderClickAndDisabled(t *testing.T) {
	tree := &plugin.UINode{
		Type: "Segmented",
		Key:  "view-mode",
		Props: map[string]any{
			"value": "grid",
			"options": []any{
				map[string]any{"value": "grid", "label": "Grid", "icon": "view-grid"},
				map[string]any{"value": "list", "label": "List", "icon": "view-list"},
				map[string]any{"value": "bad", "label": "Safe", "icon": "non-existent-icon-xyz"},
			},
		},
		Events: map[string]string{"change": "h-seg"},
	}
	tt, _, stub := testControl(tree, false)

	if !tt.HasText("Grid") || !tt.HasText("List") || !tt.HasText("Safe") {
		t.Fatalf("missing segmented labels: %v", tt.Texts())
	}
	if err := tt.Click("List"); err != nil {
		t.Fatalf("click List: %v", err)
	}
	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-seg" || stub.events[0].Payload != "list" {
		t.Fatalf("unexpected segmented events: %+v", stub.events)
	}

	stub.events = nil
	tree.Props["disabled"] = true
	tt.Frame()
	_ = tt.Click("Safe")
	if len(stub.events) != 0 {
		t.Fatalf("disabled segmented should not dispatch, got %+v", stub.events)
	}
}

func TestRadioGroupVerticalHorizontalAndDisabled(t *testing.T) {
	tree := &plugin.UINode{
		Type: "RadioGroup",
		Key:  "sort",
		Props: map[string]any{
			"value": "name",
			"options": []any{
				map[string]any{"value": "name", "label": "By Name", "description": "A to Z"},
				map[string]any{"value": "date", "label": "By Date", "description": "Newest first"},
				map[string]any{"value": "locked", "label": "Locked Option", "disabled": true},
			},
		},
		Events: map[string]string{"change": "h-radio"},
	}
	tt, _, stub := testControl(tree, false)

	if !tt.HasText("By Name") || !tt.HasText("A to Z") || !tt.HasText("By Date") {
		t.Fatalf("missing radio labels/descriptions: %v", tt.Texts())
	}

	// 点击已选中项不重复触发 change
	if err := tt.Click("By Name"); err != nil {
		t.Fatalf("click selected radio: %v", err)
	}
	if len(stub.events) != 0 {
		t.Fatalf("clicking already-selected radio should not fire change, got %+v", stub.events)
	}

	// 点击未选中项派发 change
	if err := tt.Click("By Date"); err != nil {
		t.Fatalf("click unselected radio: %v", err)
	}
	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-radio" || stub.events[0].Payload != "date" {
		t.Fatalf("unexpected radio events: %+v", stub.events)
	}

	// 单项 disabled 不触发
	stub.events = nil
	_ = tt.Click("Locked Option")
	if len(stub.events) != 0 {
		t.Fatalf("disabled radio option should not dispatch, got %+v", stub.events)
	}

	// 水平方向布局
	tree.Props["direction"] = "horizontal"
	tree.Props["gap"] = "md"
	tt.Frame()
	r1, ok1 := tt.Find("By Name")
	r2, ok2 := tt.Find("By Date")
	if !ok1 || !ok2 || r2.X <= r1.X {
		t.Fatalf("expected horizontal layout with r2.X > r1.X, got r1=%+v r2=%+v", r1, r2)
	}
}

func TestDateInputSelectClearAndDisabled(t *testing.T) {
	tree := &plugin.UINode{
		Type: "DateInput",
		Key:  "release",
		Props: map[string]any{
			"value":       "2026-04-10",
			"placeholder": "Pick Date",
			"clearable":   true,
			"width":       260.0,
		},
		Events: map[string]string{"change": "h-date"},
	}
	tt, inst, stub := testControl(tree, false)

	if !tt.HasText("2026/04/10") {
		t.Fatalf("expected formatted date text 2026/04/10, got: %v", tt.Texts())
	}

	// 点击输入框打开日历并选择 2026-04-15
	if err := tt.Click("Pick Date"); err != nil {
		t.Fatalf("click date trigger: %v", err)
	}
	if st := inst.DatePickers["release"]; st == nil || !st.Open {
		t.Fatalf("expected date picker popover to be open")
	}
	if !tt.HasText("2026/04") {
		t.Fatalf("expected calendar header 2026/04, got: %v", tt.Texts())
	}
	if err := tt.Click("2026-04-15"); err != nil {
		t.Fatalf("click calendar day: %v", err)
	}
	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-date" || stub.events[0].Payload != "2026-04-15" {
		t.Fatalf("unexpected date select events: %+v", stub.events)
	}
	if inst.DatePickers["release"].Open {
		t.Fatalf("expected date picker popover to close after selecting a day")
	}

	// 清除按钮派发空字符串
	stub.events = nil
	rClear, ok := tt.Find("Clear")
	if !ok {
		// 兼容中文 locale
		rClear, ok = tt.Find("清除")
	}
	if !ok {
		t.Fatalf("expected clear button in access tree: %v", tt.AccessAll())
	}
	tt.ClickAt(rClear.X+rClear.W/2, rClear.Y+rClear.H/2)
	if len(stub.events) != 1 || stub.events[0].Payload != "" {
		t.Fatalf("expected clear to dispatch empty string, got %+v", stub.events)
	}

	// 禁用状态无法打开
	tree.Props["disabled"] = true
	tt.Frame()
	_ = tt.Click("Pick Date")
	if inst.DatePickers["release"].Open {
		t.Fatalf("disabled date input should not open")
	}
}

func TestColorPickerPresetAndHexInput(t *testing.T) {
	tree := &plugin.UINode{
		Type: "ColorPicker",
		Key:  "accent",
		Props: map[string]any{
			"value":   "#6366f1",
			"presets": []any{"#ef4444", "#10b981", "#3b82f6"},
			"width":   220.0,
		},
		Events: map[string]string{"change": "h-color"},
	}
	tt, inst, stub := testControl(tree, false)

	if !tt.HasText("#6366F1") {
		t.Fatalf("expected uppercase hex trigger #6366F1, got: %v", tt.Texts())
	}

	// 点击触发器打开弹出面板
	if err := tt.Click("#6366F1"); err != nil {
		t.Fatalf("click color trigger: %v", err)
	}
	if st := inst.ColorPickers["accent"]; st == nil || !st.Open {
		t.Fatalf("expected color picker popover to open")
	}

	// 点击预设色块
	if err := tt.Click("#10B981"); err != nil {
		t.Fatalf("click preset swatch: %v", err)
	}
	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-color" || stub.events[0].Payload != "#10b981" {
		t.Fatalf("unexpected preset events: %+v", stub.events)
	}
	if !tt.HasText("#10B981") {
		t.Fatalf("expected trigger to reflect #10B981, got: %v", tt.Texts())
	}

	// 在 Hex 输入框中输入新颜色
	stub.events = nil
	rHex, ok := tt.Find("Hex")
	if !ok {
		t.Fatalf("expected Hex input in color popover, access: %v", tt.AccessAll())
	}
	tt.ClickAt(rHex.X+rHex.W/2, rHex.Y+rHex.H/2)
	// 清空并输入 #ff00aa
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("#ff00aa")
	tt.Key(0, ui.KeyEnter)
	if len(stub.events) == 0 || stub.events[len(stub.events)-1].Payload != "#ff00aa" {
		t.Fatalf("expected hex input dispatch #ff00aa, got %+v", stub.events)
	}

	// 非法色值不会崩溃或覆盖合法状态
	if _, _, valid := parseHexColor("not-a-color"); valid {
		t.Fatalf("expected invalid hex to fail parsing")
	}
}

func TestComboboxSingleAndMultiple(t *testing.T) {
	// 单选 + 搜索过滤 + 清除
	singleTree := &plugin.UINode{
		Type: "Combobox",
		Key:  "engine",
		Props: map[string]any{
			"value":             "",
			"placeholder":       "Select Engine",
			"searchPlaceholder": "Filter engines",
			"emptyText":         "Nothing matched",
			"clearable":         true,
			"width":             260.0,
			"options": []any{
				map[string]any{"value": "krkr", "label": "KiriKiri", "description": "Classic VN engine", "icon": "cog"},
				map[string]any{"value": "renpy", "label": "RenPy", "description": "Python visual novels"},
				map[string]any{"value": "unity", "label": "Unity", "disabled": true},
			},
		},
		Events: map[string]string{"change": "h-combo"},
	}
	tt, inst, stub := testControl(singleTree, false)

	if !tt.HasText("Select Engine") {
		t.Fatalf("expected placeholder Select Engine, got: %v", tt.Texts())
	}
	rTrig, ok := tt.Find("Select Engine")
	if !ok {
		t.Fatalf("missing trigger Select Engine")
	}
	tt.ClickAt(rTrig.X+rTrig.W/2, rTrig.Y+rTrig.H/2)
	if !inst.Comboboxes["engine"].Open {
		t.Fatalf("expected combobox popover to open")
	}

	// 搜索过滤（大小写不敏感匹配 description）
	rSearch, ok := tt.Find("Filter engines")
	if !ok {
		t.Fatalf("expected search input in popover, got: %v", tt.AccessAll())
	}
	tt.ClickAt(rSearch.X+rSearch.W/2, rSearch.Y+rSearch.H/2)
	tt.Type("python")
	if !tt.HasText("RenPy") || tt.HasText("KiriKiri") {
		t.Fatalf("expected only RenPy after filtering by 'python', got: %v", tt.Texts())
	}

	// 无匹配展示 emptyText
	tt.Type("zzz")
	if !tt.HasText("Nothing matched") {
		t.Fatalf("expected emptyText 'Nothing matched', got: %v", tt.Texts())
	}

	// 恢复搜索并选中 RenPy（单选选中后关闭）
	tt.Key(ui.Cmd, ui.KeyA)
	tt.Key(0, ui.KeyBackspace)
	tt.Type("ren")
	if err := tt.Click("RenPy"); err != nil {
		t.Fatalf("click RenPy: %v", err)
	}
	if len(stub.events) != 1 || stub.events[0].Payload != "renpy" {
		t.Fatalf("expected renpy selection event, got %+v", stub.events)
	}
	if inst.Comboboxes["engine"].Open {
		t.Fatalf("single combobox should close on select")
	}

	// 多选模式：切换选中保持打开 + 胶囊关闭按钮移除
	multiTree := &plugin.UINode{
		Type: "Combobox",
		Key:  "tags",
		Props: map[string]any{
			"value":       []any{"rpg"},
			"multiple":    true,
			"searchable":  false,
			"clearable":   true,
			"placeholder": "Pick Tags",
			"width":       300.0,
			"options": []any{
				map[string]any{"value": "rpg", "label": "RPG"},
				map[string]any{"value": "vn", "label": "Visual Novel"},
				map[string]any{"value": "act", "label": "Action", "disabled": true},
			},
		},
		Events: map[string]string{"change": "h-multi"},
	}
	ttM, instM, stubM := testControl(multiTree, false)
	if !ttM.HasText("RPG") {
		t.Fatalf("expected selected pill RPG, got: %v", ttM.Texts())
	}
	// 点击触发区空白处打开弹出层
	rPill, ok := ttM.Find("RPG")
	if !ok {
		t.Fatalf("missing RPG pill")
	}
	ttM.ClickAt(rPill.X+180, rPill.Y+rPill.H/2)
	if !instM.Comboboxes["tags"].Open {
		t.Fatalf("expected multi combobox to open")
	}
	if err := ttM.Click("Visual Novel"); err != nil {
		t.Fatalf("click Visual Novel: %v", err)
	}
	if !instM.Comboboxes["tags"].Open {
		t.Fatalf("multiple combobox should stay open after toggling")
	}
	if len(stubM.events) != 1 || !reflect.DeepEqual(stubM.events[0].Payload, []string{"rpg", "vn"}) {
		t.Fatalf("expected [rpg vn], got %#v", stubM.events)
	}

	// 禁用项不可选中
	stubM.events = nil
	_ = ttM.Click("Action")
	if len(stubM.events) != 0 {
		t.Fatalf("disabled option should not dispatch, got %+v", stubM.events)
	}

	// 在弹出层里再次点击 RPG 选项取消选中（触发器胶囊里也有 RPG 文本，这里通过坐标命中弹出层中的选项按钮）
	var popRPG ui.Rect
	for _, acc := range ttM.AccessAll() {
		if acc.Name == "RPG" && acc.Role == ui.RoleButton && acc.Bounds.Y > rPill.Y+rPill.H {
			popRPG = acc.Bounds
			break
		}
	}
	if popRPG.W == 0 {
		t.Fatalf("expected RPG option button inside popover, access: %v", ttM.AccessAll())
	}
	ttM.ClickAt(popRPG.X+popRPG.W/2, popRPG.Y+popRPG.H/2)
	if len(stubM.events) != 1 || !reflect.DeepEqual(stubM.events[0].Payload, []string{"vn"}) {
		t.Fatalf("expected [vn] after untoggle, got %#v", stubM.events)
	}
	if !instM.Comboboxes["tags"].Open {
		t.Fatalf("multiple combobox should remain open after untoggling an option")
	}

	// 点击胶囊上的移除按钮可直接移除已选项
	stubM.events = nil
	var rmVN ui.Rect
	for _, acc := range ttM.AccessAll() {
		if acc.Role == ui.RoleButton && (acc.Name == "Clear Visual Novel" || acc.Name == "清除 Visual Novel") {
			rmVN = acc.Bounds
			break
		}
	}
	if rmVN.W == 0 {
		t.Fatalf("expected pill remove button for Visual Novel, access: %v", ttM.AccessAll())
	}
	ttM.ClickAt(rmVN.X+rmVN.W/2, rmVN.Y+rmVN.H/2)
	if len(stubM.events) != 1 || !reflect.DeepEqual(stubM.events[0].Payload, []string{}) {
		t.Fatalf("expected [] after removing last pill, got %#v", stubM.events)
	}
}

func TestStandaloneModalOpenCloseAndBoxCompat(t *testing.T) {
	// open: false 不渲染
	closedTree := &plugin.UINode{
		Type:  "Modal",
		Key:   "m1",
		Props: map[string]any{"open": false, "maxWidth": 480.0},
		Children: []*plugin.UINode{
			{Type: "Text", Props: map[string]any{"text": "Hidden Modal Content"}},
		},
	}
	ttClosed, _, _ := testControl(closedTree, false)
	if ttClosed.HasText("Hidden Modal Content") {
		t.Fatalf("closed modal should render nothing, got: %v", ttClosed.Texts())
	}

	// 默认 open 为 true，渲染内容并响应 Esc 关闭
	openTree := &plugin.UINode{
		Type:   "Modal",
		Key:    "m2",
		Props:  map[string]any{"maxWidth": 520.0, "label": "Close Modal", "gap": "md"},
		Events: map[string]string{"close": "h-close"},
		Children: []*plugin.UINode{
			{Type: "Text", Props: map[string]any{"text": "Visible Modal Content"}},
		},
	}
	ttOpen, _, stub := testControl(openTree, false)
	if !ttOpen.HasText("Visible Modal Content") {
		t.Fatalf("expected open modal content, got: %v", ttOpen.Texts())
	}
	ttOpen.Key(0, ui.KeyEscape)
	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-close" {
		t.Fatalf("expected Escape to dispatch close event, got %+v", stub.events)
	}

	// 兼容旧版 Box modal + onClose
	compatTree := &plugin.UINode{
		Type:   "Box",
		Key:    "legacy-modal",
		Props:  map[string]any{"modal": true, "maxWidth": 420.0},
		Events: map[string]string{"close": "h-legacy-close"},
		Children: []*plugin.UINode{
			{Type: "Text", Props: map[string]any{"text": "Legacy Box Modal"}},
		},
	}
	ttLegacy, _, stubLegacy := testControl(compatTree, false)
	if !ttLegacy.HasText("Legacy Box Modal") {
		t.Fatalf("expected legacy Box modal content, got: %v", ttLegacy.Texts())
	}
	ttLegacy.Key(0, ui.KeyEscape)
	if len(stubLegacy.events) != 1 || stubLegacy.events[0].HandlerID != "h-legacy-close" {
		t.Fatalf("expected legacy Box modal Escape close, got %+v", stubLegacy.events)
	}
}

func TestExtraControlsFlexItemProps(t *testing.T) {
	cases := []struct {
		kind  string
		props map[string]any
	}{
		{"Slider", map[string]any{"value": 50.0}},
		{"RangeSlider", map[string]any{"value": []any{20.0, 80.0}}},
		{"Segmented", map[string]any{"value": "a", "options": []any{map[string]any{"value": "a", "label": "A"}}}},
		{"RadioGroup", map[string]any{"value": "a", "options": []any{map[string]any{"value": "a", "label": "A"}}}},
		{"DateInput", map[string]any{"value": "2026-04-10"}},
		{"ColorPicker", map[string]any{"value": "#6366f1"}},
		{"Combobox", map[string]any{"value": "a", "options": []any{map[string]any{"value": "a", "label": "A"}}}},
	}
	for _, tc := range cases {
		t.Run(tc.kind, func(t *testing.T) {
			props := map[string]any{
				"width": "50%", "alignSelf": "end", "marginRight": "md", "marginTop": 6,
			}
			for k, v := range tc.props {
				props[k] = v
			}
			tt := flexTester(&plugin.UINode{Type: tc.kind, Props: props})
			got := flexBounds(t, tt, "subject")
			if got.W != 200 || got.X != 188 || got.Y != 6 {
				t.Errorf("%s flex item bounds = %+v, want X=188 Y=6 W=200", tc.kind, got)
			}
		})
	}
}
