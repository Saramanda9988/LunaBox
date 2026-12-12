package card

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/models"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

func TestGameCardClickAndTouch(t *testing.T) {
	game := &models.Game{ID: "g1", Name: "Test Visual Novel", Company: "Studio"}
	var plays, details, toggles, removes int
	var batch, running bool

	tt := ui.NewTester(func(c *ui.Context) {
		th := theme.New(true, 1)
		ui.Box(c).Padding(20).Children(func() {
			GameCard(c, th, GameCardProps{
				Game:           game,
				Width:          200,
				NoCover:        true,
				Batch:          batch,
				Running:        running,
				OnToggleSelect: func() { toggles++ },
				OnPlay:         func() { plays++ },
				OnDetail:       func() { details++ },
				Overlay: func(hover float32) {
					ui.ButtonBase(c.Key("remove")).Absolute().Top(8).Right(8).Size(24, 24).
						Label("remove-overlay").Opacity(hover).OnClick(func() { removes++ })
				},
			})
		})
	}, 400, 400)
	tt.Frame()

	// 1. 触控轻点（无 hover、悬停遮罩不可见）：点击封面区域直接触发 OnDetail。
	tt.UsePointer(ui.PointerTouch, 0)
	tt.ClickAt(120, 120)
	tt.Frame()
	if details != 1 || plays != 0 {
		t.Fatalf("touch tap on cover: details=%d plays=%d, want 1/0", details, plays)
	}

	// 2. 鼠标悬停后点击“启动游戏”：只触发 OnPlay，不触发卡片的 OnDetail。
	tt.UsePointer(ui.PointerMouse, 0)
	tt.Move(120, 120)
	tt.Advance(250 * time.Millisecond)
	if err := tt.Click(locales.GameCardStartGame()); err != nil {
		t.Fatalf("click start game: %v", err)
	}
	tt.Frame()
	if plays != 1 || details != 1 {
		t.Fatalf("hover click play: plays=%d details=%d, want 1/1", plays, details)
	}

	// 3. 游戏运行中时点击禁用的“启动游戏”按钮：既不启动也不跳详情。
	running = true
	tt.Frame()
	if err := tt.Click(locales.GameCardStartGame()); err != nil {
		t.Fatalf("click disabled start game: %v", err)
	}
	tt.Frame()
	if plays != 1 || details != 1 {
		t.Fatalf("click disabled play: plays=%d details=%d, want 1/1", plays, details)
	}
	running = false
	tt.Frame()

	// 4. 鼠标悬停后点击“查看详情”按钮：只触发一次 OnDetail（不重复触发）。
	if err := tt.Click(locales.NativeViewDetails()); err != nil {
		t.Fatalf("click details: %v", err)
	}
	tt.Frame()
	if details != 2 {
		t.Fatalf("hover click details: details=%d, want 2", details)
	}

	// 5. 鼠标悬停后点击卡片上的叠加按钮（如收藏夹移除）：不触发 OnDetail。
	if err := tt.Click("remove-overlay"); err != nil {
		t.Fatalf("click overlay: %v", err)
	}
	tt.Frame()
	if removes != 1 || details != 2 {
		t.Fatalf("click overlay: removes=%d details=%d, want 1/2", removes, details)
	}

	// 6. 批量模式下点击卡片：只切换选中，不触发 OnDetail。
	batch = true
	tt.Frame()
	tt.ClickAt(120, 120)
	tt.Frame()
	if toggles != 1 || details != 2 {
		t.Fatalf("batch click: toggles=%d details=%d, want 1/2", toggles, details)
	}
}
