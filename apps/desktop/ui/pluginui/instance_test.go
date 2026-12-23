package pluginui

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/plugin"
	"lunabox/backend/service/cloudprovider"
	"lunabox/backend/service/launcher"
	"lunabox/desktop/api"
	"lunabox/desktop/ui/env"
)

type slotCallsStub struct {
	api.PluginService
	mounts, updates, unmounts int
}

func (s *slotCallsStub) LaunchRunners(string) []launcher.RunnerMeta           { return nil }
func (s *slotCallsStub) LaunchModes(string) []launcher.LaunchModeMeta         { return nil }
func (s *slotCallsStub) CheckLaunchModeWhen(string, any) bool                 { return true }
func (s *slotCallsStub) CloudProviders() []cloudprovider.ExternalProviderMeta { return nil }

func (s *slotCallsStub) MountSlot(string, string, string, string, any)  { s.mounts++ }
func (s *slotCallsStub) UpdateSlot(string, string, string, string, any) { s.updates++ }
func (s *slotCallsStub) UnmountSlot(string, string)                     { s.unmounts++ }

// 详情页切换游玩状态等会改变插槽 props：实例应原地更新并保留上一棵树，
// 否则重建期间 RenderSlot 报告未就绪，页面会闪回宿主的回退布局。
func TestEnsureMountedKeepsTreeWhenPropsChange(t *testing.T) {
	stub := &slotCallsStub{}
	m := New(&env.Env{Svc: &api.Services{Plugin: stub}}, HostCallbacks{})
	props := map[string]any{"gameId": "g1", "status": "playing"}
	inst := m.EnsureMounted(plugin.SlotGameDetailHero, "demo", "hero", "g1", props)
	m.applyTreeUpdate(plugin.UITreeUpdate{InstanceID: inst.ID, PluginID: "demo", Version: 1, Tree: &plugin.UINode{Type: "Column"}})

	if again := m.EnsureMounted(plugin.SlotGameDetailHero, "demo", "hero", "g1", props); again != inst || stub.updates != 0 {
		t.Fatalf("same props should reuse the instance without updating (updates=%d)", stub.updates)
	}
	props2 := map[string]any{"gameId": "g1", "status": "completed"}
	got := m.EnsureMounted(plugin.SlotGameDetailHero, "demo", "hero", "g1", props2)
	if got != inst || got.Tree == nil {
		t.Fatal("changed props should keep the instance and its last tree")
	}
	if stub.mounts != 1 || stub.updates != 1 || stub.unmounts != 0 {
		t.Fatalf("expected one mount and one in-place update, got mounts=%d updates=%d unmounts=%d", stub.mounts, stub.updates, stub.unmounts)
	}
}

type reloadStub struct {
	slotCallsStub
	slots []plugin.SlotRegistration
}

func (s *reloadStub) Slots(string) []plugin.SlotRegistration       { return s.slots }
func (s *reloadStub) Decorations() []plugin.DecorationRegistration { return nil }

func TestReloadRemountsOnlyReplacedSlots(t *testing.T) {
	s := &reloadStub{}
	m := New(&env.Env{Svc: &api.Services{Plugin: s}}, HostCallbacks{})
	m.syncRegistrations()
	mount := func(id string) *Instance {
		return m.EnsureMounted(plugin.SlotSidebarPage, "demo", id, "route", nil)
	}
	mount("home")
	if s.mounts != 0 {
		t.Fatal("mounted before registration")
	}
	for i, id := range []string{"home", "other"} {
		s.slots = append(s.slots, plugin.SlotRegistration{
			SlotName: plugin.SlotSidebarPage, PluginID: "demo", ID: id, Generation: uint64(i + 1), HasRender: true,
		})
	}
	m.syncRegistrations()
	home, other := mount("home"), mount("other")
	s.slots[0].Generation = 3
	m.syncRegistrations()
	m.applyTreeUpdate(plugin.UITreeUpdate{InstanceID: home.ID, Tree: &plugin.UINode{Type: "Text"}})
	if next := mount("home"); next == home || !next.Pending() || mount("other") != other {
		t.Fatal("expected only home to be remounted with a fresh tree")
	}
	if s.mounts != 3 || s.unmounts != 1 {
		t.Fatalf("unexpected calls: %+v", s)
	}
}

func TestDevelopmentActions(t *testing.T) {
	pressed := 0
	m := New(&env.Env{}, HostCallbacks{})
	m.recording = &devFrame{pluginID: "demo", zoom: 2}
	m.DevelopmentButton("other", "key", "Other", ui.Rect{}, func() { pressed++ })
	m.DevelopmentButton("demo", "key", "Test", ui.Rect{W: 12}, func() { pressed++ })
	if len(m.recording.nodes) != 1 || m.recording.nodes[0].Bounds.W != 24 {
		t.Fatal("captured another plugin or lost the window zoom")
	}
	if err := m.recording.act(DevAction{ID: "key", Action: "setValue"}); err == nil || pressed != 0 {
		t.Fatal("accepted invalid action")
	}
	if err := m.recording.act(DevAction{ID: "key", Action: "press"}); err != nil || pressed != 1 {
		t.Fatal("button was not activated")
	}
	inst := newInstance("inst", "demo", "sidebar.page", "test", "")
	inst.Inputs["input"] = &InputState{Value: "secret"}
	m.recordNode(inst, &plugin.UINode{Type: "Input", Props: map[string]any{"password": true}}, "input", "input", ui.Element{})
	input := m.recording.nodes[1]
	if input.Value != "" || len(input.Actions) != 0 {
		t.Fatal("password field exposed")
	}
	st := &ui.ScrollState{MaxY: 200}
	m.recording.add(&devControl{scroll: st}, ui.Rect{W: 30, H: 100})
	if err := m.recording.scroll(DevAction{X: 15, Y: 40, DY: 120}); err != nil || st.Y != 60 {
		t.Fatalf("scroll: %v, y=%f", err, st.Y)
	}
}
