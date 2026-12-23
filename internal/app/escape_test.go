package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

// TestEscapeGoesBack goes back from the diff of a file that a snippet
// opened, which has the focus and the lines of the snippet selected.
func TestEscapeGoesBack(t *testing.T) {
	app := newTestApp(t)
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	app.openRef(review.Ref{File: "cache/cache.go", Side: review.SideNew, Start: 5, End: 6})
	tt.Frame()
	app.toggleLog()
	tt.Frame()

	tt.Key(0, ui.KeyEscape)
	tt.KeyRepeat(0, ui.KeyEscape)
	tt.Frame()
	if app.logOpen.Get() || app.page() != (page{kindFile, "cache/cache.go"}) {
		t.Fatalf("holding Escape: log open %v, page %q; want the log closed alone", app.logOpen.Get(), app.page().String())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.page() != overview {
		t.Fatalf("Escape opened %q, want the overview", app.page().String())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.page() != overview {
		t.Errorf("Escape on the first page opened %q", app.page().String())
	}
}

// TestEscapeLeavesTheFieldFirst keeps the page and the text while the user
// types a question on it.
func TestEscapeLeavesTheFieldFirst(t *testing.T) {
	app := newTestApp(t)
	app.goTo(page{kindFile, "cache/cache.go"})
	app.goTo(overview)
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	if err := tt.Click("Why did the agent change the cache key?"); err != nil {
		t.Fatal(err)
	}
	tt.Type("Why")
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.page() != overview || !tt.HasText("Why") {
		t.Fatalf("Escape in the field: page %q, texts %q", app.page().String(), tt.Texts())
	}
	tt.Key(0, ui.KeyEscape)
	tt.Frame()
	if app.page() != (page{kindFile, "cache/cache.go"}) {
		t.Errorf("the second Escape opened %q, want the file", app.page().String())
	}
}
