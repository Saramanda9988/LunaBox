package plugin

import (
	"encoding/json"
	"errors"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/MoeForge/moejs"

	"lunabox/backend/appruntime"
)

type dialogRuntime struct {
	appruntime.Runtime
	visible         bool
	file, directory appruntime.OpenDialogOptions
	save            appruntime.SaveDialogOptions
}

func (r *dialogRuntime) ShowWindow() { r.visible = true }

func (r *dialogRuntime) OpenFile(o appruntime.OpenDialogOptions) (string, error) {
	if !r.visible {
		return "", errors.New("hidden parent")
	}
	switch o.Title {
	case "":
		return "", nil
	case "fail":
		return "", errors.New("picker failed")
	}
	r.file = o
	return "/image.png", nil
}

func (r *dialogRuntime) OpenDirectory(o appruntime.OpenDialogOptions) (string, error) {
	if o.Title == "" {
		return "", nil
	}
	r.directory = o
	return "/folder", nil
}

func (r *dialogRuntime) SaveFile(o appruntime.SaveDialogOptions) (string, error) {
	if o.Title == "" {
		return "", nil
	}
	r.save = o
	return "/export.jpg", nil
}

func TestNativeFileDialogs(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"files": `export async function apply(ctx) {
  const base = { directory: '/start', showHiddenFiles: true };
  const filters = [{ name: 'Images', extensions: ['png', '.jpg', '*.webp', ''] }];
  const file = await ctx.ui.openFile({ ...base, title: 'File', filters });
  const dir = await ctx.ui.openDirectory({ ...base, title: 'Folder' });
  const save = await ctx.ui.saveFile({ ...base, title: 'Save', filename: 'export.jpg', filters });
  const cancelFile = await ctx.ui.openFile();
  const cancelDir = await ctx.ui.openDirectory();
  const cancelSave = await ctx.ui.saveFile();
  const failed = await ctx.ui.openFile({title: 'fail'}).then(() => false, e => e.message === 'picker failed');
  ctx.storage.set('results', [file, dir, save, cancelFile === null, cancelDir === null, cancelSave === null, failed]);
}`,
	}, []string{"files"})
	rt := &dialogRuntime{Runtime: appruntime.Unavailable()}
	mgr.SetRuntime(rt)
	mgr.SetMainWindowVisibleProvider(func() bool { return rt.visible })
	enableTestPlugin(t, mgr, "files")
	if got := string(waitStorage(t, mgr, "files", "results")); got != `["/image.png","/folder","/export.jpg",true,true,true,true]` {
		t.Fatalf("file dialog results: %s", got)
	}
	filters := []appruntime.FileFilter{{DisplayName: "Images", Pattern: "*.png;*.jpg;*.webp"}}
	if !reflect.DeepEqual(rt.file, appruntime.OpenDialogOptions{Title: "File", Directory: "/start", ShowHiddenFiles: true, Filters: filters}) {
		t.Errorf("open file options: %+v", rt.file)
	}
	if !reflect.DeepEqual(rt.directory, appruntime.OpenDialogOptions{Title: "Folder", Directory: "/start", ShowHiddenFiles: true}) {
		t.Errorf("directory options: %+v", rt.directory)
	}
	if !reflect.DeepEqual(rt.save, appruntime.SaveDialogOptions{Title: "Save", Directory: "/start", Filename: "export.jpg", ShowHiddenFiles: true, Filters: filters}) {
		t.Errorf("save file options: %+v", rt.save)
	}
}

func TestPromptResultsAndUnload(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"prompt": `export function apply(ctx) {
  ctx.ui.prompt({ title: 'Login', message: 'Account', placeholder: 'Name', password: true, default: 'A' })
    .then(v => ctx.storage.set('text', v));
  ctx.ui.prompt().then(v => ctx.storage.set('empty', v === ''));
  ctx.ui.prompt({}).then(v => ctx.storage.set('cancel', v === null));
  ctx.ui.prompt({ title: 'Pending' });
}`,
	}, []string{"prompt"})
	actions := make(chan UIAction, 8)
	off := mgr.UI().SubscribeActions(func(a UIAction) { actions <- a })
	defer off()
	next := func(kind string) UIAction {
		t.Helper()
		select {
		case a := <-actions:
			if a.Type != kind || a.PluginID != "prompt" {
				t.Fatalf("unexpected action: %+v", a)
			}
			return a
		case <-time.After(3 * time.Second):
			t.Fatalf("missing %s action", kind)
			return UIAction{}
		}
	}
	enableTestPlugin(t, mgr, "prompt")
	first := next("dialog")
	if s := first.Dialog; s.Kind != "prompt" || s.Title != "Login" || s.Message != "Account" || s.Placeholder != "Name" || !s.Password || s.Default != "A" {
		t.Fatalf("prompt spec: %+v", s)
	}
	empty, cancel, pending := next("dialog"), next("dialog"), next("dialog")
	if empty.Dialog.Title == "" {
		t.Fatal("missing fallback title")
	}
	mgr.ResolveDialog("prompt", first.DialogID, json.RawMessage(`" B "`))
	mgr.ResolveDialog("prompt", empty.DialogID, json.RawMessage(`""`))
	mgr.ResolveDialog("prompt", cancel.DialogID, nil)
	for key, want := range map[string]string{"text": `" B "`, "empty": "true", "cancel": "true"} {
		if got := string(waitStorage(t, mgr, "prompt", key)); got != want {
			t.Errorf("%s = %s, want %s", key, got, want)
		}
	}
	if err := mgr.Disable("prompt"); err != nil {
		t.Fatal(err)
	}
	if got := next("closeDialog"); got.DialogID != pending.DialogID {
		t.Errorf("closed dialog %s, want %s", got.DialogID, pending.DialogID)
	}
}

type testClipboard struct{ text string }

func (c *testClipboard) ReadText() string      { return c.text }
func (c *testClipboard) WriteText(text string) { c.text = text }

type testNotifications struct{ sent []NotificationSpec }

func (n *testNotifications) Send(spec NotificationSpec) error {
	if spec.Title == "fail" {
		return errors.New("notification failed")
	}
	n.sent = append(n.sent, spec)
	return nil
}

func TestClipboardAndNotifications(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"desktop": `export async function apply(ctx) {
  const wrote = await ctx.clipboard.writeText("  Luna 🌙  ");
  const text = await ctx.clipboard.readText();
  await ctx.clipboard.writeText("");
  const cleared = await ctx.clipboard.readText();
  const sent = await ctx.notifications.send({
    id: 'job', title: 'Ready', subtitle: 'Update', body: 'Done', group: 'tasks',
    image: 'assets/icon.png', silent: true,
  });
  const invalid = await ctx.notifications.send({title: '  '}).then(() => false, () => true);
  const failed = await ctx.notifications.send({title: 'fail'}).then(() => false, e => e.message === 'notification failed');
  ctx.storage.set('results', [wrote === undefined, text, cleared, sent === undefined, invalid, failed]);
}`,
	}, []string{"desktop"})
	notifications := &testNotifications{}
	mgr.SetClipboard(&testClipboard{})
	mgr.SetNotifications(notifications)
	enableTestPlugin(t, mgr, "desktop")
	if got := string(waitStorage(t, mgr, "desktop", "results")); got != `[true,"  Luna 🌙  ","",true,true,true]` {
		t.Fatalf("desktop results: %s", got)
	}
	want := NotificationSpec{
		ID: "job", Title: "Ready", Subtitle: "Update", Body: "Done", Group: "tasks", Silent: true,
		ImagePath: filepath.Join(mgr.activePlugin("desktop").Dir, "assets", "icon.png"),
	}
	if len(notifications.sent) != 1 || notifications.sent[0] != want {
		t.Errorf("notifications: %+v", notifications.sent)
	}
}

func TestDesktopBridgesUnavailable(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"headless": `export async function apply(ctx) {
  const rejected = promise => promise.then(() => false, () => true);
  ctx.storage.set('results', [
    await rejected(ctx.clipboard.readText()), await rejected(ctx.clipboard.writeText('text')),
    await rejected(ctx.notifications.send({title: 'test'})), await rejected(ctx.ui.openFile()),
  ]);
}`,
	}, []string{"headless"})
	enableTestPlugin(t, mgr, "headless")
	if got := string(waitStorage(t, mgr, "headless", "results")); got != `[true,true,true,true]` {
		t.Fatalf("missing bridges should reject: %s", got)
	}
}

func TestHostThemeAndRouteSubscriptions(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"events": `export function apply(ctx) {
  ctx.storage.set('initial', [ctx.theme.isDark(), ctx.ui.getRoute()]);
  const themes = [], routes = [];
  const offTheme = ctx.theme.onChange(({dark}) => {
    themes.push(dark);
    if (dark) {
      offTheme();
      ctx.storage.set('themes', [themes, ctx.theme.isDark()]);
    }
  });
  const offRoute = ctx.ui.onNavigate(route => {
    routes.push(route);
    if (route === '/settings') {
      offRoute();
      ctx.storage.set('routes', [routes, ctx.ui.getRoute()]);
    }
  });
  ctx.theme.onChange(() => {});
  ctx.ui.onNavigate(() => {});
}`,
	}, []string{"events"})
	mgr.UpdateHostRoute("/home")
	enableTestPlugin(t, mgr, "events")
	if got := string(waitStorage(t, mgr, "events", "initial")); got != `[false,"/home"]` {
		t.Fatalf("initial theme and route: %s", got)
	}
	mgr.UpdateHostTheme(false)
	mgr.UpdateHostTheme(false)
	mgr.UpdateHostTheme(true)
	mgr.UpdateHostRoute("/home")
	mgr.UpdateHostRoute("/library")
	mgr.UpdateHostRoute("/library")
	mgr.UpdateHostRoute("/settings")
	if got := string(waitStorage(t, mgr, "events", "themes")); got != `[[false,true],true]` {
		t.Errorf("theme events and snapshot: %s", got)
	}
	if got := string(waitStorage(t, mgr, "events", "routes")); got != `[["/library","/settings"],"/settings"]` {
		t.Errorf("route events and snapshot: %s", got)
	}
	checkSubs := func(want int) {
		t.Helper()
		mgr.subMu.RLock()
		defer mgr.subMu.RUnlock()
		if len(mgr.themeModeSubs) != want || len(mgr.routeSubs) != want {
			t.Errorf("theme subscribers=%d route subscribers=%d, want %d each", len(mgr.themeModeSubs), len(mgr.routeSubs), want)
		}
	}
	checkSubs(1)
	if err := mgr.Disable("events"); err != nil {
		t.Fatal(err)
	}
	checkSubs(0)
}

func TestHostDisposerSkipsQueuedEvents(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"queued": `export function apply(ctx) {
  const routes = [];
  const off = ctx.ui.onNavigate(route => {
    routes.push(route);
    off();
  });
  ctx.theme.onChange(() => ctx.storage.set('routes', routes));
}`,
	}, []string{"queued"})
	enableTestPlugin(t, mgr, "queued")
	// 在同一轮插件任务中排入两个事件，确保第一次回调取消订阅时第二次仍在队列里。
	mgr.activePlugin("queued").Post(func(_ *moejs.Runtime) {
		mgr.UpdateHostRoute("/first")
		mgr.UpdateHostRoute("/second")
		mgr.UpdateHostTheme(true)
	})
	if got := string(waitStorage(t, mgr, "queued", "routes")); got != `["/first"]` {
		t.Fatalf("routes after unsubscribe: %s", got)
	}
}
