package library

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/common/enums"
	"lunabox/desktop/ui/covers"
	"lunabox/desktop/ui/env"
	"lunabox/desktop/ui/env/envtest"
	"lunabox/desktop/ui/theme"
)

func newTestPage(t *testing.T, n int) (*Page, *envtest.Backend, *ui.Tester) {
	t.Helper()
	b := envtest.NewBackend(n)
	e := &env.Env{Backend: b, Router: ui.NewRouter(env.PathLibrary), Covers: covers.New(), Theme: theme.New(true, 1.5), MainWidth: 1024}
	l := New(e)
	l.Reload()
	tt := ui.NewTester(l.View, 1024, 800)
	tt.SetScale(1.5)
	tt.SetDark(true)
	for range 3 {
		tt.Frame()
	}
	return l, b, tt
}

func TestLoadsAndFilters(t *testing.T) {
	l, b, tt := newTestPage(t, 7)
	for _, s := range []string{"游戏库", "共 7 个游戏", "橘光柠水随想曲", "ゆずソフト", "2026/09/11"} {
		if !tt.HasText(s) {
			t.Errorf("missing %q in %q", s, tt.Texts())
		}
	}

	// 搜索有 250ms 防抖，之后才发请求。
	l.filters.Search = "summer"
	l.filters.SearchEditedAt = tt.Now().Add(-time.Second)
	tt.Frame()
	if got := b.Reqs[len(b.Reqs)-1].SearchQuery; got != "summer" {
		t.Fatalf("last request search = %q", got)
	}
	tt.Frame()
	if !tt.HasText("共 2 个游戏") {
		t.Errorf("texts after search %q", tt.Texts())
	}

	// 状态筛选写进请求，并改变计数文案。
	l.filters.Search, l.filters.Debounced = "", ""
	l.filters.Status = enums.StatusCompleted
	l.Reload()
	tt.Frame()
	if !tt.HasText("共 3 个 已通关 游戏") {
		t.Errorf("texts after status filter %q", tt.Texts())
	}
}

func TestFilterDrawerOpens(t *testing.T) {
	_, _, tt := newTestPage(t, 3)
	if err := tt.Click("筛选 (0)"); err != nil {
		t.Fatal(err)
	}
	tt.Advance(time.Second) // 等抽屉滑入
	for _, s := range []string{"标签筛选", "元数据来源", "主排序字段", "封面展示排序字段"} {
		if !tt.HasText(s) {
			t.Errorf("drawer missing %q", s)
		}
	}
}

// 空状态的导入按钮各占网格的一格：两列标签的中点落在居中的“暂无游戏”下方（按钮撑满整个网格时会右移约半格，#105）。
func TestEmptyStateImportButtons(t *testing.T) {
	_, _, tt := newTestPage(t, 0)
	title, ok := tt.Find("暂无游戏")
	if !ok {
		t.Fatalf("empty state not shown: %q", tt.Texts())
	}
	center := title.X + title.W/2
	for i := 0; i+1 < len(importOptions); i += 2 {
		l, ok1 := tt.Find(importOptions[i].label())
		r, ok2 := tt.Find(importOptions[i+1].label())
		if !ok1 || !ok2 {
			t.Fatalf("import buttons missing: %q", tt.Texts())
		}
		// 标签前有 20 的图标与 8 的间距，文字比按钮中心偏右 14。
		mid := (l.X + l.W/2 + r.X + r.W/2) / 2
		if d := mid - 14 - center; d < -4 || d > 4 {
			t.Errorf("row %d: labels centered at %v, want about %v", i/2, mid-14, center)
		}
	}
}

func TestReflectsLiveConfigChanges(t *testing.T) {
	b := envtest.NewBackend(3)
	b.Cfg.BlurNSFWGameCovers = true
	b.Cfg.GameCardLayout = "portrait"
	e := &env.Env{Backend: b, Router: ui.NewRouter(env.PathLibrary), Covers: covers.New(), Theme: theme.New(true, 1.5), MainWidth: 1024}
	l := New(e)
	l.Reload()
	tt := ui.NewTester(l.View, 1024, 800)
	tt.SetScale(1.5)
	tt.SetDark(true)
	for range 3 {
		tt.Frame()
	}
	if !l.blurNSFW() || l.landscape() {
		t.Fatalf("initial blurNSFW=%v landscape=%v, want true/false", l.blurNSFW(), l.landscape())
	}
	portraitW := l.grid.CardW

	// 运行期间修改生效配置后，下一帧立即反映新的模糊开关与卡片布局。
	b.Cfg.BlurNSFWGameCovers = false
	b.Cfg.GameCardLayout = "landscape"
	tt.Frame()
	if l.blurNSFW() || !l.landscape() {
		t.Fatalf("updated blurNSFW=%v landscape=%v, want false/true", l.blurNSFW(), l.landscape())
	}
	if l.grid.CardW <= portraitW {
		t.Fatalf("landscape card width %.1f did not grow past portrait width %.1f", l.grid.CardW, portraitW)
	}
}

func TestRematchRightClick(t *testing.T) {
	_, _, tt := newTestPage(t, 3)
	if err := tt.RightClick("Summer Pockets"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if err := tt.Click("重新匹配元数据"); err != nil {
		t.Fatalf("%v %v", err, tt.Texts())
	}
	tt.Frame()
	if !tt.HasText("搜索") {
		t.Fatal(tt.Texts())
	}
}
