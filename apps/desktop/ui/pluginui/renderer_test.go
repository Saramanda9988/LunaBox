package pluginui

import (
	"fmt"
	"image/color"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

func TestRenderUITreeAndErrorBoundary(t *testing.T) {
	e := &env.Env{MainWidth: 800}
	mgr := New(e, HostCallbacks{})
	mgr.DevMode = true

	inst := newInstance("inst-1", "demo", plugin.SlotSettingsSection, "sec", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type:  "Column",
		Key:   "root",
		Props: map[string]any{"gap": "md"},
		Children: []*plugin.UINode{
			{Type: "Text", Props: map[string]any{"text": "Plugin Title", "size": "lg", "weight": "bold"}},
			{Type: "Input", Key: "q", Props: map[string]any{"value": "initial", "placeholder": "Search"}, Events: map[string]string{"change": "h1"}},
			{Type: "Button", Key: "go", Props: map[string]any{"label": "Run", "variant": "primary"}, Events: map[string]string{"press": "h2"}},
			{Type: "Markdown", Key: "md", Props: map[string]any{"content": "# Heading\n\n- item 1\n> quote"}},
			{Type: "Badge", Key: "b1", Props: map[string]any{"label": "OK", "tone": "success"}},
			{Type: "Progress", Key: "p1", Props: map[string]any{"value": 0.5, "label": "50%"}},
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(false, 1)
		mgr.RenderInstance(c, th, inst)
	}, 600, 400)
	tt.Advance(20 * time.Millisecond)

	if st, ok := inst.Inputs["q"]; !ok || st.Value != "initial" {
		t.Fatalf("expected input state to be initialized to 'initial', got %+v", st)
	}

	// 测试错误边界占位
	errInst := newInstance("inst-err", "broken-plugin", plugin.SlotSettingsSection, "err", "")
	errInst.Error = "ReferenceError: boom"
	tt2 := ui.NewTester(func(c *ui.Context) {
		th := theme.New(true, 1)
		mgr.RenderInstance(c, th, errInst)
	}, 600, 200)
	tt2.Advance(20 * time.Millisecond)

	if want := locales.NativePluginsUiError("broken-plugin"); want == "" {
		t.Fatalf("expected non-empty error boundary message")
	}
}

func TestRenderSpringPressBox(t *testing.T) {
	e := &env.Env{MainWidth: 800}
	mgr := New(e, HostCallbacks{})

	inst := newInstance("inst-whale", "whale-pet", plugin.SlotAppDecoration, "whale-pet-mascot", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "Box",
		Key:  "whale-spring-box",
		Props: map[string]any{
			"width":       "full",
			"height":      "full",
			"springPress": true,
			"squishX":     1.05,
			"squishY":     0.88,
			"flipX":       true,
		},
		Events: map[string]string{
			"pressIn":  "h1",
			"pressOut": "h2",
		},
		Children: []*plugin.UINode{
			{
				Type: "Image",
				Key:  "whale-img",
				Props: map[string]any{
					"src":         "",
					"width":       "full",
					"height":      "full",
					"fit":         "contain",
					"transparent": true,
				},
			},
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(false, 1)
		ui.Box(c).Size(136, 136).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 200, 200)
	tt.Frame()
	tt.Advance(100 * time.Millisecond)
}

func TestRenderPrimitivesStackGradientAndSafeIcon(t *testing.T) {
	e := &env.Env{MainWidth: 1200}
	mgr := New(e, HostCallbacks{})

	inst := newInstance("inst-primitives", "hikarinagi-detail", plugin.SlotGameDetailHero, "hikarinagi-hero", "g-1")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "Stack",
		Key:  "hero-g1",
		Props: map[string]any{
			"width":     "full",
			"minHeight": 460.0,
			"clip":      true,
			"gradient": map[string]any{
				"angle": 135.0,
				"stops": []any{
					map[string]any{"color": map[string]any{"light": "brand700", "dark": "brand800"}, "at": 0.0},
					map[string]any{"color": "fadeBg", "at": 1.0},
				},
			},
		},
		Children: []*plugin.UINode{
			{
				Type: "Box",
				Key:  "scrim-overlay",
				Props: map[string]any{
					"position":      "absolute",
					"inset":         0.0,
					"zIndex":        -1.0,
					"pointerEvents": "none",
					"gradient": map[string]any{
						"angle": 180.0,
						"stops": []any{
							map[string]any{"color": "black@0.24", "at": 0.0},
							map[string]any{"color": "fadeBg", "at": 1.0},
						},
					},
				},
			},
			{
				Type: "Row",
				Key:  "icons-row",
				Props: map[string]any{
					"gap":   8.0,
					"align": "center",
				},
				Children: []*plugin.UINode{
					{
						Type: "Icon",
						Key:  "icon-missing",
						Props: map[string]any{
							"name":     "definitely-missing-icon",
							"fallback": "",
							"size":     16.0,
							"color":    "warning400",
						},
					},
					{
						Type: "Icon",
						Key:  "icon-half-star",
						Props: map[string]any{
							"name":     "star-half-full",
							"fallback": "star-outline",
							"size":     16.0,
							"color":    "warning400",
						},
					},
					{
						Type: "Text",
						Key:  "rating-val",
						Props: map[string]any{
							"text":       "8.9",
							"size":       34.0,
							"lineHeight": 38.0,
							"weight":     "bold",
							"tone":       "light",
						},
					},
				},
			},
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(true, 1)
		mgr.RenderInstance(c, th, inst)
	}, 1200, 600)
	tt.Frame()
	tt.Advance(20 * time.Millisecond)
}

func TestImageRotatesAroundCenter(t *testing.T) {
	mgr := New(&env.Env{MainWidth: 100}, HostCallbacks{})
	inst := newInstance("image-rotation", "demo", plugin.SlotSettingsSection, "sec", "")
	props := map[string]any{
		"position": "absolute", "left": 20, "top": 40, "width": 60, "height": 20,
		"transparent": true, "background": "#ff0000", "radius": 4,
	}
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(100, 100).Background(theme.White).Children(func() {
			mgr.renderImage(c, theme.New(false, 1), inst, "cover", &plugin.UINode{Type: "Image", Props: props})
		})
	}, 100, 100)
	tt.Frame()
	if img := tt.Image(); img.RGBAAt(25, 50).G != 0 || img.RGBAAt(50, 25).G != 255 {
		t.Fatal("expected horizontal image before rotation")
	}
	props["rotate"] = -90.0
	tt.Frame()
	if img := tt.Image(); img.RGBAAt(25, 50).G != 255 || img.RGBAAt(50, 25).G != 0 {
		t.Fatal("expected vertical image centered at (50,50)")
	}
}

func TestLoadImageSourceUntypedNilAndUncachedImagePrimitives(t *testing.T) {
	e := &env.Env{MainWidth: 1200}
	mgr := New(e, HostCallbacks{})

	if src := mgr.LoadImageSource("/definitely/missing/logo.png"); src != nil {
		t.Fatalf("expected untyped nil ui.ImageSource for uncached bitmap, got %T (%v)", src, src)
	}
	if src := mgr.LoadImageSource("/definitely/missing/logo.svg"); src != nil {
		t.Fatalf("expected untyped nil ui.ImageSource for uncached svg, got %T (%v)", src, src)
	}

	inst := newInstance("inst-hero-logo", "hikarinagi-detail", plugin.SlotGameDetailHero, "hikarinagi-hero", "g-logo")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "Stack",
		Key:  "hero-g-logo",
		Props: map[string]any{
			"width":     "full",
			"minHeight": 460.0,
		},
		Children: []*plugin.UINode{
			{
				Type: "Image",
				Key:  "bg-banner",
				Props: map[string]any{
					"src":           "/definitely/missing/banner.webp",
					"fallbackSrc":   "/definitely/missing/fallback.webp",
					"position":      "absolute",
					"inset":         0.0,
					"zIndex":        -3.0,
					"pointerEvents": "none",
					"transparent":   true,
					"blur":          20.0,
				},
			},
			{
				Type: "Image",
				Key:  "logo-img",
				Props: map[string]any{
					"src":           "/definitely/missing/logo-uncached.png",
					"maxWidth":      460.0,
					"maxHeight":     132.0,
					"fit":           "contain",
					"transparent":   true,
					"hideWhenEmpty": true,
				},
			},
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(true, 1)
		mgr.RenderInstance(c, th, inst)
	}, 1200, 600)
	tt.Frame()
	tt.Advance(50 * time.Millisecond)
	tt.Frame()
}

func TestRenderStackFullBleedWithCenteredMaxWidthAndNativeProps(t *testing.T) {
	const winW = 1800
	const maxContentW = 1200

	e := &env.Env{MainWidth: winW}
	mgr := New(e, HostCallbacks{})

	inst := newInstance("inst-hero-wide", "hikarinagi-detail", plugin.SlotGameDetailHero, "hikarinagi-hero", "g-wide")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "Stack",
		Key:  "hero-wide",
		Props: map[string]any{
			"width":     "full",
			"minHeight": 560.0,
			"clip":      true,
			"label":     "hero-bg-root",
		},
		Children: []*plugin.UINode{
			{
				Type: "Column",
				Key:  "hero-fg",
				Props: map[string]any{
					"width":         "full",
					"minHeight":     560.0,
					"paddingTop":    20.0,
					"paddingRight":  32.0,
					"paddingBottom": 28.0,
					"paddingLeft":   32.0,
				},
				Children: []*plugin.UINode{
					{
						Type: "Column",
						Key:  "hero-inner",
						Props: map[string]any{
							"width":     "full",
							"maxWidth":  float64(maxContentW),
							"centerX":   true,
							"minHeight": 512.0,
							"justify":   "space-between",
						},
						Children: []*plugin.UINode{
							{
								Type: "Box",
								Key:  "back-pill",
								Props: map[string]any{
									"alignSelf":     "start",
									"paddingTop":    4.0,
									"paddingRight":  12.0,
									"paddingBottom": 4.0,
									"paddingLeft":   8.0,
									"radius":        "full",
								},
								Children: []*plugin.UINode{
									{Type: "NativeSlot", Props: map[string]any{"name": "back"}},
								},
							},
							{
								Type: "Row",
								Key:  "bottom-row",
								Props: map[string]any{
									"width": "full",
									"gap":   32.0,
									"align": "end",
								},
								Children: []*plugin.UINode{
									{
										Type: "Column",
										Key:  "left-col",
										Props: map[string]any{
											"grow":     1.0,
											"basis":    0.0,
											"minWidth": 0.0,
										},
										Children: []*plugin.UINode{
											{
												Type: "Text",
												Key:  "title",
												Props: map[string]any{
													"text":   "美好的每一天",
													"size":   34.0,
													"weight": "bold",
													"tone":   "light",
												},
											},
										},
									},
									{
										Type: "Box",
										Key:  "cover-frame",
										Props: map[string]any{
											"shrink":      0.0,
											"radius":      10.0,
											"clip":        true,
											"shadow":      "lg",
											"border":      true,
											"borderColor": "white@0.18",
										},
										Children: []*plugin.UINode{
											{Type: "NativeSlot", Props: map[string]any{"name": "cover", "width": 196.0}},
										},
									},
								},
							},
						},
					},
				},
			},
		},
	}

	var receivedCoverW float64
	natives := NativeSlots{
		"back": func(c *ui.Context, _ *theme.Theme, _ map[string]any) {
			ui.Box(c.Key("native-back")).Size(60, 24).Label("返回按钮")
		},
		"cover": func(c *ui.Context, _ *theme.Theme, props map[string]any) {
			if w, ok := props["width"].(float64); ok {
				receivedCoverW = w
			}
			ui.Box(c.Key("native-cover")).Size(196, 260).Label("游戏封面")
		},
	}

	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(true, 1)
		ui.Column(c).Width(winW).Children(func() {
			mgr.RenderInstanceWithNatives(c, th, inst, natives)
			ui.Column(c.Key("body-wrap")).FillWidth().Padding(8, 32, 0, 32).Children(func() {
				ui.Column(c.Key("body-inner")).Width(maxContentW).Margin(0, ui.Auto).Label("body-inner-root").Children(func() {
					ui.Box(c.Key("body-marker")).Size(80, 24).Label("正文标记")
				})
			})
		})
	}, winW, 900)
	tt.Frame()

	if receivedCoverW != 196 {
		t.Fatalf("expected NativeSlot cover to receive width=196, got %v", receivedCoverW)
	}

	heroRect, ok := tt.Find("hero-bg-root")
	if !ok {
		t.Fatalf("hero-bg-root not found")
	}
	bodyRect, ok := tt.Find("body-inner-root")
	if !ok {
		t.Fatalf("body-inner-root not found")
	}
	if heroRect.W != winW {
		t.Fatalf("expected hero background to span full width %d, got %v", winW, heroRect.W)
	}
	if heroRect.H < 560 {
		t.Fatalf("expected hero height >= 560, got %v", heroRect.H)
	}
	wantLeft := float32((winW - maxContentW) / 2)
	if bodyRect.X != wantLeft || bodyRect.W != maxContentW {
		t.Fatalf("expected body inner rect X=%v W=%d, got %+v", wantLeft, maxContentW, bodyRect)
	}

	titleRect, ok := tt.Find("美好的每一天")
	if !ok {
		t.Fatalf("title not found in rendered tree")
	}
	if titleRect.X != bodyRect.X {
		t.Fatalf("expected hero title left edge (%v) to align with body left edge (%v)", titleRect.X, bodyRect.X)
	}

	coverRect, ok := tt.Find("游戏封面")
	if !ok {
		t.Fatalf("cover not found in rendered tree")
	}
	coverRight := coverRect.X + coverRect.W
	bodyRight := bodyRect.X + bodyRect.W
	if diff := bodyRight - coverRight; diff < -2 || diff > 2 {
		t.Fatalf("expected hero cover right edge (%v) to align with body right edge (%v)", coverRight, bodyRight)
	}

	backRect, ok := tt.Find("返回按钮")
	if !ok {
		t.Fatalf("back button not found in rendered tree")
	}
	// back button sits inside pill with 8px left padding
	if diff := backRect.X - (bodyRect.X + 8); diff < -2 || diff > 2 {
		t.Fatalf("expected back button to align with body left edge (+8px pill pad): backX=%v bodyX=%v", backRect.X, bodyRect.X)
	}
}

func TestScrollAreaNumericPaddingAndCanvasWheelPan(t *testing.T) {
	e := &env.Env{MainWidth: 800}
	mgr := New(e, HostCallbacks{})

	inst := newInstance("inst-canvas", "kungal-detail", plugin.SlotGameDetailTab, "walkthrough", "g-1")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type:  "Row",
		Key:   "wrap",
		Props: map[string]any{"width": "full"},
		Children: []*plugin.UINode{
			{
				Type:   "Stack",
				Key:    "canvas",
				Props:  map[string]any{"width": 300.0, "height": 200.0, "label": "flow-canvas"},
				Events: map[string]string{"wheel": "on-wheel", "pan": "on-pan"},
			},
			{
				Type:  "ScrollArea",
				Key:   "inspector",
				Props: map[string]any{"height": 200.0, "padding": 16.0, "gap": 10.0},
				Children: []*plugin.UINode{
					{Type: "Text", Props: map[string]any{"text": "详情内容", "label": "inspector-text"}},
				},
			},
		},
	}

	var outerSB components.ScrollBar
	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(true, 1)
		components.ScrollArea(c, th, "outer-scroll", &outerSB, func(w ui.Element) {
			w.Fill()
		}, func(sc ui.Element) {
			sc.Children(func() {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					mgr.RenderInstance(c, th, inst)
					ui.Box(c).FillWidth().Height(600)
				})
			})
		})
	}, 600, 240)
	tt.Frame()

	// 验证 ScrollArea 数值 padding=16 生效（文本左边距相对右侧栏起点 >= 16）
	canvasRect, ok := tt.Find("flow-canvas")
	if !ok {
		t.Fatalf("flow-canvas not found")
	}
	textRect, ok := tt.Find("inspector-text")
	if !ok {
		t.Fatalf("inspector-text not found")
	}
	leftPad := textRect.X - (canvasRect.X + canvasRect.W)
	if leftPad < 15 || leftPad > 17 {
		t.Fatalf("expected ScrollArea numeric padding=16, got leftPad=%v (canvasRight=%v textX=%v)", leftPad, canvasRect.X+canvasRect.W, textRect.X)
	}
	if textRect.Y < 15 || textRect.Y > 17 {
		t.Fatalf("expected ScrollArea numeric top padding=16, got textY=%v", textRect.Y)
	}

	// 验证画布消费滚轮事件，不会穿透滚动外层页面
	tt.Scroll(canvasRect.X+50, canvasRect.Y+50, 0, 80)
	tt.Frame()
	if outerSB.State.Y != 0 {
		t.Fatalf("expected onWheel canvas to consume scroll event, but outerSB.State.Y=%v", outerSB.State.Y)
	}
}

func TestPluginScrollAreaHoverOnlyOverlay(t *testing.T) {
	e := &env.Env{MainWidth: 300}
	mgr := New(e, HostCallbacks{})

	inst := newInstance("inst-scroll", "kungal-detail", plugin.SlotGameDetailTab, "walkthrough", "g-1")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type:  "ScrollArea",
		Key:   "ins-scroll",
		Props: map[string]any{"height": 100.0},
		Children: []*plugin.UINode{
			{Type: "Box", Key: "tall", Props: map[string]any{"width": "full", "height": 300.0, "background": "#ffffff"}},
		},
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		mt := *c.Theme()
		mt.ScrollbarStyle = th.ScrollbarStyle()
		mt.Scrollbar = mt.ScrollbarStyle.Thumb
		mt.ScrollbarWidth = mt.ScrollbarStyle.ThumbWidth
		c.SetTheme(&mt)
		ui.Box(c).Size(200, 100).Background(theme.White).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 300, 200)
	tt.Frame()

	// 指针在滚动区域外时，不绘制常驻滚动条。
	tt.Move(250, 50)
	tt.Frame()
	if px := tt.Image().RGBAAt(197, 20); px.R != 255 || px.G != 255 || px.B != 255 {
		t.Fatalf("plugin ScrollArea painted scrollbar while pointer away: got %+v, want white", px)
	}

	// 指针悬停到滚动区域内时，悬浮滚动条出现。
	tt.Move(100, 50)
	tt.Frame()
	if px := tt.Image().RGBAAt(197, 20); px.R == 255 && px.G == 255 && px.B == 255 {
		t.Fatalf("plugin ScrollArea did not show scrollbar on hover")
	}
}

func TestPluginScrollAreaAutoScrollBottomAllowsUserScroll(t *testing.T) {
	e := &env.Env{MainWidth: 300}
	mgr := New(e, HostCallbacks{})

	tall := &plugin.UINode{
		Type:  "Box",
		Key:   "tall",
		Props: map[string]any{"width": "full", "height": 400.0},
	}
	inst := newInstance("inst-chat", "example-ai-agent", plugin.SlotSidebarPage, "ai-agent", "/plugin/example-ai-agent/ai-agent")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type:     "ScrollArea",
		Key:      "chat-1",
		Props:    map[string]any{"height": 100.0, "autoScrollBottom": true},
		Children: []*plugin.UINode{tall},
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(200, 100).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 200, 100)
	tt.Frame()
	tt.Frame()

	sb := inst.Scrolls["chat-1"]
	if sb == nil {
		t.Fatalf("scroll state not created")
	}
	if sb.State.MaxY != 300 || sb.State.Y != 300 {
		t.Fatalf("initial autoScrollBottom: got Y=%v MaxY=%v, want 300/300", sb.State.Y, sb.State.MaxY)
	}

	// 1. 鼠标滚轮向上滚动（带平滑动画）：不能被每帧强行拉回底部，应能顺畅上滚。
	tt.Move(100, 50)
	tt.Wheel(100, 50, 0, -120)
	tt.Advance(250 * time.Millisecond)
	tt.Frame()
	if sb.State.Y >= sb.State.MaxY-50 {
		t.Fatalf("wheel up from bottom was blocked: got Y=%v MaxY=%v", sb.State.Y, sb.State.MaxY)
	}
	scrolledY := sb.State.Y

	// 2. 用户已向上翻看历史时，即使收到流式更新导致内容变高，也应停留在用户阅读位置。
	tall.Props["height"] = 520.0
	inst.Version++
	tt.Frame()
	tt.Frame()
	if sb.State.MaxY != 420 {
		t.Fatalf("expected MaxY to grow to 420, got %v", sb.State.MaxY)
	}
	if sb.State.Y != scrolledY {
		t.Fatalf("unpinned scroll jumped on streaming update: got Y=%v, want %v", sb.State.Y, scrolledY)
	}

	// 3. 用户滚回底部后，再次收到流式更新应恢复自动贴底。
	tt.Scroll(100, 50, 0, 500)
	tt.Frame()
	if sb.State.Y != sb.State.MaxY {
		t.Fatalf("expected scroll back to bottom: got Y=%v MaxY=%v", sb.State.Y, sb.State.MaxY)
	}
	tall.Props["height"] = 640.0
	inst.Version++
	tt.Frame()
	tt.Frame()
	if sb.State.MaxY != 540 || sb.State.Y != 540 {
		t.Fatalf("re-pinned autoScrollBottom failed: got Y=%v MaxY=%v, want 540/540", sb.State.Y, sb.State.MaxY)
	}
}

func TestPluginFocusedShortcuts(t *testing.T) {
	stub := &formStub{}
	m := New(&env.Env{Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("chat", "demo", plugin.SlotSidebarPage, "chat", "")
	inst.Tree = &plugin.UINode{
		Type: "Column", Key: "card", Events: map[string]string{"escape": "deny"},
		Children: []*plugin.UINode{{
			Type: "Row", Key: "accept",
			Props:  map[string]any{"label": "Accept", "autoFocus": true, "width": 120.0, "height": 36.0},
			Events: map[string]string{"enter": "allow", "press": "click"},
		}},
	}
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Column(c).Fill().Children(func() {
			m.RenderInstance(c, th, inst)
			ui.ButtonBase(c.Key("other")).Size(120, 36).Label("Other")
		})
	}, 400, 300)
	tt.Frame()
	if !tt.Focused("Accept") {
		t.Fatal("expected focus on the default action")
	}
	tt.Key(0, ui.KeyEnter)
	tt.KeyRepeat(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	if err := tt.Click("Other"); err != nil {
		t.Fatal(err)
	}
	tt.Key(0, ui.KeyEnter)
	tt.Key(0, ui.KeyEscape)
	if len(stub.events) != 2 || stub.events[0].HandlerID != "allow" || stub.events[1].HandlerID != "deny" {
		t.Fatalf("expected exactly one Enter and one Escape: %+v", stub.events)
	}
}

func TestNativeHoverStyleGroupHoverAndOnHoverChange(t *testing.T) {
	stub := &formStub{}
	m := New(&env.Env{MainWidth: 600, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("hover-inst", "demo", plugin.SlotSidebarPage, "hover", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "Box",
		Key:  "hover-card",
		Props: map[string]any{
			"width":      160.0,
			"height":     80.0,
			"background": "#101010",
			"cursor":     "pointer",
			"hover": map[string]any{
				"background":  "#204080",
				"borderColor": "#ffffff",
				"shadow":      "md",
				"opacity":     0.9,
				"scale":       1.04,
				"translateY":  -2.0,
				"duration":    0.0,
			},
		},
		Events: map[string]string{
			"hoverChange": "h-hover",
		},
		Children: []*plugin.UINode{
			{
				Type: "Text",
				Key:  "hover-title",
				Props: map[string]any{
					"text":            "Hover Me",
					"color":           "#aaaaaa",
					"groupHoverColor": "#ffffff",
				},
			},
			{
				Type: "Box",
				Key:  "hover-child",
				Props: map[string]any{
					"width":  40.0,
					"height": 20.0,
					"groupHover": map[string]any{
						"background": "#ff0000",
						"scale":      map[string]any{"x": 1.1, "y": 1.1},
						"duration":   0.0,
					},
				},
			},
		},
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(300, 200).Children(func() {
			m.RenderInstance(c, th, inst)
		})
	}, 300, 200)
	tt.Frame()
	if len(stub.events) != 0 {
		t.Fatalf("expected no hover events before pointer enters, got %+v", stub.events)
	}

	// 移入元素：onHoverChange(true) 只触发一次，连续重绘不重复派发
	tt.Move(60, 40)
	tt.Frame()
	tt.Frame()
	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-hover" || stub.events[0].Payload != true {
		t.Fatalf("expected single hoverChange(true), got %+v", stub.events)
	}

	// 移出元素：onHoverChange(false) 只触发一次
	tt.Move(260, 180)
	tt.Frame()
	tt.Frame()
	if len(stub.events) != 2 || stub.events[1].HandlerID != "h-hover" || stub.events[1].Payload != false {
		t.Fatalf("expected single hoverChange(false), got %+v", stub.events)
	}
}

func TestScrollAreaViewportChangeAndLazyImageLoading(t *testing.T) {
	dir := t.TempDir()
	topImg := filepath.Join(dir, "top.png")
	bottomImg := filepath.Join(dir, "bottom.png")
	if err := os.WriteFile(topImg, makeTestPNG(t, 24, 24, color.RGBA{R: 255, G: 0, B: 0, A: 255}), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(bottomImg, makeTestPNG(t, 24, 24, color.RGBA{R: 0, G: 255, B: 0, A: 255}), 0o644); err != nil {
		t.Fatal(err)
	}

	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 300, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("scroll-vp", "demo", plugin.SlotSidebarPage, "vp", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "ScrollArea",
		Key:  "sc-vp",
		Props: map[string]any{
			"height":       100.0,
			"viewportStep": 60.0,
		},
		Events: map[string]string{
			"viewportChange": "h-vp",
		},
		Children: []*plugin.UINode{
			{Type: "Image", Key: "img-top", Props: map[string]any{"src": topImg, "width": 40.0, "height": 40.0}},
			{Type: "Box", Key: "gap-box", Props: map[string]any{"width": "full", "height": 900.0}},
			{Type: "Image", Key: "img-bottom", Props: map[string]any{"src": bottomImg, "width": 40.0, "height": 40.0}},
		},
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(200, 100).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 200, 100)
	tt.Frame()
	tt.Frame()

	// 1. 应派发初始视口事件
	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-vp" {
		t.Fatalf("expected 1 initial viewportChange event, got %+v", stub.events)
	}
	// 2. 顶部图片在视口内应加载，底部图片在 940px 之外不应触发加载
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if mgr.getCachedBitmap(topImg) != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if mgr.getCachedBitmap(topImg) == nil {
		t.Fatalf("expected visible top image to be loaded")
	}
	if mgr.getCachedBitmap(bottomImg) != nil {
		t.Fatalf("expected far-offscreen bottom image not to load before scrolling near it")
	}

	// 3. 小幅滚动（< viewportStep=60）不重复派发事件
	tt.Scroll(100, 50, 0, 20)
	tt.Frame()
	if len(stub.events) != 1 {
		t.Fatalf("expected scroll delta < viewportStep to be throttled, got %d events", len(stub.events))
	}

	// 4. 滚到底部：应派发 viewportChange 且底部图片按需加载
	tt.Scroll(100, 50, 0, 1000)
	tt.Frame()
	tt.Frame()
	if len(stub.events) < 2 {
		t.Fatalf("expected viewportChange after scrolling to bottom, got %+v", stub.events)
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if mgr.getCachedBitmap(bottomImg) != nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if mgr.getCachedBitmap(bottomImg) == nil {
		t.Fatalf("expected bottom image to load once scrolled into viewport")
	}
}

func TestLayoutOnLayoutPercentAspectRatioAndOverflow(t *testing.T) {
	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 400, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("layout-box", "demo", plugin.SlotSidebarPage, "layout", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "Box",
		Key:  "panel",
		Props: map[string]any{
			"width":       "50%",
			"aspectRatio": 2.0,
			"overflow":    "clip-x",
			"hover":       map[string]any{"scale": 1.12},
		},
		Events: map[string]string{
			"layout": "h-layout",
		},
		Children: []*plugin.UINode{
			{Type: "Text", Key: "lbl", Props: map[string]any{"text": "hi"}},
		},
	}

	th := theme.New(false, 1)
	containerW := float32(400)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(containerW, 300).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 400, 300)
	tt.Frame()
	tt.Frame()

	if len(stub.events) != 1 || stub.events[0].HandlerID != "h-layout" {
		t.Fatalf("expected 1 initial layout event, got %+v", stub.events)
	}
	payload, ok := stub.events[0].Payload.(map[string]any)
	if !ok {
		t.Fatalf("expected map payload, got %T", stub.events[0].Payload)
	}
	w, _ := payload["width"].(float32)
	h, _ := payload["height"].(float32)
	if w < 199 || w > 201 || h < 99 || h > 101 {
		t.Fatalf("expected 50%% width=200 and aspectRatio=2 height=100, got width=%v height=%v", w, h)
	}

	// 悬停触发 scale 视觉变换，不应误触发 onLayout（基于变换前 LayoutBounds）
	tt.Move(50, 50)
	tt.Frame()
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if len(stub.events) != 1 {
		t.Fatalf("expected hover transform not to re-fire onLayout, got %d events: %+v", len(stub.events), stub.events)
	}

	// 容器宽度变化后应触发新的 onLayout
	containerW = 280
	tt.Frame()
	tt.Frame()
	if len(stub.events) != 2 {
		t.Fatalf("expected 2nd layout event after resize, got %+v", stub.events)
	}
	payload2 := stub.events[1].Payload.(map[string]any)
	w2, _ := payload2["width"].(float32)
	h2, _ := payload2["height"].(float32)
	if w2 < 139 || w2 > 141 || h2 < 69 || h2 > 71 {
		t.Fatalf("expected resized width=140 height=70, got width=%v height=%v", w2, h2)
	}
}

func TestHorizontalScrollAreaOverflowAndReachEnd(t *testing.T) {
	makeCards := func(n int) []*plugin.UINode {
		out := make([]*plugin.UINode, 0, n)
		for i := 0; i < n; i++ {
			out = append(out, &plugin.UINode{
				Type:  "Box",
				Key:   fmt.Sprintf("card-%d", i),
				Props: map[string]any{"width": 100.0, "height": 80.0, "shrink": 0.0},
			})
		}
		return out
	}

	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 300, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("hscroll", "demo", plugin.SlotSidebarPage, "hs", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "ScrollArea",
		Key:  "h-sc",
		Props: map[string]any{
			"horizontal":     true,
			"showScrollbars": false,
			"gap":            10.0,
			"height":         100.0,
			"viewportStep":   50.0,
		},
		Events: map[string]string{
			"viewportChange": "h-vp",
			"reachEnd":       "h-end",
			"layout":         "h-layout",
		},
		Children: makeCards(6),
	}

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(300, 120).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 300, 120)
	tt.Frame()
	tt.Frame()

	var lastVP map[string]any
	var sawLayout bool
	for _, ev := range stub.events {
		if ev.HandlerID == "h-vp" {
			lastVP, _ = ev.Payload.(map[string]any)
		}
		if ev.HandlerID == "h-layout" {
			sawLayout = true
		}
	}
	if !sawLayout {
		t.Fatalf("expected ScrollArea onLayout to fire")
	}
	if lastVP == nil {
		t.Fatalf("expected initial horizontal viewportChange event, got %+v", stub.events)
	}
	if ovX, _ := lastVP["overflowX"].(bool); !ovX {
		t.Fatalf("expected overflowX=true for 650px cards in 300px viewport, got %+v", lastVP)
	}
	if ovY, _ := lastVP["overflowY"].(bool); ovY {
		t.Fatalf("expected overflowY=false, got %+v", lastVP)
	}
	if cw, _ := lastVP["contentWidth"].(float32); cw < 640 {
		t.Fatalf("expected contentWidth >= 640, got %v", cw)
	}

	// 横向滚动到最右端，触发 onReachEnd 与更新后的 scrollLeft
	tt.Scroll(150, 50, 600, 0)
	tt.Frame()
	tt.Frame()

	var sawEnd bool
	for _, ev := range stub.events {
		if ev.HandlerID == "h-vp" {
			lastVP, _ = ev.Payload.(map[string]any)
		}
		if ev.HandlerID == "h-end" {
			sawEnd = true
		}
	}
	if !sawEnd {
		t.Fatalf("expected onReachEnd after scrolling to horizontal end, events=%+v", stub.events)
	}
	if sl, _ := lastVP["scrollLeft"].(float32); sl <= 0 {
		t.Fatalf("expected scrollLeft > 0 after horizontal scroll, got %+v", lastVP)
	}

	// 减少卡片数量至不再溢出：应自动触发新的 viewportChange 且 overflowX=false
	inst.Tree.Children = makeCards(2)
	inst.Version++
	tt.Frame()
	tt.Frame()
	for _, ev := range stub.events {
		if ev.HandlerID == "h-vp" {
			lastVP, _ = ev.Payload.(map[string]any)
		}
	}
	if ovX, _ := lastVP["overflowX"].(bool); ovX {
		t.Fatalf("expected overflowX=false after shrinking to 2 cards, got %+v", lastVP)
	}
}

func TestMarqueeAutoOverflowPauseAndResize(t *testing.T) {
	stub := &formStub{}
	mgr := New(&env.Env{MainWidth: 500, Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("marquee", "demo", plugin.SlotSidebarPage, "mq", "")
	inst.Version = 1
	inst.Tree = &plugin.UINode{
		Type: "Marquee",
		Key:  "mq-rail",
		Props: map[string]any{
			"gap":          10.0,
			"repeatGap":    20.0,
			"speed":        100.0,
			"auto":         true,
			"pauseOnHover": true,
			"idleJustify":  "center",
		},
		Events: map[string]string{
			"overflowChange": "h-ov",
		},
		Children: []*plugin.UINode{
			{Type: "Box", Key: "g1", Props: map[string]any{"width": 100.0, "height": 60.0, "shrink": 0.0, "label": "card-g1"}, Events: map[string]string{"press": "h-g1"}},
			{Type: "Box", Key: "g2", Props: map[string]any{"width": 100.0, "height": 60.0, "shrink": 0.0, "label": "card-g2"}},
			{Type: "Box", Key: "g3", Props: map[string]any{"width": 100.0, "height": 60.0, "shrink": 0.0}},
		},
	}

	th := theme.New(false, 1)
	containerW := float32(500)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Box(c).Size(containerW, 100).Children(func() {
			mgr.RenderInstance(c, th, inst)
		})
	}, 500, 100)
	tt.Frame()
	tt.Frame()
	tt.Frame()

	// 1. 宽度 500 > 内容 320：不溢出，静止居中
	var lastOV map[string]any
	for _, ev := range stub.events {
		if ev.HandlerID == "h-ov" {
			lastOV, _ = ev.Payload.(map[string]any)
		}
	}
	if lastOV == nil {
		t.Fatalf("expected initial overflowChange event, got %+v", stub.events)
	}
	if ov, _ := lastOV["overflow"].(bool); ov {
		t.Fatalf("expected overflow=false when containerW=500 > contentW=320, got %+v", lastOV)
	}
	cardBefore, ok := tt.Find("card-g1")
	if !ok {
		t.Fatalf("expected to find card-g1 in static marquee")
	}
	firstCardX := cardBefore.X
	if firstCardX < 80 || firstCardX > 100 {
		t.Fatalf("expected centered static card around x=90, got %+v", cardBefore)
	}
	tt.Advance(200 * time.Millisecond)
	tt.Frame()
	if cur, ok := tt.Find("card-g1"); !ok || cur.X != firstCardX {
		t.Fatalf("expected static marquee not to move, was %v now %+v (ok=%v)", firstCardX, cur, ok)
	}

	// 2. 窗口变窄至 240（< 320）：先把指针移出容器外避免触发 pauseOnHover，自动切换为溢出循环滚动并触发 overflowChange(true)
	tt.Move(480, 95)
	containerW = 240
	tt.Frame()
	tt.Frame()
	for _, ev := range stub.events {
		if ev.HandlerID == "h-ov" {
			lastOV, _ = ev.Payload.(map[string]any)
		}
	}
	if ov, _ := lastOV["overflow"].(bool); !ov {
		t.Fatalf("expected overflow=true when containerW=240 < contentW=320, got %+v", lastOV)
	}

	startRect, ok := tt.Find("card-g2")
	if !ok {
		t.Fatalf("expected card-g2 to be present in scrolling marquee")
	}
	xStart := startRect.X
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	movedRect, ok := tt.Find("card-g2")
	if !ok {
		t.Fatalf("expected card-g2 after advancing marquee")
	}
	if movedRect.X >= xStart-5 {
		t.Fatalf("expected marquee to scroll left after advancing time: start=%v moved=%v", xStart, movedRect.X)
	}

	// 3. 鼠标悬停时原地平滑暂停，不跳回起点
	tt.Move(60, 30)
	tt.Frame()
	pausedRect, _ := tt.Find("card-g2")
	xPaused := pausedRect.X
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	afterHoverRect, _ := tt.Find("card-g2")
	if afterHoverRect.X != xPaused {
		t.Fatalf("expected hover to pause marquee in place: paused=%v after=%v", xPaused, afterHoverRect.X)
	}

	// 点击悬停中的卡片应正常触发 onPress
	g1Paused, ok := tt.Find("card-g1")
	if !ok || g1Paused.W <= 0 {
		t.Fatalf("expected clipped visible card-g1 during hover pause, got %+v", g1Paused)
	}
	tt.ClickAt(g1Paused.X+10, g1Paused.Y+10)
	tt.Frame()
	var sawCardPress bool
	for _, ev := range stub.events {
		if ev.HandlerID == "h-g1" {
			sawCardPress = true
		}
	}
	if !sawCardPress {
		t.Fatalf("expected clicking card inside marquee to dispatch onPress, events=%+v", stub.events)
	}

	// 4. 移开鼠标后从暂停位置继续向左滚动
	tt.Move(480, 95)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	tt.Advance(80 * time.Millisecond)
	tt.Frame()
	resumedRect, _ := tt.Find("card-g2")
	if resumedRect.X >= xPaused-5 {
		t.Fatalf("expected marquee to resume scrolling left from %v, got %v", xPaused, resumedRect.X)
	}
}
