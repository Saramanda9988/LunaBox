package edit

import (
	"context"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/appconf"
	"lunabox/backend/common/enums"
	"lunabox/backend/common/vo"
	"lunabox/backend/models"
	"lunabox/backend/utils/metadata"
	"lunabox/desktop/api"
	"lunabox/desktop/host"
	"lunabox/desktop/host/hosttest"
	"lunabox/desktop/ui/components"
	"lunabox/desktop/ui/components/panel"
	"lunabox/desktop/ui/covers"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/metasource"
	"lunabox/desktop/ui/theme"
)

// harness 模拟详情页：OnChange 替换游戏，OnSaved 从数据库重新读取，OnDeleted 记一次。
type harness struct {
	svc     *host.Backend
	env     *env.Env
	game    models.Game
	state   State
	changes int
	saved   int
	deleted int
	tags    []components.TagGroup // 页面里合并后的标签：OnDeleteTags 删除后重新读取
	tt      *ui.Tester
}

const (
	winW = 1280
	winH = 1900 // 面板很高，窗口要放得下才能点到下面的按钮
)

func testGame() models.Game {
	return models.Game{
		ID: "g1", Name: "千恋＊万花", Company: "ゆずソフト", Summary: "穗织的神社里，\n刺着一把神刀。",
		Rating: 8.5, ReleaseDate: "2016-07-15", CoverURL: "https://example.com/cover.jpg",
		Path: `D:\Games\Senren\SenrenBanka.exe`, GameDirectory: `D:\Games\Senren`,
		SourceType: enums.Bangumi, SourceID: "123",
		MetadataSources: []models.GameMetadataSource{
			{SourceType: enums.Bangumi, SourceID: "123"},
			{SourceType: enums.VNDB, SourceID: "v19073"},
		},
	}
}

func newHarness(t *testing.T, g models.Game) *harness {
	t.Helper()
	h := &harness{svc: hosttest.NewServices(t)}
	hosttest.AddGame(t, h.svc, g)
	h.reload(t)
	h.env = &env.Env{Svc: h.svc.API(), Covers: covers.New(), Theme: theme.New(true, 1.5), Router: ui.NewRouter("/"), MainWidth: winW - 256}
	h.tt = ui.NewTester(h.view, winW, winH)
	h.tt.SetScale(1.5)
	h.tt.SetDark(true)
	h.frames(2)
	return h
}

func (h *harness) reload(t testing.TB) {
	g, err := h.svc.Game.GetGameByID("g1")
	if err != nil {
		t.Fatal(err)
	}
	h.game = g
}

// view 是详情页里面板所在的位置：侧边栏右边、p-8 的主内容区。
func (h *harness) view(c *ui.Context) {
	t := h.env.Theme
	ui.Column(c).Fill().Padding(32, 32, 32, 256+32).Background(t.AppBg).Children(func() {
		View(c, t, &h.state, panel.Game{
			Env:  h.env,
			Game: &h.game,
			OnChange: func(g models.Game) {
				h.game = g
				h.changes++
			},
			OnSaved: func() {
				h.saved++
				if g, err := h.svc.Game.GetGameByID("g1"); err == nil {
					h.game = g
				}
			},
			OnDeleted: func() { h.deleted++ },
			Tags:      h.tags,
			OnAddTag: func(_ *ui.Context, name string) {
				if err := h.svc.Tag.AddUserTag("g1", name); err == nil {
					h.loadTags()
				}
			},
			OnDeleteTags: func(_ *ui.Context, groups []components.TagGroup) {
				var ids []string
				for _, g := range groups {
					for _, tag := range g.Tags {
						ids = append(ids, tag.ID)
					}
				}
				if err := h.svc.Tag.DeleteTags(ids); err == nil {
					h.loadTags()
				}
			},
		})
	})
}

// loadTags 读取游戏的标签并合并（同详情页）。
func (h *harness) loadTags() {
	tags, _ := h.svc.Tag.GetTagsByGame("g1")
	h.tags = components.GroupTags(tags)
}

func (h *harness) frames(n int) {
	for range n {
		h.tt.Frame()
	}
}

func (h *harness) click(t *testing.T, s string) {
	t.Helper()
	if err := h.tt.Click(s); err != nil {
		t.Fatalf("%v in %q", err, h.tt.Texts())
	}
	h.frames(2)
}

// clickBelow 点击标签下方的输入框（标签与输入框的无障碍名称相同，Tester 先找到标签）。
func (h *harness) clickBelow(t *testing.T, label string, dx float32) {
	h.clickBelowBy(t, label, dx, 24)
}

// clickBelowBy 点击标签下方 dy 处。
func (h *harness) clickBelowBy(t *testing.T, label string, dx, dy float32) {
	t.Helper()
	r, ok := h.tt.Find(label)
	if !ok {
		t.Fatalf("no %q in %q", label, h.tt.Texts())
	}
	h.tt.ClickAt(r.X+dx, r.Y+r.H+dy)
	h.frames(2)
}

func (h *harness) expectTexts(t *testing.T, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if !h.tt.HasText(s) {
			t.Errorf("missing %q in %q", s, h.tt.Texts())
		}
	}
}

// waitAnimation 等抽屉、弹窗的进出动画走完。先构建一帧，让测试从外部改的状态（drawerOpen）开始动画。
// expectNot 检查没有显示（完全相同的）文字。
func (h *harness) expectNot(t *testing.T, texts ...string) {
	t.Helper()
	for _, s := range texts {
		if _, ok := h.tt.Find(s); ok {
			t.Fatalf("unexpected %q", s)
		}
	}
}

func (h *harness) waitAnimation() {
	h.tt.Frame()
	h.tt.Advance(350 * time.Millisecond)
	h.frames(3)
}

func TestShowsFields(t *testing.T) {
	h := newHarness(t, testGame())
	h.expectTexts(t,
		"游戏名称", "游戏别名", "别名会参与游戏库搜索；支持设置多个别名。",
		"封面图片", "支持远端 URL、本地图片选取；复制图片后可在输入框粘贴导入",
		"远端封面源", "本地封面丢失或加载失败时，将回退到此远端地址。", "开发商",
		"评分", "/ 10", "按 10 分制保存，留空表示暂无评分。", "发售日期", "2016/07/15",
		"游戏目录", "可执行文件", "游戏的安装根目录，可与启动文件所在目录不同。",
		"存档路径", "您可以指定游戏的存档目录或文件，用于云端备份和多端同步", "简介",
		"元数据来源", "Bangumi", "ID", "123", "等 2 个", "编辑",
		"锁定元数据", "NSFW 游戏", "标记后，可根据全局游戏设置自动模糊此游戏的封面。",
		"从远端更新信息", "删除",
	)
	if h.changes != 0 {
		t.Errorf("building changed the game %d times", h.changes)
	}
}

func TestEditTextFields(t *testing.T) {
	h := newHarness(t, testGame())
	h.clickBelow(t, "游戏名称", 400)
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Type("Senren Banka")
	h.frames(2)
	if h.game.Name != "Senren Banka" || h.changes == 0 {
		t.Fatalf("name = %q after %d changes", h.game.Name, h.changes)
	}
	// 可执行文件显示游戏目录下的相对路径；输入相对路径会拼回游戏目录。
	h.clickBelow(t, "可执行文件", 100)
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Type(`bin\game.exe`)
	h.frames(2)
	if h.game.Path != `D:\Games\Senren\bin\game.exe` {
		t.Errorf("path = %q", h.game.Path)
	}
}

func TestRating(t *testing.T) {
	h := newHarness(t, testGame())
	h.clickBelow(t, "评分", 100)
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Type("12")
	h.frames(2)
	if h.game.Rating != 10 || h.state.rating != "10" {
		t.Fatalf("rating = %v, text %q", h.game.Rating, h.state.rating)
	}
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Key(0, ui.KeyBackspace)
	h.frames(2)
	if h.game.Rating != 0 || h.state.rating != "" {
		t.Fatalf("cleared rating = %v, text %q", h.game.Rating, h.state.rating)
	}
	h.tt.Type("7.5")
	h.frames(2)
	if h.game.Rating != 7.5 {
		t.Fatalf("rating = %v", h.game.Rating)
	}
}

func TestAliases(t *testing.T) {
	h := newHarness(t, testGame())
	h.click(t, "添加别名")
	h.tt.Type("Senren")
	h.tt.Key(0, ui.KeyEnter)
	h.frames(2)
	if !slices.Equal(h.game.Aliases, []string{"Senren"}) || h.state.aliasAdding {
		t.Fatalf("aliases %q, adding %v", h.game.Aliases, h.state.aliasAdding)
	}
	// 重复（忽略大小写）的不加。
	h.click(t, "添加别名")
	h.tt.Type("senren")
	h.tt.Key(0, ui.KeyEnter)
	h.frames(2)
	if len(h.game.Aliases) != 1 {
		t.Fatalf("duplicate added: %q", h.game.Aliases)
	}
	// Esc 放弃草稿。
	h.click(t, "添加别名")
	h.tt.Type("放弃")
	h.tt.Key(0, ui.KeyEscape)
	h.frames(2)
	if h.state.aliasAdding || len(h.game.Aliases) != 1 {
		t.Fatalf("escape: adding %v, aliases %q", h.state.aliasAdding, h.game.Aliases)
	}
	// 草稿为空时退格删除最后一个别名。
	h.click(t, "添加别名")
	h.tt.Key(0, ui.KeyBackspace)
	h.frames(2)
	if len(h.game.Aliases) != 0 {
		t.Fatalf("backspace: aliases %q", h.game.Aliases)
	}
	// 失去焦点时添加。
	h.tt.Type("ばんか")
	h.frames(1)
	h.clickBelow(t, "开发商", 400)
	if !slices.Equal(h.game.Aliases, []string{"ばんか"}) {
		t.Fatalf("blur: aliases %q", h.game.Aliases)
	}
	h.click(t, "删除别名 ばんか")
	if len(h.game.Aliases) != 0 {
		t.Fatalf("remove: aliases %q", h.game.Aliases)
	}
}

// 输入法组字时按下的 Enter 只选定候选，松开 Enter 时添加（原版 submitAliasAfterComposition）；
// 用空格选词后松开空格不添加。
func TestAliasAfterComposition(t *testing.T) {
	h := newHarness(t, testGame())
	h.click(t, "添加别名")
	h.tt.Compose("qianlian", 8)
	h.frames(1)
	h.tt.Type("千恋") // 按下 Enter：输入法提交候选，这个键不交给应用
	h.frames(2)
	if len(h.game.Aliases) != 0 || !h.state.aliasAdding {
		t.Fatalf("committing the candidate added %q", h.game.Aliases)
	}
	h.tt.KeyUp(ui.KeyEnter)
	h.frames(2)
	if !slices.Equal(h.game.Aliases, []string{"千恋"}) || h.state.aliasAdding {
		t.Fatalf("enter after composition: aliases %q, adding %v", h.game.Aliases, h.state.aliasAdding)
	}

	h.click(t, "添加别名")
	h.tt.Compose("wanhua", 6)
	h.frames(1)
	h.tt.Type("万花")
	h.frames(2)
	h.tt.KeyUp(ui.KeySpace)
	h.frames(2)
	if len(h.game.Aliases) != 1 || h.state.aliasDraft != "万花" {
		t.Fatalf("space after composition: aliases %q, draft %q", h.game.Aliases, h.state.aliasDraft)
	}
	h.tt.Key(0, ui.KeyEnter)
	h.frames(2)
	if !slices.Equal(h.game.Aliases, []string{"千恋", "万花"}) {
		t.Fatalf("enter: aliases %q", h.game.Aliases)
	}
}

func TestReleaseDatePicker(t *testing.T) {
	h := newHarness(t, testGame())
	h.clickBelow(t, "发售日期", 100)
	if !h.state.dateOpen {
		t.Fatal("calendar not open")
	}
	h.expectTexts(t, "2016/07", "Su", "Sa")
	h.click(t, "Next month")
	h.expectTexts(t, "2016/08")
	h.click(t, "2016-08-20")
	if h.game.ReleaseDate != "2016-08-20" || h.state.dateOpen {
		t.Fatalf("release = %q, open %v", h.game.ReleaseDate, h.state.dateOpen)
	}
	h.expectTexts(t, "2016/08/20")
	h.click(t, "清除发售日期")
	if h.game.ReleaseDate != "" {
		t.Fatalf("release = %q", h.game.ReleaseDate)
	}
}

func TestUnsupportedReleaseDate(t *testing.T) {
	g := testGame()
	g.ReleaseDate = "2016年7月"
	h := newHarness(t, g)
	h.expectTexts(t, "当前值：2016年7月。选择日期后会按 YYYY-MM-DD 保存。", "清除发售日期")
}

func TestSwitches(t *testing.T) {
	h := newHarness(t, testGame())
	h.click(t, "锁定元数据")
	if !h.game.MetadataLocked {
		t.Fatal("not locked")
	}
	// 锁定后“从远端更新信息”禁用。
	h.click(t, "从远端更新信息")
	if h.state.fieldsOpen {
		t.Fatal("field modal opened while locked")
	}
	h.click(t, "NSFW 游戏")
	if !h.game.IsNSFW {
		t.Fatal("not nsfw")
	}
}

func TestDeleteGame(t *testing.T) {
	h := newHarness(t, testGame())
	h.click(t, "删除")
	h.expectTexts(t, "删除游戏", `确定要删除游戏 "千恋＊万花" 吗？此操作将从库中移除该游戏，但不会删除本地游戏文件。`, "确认删除")
	h.click(t, "取消")
	if h.state.deleteOpen || h.deleted != 0 {
		t.Fatalf("cancel: open %v, deleted %d", h.state.deleteOpen, h.deleted)
	}
	h.click(t, "删除")
	h.click(t, "确认删除")
	if h.deleted != 1 {
		t.Fatalf("deleted %d", h.deleted)
	}
	if _, err := h.svc.Game.GetGameByID("g1"); err == nil {
		t.Fatal("game still in the database")
	}
}

func TestFieldSelectModal(t *testing.T) {
	h := newHarness(t, testGame())
	h.click(t, "从远端更新信息")
	h.expectTexts(t, "选择要更新的字段", "只会从远端覆盖你勾选的字段，未勾选的本地内容会保留。", "更新全部字段",
		"已选择 8 / 8 个字段", "游戏名称", "使用远端条目标题覆盖本地名称", "更新自动标签", "开始更新")
	h.click(t, "更新自动标签")
	h.expectTexts(t, "已选择 7 / 8 个字段")
	if slices.Contains(h.state.fields, enums.MetadataUpdateFieldTags) {
		t.Fatalf("fields %q", h.state.fields)
	}
	h.click(t, "关闭")
	if h.state.fieldsOpen {
		t.Fatal("modal still open")
	}
}

// setRefreshStrategy 从字段弹窗打开组合策略弹窗，把“更新元数据时使用组合策略”改为 on（立即保存），按 Esc 回到字段弹窗。
func (h *harness) setRefreshStrategy(t *testing.T, on bool) {
	t.Helper()
	h.click(t, locales.NativeMetadataStrategySettingsLabel())
	h.expectTexts(t, locales.NativeMetadataStrategyBase(), locales.NativeMetadataRefreshUseStrategy())
	if h.env.Config().MetadataRefreshUseStrategy != on {
		// 开关在那一行的右端（与底部重置按钮的右边对齐，行有 p-3），上下居中。
		reset, ok1 := h.tt.Find(locales.NativeMetadataStrategyReset())
		title, ok2 := h.tt.Find(locales.NativeMetadataRefreshUseStrategy())
		hint, ok3 := h.tt.Find(locales.NativeMetadataRefreshUseStrategyHint())
		if !ok1 || !ok2 || !ok3 {
			t.Fatalf("no refresh switch in %q", h.tt.Texts())
		}
		h.tt.ClickAt(reset.X+reset.W-12-22, (title.Y+hint.Y+hint.H)/2)
		h.frames(2)
	}
	h.tt.Key(0, ui.KeyEscape)
	h.frames(2)
	if !h.state.fieldsOpen || h.state.strategy.IsOpen() {
		t.Fatalf("fields open %v, strategy open %v", h.state.fieldsOpen, h.state.strategy.IsOpen())
	}
	if h.env.Config().MetadataRefreshUseStrategy != on {
		t.Fatalf("refresh switch should be saved as %v", on)
	}
}

// 更新元数据时的组合策略由组合策略弹窗里“更新元数据时使用组合策略”的开关单独控制（默认关闭，与刮削的开关无关），
// 字段弹窗里没有开关。关闭时字段不标来源；打开后按 字段指定的来源 → 必选数据源 → 默认来源 标出，默认来源旁边标出“组合策略”。
// 弹窗底部的“取消”换成了打开组合策略弹窗的按钮。
func TestFieldSelectModalShowsStrategy(t *testing.T) {
	h := newHarness(t, testGame())                                       // 默认来源 Bangumi，另有 VNDB 的 ID
	h.svc.Config.SetStrategy(appconf.MetadataStrategy{Base: enums.VNDB}. // 刮削的开关关闭
										WithFieldSource(enums.MetadataUpdateFieldCover, enums.Bangumi).
										WithFieldSource(enums.MetadataUpdateFieldName, enums.VNDB))
	h.frames(2)
	h.expectNot(t, locales.NativeMetadataStrategyButton())

	h.click(t, "从远端更新信息")
	h.expectTexts(t, locales.NativeMetadataStrategySettingsLabel())
	h.expectNot(t, locales.NativeMetadataRefreshUseStrategy(), locales.NativeMetadataStrategyFieldFrom("Bangumi"),
		locales.NativeMetadataStrategyFieldFrom("VNDB"), locales.CommonCancel())

	h.setRefreshStrategy(t, true)
	// 名称指定了 VNDB（有 ID，不回退）；其余字段取游戏的默认来源 Bangumi，必选数据源不参与。
	h.expectTexts(t, locales.NativeMetadataStrategyFieldFrom("VNDB"), locales.NativeMetadataStrategyFieldFrom("Bangumi"),
		locales.NativeMetadataStrategyButton())
	h.expectNot(t, locales.NativeMetadataStrategyNoSourceID("VNDB"))
	h.waitAnimation()
	if dir := os.Getenv("DESKTOP_MYGO_PNG"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "edit-fields-strategy.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, h.tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	// 再关掉开关：都从默认来源更新，不标来源。
	h.setRefreshStrategy(t, false)
	h.expectNot(t, locales.NativeMetadataStrategyFieldFrom("VNDB"), locales.NativeMetadataStrategyFieldFrom("Bangumi"))
}

// 字段指定的来源与必选数据源不可用（没有启用、没有元数据 ID 也查不到对照）时回退到默认来源：琥珀色的“将从 默认来源 更新”，
// 原因在标签的提示里，点标签不会切换字段。本地游戏都标“暂无元数据 ID”。
func TestFieldSelectModalShowsFallback(t *testing.T) {
	g := testGame()
	g.SourceID = "999999999" // 对照表里没有
	g.MetadataSources = []models.GameMetadataSource{{SourceType: enums.Bangumi, SourceID: g.SourceID}}
	h := newHarness(t, g)
	h.svc.Config.MetadataRefreshUseStrategy = true
	h.svc.Config.SetStrategy(appconf.MetadataStrategy{Base: enums.VNDB}.
		WithFieldSource(enums.MetadataUpdateFieldName, enums.Ymgal). // 默认没有启用 YMGAL
		WithFieldSource(enums.MetadataUpdateFieldCover, enums.VNDB)) // 没有 VNDB 的 ID
	h.frames(2)
	h.click(t, "从远端更新信息")
	noVNDB := locales.NativeMetadataStrategyNoSourceID("VNDB")
	nameReason := locales.NativeMetadataStrategyReasonDisabled(metasource.Label(enums.Ymgal))
	h.expectTexts(t, locales.NativeMetadataStrategyFieldFrom("Bangumi"), noVNDB, nameReason)
	h.expectNot(t, locales.NativeMetadataStrategyFieldFrom("VNDB"))
	h.click(t, nameReason)
	if len(h.state.fields) != len(enums.DefaultMetadataUpdateFields) {
		t.Fatalf("clicking the badge toggled a field: %q", h.state.fields)
	}
	// 悬停标签显示原因。
	r, _ := h.tt.Find(nameReason)
	h.tt.Move(r.X+r.W/2, r.Y+r.H/2)
	h.frames(1)
	h.tt.Advance(350 * time.Millisecond)
	h.frames(2)
	if dir := os.Getenv("DESKTOP_MYGO_PNG"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "edit-fields-fallback.png"))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, h.tt.Image()); err != nil {
			t.Fatal(err)
		}
	}

	local := testGame()
	local.SourceType, local.SourceID, local.MetadataSources = enums.Local, "", nil
	h = newHarness(t, local)
	h.click(t, "从远端更新信息")
	h.expectTexts(t, locales.NativeMetadataStrategyNoMetadataID())
}

func TestMetadataDrawer(t *testing.T) {
	h := newHarness(t, testGame())
	h.click(t, "编辑")
	h.waitAnimation()
	h.expectTexts(t, "元数据来源", "Bangumi", "VNDB", "添加来源", "或",
		"根据当前游戏名称重新搜索（仅更新来源关联）", "根据当前游戏名称重新搜索（更新元数据）")
	if !h.tt.HasText("默认") {
		t.Errorf("no default star in %q", h.tt.Texts())
	}

	// 把 VNDB 设为默认。
	h.click(t, "设为默认")
	if h.game.SourceType != enums.VNDB || h.saved == 0 {
		t.Fatalf("default = %q, saved %d", h.game.SourceType, h.saved)
	}

	// 修改 Bangumi 的 ID（VNDB 成为默认后，“Bangumi”只出现在抽屉里），500ms 后自动保存。
	h.clickBelowBy(t, "Bangumi", 200, 40)
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Type("999")
	h.frames(1)
	if h.state.sourceEdits[enums.Bangumi] != "999" {
		t.Fatalf("edits %q", h.state.sourceEdits)
	}
	h.tt.Advance(sourceSaveDelay + 100*time.Millisecond)
	h.frames(2)
	if i := slices.IndexFunc(h.game.MetadataSources, func(s models.GameMetadataSource) bool { return s.SourceType == enums.Bangumi }); i < 0 || h.game.MetadataSources[i].SourceID != "999" {
		t.Fatalf("sources after auto-save: %+v", h.game.MetadataSources)
	}

	// 删除 Bangumi（第一行）。
	h.click(t, "删除元数据来源")
	if len(h.game.MetadataSources) != 1 || h.game.MetadataSources[0].SourceType != enums.VNDB {
		t.Fatalf("sources after delete: %+v", h.game.MetadataSources)
	}
}

// 抽屉打开时离开页面：还没到期的来源 ID 由详情页调用 Flush 立即保存（原版卸载时补存）。
func TestFlushSourceSaves(t *testing.T) {
	h := newHarness(t, testGame())
	h.click(t, "编辑")
	h.waitAnimation()
	h.click(t, "设为默认") // VNDB 成为默认后，“Bangumi”只出现在抽屉里
	h.clickBelowBy(t, "Bangumi", 200, 40)
	h.tt.Key(ui.Cmd, ui.KeyA)
	h.tt.Type("777")
	h.frames(1)
	if len(h.state.sourceSaves) != 1 {
		t.Fatalf("pending saves %+v", h.state.sourceSaves)
	}
	saved := h.saved
	Flush(&h.state, panel.Game{Env: h.env, Game: &h.game, OnSaved: func() { h.saved++ }})
	if len(h.state.sourceSaves) != 0 || h.saved != saved+1 {
		t.Fatalf("pending %+v, saved %d", h.state.sourceSaves, h.saved-saved)
	}
	h.reload(t)
	if i := slices.IndexFunc(h.game.MetadataSources, func(s models.GameMetadataSource) bool { return s.SourceType == enums.Bangumi }); i < 0 || h.game.MetadataSources[i].SourceID != "777" {
		t.Fatalf("sources after flush: %+v", h.game.MetadataSources)
	}
}

func TestAddSource(t *testing.T) {
	g := testGame()
	h := newHarness(t, g)
	h.state.drawerOpen = true
	h.waitAnimation()
	h.state.sourceDraftType = enums.Steam
	h.state.sourceDraftID = "1144400"
	h.frames(2)
	r, ok := h.tt.Find("添加来源")
	if !ok {
		t.Fatal("no add form")
	}
	h.tt.ClickAt(float32(winW)-16-50, r.Y+r.H+8+20)
	h.frames(2)
	if !configured(&h.game, enums.Steam) {
		t.Fatalf("sources %+v", h.game.MetadataSources)
	}
	if h.state.sourceDraftID != "" || h.state.sourceDraftType != enums.Ymgal {
		t.Errorf("draft %q %q", h.state.sourceDraftType, h.state.sourceDraftID)
	}
}

func searchResults() []vo.GameMetadataFromWebVO {
	return []vo.GameMetadataFromWebVO{
		{Source: enums.Bangumi, Game: models.Game{Name: "千恋＊万花", SourceID: "160559"}},
		{Source: enums.VNDB, Game: models.Game{Name: "Senren * Banka", SourceID: "v19073"}},
		{Source: enums.Ymgal, Game: models.Game{Name: "千恋万花", SourceID: "15832"}},
	}
}

func TestSearchModal(t *testing.T) {
	h := newHarness(t, testGame())
	h.state.results, h.state.searchOpen = searchResults(), true
	h.frames(2)
	h.expectTexts(t, "重新选择元数据来源", "哪些结果是您期望的？", "Senren * Banka", "来自 VNDB", "来自 月幕gal", "←返回")
	h.click(t, "查看候选结果选择说明")
	h.expectTexts(t, "如何选择候选结果", "每个数据源仅保留一个正确结果。")
	h.tt.Key(0, ui.KeyEscape)
	h.frames(2)

	h.click(t, "移除 月幕gal 的这个结果")
	if len(h.state.results) != 2 {
		t.Fatalf("results %d", len(h.state.results))
	}
	// 选择 VNDB：两个来源都关联，VNDB 设为默认。
	h.click(t, "Senren * Banka")
	if h.state.searchOpen {
		t.Fatal("modal still open")
	}
	if h.game.SourceType != enums.VNDB || h.game.SourceID != "v19073" || !configured(&h.game, enums.Bangumi) {
		t.Fatalf("game %q %q %+v", h.game.SourceType, h.game.SourceID, h.game.MetadataSources)
	}
	for _, s := range h.game.MetadataSources {
		if s.SourceType == enums.Bangumi && s.SourceID != "160559" {
			t.Errorf("bangumi id = %q", s.SourceID)
		}
	}
}

// 按名称重新搜索（更新元数据）时，刮削时使用组合策略的话最前面是组合结果：默认以游戏的默认来源为基底（不是必选数据源），
// 卡片上可以改基底；选中它时关联各结果，以基底为默认来源，按组合策略更新。底部有打开组合策略弹窗的按钮（标出刮削的开关）。
// 只更新关联时没有组合结果。
func TestSearchModalStrategyLead(t *testing.T) {
	h := newHarness(t, testGame()) // 默认来源 Bangumi
	fake := &remoteGame{GameService: h.env.Svc.Game}
	h.env.Svc.Game = fake
	h.svc.Config.SetStrategy(appconf.MetadataStrategy{Base: enums.VNDB, Enabled: true}.
		WithFieldSource(enums.MetadataUpdateFieldName, enums.VNDB))
	cardBase, on := locales.NativeMetadataStrategyCardBase(), locales.NativeMetadataStrategyButtonOn()

	h.state.results, h.state.searchMode, h.state.searchOpen = searchResults(), searchSourceRelations, true
	h.frames(2)
	h.expectNot(t, cardBase, on)
	h.state.searchOpen = false
	h.frames(2)

	h.state.results, h.state.searchMode, h.state.searchOpen = searchResults(), searchUpdateMetadata, true
	h.frames(2)
	h.expectTexts(t, cardBase, "Bangumi", on)
	if dir := os.Getenv("DESKTOP_MYGO_PNG"); dir != "" {
		save := func(name string) {
			f, err := os.Create(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			err = png.Encode(f, h.tt.Image())
			f.Close()
			if err != nil {
				t.Fatal(err)
			}
		}
		save("edit-search-strategy-lead.png")
		// 点开卡片上的基底下拉框（“基底”右边）。
		r, _ := h.tt.Find(cardBase)
		h.tt.ClickAt(r.X+r.W+20, r.Y+r.H/2)
		h.frames(2)
		save("edit-search-strategy-lead-menu.png")
		h.tt.Key(0, ui.KeyEscape)
		h.frames(2)
		// 多个字段取自不同来源时，悬停卡片的提示每个来源一行，在 max-w-72 内换行。
		saved := h.svc.Config.Strategy()
		h.svc.Config.SetStrategy(saved.
			WithFieldSource(enums.MetadataUpdateFieldAliases, enums.VNDB).
			WithFieldSource(enums.MetadataUpdateFieldReleaseDate, enums.VNDB).
			WithFieldSource(enums.MetadataUpdateFieldTags, enums.VNDB).
			WithFieldSource(enums.MetadataUpdateFieldCover, enums.Ymgal).
			WithFieldSource(enums.MetadataUpdateFieldCompany, enums.Ymgal).
			WithFieldSource(enums.MetadataUpdateFieldSummary, enums.Ymgal))
		savedResults := h.state.results
		rich := slices.Clone(savedResults)
		for i := range rich {
			g := &rich[i].Game
			g.Aliases, g.ReleaseDate, g.CoverURL, g.Company, g.Summary = []string{"别名"}, "2016-07-15", "https://example.com/c.jpg", "ゆずソフト", "简介"
			rich[i].Tags = []metadata.TagItem{{Name: "标签"}}
		}
		h.state.results = rich
		h.frames(2)
		r, _ = h.tt.Find(locales.NativeMetadataStrategyCardHint())
		h.tt.Move(r.X+r.W/2, r.Y+r.H/2)
		h.frames(1)
		h.tt.Advance(350 * time.Millisecond)
		h.frames(2)
		save("edit-search-strategy-lead-tooltip.png")
		h.tt.Move(1, 1)
		h.svc.Config.SetStrategy(saved)
		h.state.results = savedResults
		h.frames(2)
	}
	h.click(t, locales.NativeMetadataStrategySettingsLabel())
	if !h.state.strategy.IsOpen() {
		t.Fatal("strategy modal should open")
	}
	h.tt.Key(0, ui.KeyEscape)
	h.frames(2)
	if h.state.strategy.IsOpen() || !h.state.searchOpen {
		t.Fatalf("Esc: strategy open %v, search open %v", h.state.strategy.IsOpen(), h.state.searchOpen)
	}

	// 卡片上改用月幕gal 作基底，选中组合结果。
	h.state.leadBase = enums.Ymgal
	h.frames(2)
	h.click(t, locales.NativeMetadataStrategyCardHint())
	if fake.strategyUpdates != 1 || fake.strategySource != enums.Ymgal || fake.sourceUpdates != 0 {
		t.Fatalf("strategy updates %d from %q, source updates %d", fake.strategyUpdates, fake.strategySource, fake.sourceUpdates)
	}
	if h.state.searchOpen || h.game.SourceType != enums.Ymgal || !configured(&h.game, enums.Bangumi) || !configured(&h.game, enums.VNDB) {
		t.Fatalf("open %v, game %q %+v", h.state.searchOpen, h.game.SourceType, h.game.MetadataSources)
	}

	// 刮削时不使用组合策略：没有组合结果，按钮不标“已启用”。
	h.svc.Config.SetStrategy(appconf.MetadataStrategy{Base: enums.VNDB}.WithFieldSource(enums.MetadataUpdateFieldName, enums.VNDB))
	h.state.results, h.state.leadBase, h.state.searchOpen = searchResults(), "", true
	h.frames(2)
	h.expectNot(t, cardBase, on)
	h.expectTexts(t, locales.NativeMetadataStrategySettingsLabel())
}

func TestSearchModalDuplicateSource(t *testing.T) {
	h := newHarness(t, testGame())
	h.state.results = append(searchResults(), vo.GameMetadataFromWebVO{Source: enums.VNDB, Game: models.Game{Name: "Other", SourceID: "v1"}})
	h.state.searchOpen = true
	h.frames(2)
	h.click(t, "Senren * Banka")
	if !h.state.searchOpen || h.game.SourceType != enums.Bangumi {
		t.Fatalf("applied despite duplicate: open %v, default %q", h.state.searchOpen, h.game.SourceType)
	}
}

func TestSearchModalAlternativeOnlyLinksSelection(t *testing.T) {
	h := newHarness(t, testGame())
	h.state.results = []vo.GameMetadataFromWebVO{
		{Alternative: true, Source: enums.VNDB, Game: models.Game{Name: "First", SourceID: "v1"}},
		{Alternative: true, Source: enums.VNDB, Game: models.Game{Name: "Second", SourceID: "v2"}},
		{Alternative: true, Source: enums.Bangumi, Game: models.Game{Name: "Third", SourceID: "99"}},
	}
	h.state.searchOpen = true
	h.frames(2)
	h.click(t, "Second")
	if h.state.searchOpen || h.game.SourceType != enums.VNDB || h.game.SourceID != "v2" {
		t.Fatal(h.game.MetadataSources)
	}
	for _, link := range h.game.MetadataSources {
		if link.SourceID == "99" {
			t.Fatal("unselected alternative was linked")
		}
	}
}

func TestSearchModalEmpty(t *testing.T) {
	h := newHarness(t, testGame())
	h.state.searchOpen = true
	h.frames(2)
	h.expectTexts(t, "没有找到匹配的元数据", locales.NativeBrowseAllSearchResults())
	h.click(t, "←返回")
	if h.state.searchOpen {
		t.Fatal("still open")
	}
}

// 详情页重新搜索弹窗支持“浏览全部结果”：继承首次搜索结果、标记“已在候选”、加入候选后留在当前页，
// 返回卡片页后统一选择并应用来源。
func TestSearchModalBrowseAllResults(t *testing.T) {
	h := newHarness(t, testGame())
	h.svc.Config.MetadataSources = []string{string(enums.Bangumi), string(enums.VNDB)}
	vndbFull := vo.GameMetadataFromWebVO{
		Source: enums.VNDB,
		Game:   models.Game{Name: "Senren * Banka (Correct)", SourceID: "v19073", SourceType: enums.VNDB},
	}
	fake := &remoteGame{
		GameService: h.env.Svc.Game,
		listResults: map[enums.SourceType][]vo.MetadataSearchListItem{
			enums.VNDB: {
				{Source: enums.VNDB, SourceID: "v19073", Name: "Senren * Banka (Correct)", SubName: "千恋＊万花", Company: "Yuzusoft", ReleaseDate: "2016-07-29", Full: &vndbFull},
				{Source: enums.VNDB, SourceID: "v14231", Name: "冲破万里晴空之上", SubName: "あの晴れわたる空より高く", Company: "ChuableSoft", ReleaseDate: "2014-09-26"},
				{Source: enums.VNDB, SourceID: "v16044", Name: "魔女的夜宴", SubName: "サノバウィッチ", Company: "Yuzusoft", ReleaseDate: "2015-02-27"},
			},
		},
	}
	h.env.Svc.Game = fake
	h.state.results = []vo.GameMetadataFromWebVO{
		{Source: enums.Bangumi, Game: models.Game{Name: "千恋＊万花", SourceID: "160559"}},
	}
	h.state.browser.Seed(h.game.Name, fake.listResults)
	h.state.searchMode, h.state.searchOpen = searchSourceRelations, true
	h.frames(2)

	// 点击“浏览全部结果”：自动选中尚未命中的 VNDB，直接展示继承列表（零额外请求）。
	h.click(t, locales.NativeBrowseAllSearchResults())
	if !h.state.browseOpen || h.state.browser.Source() != enums.VNDB {
		t.Fatalf("browseOpen %v, source %q", h.state.browseOpen, h.state.browser.Source())
	}
	h.expectTexts(t, "Senren * Banka (Correct)", "v19073")
	h.click(t, "Senren * Banka (Correct)")
	h.click(t, locales.NativeBrowseSearchResultsAddToCandidates())
	if !h.state.browseOpen || len(h.state.results) != 2 {
		t.Fatalf("after add candidate should stay in browse: browseOpen %v, results %+v", h.state.browseOpen, h.state.results)
	}
	h.expectTexts(t, locales.NativeBrowseSearchResultsInCandidates())

	// 选中另一行（v14231），此时上面一行 v19073 显示“已在候选”徽章，底部按钮为“+ 加入候选”。
	h.click(t, "冲破万里晴空之上")
	if dir := os.Getenv("DESKTOP_MYGO_PNG"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "browse-all-results-dark.png"))
		if err != nil {
			t.Fatal(err)
		}
		if err := png.Encode(f, h.tt.Image()); err != nil {
			f.Close()
			t.Fatal(err)
		}
		f.Close()
	}

	// 返回候选卡片页，选择 VNDB 卡片应用关联。
	h.click(t, locales.AddGameModalGoBack())
	if h.state.browseOpen {
		t.Fatal("expected back to candidate cards")
	}
	h.expectTexts(t, "Senren * Banka (Correct)", "千恋＊万花")
	h.click(t, "Senren * Banka (Correct)")
	if h.state.searchOpen {
		t.Fatal("modal should close after selecting candidate card")
	}
	if h.game.SourceType != enums.VNDB || h.game.SourceID != "v19073" || !configured(&h.game, enums.Bangumi) {
		t.Fatalf("game default source = %q %q, sources = %+v", h.game.SourceType, h.game.SourceID, h.game.MetadataSources)
	}
}

func TestAsyncPatches(t *testing.T) {
	h := newHarness(t, testGame())
	h.state.patch("g1", func(g *models.Game) { g.SavePath = `D:\Saves` })
	h.state.patch("other", func(g *models.Game) { g.SavePath = "wrong" })
	h.frames(2)
	if h.game.SavePath != `D:\Saves` {
		t.Fatalf("save path = %q", h.game.SavePath)
	}
}

func TestPathHelpers(t *testing.T) {
	for _, c := range []struct{ path, dir, display string }{
		{`D:\Games\A\a.exe`, `D:\Games\A`, `a.exe`},
		{`D:\Games\A\a.exe`, `d:/games/a/`, `a.exe`},
		{`E:\a.exe`, `D:\Games\A`, `E:\a.exe`},
		{`a.exe`, ``, `a.exe`},
	} {
		if got := executableDisplayPath(c.path, c.dir); got != c.display {
			t.Errorf("display(%q, %q) = %q", c.path, c.dir, got)
		}
	}
	for _, c := range []struct{ in, dir, want string }{
		{`bin\a.exe`, `D:\Games\A\`, `D:\Games\A\bin\a.exe`},
		{`/a.exe`, `/games`, `/games/a.exe`},
		{`C:\x.exe`, `D:\Games`, `C:\x.exe`},
		{`\\nas\x.exe`, `D:\Games`, `\\nas\x.exe`},
	} {
		if got := resolveExecutablePath(c.in, c.dir); got != c.want {
			t.Errorf("resolve(%q, %q) = %q, want %q", c.in, c.dir, got, c.want)
		}
	}
}

// DESKTOP_MYGO_PNG=<目录> 时把面板与它的抽屉、弹窗存成图片（深色，150%），用于目测。
func TestScreenshotDump(t *testing.T) {
	dir := os.Getenv("DESKTOP_MYGO_PNG")
	if dir == "" {
		t.Skip("DESKTOP_MYGO_PNG not set")
	}
	save := func(h *harness, name string) {
		t.Helper()
		f, err := os.Create(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
		if err := png.Encode(f, h.tt.Image()); err != nil {
			t.Fatal(err)
		}
	}
	g := testGame()
	g.MetadataSources = append(g.MetadataSources, models.GameMetadataSource{SourceType: enums.Ymgal, SourceID: "15832"},
		models.GameMetadataSource{SourceType: enums.Steam, SourceID: "1144400"},
		models.GameMetadataSource{SourceType: enums.ErogameScape, SourceID: "22414"})
	h := newHarness(t, g)
	h.game.Aliases = []string{"Senren Banka", "千恋万花"}
	h.frames(2)
	save(h, "edit-panel.png")

	h.click(t, "添加别名")
	h.tt.Type("サノバ")
	h.clickBelow(t, "发售日期", 100)
	save(h, "edit-date-picker.png")
	h.tt.Key(0, ui.KeyEscape)
	h.frames(2)

	h.state.drawerOpen = true
	h.waitAnimation()
	save(h, "edit-drawer.png")
	h.state.drawerOpen = false
	h.waitAnimation()

	h.state.fieldsOpen, h.state.fields = true, slices.Clone(enums.DefaultMetadataUpdateFields[:5])
	h.frames(2)
	save(h, "edit-fields.png")
	h.state.fieldsOpen = false

	h.state.results, h.state.searchOpen = append(searchResults(), searchResults()...), true
	h.frames(2)
	save(h, "edit-search.png")
	h.click(t, "查看候选结果选择说明")
	save(h, "edit-search-help.png")
	h.state.searchOpen = false
	h.state.resultsUI.Reset()

	h.state.deleteOpen = true
	h.frames(2)
	save(h, "edit-delete.png")
}

// remoteGame 替换真实服务里请求网络的两个方法：during 在请求返回之前调用（模拟用户在等待时点了取消）。
type remoteGame struct {
	api.GameService
	during  func()
	ctx     context.Context
	updates int

	sourceUpdates, strategyUpdates int              // 选中搜索结果后的从远端更新（按来源 / 按组合策略）
	strategySource                 enums.SourceType // 按组合策略更新时的基底

	listResults map[enums.SourceType][]vo.MetadataSearchListItem
	fetchCalls  []vo.MetadataRequest
}

func (r *remoteGame) SearchMetadataListBySourceContext(ctx context.Context, source enums.SourceType, _ string, _ int) ([]vo.MetadataSearchListItem, error) {
	r.ctx = ctx
	if r.during != nil {
		r.during()
	}
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	return r.listResults[source], nil
}

func (r *remoteGame) FetchMetadataFromWebContext(ctx context.Context, req vo.MetadataRequest) (vo.GameMetadataFromWebVO, error) {
	r.ctx = ctx
	r.fetchCalls = append(r.fetchCalls, req)
	return vo.GameMetadataFromWebVO{
		Source: req.Source,
		Game:   models.Game{Name: "Fetched " + req.ID, SourceID: req.ID, SourceType: req.Source},
	}, nil
}

func (r *remoteGame) UpdateGameFromRemoteBySourceContext(context.Context, string, enums.SourceType) error {
	r.sourceUpdates++
	return nil
}

func (r *remoteGame) UpdateGameFromRemoteWithStrategyContext(_ context.Context, _ string, source enums.SourceType) error {
	r.strategyUpdates++
	r.strategySource = source
	return nil
}

func (r *remoteGame) FetchMetadataByNameContext(ctx context.Context, _ string, executable ...string) ([]vo.GameMetadataFromWebVO, error) {
	r.ctx = ctx
	if r.during != nil {
		r.during()
	}
	return searchResults(), nil
}

func (r *remoteGame) FetchMetadataByNameWithListsContext(ctx context.Context, _ string) (vo.MetadataNameSearchResult, error) {
	r.ctx = ctx
	if r.during != nil {
		r.during()
	}
	if ctx.Err() != nil {
		return vo.MetadataNameSearchResult{}, ctx.Err()
	}
	return vo.MetadataNameSearchResult{
		Candidates:  searchResults(),
		SourceLists: r.listResults,
	}, nil
}

func (r *remoteGame) UpdateGameFromRemoteWithFieldsContext(ctx context.Context, _ string, _ []enums.MetadataUpdateField) error {
	r.ctx = ctx
	if r.during != nil {
		r.during()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	r.updates++
	return nil
}

func countText(texts []string, s string) int {
	n := 0
	for _, text := range texts {
		if text == s {
			n++
		}
	}
	return n
}

// 按名称搜索与从远端更新都可以取消：等待时按钮显示“点击取消”，请求返回前取消的不打开结果、不提示。
func TestCancelRemoteRequests(t *testing.T) {
	h := newHarness(t, testGame())
	fake := &remoteGame{GameService: h.env.Svc.Game}
	h.env.Svc.Game = fake
	h.click(t, "编辑")
	h.waitAnimation()
	fake.during = h.state.cancelSearch
	h.click(t, "根据当前游戏名称重新搜索（更新元数据）")
	if fake.ctx == nil || fake.ctx.Err() == nil || h.state.searching || h.state.searchOpen {
		t.Fatalf("cancelled search: ctx %v, searching %v, open %v", fake.ctx, h.state.searching, h.state.searchOpen)
	}
	// 等待中发起搜索的按钮显示“点击取消”（另一个照常禁用），点它取消。
	h.state.searching, h.state.searchingMode = true, searchUpdateMetadata
	ctx := h.state.search.Start()
	h.frames(1)
	if n := countText(h.tt.Texts(), "点击取消"); n == 0 {
		t.Fatalf("no click-to-cancel while searching in %q", h.tt.Texts())
	}
	h.click(t, "点击取消")
	if ctx.Err() == nil || h.state.searching || h.state.searchOpen || h.tt.HasText("点击取消") {
		t.Fatalf("click to cancel search: ctx %v, searching %v", ctx.Err(), h.state.searching)
	}
	fake.during = nil
	h.click(t, "根据当前游戏名称重新搜索（更新元数据）")
	if !h.state.searchOpen || len(h.state.results) != len(searchResults()) {
		t.Fatalf("search: open %v, results %d", h.state.searchOpen, len(h.state.results))
	}
	h.state.searchOpen, h.state.drawerOpen = false, false
	h.waitAnimation()

	// 底部“重新搜索游戏”按钮与抽屉里的“根据当前游戏名称重新搜索（更新元数据）”等价。
	h.click(t, locales.NativeGameEditResearchGame())
	if !h.state.searchOpen || h.state.searchMode != searchUpdateMetadata || len(h.state.results) != len(searchResults()) {
		t.Fatalf("footer research: open %v, mode %v, results %d", h.state.searchOpen, h.state.searchMode, len(h.state.results))
	}
	h.state.searchOpen = false
	h.frames(2)

	fake.during = h.state.cancelUpdate
	h.click(t, "从远端更新信息")
	h.click(t, "开始更新")
	if fake.ctx.Err() == nil || h.state.updating || fake.updates != 0 {
		t.Fatalf("cancelled update: ctx %v, updating %v, updates %d", fake.ctx.Err(), h.state.updating, fake.updates)
	}
	h.state.updating = true
	ctx = h.state.update.Start()
	h.frames(1)
	h.click(t, "点击取消")
	if ctx.Err() == nil || h.state.updating || h.state.fieldsOpen || h.tt.HasText("点击取消") {
		t.Fatalf("click to cancel update: ctx %v, updating %v, fields open %v", ctx.Err(), h.state.updating, h.state.fieldsOpen)
	}
	fake.during = nil
	h.click(t, "从远端更新信息")
	h.click(t, "开始更新")
	if fake.updates != 1 || h.state.updating {
		t.Fatalf("update: updates %d, updating %v", fake.updates, h.state.updating)
	}
}

// 游戏标签：同名标签合并显示；点标签选中（胶囊尺寸不变），全选、删除所选一次删除；叉删除一个。
func TestTags(t *testing.T) {
	h := newHarness(t, testGame())
	// 没有标签时也显示（可以用“+”添加），但没有全选。
	h.expectTexts(t, "游戏标签")
	h.expectNot(t, "全选")
	h.click(t, "添加标签")
	h.tt.Type("新标签")
	h.tt.Key(0, ui.KeyEnter)
	h.frames(2)
	if tags, _ := h.svc.Tag.GetTagsByGame("g1"); len(tags) != 1 || tags[0].Name != "新标签" || tags[0].Source != "user" {
		t.Fatalf("tag not added: %+v", tags)
	}
	h.click(t, "删除标签")
	hosttest.AddTag(t, h.svc, "g1", "t1", "纯爱", "bangumi", false)
	hosttest.AddTag(t, h.svc, "g1", "t2", "纯爱", "vndb", false)
	hosttest.AddTag(t, h.svc, "g1", "t3", "Drama", "vndb", false)
	hosttest.AddTag(t, h.svc, "g1", "t4", "我的标签", "user", false)
	h.loadTags()
	h.frames(2)
	h.expectTexts(t, "游戏标签", "全选")
	h.expectNot(t, "删除所选（0）") // 没有选中时不显示

	before, ok := h.tt.Find("纯爱")
	if !ok {
		t.Fatalf("no tag chip in %q", h.tt.Texts())
	}
	h.click(t, "纯爱")
	after, _ := h.tt.Find("纯爱")
	if before.W != after.W || before.H != after.H {
		t.Fatalf("chip size changed when selected: %+v -> %+v", before, after)
	}
	h.expectTexts(t, "删除所选（1）")
	h.click(t, "纯爱") // 再点取消选中
	h.expectNot(t, "删除所选（1）")

	h.click(t, "全选")
	h.expectTexts(t, "删除所选（3）", "取消全选")
	h.click(t, "我的标签") // 去掉一个
	if dir := os.Getenv("DESKTOP_MYGO_PNG"); dir != "" {
		f, err := os.Create(filepath.Join(dir, "edit-tags.png"))
		if err != nil {
			t.Fatal(err)
		}
		err = png.Encode(f, h.tt.Image())
		f.Close()
		if err != nil {
			t.Fatal(err)
		}
	}
	h.click(t, "删除所选（2）")
	tags, _ := h.svc.Tag.GetTagsByGame("g1")
	if len(tags) != 1 || tags[0].Name != "我的标签" {
		t.Fatalf("remaining tags = %+v", tags)
	}
	if len(h.state.tagSelected) != 0 {
		t.Fatalf("selection kept for deleted tags: %+v", h.state.tagSelected)
	}

	h.click(t, "删除标签")
	if tags, _ := h.svc.Tag.GetTagsByGame("g1"); len(tags) != 0 {
		t.Fatalf("tag not deleted: %+v", tags)
	}
	h.expectNot(t, "全选")
}

// 自动标签名称后面的问号提示当前的更新方式（点击即显示），跟着“更新元数据时替换旧标签”变；
// 下面的“去修改”关闭弹窗，跳到设置里的标签一组。
func TestFieldSelectModalTagsBehavior(t *testing.T) {
	h := newHarness(t, testGame())
	h.click(t, "从远端更新信息")
	h.expectNot(t, locales.NativeMetadataUpdateFieldsTagsHintSource()) // 只在提示里
	h.click(t, locales.NativeMetadataUpdateFieldsTagsHelpLabel())
	h.expectTexts(t, locales.NativeMetadataUpdateFieldsTagsHintSource())
	if !slices.Contains(h.state.fields, enums.MetadataUpdateFieldTags) {
		t.Fatalf("clicking the help toggled the field: %q", h.state.fields)
	}

	h.svc.Config.ReplaceTagsOnMetadataUpdate = true
	h.frames(2)
	h.expectTexts(t, locales.NativeMetadataUpdateFieldsTagsHintReplace(), "覆盖自动标签")
	h.expectNot(t, "更新自动标签")

	h.click(t, locales.NativeMetadataUpdateFieldsTagsSettings())
	if h.state.fieldsOpen {
		t.Fatal("modal still open")
	}
	if got, want := h.env.Router.Location(), env.SettingsPath("metadata", "tags"); got != want {
		t.Fatalf("navigated to %q, want %q", got, want)
	}
}
