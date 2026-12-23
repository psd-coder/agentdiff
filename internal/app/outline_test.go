package app

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
)

// outlined opens an app whose overview has two steps, a deeper walkthrough
// into the first one, and a section, then the sections in more. Its texts
// are longer than the window.
func outlined(t *testing.T, more ...review.Section) (*app, *ui.Tester) {
	t.Helper()
	app := newTestApp(t)
	long := strings.Repeat("One more line.\n\n", 18)
	cache := review.Ref{File: "cache/cache.go", Side: review.SideNew, Start: 5, End: 7}
	unchanged := review.Ref{File: "README.md", Side: review.SideNew, Start: 1, End: 1}
	handler := review.Ref{File: "api/handler.go", Side: review.SideNew, Start: 3, End: 5}
	app.rev.Get().Overview = &review.Overview{ID: "ov", Agent: agent.Claude, Walk: &review.Walkthrough{
		Summary: "s",
		Steps: []review.Step{
			{ID: "s1", Title: "Keys", Text: long, Refs: []review.Ref{cache, unchanged}},
			{ID: "s2", Title: "Handler", Text: "About the handler.\n\n" + long, Refs: []review.Ref{handler}},
		},
		Sections: append([]review.Section{{Title: "Data changes", Items: []review.Step{{Title: "Old keys", Text: long, Refs: []review.Ref{cache}}}}}, more...),
	}}
	app.rev.Get().AddWalk("ov", "s1", "").Content = &review.Walkthrough{Steps: []review.Step{{ID: "d1", Title: "Inside Get", Refs: []review.Ref{cache}}}}
	app.saveReview()
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	return app, tt
}

func rowTitles(app *app) []string {
	var titles []string
	for _, row := range app.outline() {
		titles = append(titles, strings.Repeat("-", row.depth)+row.title)
	}
	return titles
}

func wantRows(t *testing.T, app *app, when string, want ...string) {
	t.Helper()
	if got := rowTitles(app); !slices.Equal(got, want) {
		t.Errorf("%s: rows %q, want %q", when, got, want)
	}
}

func clickRow(t *testing.T, tt *ui.Tester, title string) {
	t.Helper()
	if err := tt.Click(title); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	tt.Frame()
}

func scrollPage(app *app, tt *ui.Tester, to float32) {
	app.scrollOf("overview").ScrollTo(0, to)
	tt.Frame()
	tt.Frame()
}

// TestScrollChoosesThePartBeingRead scrolls the overview down to its end
// and back. A step is chosen once its card is at the top of the page.
func TestScrollChoosesThePartBeingRead(t *testing.T) {
	app, tt := outlined(t)
	handler, _ := tt.Find("About the handler.")
	atHandler := handler.Y - titleBarHeight
	wantRows(t, app, "at first", "Steps", "1. Keys", "2. Handler", "Data changes", "Old keys")
	for _, stop := range []struct {
		at   float32
		want string
	}{{atHandler - 300, "item:0.1"}, {atHandler, "item:0.2"}, {math.MaxFloat32, "item:1.1"}, {atHandler, "item:0.2"}, {0, "overview"}} {
		scrollPage(app, tt, stop.at)
		if got := app.chosenRow(); got != stop.want {
			t.Errorf("scrolled to %v: chosen row %q, want %q", stop.at, got, stop.want)
		}
	}
	scrollPage(app, tt, atHandler)
	wantRows(t, app, "at step 2", "Steps", "1. Keys", "2. Handler", "Data changes", "Old keys")
	snapshot(t, tt, "outline-step")
	wantSignalsFollowed(t, tt)
	tt.Resize(1300, 6000)
	tt.Frame()
	tt.Frame()
	if got := app.chosenRow(); got != "overview" {
		t.Errorf("chosen row %q in a window that shows the whole page", got)
	}
}

// TestClickedPartStaysChosenAtTheEnd clicks the first of many short items
// at the end of the page, which cannot scroll to the top. It stays chosen
// until the reader scrolls. The sidebar scrolls to the last item with the
// page.
func TestClickedPartStaysChosenAtTheEnd(t *testing.T) {
	var items []review.Step
	for i := range 15 {
		items = append(items, review.Step{Title: fmt.Sprintf("Item no. %d", i+1)})
	}
	app, tt := outlined(t, review.Section{Title: "Last", Items: items})
	app.openRow("item:2.14")
	tt.Frame()
	tt.Frame()
	state := app.scrollOf("overview")
	if state.Y() != state.MaxY() || app.chosenRow() != "item:2.14" {
		t.Fatalf("at %v of %v, chosen row %q", state.Y(), state.MaxY(), app.chosenRow())
	}
	scrollPage(app, tt, 0)
	scrollPage(app, tt, math.MaxFloat32)
	if app.chosenRow() != "item:2.15" {
		t.Errorf("chosen row %q at the end, want the last item", app.chosenRow())
	}
	tt.Frame()
	if row, ok := tt.AccessNamed("Item no. 15"); !ok || row.Offscreen {
		t.Errorf("the row of the last item is not in view: %+v", row)
	}
}

// TestOutlinePartScrollsToItsCard chooses parts from the overview, from the
// diff of a file, and again after the reader scrolled away.
func TestOutlinePartScrollsToItsCard(t *testing.T) {
	app, tt := outlined(t)
	atTop := func(when string) {
		t.Helper()
		if app.page() != overview {
			t.Fatalf("%s: page %q", when, app.page().String())
		}
		text, ok := tt.Find("About the handler.")
		if !ok || text.Y < titleBarHeight || text.Y > titleBarHeight+80 {
			t.Errorf("%s: the text of the step is at %v, want it at the top of the page", when, text.Y)
		}
	}
	app.openRow("item:0.2")
	tt.Frame()
	tt.Frame()
	atTop("from the overview")
	app.openRow("item:0.1")
	tt.Frame()
	tt.Frame()
	app.goTo(page{kindFile, "cache/cache.go"})
	tt.Frame()
	app.openRow("item:0.2")
	tt.Frame()
	tt.Frame()
	atTop("from a diff")
	app.scrollOf("overview").ScrollTo(0, 0)
	tt.Frame()
	clickRow(t, tt, "2. Handler")
	atTop("again")
}

// TestCodeOfAPartKeepsItsStep opens a snippet of a step that is not the
// one chosen: the diff opens beside the outline, with that step chosen.
func TestCodeOfAPartKeepsItsStep(t *testing.T) {
	app, tt := outlined(t)
	clickRow(t, tt, "2. Handler")
	app.choosePart(outlineItem{})
	clickRow(t, tt, "api/handler.go:3-5 (+)")
	if app.page() != (page{kindFile, "api/handler.go"}) || app.nav.Get().row() != "item:0.2" {
		t.Errorf("page %q, chosen row %q", app.page().String(), app.nav.Get().row())
	}
	snapshot(t, tt, "outline-code")
	app.goBack()
	clickRow(t, tt, "2. Handler")
	app.goTo(page{kindFile, "cache/cache.go"})
	tt.Frame()
	app.goBack()
	tt.Frame()
	tt.Frame()
	if app.page() != overview || app.nav.Get().row() != "item:0.2" {
		t.Errorf("Back opened %q, chosen row %q", app.page().String(), app.nav.Get().row())
	}
}

// TestDownGoesThroughTheParts walks down the rows with the keyboard.
func TestDownGoesThroughTheParts(t *testing.T) {
	app, tt := outlined(t)
	clickRow(t, tt, "1. Keys")
	for i, want := range []string{"item:0.2", "item:1.1"} {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		tt.Frame()
		if app.chosenRow() != want {
			t.Fatalf("Down %d chose %q, want %q", i+1, app.chosenRow(), want)
		}
	}
}

// TestDeeperWalkKeepsItsStepOpen opens a deeper walkthrough, and a file
// from it.
func TestDeeperWalkKeepsItsStepOpen(t *testing.T) {
	app, tt := outlined(t)
	deeper := page{kindWalk, app.rev.Get().Walks[0].ID}
	app.goTo(deeper)
	tt.Frame()
	open := []string{"Steps", "1. Keys", "-Deeper walkthrough", "2. Handler", "Data changes", "Old keys"}
	wantRows(t, app, "the walkthrough", open...)
	clickRow(t, tt, "cache/cache.go:5-7 (+)")
	if app.page().kind != kindFile {
		t.Fatalf("page %q", app.page().String())
	}
	wantRows(t, app, "a file of the walkthrough", open...)
	if got := app.nav.Get().row(); got != deeper.String() {
		t.Errorf("chosen row %q, want the walkthrough", got)
	}
}

// TestOutlineOfAnEarlierVersion keeps the outline of the version beside the
// code opened from it.
func TestOutlineOfAnEarlierVersion(t *testing.T) {
	app, tt := outlined(t)
	rev := app.rev.Get()
	rev.Previous = []*review.Overview{rev.Overview}
	rev.Overview = &review.Overview{ID: "ov2", Version: 2, Agent: agent.Claude, Walk: &review.Walkthrough{Steps: []review.Step{{ID: "n1", Title: "New step"}}}}
	app.saveReview()
	wantRows(t, app, "the latest version", "Steps", "1. New step")
	app.goTo(page{kindOverview, "ov"})
	tt.Frame()
	clickRow(t, tt, "2. Handler")
	clickRow(t, tt, "api/handler.go:3-5 (+)")
	wantRows(t, app, "the code of the earlier version", "Steps", "1. Keys", "2. Handler", "Data changes", "Old keys")
	clickRow(t, tt, "1. Keys")
	if app.page() != (page{kindOverview, "ov"}) {
		t.Errorf("the step opened %q", app.page().String())
	}
}

func TestOutlineCountsThreadsOfAPart(t *testing.T) {
	app, _ := outlined(t)
	for _, label := range []string{"Handler", "Data changes › Old keys", "Gone"} {
		app.rev.Get().AddThread(review.Anchor{Kind: review.AnchorSection, Section: label})
	}
	got := map[string]int{}
	for _, row := range app.outline() {
		if row.threads > 0 {
			got[row.title] = row.threads
		}
	}
	if fmt.Sprint(got) != "map[2. Handler:1 Old keys:1]" {
		t.Errorf("threads %v", got)
	}
}

// TestOutlineWithoutAnOverview offers to explain the changes. A commit
// opened from a step starts on its own overview, with no part chosen.
func TestOutlineWithoutAnOverview(t *testing.T) {
	app, tt := outlined(t)
	clickRow(t, tt, "1. Keys")
	const hint = "The steps show here once an agent has explained the changes."
	if tt.HasText(hint) {
		t.Error("offers to explain changes that have an overview")
	}
	app.setScope(gitx.Scope{Kind: gitx.ScopeCommit, Commit: "HEAD"})
	tt.Frame()
	snapshot(t, tt, "outline-empty")
	wantRows(t, app, "no overview")
	if !tt.HasText(hint) || app.nav.Get().row() != "overview" {
		t.Errorf("chosen row %q, texts %q", app.nav.Get().row(), tt.Texts())
	}
}
