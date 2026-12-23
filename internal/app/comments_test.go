package app

import (
	"fmt"
	"math"
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

func addComment(app *app, anchor review.Anchor, text string) *review.Thread {
	thread := app.rev.Get().AddThread(anchor)
	if text != "" {
		thread.Messages = []review.Message{{Role: review.RoleUser, Text: text}}
	}
	app.saveReview()
	return thread
}

func cacheLines(start, end int) review.Anchor {
	return review.Anchor{Kind: review.AnchorLines, File: "cache/cache.go", Side: review.SideNew, Start: start, End: end}
}

// TestCommentsTabListsThreadsAndQuestions leaves out a thread without a
// message, and puts the resolved ones last.
func TestCommentsTabListsThreadsAndQuestions(t *testing.T) {
	app := newTestApp(t)
	app.openTab(tabComments)
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	if !tt.HasText("Feedback for the coding agent") || app.commentRows() != nil {
		t.Fatalf("rows %+v, texts %q", app.commentRows(), tt.Texts())
	}
	addComment(app, cacheLines(6, 6), "Done already.").Resolved = true
	addComment(app, cacheLines(5, 5), "Keep the case.")
	addComment(app, review.Anchor{Kind: review.AnchorSection, Section: "Keys"}, "Why here?").Excluded = true
	addComment(app, cacheLines(1, 1), "")
	app.rev.Get().AddWalk("", "", "And the tests?")
	app.saveReview()
	tt.Frame()
	var got []string
	for _, row := range app.commentRows() {
		got = append(got, strings.TrimSpace(row.title+" "+row.about))
	}
	want := []string{"Open", "Keep the case. cache/cache.go:5 (+)", "Why here? Overview: Keys, not in feedback", "Questions", "And the tests? the whole change set", "Resolved", "Done already. cache/cache.go:6 (+)"}
	if !slices.Equal(got, want) {
		t.Errorf("rows %q, want %q", got, want)
	}
	if count := app.openComments(); count != 2 {
		t.Errorf("%d open comments, want 2", count)
	}
	snapshot(t, tt, "comments")
	wantSignalsFollowed(t, tt)
}

// TestCommentOpensBesideItsCode chooses a comment on a line far down a
// file, then a question, then the feedback.
func TestCommentOpensBesideItsCode(t *testing.T) {
	app := newTestApp(t)
	var lines strings.Builder
	for i := range 200 {
		fmt.Fprintf(&lines, "line %d\n", i+1)
	}
	write(t, app.repo.Get().Root, "long.txt", lines.String())
	git(t, app.repo.Get().Root, "add", "long.txt")
	git(t, app.repo.Get().Root, "commit", "-qm", "Add lines")
	write(t, app.repo.Get().Root, "long.txt", strings.Replace(lines.String(), "line 150\n", "changed line\n", 1))
	app.refresh()
	thread := addComment(app, review.Anchor{Kind: review.AnchorLines, File: "long.txt", Side: review.SideNew, Start: 150, End: 150}, "Why this line?")
	question := app.rev.Get().AddWalk("", "", "And the tests?")
	app.openTab(tabComments)
	app.openRow("thread:" + thread.ID)
	if to := app.reveal.Get(); to == nil || *to != (reveal{file: "long.txt", hunk: 0}) {
		t.Errorf("the diff scrolls to %+v, want the hunk of the line", to)
	}
	app.closeThread()
	app.goTo(overview)
	app.openTab(tabComments)
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()

	clickRow(t, tt, "Why this line?")
	if app.page() != (page{kindFile, "long.txt"}) || app.nav.Get().tab != tabComments || app.threadID() != thread.ID {
		t.Fatalf("page %q, tab %d, thread %q", app.page().String(), app.nav.Get().tab, app.threadID())
	}
	snapshot(t, tt, "comment-code")
	clickRow(t, tt, "And the tests?")
	if app.questionID() != question.ID || app.chosenRow() != "question:"+question.ID {
		t.Errorf("question %q, chosen row %q", app.questionID(), app.chosenRow())
	}
	for range 2 {
		clickRow(t, tt, "Feedback")
		if app.page() != (page{kind: kindFeedback}) || app.panel.Get() != nil || app.chosenRow() != "feedback" {
			t.Errorf("page %q, panel %v, chosen row %q", app.page().String(), app.panel.Get(), app.chosenRow())
		}
		app.openThread(thread.ID)
		tt.Frame()
	}
}

// TestArrowsMoveThroughComments keeps the keyboard focus in the list. A
// click on a comment moves it to the reply.
func TestArrowsMoveThroughComments(t *testing.T) {
	app := newTestApp(t)
	for _, text := range []string{"First.", "Second.", "Third."} {
		addComment(app, cacheLines(5, 5), text)
	}
	app.openTab(tabComments)
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	clickRow(t, tt, "Feedback")
	for i, thread := range app.rev.Get().Threads {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		tt.Frame()
		if app.threadID() != thread.ID || !tt.Focused("Comments") {
			t.Fatalf("Down %d: thread %q, want %q; list focused %v", i+1, app.threadID(), thread.ID, tt.Focused("Comments"))
		}
	}
	clickRow(t, tt, "First.")
	if tt.Focused("Comments") {
		t.Error("a click on a comment left the focus in the list")
	}
}

// TestCommentOnAGoneFileOpensItsThread keeps the page for a comment on a
// file that left the changes.
func TestCommentOnAGoneFileOpensItsThread(t *testing.T) {
	app := newTestApp(t)
	thread := addComment(app, review.Anchor{Kind: review.AnchorFile, File: "gone.go"}, "Why?")
	app.openTab(tabComments)
	app.openRow(app.commentRows()[1].id)
	if app.page() != (page{kind: kindFeedback}) || app.threadID() != thread.ID {
		t.Errorf("page %q, thread %q", app.page().String(), app.threadID())
	}
}

// TestTabsAreEqual also shows a count of two digits, which must not make
// its tab wider. In a narrow sidebar the names stay in full.
func TestTabsAreEqual(t *testing.T) {
	app := newTestApp(t)
	for range 12 {
		addComment(app, cacheLines(5, 5), "Why?")
	}
	tt := ui.NewTester(app.view, 1300, 800)
	tabWidth := func(name string) float64 {
		tab, ok := tt.Find(name)
		if !ok {
			t.Fatalf("no tab %q: %q", name, tt.Texts())
		}
		return float64(tab.W)
	}
	tt.Frame()
	snapshot(t, tt, "tabs")
	names := []string{"Walkthrough", "Code", "Comments"}
	for _, name := range names {
		if got, want := tabWidth(name), tabWidth("Code"); math.Abs(got-want) > 0.1 {
			t.Errorf("%s is %.1f wide, want %.1f as Code", name, got, want)
		}
	}
	app.sidebarW.Set(220)
	tt.Frame()
	snapshot(t, tt, "tabs-narrow")
	label := ui.NewTester(func() {
		for _, name := range names {
			ui.Text(name).Style(style.FontSize(fontSmall), style.AlignSelf(style.Start))
		}
	}, 300, 100)
	label.Frame()
	for _, name := range names {
		if full, _ := label.Find(name); tabWidth(name) < float64(full.W) {
			t.Errorf("%s is %.1f wide in a narrow sidebar, and its name needs %.1f", name, tabWidth(name), full.W)
		}
	}
}
