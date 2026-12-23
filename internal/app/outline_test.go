package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
)

// outlined opens an app whose overview has two steps, a deeper walkthrough
// into the first one, and a section. Its texts are longer than the window.
func outlined(t *testing.T) (*app, *ui.Tester) {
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
		Sections: []review.Section{{Title: "Data changes", Items: []review.Step{{Title: "Old keys", Text: long, Refs: []review.Ref{cache}}}}},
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

// TestOutlineShowsWhatTheChosenPartHas chooses a step: only that step lists
// its code in the changes and its deeper walkthrough.
func TestOutlineShowsWhatTheChosenPartHas(t *testing.T) {
	app, tt := outlined(t)
	wantRows(t, app, "at first", "Steps", "1. Keys", "2. Handler", "Data changes", "Old keys")
	clickRow(t, tt, "1. Keys")
	wantRows(t, app, "step 1", "Steps", "1. Keys", "-cache.go:5-7", "-Deeper walkthrough", "2. Handler", "Data changes", "Old keys")
	snapshot(t, tt, "outline-step")
	clickRow(t, tt, "Old keys")
	wantRows(t, app, "the item", "Steps", "1. Keys", "2. Handler", "Data changes", "Old keys", "-cache.go:5-7")
	wantSignalsFollowed(t, tt)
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
	keys := "item:0.1.0"
	app.openRow("item:0.2.0")
	tt.Frame()
	tt.Frame()
	atTop("from the overview")
	app.openRow(keys)
	tt.Frame()
	tt.Frame()
	app.openRow("item:0.1.1")
	tt.Frame()
	app.openRow("item:0.2.0")
	tt.Frame()
	tt.Frame()
	atTop("from a diff")
	app.scrollOf("overview").ScrollTo(0, 0)
	tt.Frame()
	clickRow(t, tt, "2. Handler")
	atTop("again")
}

// TestCodeOfAPartKeepsTheOutline opens the code of the parts from the
// sidebar and from the page: the diff opens beside the outline.
func TestCodeOfAPartKeepsTheOutline(t *testing.T) {
	app, tt := outlined(t)
	clickRow(t, tt, "1. Keys")
	clickRow(t, tt, "cache.go:5-7")
	if app.page() != (page{kindFile, "cache/cache.go"}) || app.nav.Get().tab != tabWalkthrough {
		t.Fatalf("page %q, tab %d", app.page().String(), app.nav.Get().tab)
	}
	if lines, ok := app.selectedLines("cache/cache.go"); !ok || lines.Start != 4 || lines.End != 6 {
		t.Errorf("selected lines %+v, %v", lines, ok)
	}
	snapshot(t, tt, "outline-code")
	wantRows(t, app, "beside the diff", "Steps", "1. Keys", "-cache.go:5-7", "-Deeper walkthrough", "2. Handler", "Data changes", "Old keys")

	clickRow(t, tt, "2. Handler")
	app.choosePart(outlineItem{})
	clickRow(t, tt, "api/handler.go:3-5 (+)")
	if got := app.nav.Get().row(); got != "item:0.2.1" {
		t.Errorf("a snippet of step 2 leaves %q chosen", got)
	}
	app.goBack()
	if app.page() != overview {
		t.Errorf("Back opened %q", app.page().String())
	}
}

// TestDownReadsThroughTheOutline walks down the rows with the keyboard.
func TestDownReadsThroughTheOutline(t *testing.T) {
	app, tt := outlined(t)
	clickRow(t, tt, "1. Keys")
	deeper := app.rev.Get().Walks[0].ID
	for i, want := range []page{{kindFile, "cache/cache.go"}, {kindWalk, deeper}, overview, {kindFile, "api/handler.go"}} {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if app.page() != want {
			t.Fatalf("Down %d opened %q, want %q", i+1, app.page().String(), want.String())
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
	open := []string{"Steps", "1. Keys", "-cache.go:5-7", "-Deeper walkthrough", "2. Handler", "Data changes", "Old keys"}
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
	clickRow(t, tt, "handler.go:3-5")
	wantRows(t, app, "the code of the earlier version", "Steps", "1. Keys", "2. Handler", "-handler.go:3-5", "Data changes", "Old keys")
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
