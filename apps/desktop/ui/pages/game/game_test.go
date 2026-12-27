package game

import (
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/common/enums"
	"lunabox/backend/models"
	"lunabox/backend/plugin"
	"lunabox/desktop/host"
	"lunabox/desktop/host/hosttest"
	"lunabox/desktop/ui/components/chart"
	"lunabox/desktop/ui/covers"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/env/envtest"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/pluginui"
	"lunabox/desktop/ui/theme"
	"lunabox/desktop/ui/timefmt"
)

type testPage struct {
	*Page
	svc      *host.Backend
	tt       *ui.Tester
	today    time.Time // 今天（数据库时区 UTC）的第一条游玩记录
	searched []string
	tagged   []string
}

// newTestPage 打开第一个游戏的详情页；width 是窗口宽度，侧边栏展开时主内容区少 256。
// 数据在真实的 DuckDB 里：今天 10 分钟、两天前 35 分钟、四天前 20 分钟。
func newTestPage(t *testing.T, width int) *testPage {
	t.Helper()
	svc := hosttest.NewServices(t)
	b := envtest.NewBackend(3)
	for i, g := range b.Games {
		if i == 0 {
			g.Summary = "夏日的岛上，\n与少女们相遇。"
			g.SourceType, g.SourceID = enums.Bangumi, "123"
			g.Rating, g.ReleaseDate = 8.5, "2024-05-31"
		}
		hosttest.AddGame(t, svc, g)
	}
	hosttest.AddTag(t, svc, "0", "t1", "纯爱", "bangumi", false)
	hosttest.AddTag(t, svc, "0", "t2", "我的标签", "user", false)
	today := time.Now().UTC().Truncate(24 * time.Hour).Add(time.Minute)
	hosttest.AddSession(t, svc, "0", today, 600)
	hosttest.AddSession(t, svc, "0", today.AddDate(0, 0, -2), 2100)
	hosttest.AddSession(t, svc, "0", today.AddDate(0, 0, -4), 1200)

	tp := &testPage{svc: svc, today: today}
	e := &env.Env{Backend: b, Svc: svc.API(), Router: ui.NewRouter(env.GamePath("0")), Covers: covers.New(), Theme: theme.New(true, 1.5),
		MainWidth: float32(width - 256)}
	tp.Page = New(e, Links{
		SearchLibrary: func(q string) { tp.searched = append(tp.searched, q) },
		FilterByTag:   func(tag string) { tp.tagged = append(tp.tagged, tag) },
	})
	tp.Open("0", time.Now())
	tp.tt = ui.NewTester(tp.View, width, 800)
	tp.tt.SetScale(1.5)
	tp.tt.SetDark(true)
	tp.frames(3)
	return tp
}

func (tp *testPage) frames(n int) {
	for range n {
		tp.tt.Frame()
	}
}

func (tp *testPage) expectTexts(t *testing.T, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if !tp.tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tp.tt.Texts())
		}
	}
}

func TestShowsDetails(t *testing.T) {
	tp := newTestPage(t, 1280)
	tp.expectTexts(t,
		"橘光柠水随想曲", "返回", "启动游戏", "未开始",
		"数据源", "bangumi", "开发", "ゆずソフト", "添加时间", "2026-09-11", "评分", "8.5 / 10", "发售日期", "2024-05-31",
		"简介", "夏日的岛上，\n与少女们相遇。", "纯爱", "我的标签", "添加标签",
		"游戏统计", "编辑", "启动配置", "备份", "游玩进度", "评价",
		"本周游戏次数", "3", "今日游戏时长", "10分钟", "本周总时长", "1小时5分钟",
		"周", "月", "年", "全部", "手动添加",
	)
	if tp.Title() != "橘光柠水随想曲" {
		t.Errorf("title = %q", tp.Title())
	}
}

func TestHeroKeepsTopClearWhileGameLoadsAndRecoversFromTimeout(t *testing.T) {
	tp := newTestPage(t, 960)
	tp.SetPluginUI(pluginui.New(tp.env, pluginui.HostCallbacks{}))
	tp.svc.Plugin.UI().RegisterSlot(plugin.SlotRegistration{
		SlotName: plugin.SlotGameDetailHero, PluginID: "demo", ID: "hero", HasRender: true,
	})
	game := tp.game
	tp.env.Theme.TopbarHidden = true
	tp.game, tp.loading = nil, true
	tp.tt.Frame()
	if !tp.env.FullBleedTop || tp.tt.HasText(locales.CommonBack()) {
		t.Fatal("expected full bleed while fetching game data")
	}
	tp.game, tp.loading = game, false
	tp.tt.Frame()
	if !tp.Loading() || !tp.env.FullBleedTop || tp.tt.HasText(locales.CommonBack()) {
		t.Fatal("expected to wait for the plugin before rendering the header")
	}
	tp.tt.Advance(10 * time.Second)
	tp.tt.Frame()
	if tp.Loading() || tp.env.FullBleedTop || !tp.tt.HasText(locales.CommonBack()) {
		t.Fatal("unresponsive plugin blocked the native game detail")
	}
	tp.Open("0", tp.tt.Now())
	tp.tt.Frame()
	if !tp.Loading() || !tp.env.FullBleedTop {
		t.Fatal("reopening the game did not retry the plugin")
	}
}

func TestLinks(t *testing.T) {
	tp := newTestPage(t, 1280)
	if err := tp.tt.Click("打开数据源网页"); err != nil {
		t.Fatal(err)
	}
	if got := tp.tt.OpenedURLs(); !slices.Equal(got, []string{"https://bgm.tv/subject/123"}) {
		t.Errorf("opened %q", got)
	}
	if err := tp.tt.Click("ゆずソフト"); err != nil {
		t.Fatal(err)
	}
	if err := tp.tt.Click("纯爱"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(tp.searched, []string{"ゆずソフト"}) || !slices.Equal(tp.tagged, []string{"纯爱"}) {
		t.Errorf("searched %q, tagged %q", tp.searched, tp.tagged)
	}
}

func TestStatusButtons(t *testing.T) {
	tp := newTestPage(t, 1280)
	if err := tp.tt.Click("想玩"); err != nil {
		t.Fatal(err)
	}
	tp.frames(1)
	if tp.game.Status != enums.StatusWantToPlay {
		t.Fatalf("status = %q", tp.game.Status)
	}
	tp.expectTexts(t, "想玩")
}

// 窗口窄到放不下全部状态按钮时，状态改成下拉菜单。
func TestCompactStatusMenu(t *testing.T) {
	tp := newTestPage(t, 960)
	if err := tp.tt.Click("状态: 未开始"); err != nil {
		t.Fatal(err)
	}
	tp.frames(2)
	if err := tp.tt.Click("已通关"); err != nil {
		t.Fatalf("%v in %q", err, tp.tt.Texts())
	}
	tp.frames(2)
	if tp.game.Status != enums.StatusCompleted || tp.statusOpen {
		t.Fatalf("status = %q, menu open = %v", tp.game.Status, tp.statusOpen)
	}
	tp.expectTexts(t, "已通关")
}

func TestStatsPeriodAndSessions(t *testing.T) {
	tp := newTestPage(t, 1280)
	tp.tt.SetSize(1280, 1600) // 底部的时间维度与视图切换在 800 高的窗口里要滚动才看得到
	tp.frames(2)
	for _, period := range []struct {
		label string
		want  enums.Period
		text  string
	}{{"月", enums.Month, "本月游戏次数"}, {"全部", enums.All, "累计游戏次数"}, {"年", enums.Year, "今年总时长"}} {
		if err := tp.tt.Click(period.label); err != nil {
			t.Fatal(err)
		}
		tp.frames(2)
		if tp.stats.period != period.want {
			t.Errorf("period after %s = %s", period.label, tp.stats.period)
		}
		tp.expectTexts(t, period.text, "3", "1小时5分钟")
	}

	if err := tp.tt.Click("查看游玩记录"); err != nil {
		t.Fatal(err)
	}
	tp.frames(2)
	tp.expectTexts(t, timefmt.DateTime(tp.today, time.Local), "时长: 10分钟", "时长: 35分钟", "时长: 20分钟")

	sessions, err := tp.svc.Session.GetPlaySessions("0")
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sessions {
		if err := tp.svc.Session.DeletePlaySession(s.ID); err != nil {
			t.Fatal(err)
		}
	}
	tp.stats.load(tp.env, "0")
	tp.frames(2)
	tp.expectTexts(t, "暂无游玩记录")
}

// “全部”的时间轴按数据定范围：后端的 start_date 是带时间的字符串，原版解析不了（见 durationChart）。
func TestAllPeriodChartCoversData(t *testing.T) {
	tp := newTestPage(t, 1280)
	tp.stats.period = enums.All
	tp.stats.load(tp.env, "0")
	tp.frames(2)
	if tp.stats.stats == nil || len(tp.stats.stats.RecentPlayHistory) != 3 {
		t.Fatalf("all-time history = %+v", tp.stats.stats)
	}
	from, to := chart.DataRange([]chart.Point{{Time: tp.today.AddDate(0, 0, -4)}, {Time: tp.today}}, time.Now())
	if !from.Equal(tp.today.AddDate(0, 0, -4)) || !to.Equal(tp.today) {
		t.Errorf("range %v..%v", from, to)
	}
}

// 每个标签页都换成自己的内容（不再是统计页）。
func TestTabsSwitch(t *testing.T) {
	tp := newTestPage(t, 1280)
	for _, tab := range tabs[1:] {
		if err := tp.tt.Click(tab.label()); err != nil {
			t.Fatal(err)
		}
		tp.frames(2)
		if tp.tab != tab.key || tp.tt.HasText("本周游戏次数") || tp.tt.HasText("此标签页未迁移到原型") {
			t.Errorf("tab %s: %q", tab.label(), tp.tt.Texts())
		}
	}
}

// 切到游戏统计标签页时（例如插件把其他标签设为默认页后再点进游戏统计），折线图首帧就按真实宽度排版，
// 后续帧（包括玻璃模式下带边框时）位置不发生跳变。
func TestStatsChartFirstFrameMatchesContainer(t *testing.T) {
	for _, glass := range []bool{false, true} {
		tp := newTestPage(t, 1280)
		tp.env.Theme.Glass = glass
		tp.tt.SetSize(1280, 1400)
		tp.frames(2)

		// 切到其他标签并重置图表缓存宽度，模拟插件默认停在非统计页、统计数据已加载后再切进统计页
		tp.tab = "edit"
		tp.stats.chart = chart.State{}
		tp.frames(2)

		tp.tab = "stats"
		tp.tt.Frame() // 切进统计页的第一帧
		lastLabel := tp.today.In(timefmt.Location(tp.env.Config())).Format("2006-01-02")
		f1, ok := tp.tt.Find(lastLabel)
		if !ok {
			t.Fatalf("glass=%v: first frame missing %q in %q", glass, lastLabel, tp.tt.Texts())
		}
		tp.tt.Frame() // 第二帧
		f2, _ := tp.tt.Find(lastLabel)
		if f1.X != f2.X {
			t.Errorf("glass=%v: chart relayout between frame 1 (%v) and frame 2 (%v)", glass, f1, f2)
		}
		// 校验传入的 chartWidth 与容器实测宽度一致（玻璃模式下扣除 2*t.HL 边框）
		canvas, ok := tp.tt.Find("游戏时长")
		if !ok {
			t.Fatalf("glass=%v: chart canvas not found", glass)
		}
		wantW := tp.env.MainWidth - 2*pagePadding - 2*chartCardPad
		if glass {
			wantW -= 2 * tp.env.Theme.HL
		}
		if diff := canvas.W - wantW; diff < -0.5 || diff > 0.5 {
			t.Errorf("glass=%v: canvas width = %v, want %v", glass, canvas.W, wantW)
		}
	}
}

func TestNotFound(t *testing.T) {
	tp := newTestPage(t, 1280)
	tp.Open("missing", time.Now())
	tp.frames(2)
	tp.expectTexts(t, "未找到该游戏", "返回库")
}

func TestSourceURLs(t *testing.T) {
	for _, tc := range []struct {
		source enums.SourceType
		id     string
		want   string
	}{
		{enums.VNDB, "v17", "https://vndb.org/v17"},
		{enums.DLsite, "RJ01", "https://www.dlsite.com/maniax/work/=/product_id/RJ01.html"},
		{enums.ErogameScape, "a b", "https://erogamescape.org/~ap2/ero/toukei_kaiseki/game.php?game=a%20b"},
		{enums.Local, "x", ""},
	} {
		if got := sourceURL(tc.source, tc.id, ""); got != tc.want {
			t.Errorf("sourceURL(%s, %q) = %q, want %q", tc.source, tc.id, got, tc.want)
		}
	}
	g := &models.Game{SourceType: enums.VNDB, MetadataSources: []models.GameMetadataSource{
		{SourceType: enums.Bangumi, SourceID: "1"}, {SourceType: enums.VNDB, SourceID: "v2"},
	}}
	links := sourceLinks(g, "")
	if len(links) != 2 || links[0].source != enums.VNDB {
		t.Errorf("default source first: %+v", links)
	}
	if got := metadataSourceText(g); got != "vndb 等 2 个" {
		t.Errorf("metadataSourceText = %q", got)
	}
}

func TestPluginLaunchModeAndToolbarSlot(t *testing.T) {
	tp := newTestPage(t, 1280)
	mgr := pluginui.New(tp.env, pluginui.HostCallbacks{})
	mgr.Attach(nil)
	tp.SetPluginUI(mgr)

	var toastMsg string
	unsubAct := tp.svc.Plugin.UI().SubscribeActions(func(a plugin.UIAction) {
		if a.Type == "toast" {
			toastMsg = a.Message
		}
	})
	t.Cleanup(func() {
		unsubAct()
		mgr.Close()
	})

	// Register a plugin that adds both a custom launch mode and game.detail.toolbar slots
	devDir := t.TempDir()
	manifest := `{"id":"toolbar-demo","name":{"zh-CN":"Toolbar Demo"},"version":"1.0.0","apiVersion":1,"main":"main.js"}`
	script := `import { Text } from 'lunabox';
	export function apply(ctx) {
		ctx.launchers.registerMode({
			id: 'cloud',
			name: '云游戏启动',
			description: '通过云端串流运行',
			icon: 'cloud-outline',
			when: (game) => game.id === '0',
			plan: () => ({ file: '/bin/cloud' }),
		});
		ctx.launchers.registerMode({
			id: 'other',
			name: '不匹配启动',
			when: (game) => game.id === '999',
			plan: () => ({ file: '/bin/other' }),
		});
		ctx.ui.slot('game.detail.toolbar', {
			id: 'quick-sync',
			title: '立即同步',
			icon: 'cloud-sync-outline',
			when: (game) => game.id === '0',
			onPress: (game) => ctx.ui.toast('synced:' + game.id),
		});
		ctx.ui.slot('game.detail.toolbar', {
			id: 'hidden-btn',
			title: '隐藏按钮',
			icon: 'eye-off',
			when: () => false,
			onPress: () => {},
		});
		ctx.ui.slot('game.detail.toolbar', {
			id: 'custom-badge',
			render: ({ game }) => Text({ text: '徽章:' + game.id }),
		});
	}`
	if err := os.WriteFile(filepath.Join(devDir, "plugin.json"), []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(devDir, "main.js"), []byte(script), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := tp.svc.Plugin.AddDevPath(devDir); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = tp.svc.Plugin.RemoveDevPath(devDir) })

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		tp.frames(2)
		if tp.tt.HasText("徽章:0") {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	tp.expectTexts(t, "徽章:0")

	// Click lightweight toolbar action button and verify plugin receives the game payload
	if err := tp.tt.Click("立即同步"); err != nil {
		t.Fatalf("click toolbar button: %v", err)
	}
	deadline = time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) && toastMsg == "" {
		time.Sleep(10 * time.Millisecond)
	}
	if toastMsg != "synced:0" {
		t.Fatalf("toolbar action toast = %q, want %q", toastMsg, "synced:0")
	}
	if tp.tt.Click("隐藏按钮") == nil {
		t.Fatal("expected hidden toolbar button not to render")
	}

	// Open the temporary launch mode split button menu and select the plugin launch mode
	if err := tp.tt.Click(locales.GameCardLaunchMode()); err != nil {
		t.Fatalf("open launch mode menu: %v", err)
	}
	tp.frames(2)
	tp.expectTexts(t, "云游戏启动", "通过云端串流运行")
	if tp.tt.HasText("不匹配启动") {
		t.Fatal("expected launch mode with when=false to be hidden")
	}
	if err := tp.tt.Click("云游戏启动"); err != nil {
		t.Fatalf("select plugin launch mode: %v", err)
	}
	tp.frames(2)
	if tp.launchMode != enums.LaunchMode("plugin:toolbar-demo/cloud") {
		t.Fatalf("selected launchMode = %q", tp.launchMode)
	}

	// Verify Leave() unmounts toolbar custom render slots cleanly
	tp.Leave()
}

func TestOpenRefreshesLocalExists(t *testing.T) {
	svc := hosttest.NewServices(t)
	dir := t.TempDir()
	exe := filepath.Join(dir, "game.exe")
	if err := os.WriteFile(exe, []byte("exe"), 0o644); err != nil {
		t.Fatal(err)
	}
	hosttest.AddGame(t, svc, models.Game{ID: "g-local", Name: "Local Check", Path: exe})

	var libraryReloads int
	e := &env.Env{
		Backend:   envtest.NewBackend(0),
		Svc:       svc.API(),
		Router:    ui.NewRouter(env.GamePath("g-local")),
		Covers:    covers.New(),
		Theme:     theme.New(true, 1.5),
		MainWidth: 960,
	}
	p := New(e, Links{LibraryChanged: func() { libraryReloads++ }})
	tt := ui.NewTester(p.View, 1280, 800)

	// 文件存在时打开：LocalExists 为 true，未发生变化不触发重复刷新。
	p.Open("g-local", time.Now())
	for range 3 {
		tt.Frame()
	}
	if p.game == nil || !p.game.LocalExists {
		t.Fatalf("expected LocalExists=true while file exists, got %+v", p.game)
	}
	if libraryReloads != 0 {
		t.Fatalf("expected 0 library reloads when unchanged, got %d", libraryReloads)
	}

	// 删除本地文件后再次打开：自动检测并写回 LocalExists=false，同时通知库刷新。
	if err := os.Remove(exe); err != nil {
		t.Fatal(err)
	}
	p.Open("g-local", time.Now())
	for range 3 {
		tt.Frame()
	}
	if p.game == nil || p.game.LocalExists {
		t.Fatalf("expected LocalExists=false after file removed, got %+v", p.game)
	}
	if libraryReloads != 1 {
		t.Fatalf("expected 1 library reload after local_exists changed, got %d", libraryReloads)
	}
	saved, err := svc.API().Game.GetGameByID("g-local")
	if err != nil {
		t.Fatal(err)
	}
	if saved.LocalExists {
		t.Fatalf("expected persisted LocalExists=false in DB")
	}
}

// DESKTOP_MYGO_PNG=<目录> 时把 Tester 渲染的详情页（图表、游玩记录、窄屏状态菜单）存成图片，用于目测。
func TestScreenshotDump(t *testing.T) {
	dir := os.Getenv("DESKTOP_MYGO_PNG")
	if dir == "" {
		t.Skip("DESKTOP_MYGO_PNG not set")
	}
	save := func(tp *testPage, name string) {
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, tp.tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	tp := newTestPage(t, 1280)
	tp.tt.SetSize(1280, 1500)
	tp.frames(3)
	if r, ok := tp.tt.Find(tp.today.AddDate(0, 0, -2).Format("2006-01-02")); ok {
		tp.tt.Move(r.X+r.W/2, r.Y-60) // 悬停在图表上显示提示框
	}
	tp.frames(3)
	save(tp, "game-chart.png")
	if err := tp.tt.Click("查看游玩记录"); err != nil {
		t.Fatal(err)
	}
	tp.frames(3)
	save(tp, "game-sessions.png")

	narrow := newTestPage(t, 960)
	if err := narrow.tt.Click("状态: 未开始"); err != nil {
		t.Fatal(err)
	}
	narrow.frames(3)
	save(narrow, "game-narrow.png")
}
