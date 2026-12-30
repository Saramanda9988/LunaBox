package pluginui

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/launcher"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

type dialogStub struct {
	api.PluginService
	ids     []string
	results []any
}

func (s *dialogStub) LaunchRunners(string) []launcher.RunnerMeta           { return nil }
func (s *dialogStub) LaunchModes(string) []launcher.LaunchModeMeta         { return nil }
func (s *dialogStub) CheckLaunchModeWhen(string, any) bool                 { return true }
func (s *dialogStub) CloudProviders() []cloudprovider.ExternalProviderMeta { return nil }

func (s *dialogStub) List() []plugin.PluginInfo {
	return []plugin.PluginInfo{{ID: "steam-accounts", Name: "Steam 多账号"}}
}

func (s *dialogStub) ResolveDialog(_, dialogID string, result any) {
	s.ids = append(s.ids, dialogID)
	s.results = append(s.results, result)
}

// 插件对话框按请求顺序逐个显示：select 必须先选中才能确认，作答后显示下一个；confirm 取消回传 false。
func TestPluginDialogsAnswerInOrder(t *testing.T) {
	stub := &dialogStub{}
	m := New(&env.Env{Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	m.handleAction(plugin.UIAction{Type: "dialog", PluginID: "steam-accounts", DialogID: "d1", Dialog: &plugin.DialogSpec{
		Kind:  "select",
		Title: "选择 Steam 账号",
		Options: []plugin.DialogOption{
			{Value: "alice", Label: "Alice", Description: "alice_login"},
			{Value: "bob", Label: "Bob"},
		},
	}})
	m.handleAction(plugin.UIAction{Type: "dialog", PluginID: "steam-accounts", DialogID: "d2", Dialog: &plugin.DialogSpec{
		Kind: "confirm", Title: "删除这个游戏？", Danger: true,
	}})
	m.handleAction(plugin.UIAction{Type: "dialog", PluginID: "steam-accounts", DialogID: "d3", Dialog: &plugin.DialogSpec{
		Kind: "confirm", Title: "插件卸载时关闭",
	}})

	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) { m.DialogView(c, th, 0) }, 900, 700)
	frames := func() { tt.Advance(20 * time.Millisecond); tt.Advance(20 * time.Millisecond) }
	frames()

	texts := tt.Texts()
	if !slices.Contains(texts, "选择 Steam 账号") || !slices.Contains(texts, "Steam 多账号") || slices.Contains(texts, "删除这个游戏？") {
		t.Fatalf("first dialog should show alone with the plugin name: %q", texts)
	}
	// 没有选中项时确认无效
	if err := tt.Click(locales.CommonConfirm()); err != nil {
		t.Fatal(err)
	}
	frames()
	if len(stub.ids) != 0 {
		t.Fatalf("confirm without a selection should do nothing, got %v", stub.results)
	}
	if err := tt.Click("Bob"); err != nil {
		t.Fatal(err)
	}
	frames()
	if err := tt.Click(locales.CommonConfirm()); err != nil {
		t.Fatal(err)
	}
	frames()
	if len(stub.ids) != 1 || stub.ids[0] != "d1" || stub.results[0] != "bob" {
		t.Fatalf("select answer: ids=%v results=%v", stub.ids, stub.results)
	}

	if texts := tt.Texts(); !slices.Contains(texts, "删除这个游戏？") {
		t.Fatalf("second dialog should show next: %q", texts)
	}
	if err := tt.Click(locales.CommonCancel()); err != nil {
		t.Fatal(err)
	}
	frames()
	if len(stub.ids) != 2 || stub.ids[1] != "d2" || stub.results[1] != false {
		t.Fatalf("confirm cancel: ids=%v results=%v", stub.ids, stub.results)
	}

	// 插件卸载：宿主发 closeDialog，直接移除，不再回传
	m.handleAction(plugin.UIAction{Type: "closeDialog", PluginID: "steam-accounts", DialogID: "d3"})
	frames()
	if len(m.dialogs) != 0 || len(stub.ids) != 2 {
		t.Fatalf("closeDialog should drop the dialog silently: dialogs=%d ids=%v", len(m.dialogs), stub.ids)
	}
}

type formStub struct {
	api.PluginService
	events []plugin.UIEvent
}

func (s *formStub) DispatchEvent(event plugin.UIEvent) {
	s.events = append(s.events, event)
}

func TestModalBoxInsideScroll(t *testing.T) {
	stub := &formStub{}
	m := New(&env.Env{Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	inst := newInstance("settings", "example", plugin.SlotSettingsSection, "providers", "")
	inst.Tree = &plugin.UINode{Type: "Box", Key: "form",
		Props:  map[string]any{"modal": true, "maxWidth": 400.0},
		Events: map[string]string{"close": "cancel"},
		Children: []*plugin.UINode{
			{Type: "Input", Key: "name", Props: map[string]any{"value": "old"}},
			{Type: "Textarea", Key: "models", Props: map[string]any{"value": "alpha"}},
			{Type: "Button", Key: "save", Props: map[string]any{
				"label": "Save", "inputKeys": []any{"name", "models"},
			}, Events: map[string]string{"press": "submit"}},
		},
	}
	th := theme.New(false, 1)
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Size(180, 80).Children(func() {
			m.RenderInstance(c, th, inst)
		})
	}, 800, 640)
	tt.Frame()
	tt.Frame()
	if r, ok := tt.Find("Save"); !ok || r.X < 180 || r.Y < 80 {
		t.Fatalf("expected a modal outside the parent scroll area, got %+v", r)
	}
	inst.Inputs["name"].Value = "current"
	inst.Inputs["private"] = &InputState{Value: "unrelated"}
	if err := tt.Click("Save"); err != nil {
		t.Fatal(err)
	}
	if len(stub.events) != 1 || stub.events[0].HandlerID != "submit" {
		t.Fatalf("unexpected events: %+v", stub.events)
	}
	values, ok := stub.events[0].Payload.(map[string]string)
	if !ok || len(values) != 2 || values["name"] != "current" || values["models"] != "alpha" {
		t.Fatalf("expected latest values for requested keys only: %v", values)
	}
	tt.Key(0, ui.KeyEscape)
	tt.ClickAt(60, 120)
	if len(stub.events) != 3 || stub.events[1].HandlerID != "cancel" || stub.events[2].HandlerID != "cancel" {
		t.Fatalf("expected close events from Esc and backdrop, got %+v", stub.events)
	}
}

func TestPluginPrompt(t *testing.T) {
	for _, tc := range []struct {
		name     string
		initial  string
		typed    string
		password bool
		action   string
		want     any
	}{
		{name: "confirm default", initial: "Alice", action: "confirm", want: "Alice"},
		{name: "confirm empty", action: "confirm", want: ""},
		{name: "confirm typed", typed: "  Bob  ", action: "confirm", want: "  Bob  "},
		{name: "submit password", typed: "secret", password: true, action: "enter", want: "secret"},
		{name: "cancel", initial: "Alice", action: "cancel"},
		{name: "escape while typing", typed: "draft", action: "escape"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			stub := &dialogStub{}
			m := New(&env.Env{Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
			m.handleAction(plugin.UIAction{Type: "dialog", PluginID: "steam-accounts", DialogID: "prompt", Dialog: &plugin.DialogSpec{
				Kind: "prompt", Title: "Account", Placeholder: "Enter value", Default: tc.initial, Password: tc.password,
			}})
			th := theme.New(tc.password, 1)
			tt := ui.NewTester(func(c *ui.Context) { m.DialogView(c, th, 0) }, 900, 700)
			tt.Frame()
			tt.Frame()
			click := func(text string) {
				t.Helper()
				if err := tt.Click(text); err != nil {
					t.Fatal(err)
				}
			}
			if tc.typed != "" {
				click("Enter value")
				tt.Type(tc.typed)
				tt.Frame()
				if tc.password && tt.HasText(tc.typed) {
					t.Fatal("password rendered as plain text")
				}
			}
			switch tc.action {
			case "confirm":
				click(locales.CommonConfirm())
			case "cancel":
				click(locales.CommonCancel())
			case "enter":
				tt.Key(0, ui.KeyEnter)
			case "escape":
				tt.Key(0, ui.KeyEscape)
			}
			tt.Frame()
			if len(m.dialogs) != 0 || len(stub.results) != 1 || stub.ids[0] != "prompt" || stub.results[0] != tc.want {
				t.Fatalf("pending=%d ids=%v results=%#v, want %#v", len(m.dialogs), stub.ids, stub.results, tc.want)
			}
		})
	}
}
