package components

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"lunabox/backend/models"
	"lunabox/desktop/ui/locales"
	"lunabox/desktop/ui/theme"
)

func TestGameTagsFourRows(t *testing.T) {
	var tags []models.GameTag
	for i := range 100 {
		tags = append(tags, models.GameTag{Name: fmt.Sprintf("%s%d", strings.Repeat("Tag", i%5+1), i), Source: "vndb"})
	}
	th := theme.New(true, 1.5)
	p := GameTagsProps{Groups: GroupTags(tags), Editor: &TagEditor{}}
	tt := ui.NewTester(func(c *ui.Context) { GameTags(c, th, p) }, 960, 1200)
	tt.SetScale(1.5)
	expand, collapse := locales.NativeTagsExpandAll(), locales.NativeTagsCollapse()
	last := tags[len(tags)-1].Name
	for _, width := range []int{960, 185, 320, 690, 1200} {
		tt.SetSize(width, 1200)
		tt.Frame()
		tt.Frame()
		btn, ok := tt.AccessByRole(ui.RoleButton, expand)
		rows := map[float32]bool{}
		for _, tag := range tags {
			if info, found := tt.Access(tag.Name); found && !info.Offscreen {
				rows[info.Bounds.Y] = true
			}
		}
		step := theme.TextXS.Line + 12 + 2*th.HL + tagGap
		first, _ := tt.Access(tags[0].Name)
		fifthCenter := first.Bounds.Y + first.Bounds.H/2 + 4*step
		center := btn.Bounds.Y + btn.Bounds.H/2
		if !ok || btn.Expanded || len(rows) != 4 || center < fifthCenter-1 || center > fifthCenter+1 {
			t.Fatalf("width %d: expected a four-row preview, rows=%v button=%+v", width, rows, btn)
		}
	}
	if err := tt.Click(expand); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	first, _ := tt.Access(tags[0].Name)
	end, ok := tt.Access(last)
	if !ok || first.Offscreen || end.Offscreen || !tt.HasText(locales.TagsAdd()) {
		t.Fatal("expanded tags should include the last tag and add action")
	}
	if err := tt.Click(locales.TagsAdd()); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !p.Editor.Adding {
		t.Fatal("expected the tag editor after expanding")
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if err := tt.Click(collapse); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if _, ok := tt.Access(last); ok || !tt.HasText(expand) {
		t.Fatal("expected collapsed tags")
	}
	p.Groups = p.Groups[:3]
	tt.Frame()
	tt.Frame()
	if tt.HasText(expand) || tt.HasText(collapse) || !tt.HasText(locales.TagsAdd()) {
		t.Fatal("short tag lists should only offer the add action")
	}
}

func TestGameTagsMeasuredContainer(t *testing.T) {
	var tags []models.GameTag
	for i := range 8 {
		tags = append(tags, models.GameTag{Name: fmt.Sprintf("Game tag %d", i)})
	}
	th := theme.New(false, 1)
	p := GameTagsProps{Groups: GroupTags(tags), Editor: &TagEditor{}}
	tt := ui.NewTester(func(c *ui.Context) { GameTags(c, th, p) }, 1000, 400)
	for _, width := range []int{1000, 160, 1000} {
		tt.SetSize(width, 400)
		tt.Frame()
		tt.Frame()
		if !tt.HasText(tags[0].Name) || tt.HasText(locales.NativeTagsExpandAll()) != (width == 160) {
			t.Fatalf("width %d: %q", width, tt.Texts())
		}
	}
}

func TestGameTagsScrollsWithPage(t *testing.T) {
	var tags []models.GameTag
	for i := range 48 {
		tags = append(tags, models.GameTag{Name: fmt.Sprintf("Game tag %d", i)})
	}
	th := theme.New(true, 1)
	p := GameTagsProps{Groups: GroupTags(tags), Editor: &TagEditor{}}
	var page ui.ScrollState
	tt := ui.NewTester(func(c *ui.Context) {
		ui.Scroll(c).Fill().TrackScroll(&page).Children(func() {
			ui.Box(c).Height(100)
			GameTags(c, th, p)
			ui.Box(c).Height(800)
		})
	}, 420, 400)
	tt.Frame()
	tt.Frame()
	before, _ := tt.Find(tags[0].Name)
	tt.Scroll(60, 150, 0, 60)
	tt.Frame()
	tt.Frame()
	after, ok := tt.Find(tags[0].Name)
	if !ok || page.Y <= 0 || after.Y != before.Y-page.Y {
		t.Fatalf("page scroll=%v, first tag y=%v -> %v", page.Y, before.Y, after.Y)
	}
}
