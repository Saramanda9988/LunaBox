package grid

import (
	"errors"
	"fmt"
	"testing"

	"lunabox/backend/models"
	"lunabox/desktop/ui/env"
)

// 拖动滚动条停在页尾附近时，第一次补的窗口只覆盖到可见范围开头；返回后应从第一个缺口继续补，
// 而不是重算出同一个已加载的窗口后停下。
func TestEnsureFillsWholeVisibleRange(t *testing.T) {
	const total = 2000
	p := NewPages(&env.Env{})
	p.Reload("q", func(offset, limit int) ([]models.Game, int, error) {
		end := min(total, offset+limit)
		return make([]models.Game, max(0, end-offset)), total, nil
	})

	// 11 列、9 行（含上下 overscan），从 1199 开始：首个窗口 [960, 1200) 只覆盖 1199。
	start, end := 1199, 1199+99-1
	for range 5 { // 每次加载返回后页面重建，VirtualGrid 会再次报告同一范围
		p.Ensure(start, end)
	}
	for i := start; i <= end; i++ {
		if p.Games[i] == nil {
			t.Fatalf("index %d still missing after Ensure", i)
		}
	}
}

// Refresh 在可见范围深处静默刷新整个可见窗口，不重置到首页，也不在请求失败时清空现有数据。
func TestRefreshReloadsVisibleWindowAndKeepsOnError(t *testing.T) {
	const total = 2000
	p := NewPages(&env.Env{})
	makeFetch := func(prefix string) Fetch {
		return func(offset, limit int) ([]models.Game, int, error) {
			end := min(total, offset+limit)
			out := make([]models.Game, max(0, end-offset))
			for i := range out {
				out[i] = models.Game{ID: fmt.Sprintf("%s-%d", prefix, offset+i)}
			}
			return out, total, nil
		}
	}
	p.Reload("q", makeFetch("v1"))
	start, end := 1199, 1199+99-1
	for range 5 {
		p.Ensure(start, end)
	}

	var gotOffset, gotLimit int
	p.Refresh("q", func(offset, limit int) ([]models.Game, int, error) {
		gotOffset, gotLimit = offset, limit
		return makeFetch("v2")(offset, limit)
	})
	if gotOffset == 0 || gotOffset+gotLimit <= end {
		t.Fatalf("Refresh fetched [%d, %d), want window covering [%d, %d]", gotOffset, gotOffset+gotLimit, start, end)
	}
	for i := start; i <= end; i++ {
		if p.Games[i] == nil || p.Games[i].ID != fmt.Sprintf("v2-%d", i) {
			t.Fatalf("index %d = %+v, want v2-%d", i, p.Games[i], i)
		}
	}

	// 刷新失败时保留已缓存的数据。
	var errCalled bool
	p.OnError = func() { errCalled = true }
	p.Refresh("q", func(offset, limit int) ([]models.Game, int, error) {
		return nil, 0, errors.New("boom")
	})
	if !errCalled {
		t.Fatal("OnError not called")
	}
	if p.Games[start] == nil || p.Games[start].ID != fmt.Sprintf("v2-%d", start) {
		t.Fatalf("cached game wiped on refresh error: %+v", p.Games[start])
	}
}
