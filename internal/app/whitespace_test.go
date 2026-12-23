package app

import (
	"fmt"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

// reindentedRepo adds two files to the changes of the fixture repository.
// Both wrap 30 lines in a block and change one of them.
func reindentedRepo(t *testing.T, app *app) {
	t.Helper()
	dir := app.repo.Get().Root
	var before, after strings.Builder
	after.WriteString("if on {\n")
	for i := range 30 {
		fmt.Fprintf(&before, "call(%d)\n", i)
		if i == 15 {
			after.WriteString("\tcall(99)\n")
			continue
		}
		fmt.Fprintf(&after, "\tcall(%d)\n", i)
	}
	after.WriteString("}\n")
	for _, file := range []string{"one.txt", "two.txt"} {
		write(t, dir, file, before.String())
	}
	git(t, dir, "add", "one.txt", "two.txt")
	git(t, dir, "commit", "-qm", "Add calls")
	for _, file := range []string{"one.txt", "two.txt"} {
		write(t, dir, file, after.String())
	}
	app.openRepo(dir)
}

// TestIgnoreWhitespace leaves only the lines whose code changed in every
// diff, also in one that is not on screen, and after a restart.
func TestIgnoreWhitespace(t *testing.T) {
	app := newTestApp(t)
	reindentedRepo(t, app)
	app.goTo(page{kindFile, "one.txt"})
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	wantStats(t, app, 32, 30)
	snapshot(t, tt, "whitespace-shown")
	if err := tt.Click("Ignore whitespace"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wantStats(t, app, 3, 1)
	snapshot(t, tt, "whitespace-ignored")

	again := newApp(app.store)
	t.Cleanup(again.streams.Wait)
	again.openRepo(app.repo.Get().Root)
	wantStats(t, again, 3, 1)

	if err := tt.Click("Ignore whitespace"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	wantStats(t, app, 32, 30)
}

// wantStats checks the line counts that both re-indented files show.
func wantStats(t *testing.T, app *app, added, deleted int) {
	t.Helper()
	for _, file := range []string{"one.txt", "two.txt"} {
		if gotAdded, gotDeleted := app.loaded.Get().diffs[file].state().Stats(); gotAdded != added || gotDeleted != deleted {
			t.Errorf("%s shows +%d -%d, want +%d -%d", file, gotAdded, gotDeleted, added, deleted)
		}
	}
}

// TestWhitespaceButtonLeavesRoom shows the button in the header of a file
// in the smallest window. While lines are selected, the button that
// comments on them takes its room, unless the window is wider.
func TestWhitespaceButtonLeavesRoom(t *testing.T) {
	app := newTestApp(t)
	app.goTo(page{kindFile, "cache/cache.go"})
	small, wide := ui.NewTester(app.view, 900, 560), ui.NewTester(app.view, 1300, 800)
	small.Frame()
	snapshot(t, small, "file-narrow")
	if !small.HasText("Ignore whitespace") {
		t.Error("the small window lacks the button")
	}
	if viewed, ok := small.Find("Viewed"); !ok || viewed.X+viewed.W > 900 {
		t.Errorf("Viewed is at %+v, want it inside the window", viewed)
	}
	app.loaded.Get().diffs["cache/cache.go"].selectLines(selectedLines{editor.DiffLineRange{Side: editor.DiffNew, Start: 4, End: 5}, true})
	small.Frame()
	wide.Frame()
	if small.HasText("Ignore whitespace") {
		t.Error("the small window keeps the button next to the selection")
	}
	if !wide.HasText("Ignore whitespace") {
		t.Error("the wide window lacks the button")
	}
}
