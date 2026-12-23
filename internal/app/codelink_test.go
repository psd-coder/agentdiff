package app

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
)

func TestCodeLink(t *testing.T) {
	app := newTestApp(t)
	for _, file := range []string{"cache/doc.go", "api/doc.go"} {
		app.loaded.Get().diffs[file] = newFileDiff(gitx.FileChange{Path: file})
	}
	app.loaded.Get().diffs["gone.go"] = newFileDiff(gitx.FileChange{Path: "gone.go", Status: gitx.StatusDeleted})
	const cache = "cache/cache.go"
	for code, want := range map[string]review.Ref{
		"cache/cache.go":       {File: cache, Side: review.SideNew},
		"cache.go":             {File: cache, Side: review.SideNew},
		"cache.go:6":           {File: cache, Side: review.SideNew, Start: 6, End: 6},
		"cache.go:5-7":         {File: cache, Side: review.SideNew, Start: 5, End: 7},
		"cache.go:7-5":         {File: cache, Side: review.SideNew, Start: 7, End: 7},
		"cache.go:6:12":        {File: cache, Side: review.SideNew, Start: 6, End: 6},
		"cache.go#L5-L7":       {File: cache, Side: review.SideNew, Start: 5, End: 7},
		"gone.go:3":            {File: "gone.go", Side: review.SideOld, Start: 3, End: 3},
		"doc.go:1":             {},
		"other.go:1":           {},
		"ache.go:1":            {},
		"strings.ToLower(key)": {},
		"see cache.go":         {},
		"https://cache.go":     {},
		"":                     {},
	} {
		got, ok := app.codeLink(code)
		if ok != (want.File != "") || got.File != want.File || got.Side != want.Side || got.Start != want.Start || got.End != want.End {
			t.Errorf("%q links to %+v, %v, want %+v", code, got, ok, want)
		}
	}
}

func TestCodeInAnAnswerOpensTheDiff(t *testing.T) {
	app := newTestApp(t)
	loaded := app.loaded.Get()
	app.loaded.Set(newPerLoad())
	step := review.Step{Title: "Keys", Text: "See `cache.go:6` and `other.go:1`."}
	app.rev.Get().Overview = &review.Overview{ID: "ov", Agent: agent.Claude, Generated: time.Now(), Walk: &review.Walkthrough{Summary: "s", Steps: []review.Step{step}}}
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	var at ui.Rect
	links := func() []string {
		var names []string
		for _, node := range tt.AccessAll() {
			if node.Role == ui.RoleLink && (node.Name == "cache.go:6" || node.Name == "other.go:1") {
				names = append(names, node.Name)
				at = node.Bounds
			}
		}
		return names
	}
	if got := links(); len(got) != 0 {
		t.Fatalf("links before the changes are read: %q", got)
	}
	app.loaded.Set(loaded)
	tt.Frame()
	if got := links(); len(got) != 1 || got[0] != "cache.go:6" {
		t.Fatalf("links %q, want cache.go:6 alone", got)
	}
	tt.ClickAt(ui.Point{X: at.X + at.W/2, Y: at.Y + at.H/2})
	if app.page() != (page{kindFile, "cache/cache.go"}) {
		t.Fatalf("page = %q", app.page().String())
	}
	want := editor.DiffLineRange{Side: editor.DiffNew, Start: 5, End: 5}
	if got, ok := app.loaded.Get().diffs["cache/cache.go"].state().SelectedLines(); !ok || got != want {
		t.Errorf("selected lines %+v, %v, want %+v", got, ok, want)
	}
}

// TestCodeLinkPastTheEnd follows links whose lines the file does not have.
func TestCodeLinkPastTheEnd(t *testing.T) {
	for _, link := range []string{"cache.go:999", "cache.go:5-999", "cache.go:99999999999999999999", "README.md:40"} {
		app := newTestApp(t)
		git(t, app.repo.Get().Root, "rm", "-q", "README.md")
		app.openRepo(app.repo.Get().Root)
		tt := ui.NewTester(app.view, 1300, 800)
		tt.Frame()
		if !app.followLink(link) {
			t.Errorf("%s is left for MyGo to open", link)
		}
		tt.Frame()
		tt.Frame()
		if app.page().kind != kindFile {
			t.Errorf("%s opened %q", link, app.page().String())
		}
	}
}

// TestOtherLinksAreLeftToMyGo follows links that name no changed file. The
// page stays, and the Markdown view opens the address.
func TestOtherLinksAreLeftToMyGo(t *testing.T) {
	app := newTestApp(t)
	before := app.page()
	for _, link := range []string{"https://example.com", "mailto:a@example.com", "other.go:1"} {
		if app.followLink(link) {
			t.Errorf("%s is handled by the app", link)
		}
	}
	if app.page() != before {
		t.Errorf("the page changed to %q", app.page().String())
	}
}
