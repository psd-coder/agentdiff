package app

import (
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestDragDiffSplitOnAFilePage drags the divider while the diff of the
// other file never showed.
func TestDragDiffSplitOnAFilePage(t *testing.T) {
	app := newTestApp(t)
	app.goTo(page{kindFile, "cache/cache.go"})
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	divider := diffDividers(tt)[0]
	from := ui.Point{X: divider.X + divider.W/2, Y: divider.Y + divider.H/2}
	tt.Drag(from, ui.Point{X: from.X - 100, Y: from.Y})
	split := app.cfg.Get().DiffSplit
	if split < 35 || split > 45 {
		t.Fatalf("saved split %v, want about 40", split)
	}
	app.goTo(page{kindFile, "api/handler.go"})
	app.changed()
	tt.Frame()
	if got := diffDividers(tt)[0].X; got >= divider.X-50 {
		t.Errorf("the divider of the other file is at %v, want about %v", got, divider.X-100)
	}
}

// diffDividers are the dividers of the diffs on the page.
func diffDividers(tt *ui.Tester) []ui.Rect {
	const sidebar = 280
	var dividers []ui.Rect
	for _, node := range tt.AccessAll() {
		if node.Role == ui.RoleSplitter && node.Bounds.X > sidebar+100 {
			dividers = append(dividers, node.Bounds)
		}
	}
	return dividers
}

// TestDraggedDiffSplitIsKept drags the divider of one diff. The other
// diffs follow, also after a click in them, and the next start has it too.
func TestDraggedDiffSplitIsKept(t *testing.T) {
	app := newTestApp(t)
	app.goTo(page{kind: kindAll})
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	dividers := diffDividers(tt)
	if len(dividers) != 2 {
		t.Fatalf("%d dividers, want one in each diff", len(dividers))
	}
	first, second := dividers[0], dividers[1]
	from := ui.Point{X: first.X + first.W/2, Y: first.Y + first.H/2}
	tt.Drag(from, ui.Point{X: from.X - 100, Y: from.Y})
	tt.ClickAt(ui.Point{X: second.X + 200, Y: second.Y + second.H/2})

	again := newApp(app.store)
	t.Cleanup(again.streams.Wait)
	if got := again.cfg.Get().DiffSplit; got < 35 || got > 45 {
		t.Fatalf("saved split %v, want about 40", got)
	}
	for file, diff := range app.loaded.Get().diffs {
		if got := diff.state().SplitPercent; got != again.cfg.Get().DiffSplit {
			t.Errorf("%s splits at %v, want %v", file, got, again.cfg.Get().DiffSplit)
		}
	}
	again.openRepo(app.repo.Get().Root)
	again.goTo(page{kindFile, "cache/cache.go"})
	ui.NewTester(again.view, 1300, 800).Frame()
	if got := again.loaded.Get().diffs["cache/cache.go"].state().SplitPercent; got != again.cfg.Get().DiffSplit {
		t.Errorf("after a restart the diff splits at %v, want %v", got, again.cfg.Get().DiffSplit)
	}
}
