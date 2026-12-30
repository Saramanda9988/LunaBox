package plugin

import (
	"context"
	"encoding/json"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/MoeForge/moejs"

	"lunabox/backend/appconf"
	"lunabox/backend/common/hooks"
	"lunabox/backend/models"
)

func startTestManager(t *testing.T, plugins map[string]string, order []string) *Manager {
	t.Helper()
	tmp := t.TempDir()
	pluginsDir := filepath.Join(tmp, "plugins")
	entries := make([]appconf.PluginEntry, 0, len(order))
	for _, id := range order {
		writeTestPlugin(t, pluginsDir, id, "1.0.0", plugins[id])
		entries = append(entries, appconf.PluginEntry{ID: id, Enabled: true})
	}
	mgr := NewManager()
	mgr.Init(context.Background(), Dependencies{
		Config:      &appconf.AppConfig{Language: "zh-CN", Plugins: entries},
		DataDir:     tmp,
		HostVersion: "2.1.0",
	})
	t.Cleanup(mgr.Shutdown)
	mgr.Discover()
	return mgr
}

func enableTestPlugin(t *testing.T, mgr *Manager, id string) {
	t.Helper()
	if _, err := mgr.Enable(id); err != nil {
		t.Fatalf("enable %s: %v", id, err)
	}
}

// waitStorage 等插件把结果写进 ctx.storage。
func waitStorage(t *testing.T, mgr *Manager, id, key string) json.RawMessage {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for time.Now().Before(deadline) {
		if p := mgr.activePlugin(id); p != nil {
			if raw, ok := p.storage.Get(key); ok {
				return raw
			}
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("plugin %s never stored %q", id, key)
	return nil
}

func TestLaunchPlanInterceptorsMergeCancelAndTimeout(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"args-plugin": `export function apply(ctx) {
  ctx.on('launch/plan', ({ plan }) => ({ plan: { args: [...plan.args, '-login', 'alice'] } }));
}`,
		"env-plugin": `export function apply(ctx) {
  ctx.on('launch/plan', async () => {
    await new Promise((r) => setTimeout(r, 50));
    return { plan: { env: { FOO: 'bar' } } };
  }, { timeout: 5000 });
}`,
		"slow-plugin": `export function apply(ctx) {
  ctx.on('launch/plan', async () => {
    await new Promise((r) => setTimeout(r, 1000));
    return { plan: { file: 'hijacked.exe' } };
  }, { timeout: 100 });
}`,
	}, []string{"args-plugin", "env-plugin", "slow-plugin"})
	for _, id := range []string{"args-plugin", "env-plugin", "slow-plugin"} {
		enableTestPlugin(t, mgr, id)
	}

	raw, err := mgr.HookBus().Intercept(context.Background(), hooks.EventLaunchPlan, hooks.LaunchPlanPayload{
		Game: models.Game{ID: "g1", Name: "Game"},
		Plan: hooks.LaunchPlan{File: "steam.exe", Args: []string{"-silent", "steam://rungameid/1"}, Dir: "C:/Steam"},
	})
	if err != nil {
		t.Fatalf("Intercept: %v", err)
	}
	var res hooks.LaunchPlanPayload
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatalf("decode: %v (%s)", err, raw)
	}
	if res.Cancel {
		t.Fatalf("unexpected cancel: %s", raw)
	}
	if got := strings.Join(res.Plan.Args, " "); got != "-silent steam://rungameid/1 -login alice" {
		t.Fatalf("args not merged: %q", got)
	}
	if res.Plan.Env["FOO"] != "bar" {
		t.Fatalf("env not merged: %v", res.Plan.Env)
	}
	if res.Plan.File != "steam.exe" || res.Plan.Dir != "C:/Steam" {
		t.Fatalf("timed-out interceptor or partial patch changed untouched fields: %+v", res.Plan)
	}
	if res.Game.ID != "g1" {
		t.Fatalf("game lost in merge: %+v", res.Game)
	}
}

func TestLaunchPrepareCancelStopsChain(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"cancel-plugin": `export function apply(ctx) {
  ctx.on('launch/prepare', ({ options }) => options.use_steam ? { cancel: true, reason: 'pick an account first' } : undefined);
}`,
		"after-plugin": `export function apply(ctx) {
  ctx.on('launch/prepare', () => { ctx.storage.set('called', true); return { options: { run_as_admin: true } }; });
}`,
	}, []string{"cancel-plugin", "after-plugin"})
	enableTestPlugin(t, mgr, "cancel-plugin")
	enableTestPlugin(t, mgr, "after-plugin")

	yes := true
	raw, err := mgr.HookBus().Intercept(context.Background(), hooks.EventLaunchPrepare, hooks.LaunchPreparePayload{
		Game:    models.Game{ID: "g1"},
		Options: hooks.LaunchOptions{UseSteam: &yes},
	})
	if err != nil {
		t.Fatalf("Intercept: %v", err)
	}
	var res hooks.LaunchPreparePayload
	if err := json.Unmarshal(raw, &res); err != nil {
		t.Fatal(err)
	}
	if !res.Cancel || res.Reason != "pick an account first" {
		t.Fatalf("expected cancel, got %s", raw)
	}
	if res.Options.RunAsAdmin != nil {
		t.Fatalf("interceptor after cancel should not run: %s", raw)
	}
	if p := mgr.activePlugin("after-plugin"); p != nil {
		if _, called := p.storage.Get("called"); called {
			t.Fatalf("interceptor after cancel was called")
		}
	}
}

func TestProcessExecSpawnAndWebCompat(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"proc": `export async function apply(ctx) {
  const r = await ctx.process.exec('echo hello-lunabox', { shell: true });
  ctx.storage.set('exec', r);
  const missing = await ctx.process.exec('lunabox-no-such-command-xyz').then(() => 'ok', (e) => 'err');
  ctx.storage.set('missing', missing);
  const failing = await ctx.process.exec('exit 3', { shell: true });
  ctx.storage.set('failing', failing.code);
  const h = ctx.process.spawn('echo spawned-out', { shell: true });
  let out = '';
  h.onStdout((t) => { out += t; });
  h.onExit(({ code }) => ctx.storage.set('spawn', { out, code }));
  ctx.storage.set('platform', ctx.process.platform);

  ctx.storage.set('uuid', crypto.randomUUID());
  const bytes = crypto.getRandomValues(new Uint8Array(32));
  ctx.storage.set('randomNonZero', bytes.some((b) => b !== 0));
  const fd = new FormData();
  fd.append('a', '1');
  fd.append('f', new Blob(['xyz'], { type: 'text/plain' }), 'x.txt');
  ctx.storage.set('formData', { a: fd.get('a'), name: fd.get('f').name, size: fd.get('f').size, blobText: await new Blob(['hi']).text() });
  ctx.storage.set('finalization', typeof new FinalizationRegistry(() => {}).register);
}`,
	}, []string{"proc"})
	enableTestPlugin(t, mgr, "proc")

	var execRes execResult
	if err := json.Unmarshal(waitStorage(t, mgr, "proc", "exec"), &execRes); err != nil {
		t.Fatal(err)
	}
	if execRes.Code != 0 || strings.TrimSpace(execRes.Stdout) != "hello-lunabox" {
		t.Fatalf("exec result: %+v", execRes)
	}
	if got := string(waitStorage(t, mgr, "proc", "missing")); got != `"err"` {
		t.Fatalf("missing command should reject, got %s", got)
	}
	if got := string(waitStorage(t, mgr, "proc", "failing")); got != "3" {
		t.Fatalf("non-zero exit code should resolve with code, got %s", got)
	}
	var spawnRes struct {
		Out  string `json:"out"`
		Code int    `json:"code"`
	}
	if err := json.Unmarshal(waitStorage(t, mgr, "proc", "spawn"), &spawnRes); err != nil {
		t.Fatal(err)
	}
	if spawnRes.Code != 0 || strings.TrimSpace(spawnRes.Out) != "spawned-out" {
		t.Fatalf("spawn result: %+v", spawnRes)
	}

	var uuid string
	_ = json.Unmarshal(waitStorage(t, mgr, "proc", "uuid"), &uuid)
	if !regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`).MatchString(uuid) {
		t.Fatalf("crypto.randomUUID returned %q", uuid)
	}
	if got := string(waitStorage(t, mgr, "proc", "randomNonZero")); got != "true" {
		t.Fatalf("getRandomValues did not fill the array")
	}
	var fd struct {
		A        string `json:"a"`
		Name     string `json:"name"`
		Size     int    `json:"size"`
		BlobText string `json:"blobText"`
	}
	if err := json.Unmarshal(waitStorage(t, mgr, "proc", "formData"), &fd); err != nil || fd.A != "1" || fd.Name != "x.txt" || fd.Size != 3 || fd.BlobText != "hi" {
		t.Fatalf("FormData/Blob: %+v %v", fd, err)
	}
	if got := string(waitStorage(t, mgr, "proc", "finalization")); got != `"function"` {
		t.Fatalf("FinalizationRegistry: %s", got)
	}
}

func TestDialogConfirmSelectAndCloseOnUnload(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"dlg": `export function apply(ctx) {
  ctx.ui.confirm({ title: 'Delete?', message: 'really', danger: true }).then((ok) => ctx.storage.set('confirm', ok));
  ctx.ui.select({ title: 'Account', options: [{ value: 'a', label: 'A' }, { value: 'b', label: 'B' }] })
    .then((v) => ctx.storage.set('select', v === null ? 'cancelled' : v));
  ctx.ui.confirm({ title: 'never answered' });
}`,
	}, []string{"dlg"})

	var mu sync.Mutex
	var actions []UIAction
	unsub := mgr.UI().SubscribeActions(func(a UIAction) {
		mu.Lock()
		actions = append(actions, a)
		mu.Unlock()
	})
	defer unsub()
	enableTestPlugin(t, mgr, "dlg")

	dialogs := func(kind string) []UIAction {
		mu.Lock()
		defer mu.Unlock()
		var out []UIAction
		for _, a := range actions {
			if a.Type == kind {
				out = append(out, a)
			}
		}
		return out
	}
	deadline := time.Now().Add(5 * time.Second)
	for len(dialogs("dialog")) < 3 && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	opened := dialogs("dialog")
	if len(opened) != 3 {
		t.Fatalf("expected 3 dialogs, got %d", len(opened))
	}
	if opened[0].Dialog.Kind != "confirm" || !opened[0].Dialog.Danger || opened[1].Dialog.Kind != "select" || len(opened[1].Dialog.Options) != 2 {
		t.Fatalf("unexpected dialog specs: %+v %+v", opened[0].Dialog, opened[1].Dialog)
	}

	mgr.ResolveDialog("dlg", opened[0].DialogID, json.RawMessage("true"))
	mgr.ResolveDialog("dlg", opened[1].DialogID, nil)
	if got := string(waitStorage(t, mgr, "dlg", "confirm")); got != "true" {
		t.Fatalf("confirm result %s", got)
	}
	if got := string(waitStorage(t, mgr, "dlg", "select")); got != `"cancelled"` {
		t.Fatalf("select result %s", got)
	}
	// 重复作答是空操作
	mgr.ResolveDialog("dlg", opened[0].DialogID, json.RawMessage("false"))

	if err := mgr.Disable("dlg"); err != nil {
		t.Fatal(err)
	}
	closed := dialogs("closeDialog")
	if len(closed) != 1 || closed[0].DialogID != opened[2].DialogID {
		t.Fatalf("expected only the unanswered dialog to be closed on unload, got %+v", closed)
	}
}

func TestApplyGamePatchFields(t *testing.T) {
	g := models.Game{ID: "g1", Name: "Old", Path: "C:/a.exe", SteamLaunchID: "123"}
	err := applyGamePatch(&g, json.RawMessage(`{"name":"New","path":"D:/b.exe","launch_mode":"steam","use_magpie":true,"id":"hijack","steam_launch_id":"999"}`))
	if err != nil {
		t.Fatal(err)
	}
	if g.ID != "g1" || g.SteamLaunchID != "123" {
		t.Fatalf("read-only fields changed: %+v", g)
	}
	if g.Name != "New" || g.Path != "D:/b.exe" || g.LaunchMode != "steam" || !g.UseMagpie {
		t.Fatalf("writable fields not applied: %+v", g)
	}
	if err := applyGamePatch(&g, json.RawMessage(`{"nmae":"typo"}`)); err == nil || !strings.Contains(err.Error(), "nmae") {
		t.Fatalf("unknown field should be rejected, got %v", err)
	}
	if err := applyGamePatch(&g, json.RawMessage(`{"rating":"high"}`)); err == nil {
		t.Fatalf("wrong field type should be rejected")
	}
}

func TestWindowSizeMainAndPluginWindowAPIs(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"win-size": `import { Text } from 'lunabox';
export function apply(ctx) {
  ctx.storage.set('initialMain', ctx.window.main.getSize());
  const mainEvents = [];
  const offMain = ctx.window.main.onResize((sz) => {
    mainEvents.push(sz);
    ctx.storage.set('mainEvents', mainEvents);
    ctx.storage.set('latestMain', ctx.window.main.getSize());
    if (mainEvents.length === 1) offMain();
  });

  const win = ctx.window.open('float', {
    title: 'Float',
    width: 360,
    height: 240,
    render: () => Text({ text: 'hi' }),
  });
  ctx.storage.set('initialSub', win.getSize());
  const subEvents = [];
  const offSub = win.onResize((sz) => {
    subEvents.push(sz);
    ctx.storage.set('subEvents', subEvents);
    ctx.storage.set('latestSub', win.getSize());
    if (subEvents.length === 1) offSub();
  });
}`,
	}, []string{"win-size"})

	mgr.UpdateMainWindowSize(MainWindowSize{
		Width: 1280, Height: 800, ContentWidth: 1280, ContentHeight: 772, MainWidth: 1024,
	})
	enableTestPlugin(t, mgr, "win-size")

	var initialMain MainWindowSize
	if err := json.Unmarshal(waitStorage(t, mgr, "win-size", "initialMain"), &initialMain); err != nil {
		t.Fatal(err)
	}
	if initialMain.Width != 1280 || initialMain.ContentHeight != 772 || initialMain.MainWidth != 1024 {
		t.Fatalf("unexpected initial main size: %+v", initialMain)
	}

	// 第一次变化应触发回调，并随后取消订阅
	mgr.UpdateMainWindowSize(MainWindowSize{
		Width: 1440, Height: 900, ContentWidth: 1440, ContentHeight: 872, MainWidth: 1184,
	})
	var mainEvents []MainWindowSize
	if err := json.Unmarshal(waitStorage(t, mgr, "win-size", "mainEvents"), &mainEvents); err != nil {
		t.Fatal(err)
	}
	if len(mainEvents) != 1 || mainEvents[0].Width != 1440 || mainEvents[0].MainWidth != 1184 {
		t.Fatalf("unexpected main resize events: %+v", mainEvents)
	}
	// 第二次变化不应再投递到已取消订阅的监听函数
	mgr.UpdateMainWindowSize(MainWindowSize{
		Width: 1600, Height: 900, ContentWidth: 1600, ContentHeight: 872, MainWidth: 1344,
	})
	time.Sleep(50 * time.Millisecond)
	if p := mgr.activePlugin("win-size"); p != nil {
		if raw, ok := p.storage.Get("mainEvents"); ok {
			var after []MainWindowSize
			_ = json.Unmarshal(raw, &after)
			if len(after) != 1 {
				t.Fatalf("disposed main onResize still fired: %+v", after)
			}
		}
	}

	var initialSub WindowSize
	if err := json.Unmarshal(waitStorage(t, mgr, "win-size", "initialSub"), &initialSub); err != nil {
		t.Fatal(err)
	}
	if initialSub.Width != 360 || initialSub.Height != 240 {
		t.Fatalf("unexpected initial sub window size: %+v", initialSub)
	}

	mgr.NotifyWindowEvent("win-size", "float", "resize", map[string]any{
		"width": 500, "height": 320, "contentWidth": 500, "contentHeight": 292,
	})
	var subEvents []WindowSize
	if err := json.Unmarshal(waitStorage(t, mgr, "win-size", "subEvents"), &subEvents); err != nil {
		t.Fatal(err)
	}
	if len(subEvents) != 1 || subEvents[0].Width != 500 || subEvents[0].ContentHeight != 292 {
		t.Fatalf("unexpected sub resize events: %+v", subEvents)
	}
	var latestSub WindowSize
	if err := json.Unmarshal(waitStorage(t, mgr, "win-size", "latestSub"), &latestSub); err != nil {
		t.Fatal(err)
	}
	if latestSub.Width != 500 || latestSub.Height != 320 || latestSub.ContentHeight != 292 {
		t.Fatalf("sub getSize did not update: %+v", latestSub)
	}
}

func TestVirtualListAndVirtualGridUnloadOffscreenItems(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"virt": `import { VirtualList, VirtualGrid, Box, Text } from 'lunabox';
export function apply(ctx) {
  const layout = {
    width: '75%', minWidth: 80, maxWidth: '90%', minHeight: '20%', maxHeight: 400,
    grow: 1, shrink: 0, basis: '30%', alignSelf: 'end', aspectRatio: 2,
    margin: 'auto', marginX: 4, marginY: 'sm', marginTop: 'auto', marginRight: 0,
    marginBottom: 6, marginLeft: 'auto', centerX: true,
    padding: 'xl', paddingX: 'md', paddingY: 4, paddingTop: 0, paddingBottom: 'none',
    paddingLeft: 0, paddingRight: 14,
  };
  const items = Array.from({ length: 3000 }, (_, i) => ({ id: 'g-' + i, title: 'Game ' + i }));
  ctx.ui.slot('sidebar.page', {
    id: 'list',
    title: 'List',
    render: () => VirtualList({
      ...layout, k: 'vl',
      items,
      itemHeight: 50,
      gap: 10,
      height: 240,
      overscan: 1,
      keyExtractor: (it) => it.id,
      onRangeChange: (r) => ctx.storage.set('listRange', r),
      renderItem: (it) => Box({ k: it.id + '-row', children: Text({ text: it.title }) }),
    }),
  });
  ctx.ui.slot('sidebar.page', {
    id: 'grid',
    title: 'Grid',
    render: () => VirtualGrid({
      ...layout, k: 'vg',
      items,
      minColWidth: 180,
      itemHeight: (w) => Math.ceil(w * 1.2),
      gap: 12,
      gapX: 'sm',
      gapY: 0,
      height: 'full',
      initialViewportHeight: 300,
      overscan: 1,
      initialViewportWidth: 600,
      keyExtractor: (it) => it.id,
      onRangeChange: (r) => ctx.storage.set('gridRange', r),
      renderItem: (it) => Box({ k: it.id + '-card', children: Text({ text: it.title }) }),
    }),
  });
}`,
	}, []string{"virt"})

	var mu sync.Mutex
	trees := map[string]UITreeUpdate{}
	unsub := mgr.UI().SubscribeTreeUpdates(func(u UITreeUpdate) {
		mu.Lock()
		trees[u.InstanceID] = u
		mu.Unlock()
	})
	defer unsub()
	enableTestPlugin(t, mgr, "virt")

	waitTree := func(instID string, minVer uint64) UITreeUpdate {
		deadline := time.Now().Add(5 * time.Second)
		for time.Now().Before(deadline) {
			mu.Lock()
			u, ok := trees[instID]
			mu.Unlock()
			if ok && u.Version >= minVer {
				return u
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatalf("timed out waiting for tree %s v>=%d", instID, minVer)
		return UITreeUpdate{}
	}

	// 1. VirtualList 3000 项：初始只渲染首屏 + overscan，不会触发 2000 节点上限
	mgr.MountSlot("inst-vlist", "virt", SlotSidebarPage, "list", nil)
	u1 := waitTree("inst-vlist", 1)
	if u1.Error != "" || u1.Tree == nil {
		t.Fatalf("VirtualList initial render failed: err=%q tree=%v", u1.Error, u1.Tree)
	}
	if u1.Tree.Type != "ScrollArea" || len(u1.Tree.Children) != 1 {
		t.Fatalf("unexpected VirtualList root: %+v", u1.Tree)
	}
	checkLayout := func(tree *UINode, height any) {
		t.Helper()
		want := map[string]any{
			"width": "75%", "height": height, "minWidth": 80.0, "maxWidth": "90%", "minHeight": "20%", "maxHeight": 400.0,
			"grow": 1.0, "shrink": 0.0, "basis": "30%", "alignSelf": "end", "aspectRatio": 2.0,
			"margin": "auto", "marginX": 4.0, "marginY": "sm", "marginTop": "auto", "marginRight": 0.0,
			"marginBottom": 6.0, "marginLeft": "auto", "centerX": true,
			"padding": "xl", "paddingX": "md", "paddingY": 4.0, "paddingTop": 0.0, "paddingBottom": "none",
			"paddingLeft": 0.0, "paddingRight": 14.0,
		}
		for key, value := range want {
			if got := tree.Props[key]; got != value {
				t.Errorf("%s: %s = %v, want %v", tree.Key, key, got, value)
			}
		}
	}
	checkLayout(u1.Tree, 240.0)
	canvas := u1.Tree.Children[0]
	if got := len(canvas.Children); got == 0 || got > 12 {
		t.Fatalf("expected only visible window items in canvas, got %d", got)
	}
	if canvas.Children[0].Key != "g-0" {
		t.Fatalf("expected first mounted key g-0, got %q", canvas.Children[0].Key)
	}
	vpHandler := u1.Tree.Events["viewportChange"]
	if vpHandler == "" {
		t.Fatalf("expected viewportChange handler on ScrollArea")
	}

	// 滚动到第 1000 项附近（stride=60 -> scrollTop=60000）
	mgr.DispatchEvent(UIEvent{
		InstanceID: "inst-vlist",
		PluginID:   "virt",
		HandlerID:  vpHandler,
		Version:    u1.Version,
		Payload:    map[string]any{"scrollTop": 60000.0, "viewportHeight": 240.0, "viewportWidth": 500.0, "maxScroll": 179000.0},
	})
	u2 := waitTree("inst-vlist", u1.Version+1)
	if u2.Error != "" || u2.Tree == nil {
		t.Fatalf("VirtualList scrolled render failed: err=%q", u2.Error)
	}
	scrolledCanvas := u2.Tree.Children[0]
	if len(scrolledCanvas.Children) == 0 || scrolledCanvas.Children[0].Key != "g-999" {
		t.Fatalf("expected scrolled window to start at g-999 (1000-overscan), got %+v", scrolledCanvas.Children[0].Key)
	}

	// 2. VirtualGrid 3000 项：600px 宽下应为 3 列，仅挂载首屏少量行
	mgr.MountSlot("inst-vgrid", "virt", SlotSidebarPage, "grid", nil)
	g1 := waitTree("inst-vgrid", 1)
	if g1.Error != "" || g1.Tree == nil {
		t.Fatalf("VirtualGrid initial render failed: err=%q", g1.Error)
	}
	checkLayout(g1.Tree, "full")
	gCanvas := g1.Tree.Children[0]
	if len(gCanvas.Children) == 0 || len(gCanvas.Children) > 8 {
		t.Fatalf("expected only visible rows in VirtualGrid, got %d", len(gCanvas.Children))
	}
	if len(gCanvas.Children[0].Children) != 3 {
		t.Fatalf("expected 3 columns at 600px width, got %d", len(gCanvas.Children[0].Children))
	}
	// (600 - 14 - 2*8) / 3 = 190, ceil(190 * 1.2) = 228.
	if len(gCanvas.Children) < 2 || gCanvas.Children[0].Props["gap"] != 8.0 ||
		gCanvas.Children[1].Props["top"] != 228.0 || gCanvas.Props["height"] != 228000.0 {
		t.Fatalf("unexpected grid spacing: canvas=%v first row=%v", gCanvas.Props, gCanvas.Children[0].Props)
	}
}

func TestMergeJSONObject(t *testing.T) {
	dst := map[string]any{"plan": map[string]any{"file": "a", "args": []any{"x"}}, "keep": 1.0}
	mergeJSONObject(dst, map[string]any{"plan": map[string]any{"args": []any{"y"}}, "cancel": true})
	plan := dst["plan"].(map[string]any)
	if plan["file"] != "a" || len(plan["args"].([]any)) != 1 || plan["args"].([]any)[0] != "y" || dst["keep"] != 1.0 || dst["cancel"] != true {
		t.Fatalf("merge result: %#v", dst)
	}
}

func TestToJSValueConvertsNilSlicesToEmptyArray(t *testing.T) {
	rt := moejs.NewRuntime(moejs.Options{})
	var nilSessions []models.PlaySession
	val, err := toJSValue(rt, nilSessions)
	if err != nil {
		t.Fatalf("toJSValue(nil slice): %v", err)
	}
	raw, err := rt.AppendJSON(nil, val)
	if err != nil {
		t.Fatalf("AppendJSON: %v", err)
	}
	if string(raw) != "[]" {
		t.Fatalf("nil slice serialized as %s, want []", raw)
	}

	undef, err := toJSValue(rt, nil)
	if err != nil {
		t.Fatalf("toJSValue(nil): %v", err)
	}
	if !undef.IsUndefined() {
		t.Fatalf("nil interface expected undefined, got %v", undef)
	}
}

func TestPopoverTriggerSerialization(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"containers": `import { jsx, Split, Popover, Button, Text, useState } from 'lunabox';
export function apply(ctx) {
  ctx.ui.slot('sidebar.page', {
    id: 'page', title: 'Containers',
    render() {
      const [label, setLabel] = useState('Open');
      return jsx(Split, { size: '30%', onResize: () => {}, children: [
        jsx(Popover, {
          placement: 'top-end', onOpenChange: () => {}, onClose: () => {},
          trigger: jsx(Button, { label, onPress: () => setLabel('Pressed') }, 'button'),
          children: [jsx(Text, { text: 'One' }), 'Two'],
        }, 'menu'),
        { t: 'Popover', k: 'raw', c: [Button({ label: 'Raw' }), Text({ text: 'Content' })] },
      ] });
    },
  });
}`,
	}, []string{"containers"})
	enableTestPlugin(t, mgr, "containers")
	updates := make(chan UITreeUpdate, 4)
	defer mgr.UI().SubscribeTreeUpdates(func(u UITreeUpdate) { updates <- u })()
	next := func() UITreeUpdate {
		t.Helper()
		select {
		case u := <-updates:
			if u.Error != "" || u.Tree == nil || u.Tree.Type != "Split" || len(u.Tree.Children) != 2 {
				t.Fatalf("unexpected split: %+v", u)
			}
			return u
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for container tree")
			return UITreeUpdate{}
		}
	}

	mgr.MountSlot("containers-page", "containers", SlotSidebarPage, "page", nil)
	first := next()
	menu, raw := first.Tree.Children[0], first.Tree.Children[1]
	if first.Tree.Events["resize"] == "" || first.Tree.Props["size"] != "30%" ||
		menu.Type != "Popover" || menu.Key != "menu" || menu.Props["placement"] != "top-end" ||
		len(menu.Props) != 1 || menu.Events["openChange"] == "" || menu.Events["close"] == "" || len(menu.Children) != 3 {
		t.Fatalf("unexpected popover props or events: %+v, %+v", first.Tree, menu)
	}
	button := menu.Children[0]
	if button.Type != "Button" || button.Key != "button" || button.Events["press"] == "" || button.Props["label"] != "Open" ||
		menu.Children[1].Props["text"] != "One" || menu.Children[2].Props["text"] != "Two" {
		t.Fatalf("unexpected trigger or content: %+v", menu.Children)
	}
	if raw.Type != "Popover" || raw.Key != "raw" || len(raw.Children) != 2 ||
		raw.Children[0].Type != "Button" || raw.Children[1].Props["text"] != "Content" {
		t.Fatalf("unexpected raw popover: %+v", raw)
	}
	mgr.DispatchEvent(UIEvent{InstanceID: first.InstanceID, PluginID: first.PluginID, Version: first.Version, HandlerID: button.Events["press"]})
	if label := next().Tree.Children[0].Children[0].Props["label"]; label != "Pressed" {
		t.Fatalf("trigger did not update its label: %v", label)
	}
}

func TestTableCustomColumnRenderAndRichPrimitivesSerialization(t *testing.T) {
	mgr := startTestManager(t, map[string]string{
		"rich-tbl": `import { jsx, Column, Table, Badge, Button, RichText, Link, Chart, SVG, useState } from 'lunabox';
export function apply(ctx) {
  ctx.ui.slot('sidebar.page', {
    id: 'page', title: 'Rich & Table',
    render() {
      const [status, setStatus] = useState('idle');
      return jsx(Column, {
        children: [
          jsx(RichText, { spans: [{ text: 'Hello ' }, { text: 'Docs', href: 'https://example.com' }] }),
          jsx(Link, { label: 'Settings', href: '/settings' }),
          jsx(Chart, { type: 'bar', labels: ['A'], series: [{ name: 'S', data: [10] }] }),
          jsx(SVG, { content: '<svg viewBox="0 0 10 10"><circle cx="5" cy="5" r="4"/></svg>' }),
          jsx(Table, {
            k: 'tbl',
            columns: [
              { key: 'name', label: 'Name', width: 2, sortable: true },
              {
                key: 'state',
                label: 'State',
                render: (val, row, idx) => jsx(Badge, { label: val + '#' + idx + ':' + row.name, tone: 'success' }),
              },
              {
                key: 'action',
                label: 'Action',
                render: (_val, row) => jsx(Button, { label: status + '-' + row.name, onPress: () => setStatus('done') }),
              },
            ],
            rows: [
              { name: 'Alpha', state: 'ok' },
              { name: 'Beta', state: 'new' },
            ],
            onSort: () => {},
          }),
        ],
      });
    },
  });
}`,
	}, []string{"rich-tbl"})
	enableTestPlugin(t, mgr, "rich-tbl")

	updates := make(chan UITreeUpdate, 4)
	defer mgr.UI().SubscribeTreeUpdates(func(u UITreeUpdate) { updates <- u })()
	next := func() UITreeUpdate {
		t.Helper()
		select {
		case u := <-updates:
			if u.Error != "" || u.Tree == nil {
				t.Fatalf("unexpected tree error: %+v", u)
			}
			return u
		case <-time.After(3 * time.Second):
			t.Fatal("timed out waiting for tree")
			return UITreeUpdate{}
		}
	}

	mgr.MountSlot("rich-tbl-page", "rich-tbl", SlotSidebarPage, "page", nil)
	first := next()
	if len(first.Tree.Children) != 5 {
		t.Fatalf("expected 5 children, got %d", len(first.Tree.Children))
	}
	for i, wantType := range []string{"RichText", "Link", "Chart", "SVG", "Table"} {
		if got := first.Tree.Children[i].Type; got != wantType {
			t.Fatalf("child[%d].Type = %q, want %q", i, got, wantType)
		}
		if _, ok := AllowedComponentTypes[wantType]; !ok {
			t.Fatalf("%q missing from AllowedComponentTypes", wantType)
		}
	}

	tbl := first.Tree.Children[4]
	if tbl.Events["sort"] == "" {
		t.Fatalf("expected sort event on Table, got %+v", tbl.Events)
	}
	rawCols, ok := tbl.Props["columns"].([]any)
	if !ok || len(rawCols) != 3 {
		t.Fatalf("expected 3 serialized columns, got %#v", tbl.Props["columns"])
	}
	for i, rc := range rawCols {
		cm, _ := rc.(map[string]any)
		if _, hasRender := cm["render"]; hasRender {
			t.Fatalf("column %d still contains render function", i)
		}
	}

	// 2 rows * 2 columns with custom render = 4 keyed cell slots
	if len(tbl.Children) != 4 {
		t.Fatalf("expected 4 custom cell children, got %d", len(tbl.Children))
	}
	byKey := map[string]*UINode{}
	for _, ch := range tbl.Children {
		byKey[ch.Key] = ch
	}
	if slot := byKey["cell:0:state"]; slot == nil || len(slot.Children) != 1 || slot.Children[0].Type != "Badge" || slot.Children[0].Props["label"] != "ok#0:Alpha" {
		t.Fatalf("unexpected cell:0:state: %+v", slot)
	}
	if slot := byKey["cell:1:state"]; slot == nil || len(slot.Children) != 1 || slot.Children[0].Props["label"] != "new#1:Beta" {
		t.Fatalf("unexpected cell:1:state: %+v", slot)
	}
	actionSlot := byKey["cell:0:action"]
	if actionSlot == nil || len(actionSlot.Children) != 1 || actionSlot.Children[0].Type != "Button" {
		t.Fatalf("unexpected cell:0:action: %+v", actionSlot)
	}
	btn := actionSlot.Children[0]
	if btn.Props["label"] != "idle-Alpha" || btn.Events["press"] == "" {
		t.Fatalf("unexpected cell button: %+v", btn)
	}

	// Dispatch press inside custom cell Button -> triggers re-render with updated label
	mgr.DispatchEvent(UIEvent{InstanceID: first.InstanceID, PluginID: first.PluginID, Version: first.Version, HandlerID: btn.Events["press"]})
	second := next()
	tbl2 := second.Tree.Children[4]
	var updatedLabel any
	for _, ch := range tbl2.Children {
		if ch.Key == "cell:0:action" && len(ch.Children) == 1 {
			updatedLabel = ch.Children[0].Props["label"]
		}
	}
	if updatedLabel != "done-Alpha" {
		t.Fatalf("expected updated button label 'done-Alpha', got %v", updatedLabel)
	}
}
