package app

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
)

// TestScopeKeepsPage opens the first commit, which has cache/cache.go and
// lacks api/handler.go, from each kind of page.
func TestScopeKeepsPage(t *testing.T) {
	all := page{kind: kindAll}
	for _, test := range []struct {
		name     string
		from, to page
	}{
		{"overview", overview, overview},
		{"all files", all, all},
		{"comments", page{kind: kindThreads}, page{kind: kindThreads}},
		{"feedback", page{kind: kindFeedback}, page{kind: kindFeedback}},
		{"file in both", page{kindFile, "cache/cache.go"}, page{kindFile, "cache/cache.go"}},
		{"file the commit lacks", page{kindFile, "api/handler.go"}, all},
		{"group in both", page{kindGroup, "cache"}, page{kindGroup, "cache"}},
		{"group the commit lacks", page{kindGroup, "api"}, all},
		{"walk", page{kindWalk, "w1"}, overview},
	} {
		t.Run(test.name, func(t *testing.T) {
			app := newTestApp(t)
			app.rev.Get().Walks = []*review.Walk{{ID: "w1", Question: "Why?"}}
			app.saveReview()
			app.goTo(test.from)
			tt := ui.NewTester(app.view, 1300, 800)
			tt.Frame()
			app.setScope(gitx.Scope{Kind: gitx.ScopeCommit, Commit: "HEAD"})
			tt.Frame()
			if app.page() != test.to {
				t.Errorf("the commit opened on %q, want %q", app.page().String(), test.to.String())
			}
			if back, ok := app.backPage(); ok {
				t.Errorf("Back opens %q of the scope before", back.String())
			}
		})
	}
}

// TestScopeKeepsPageOverArchive opens the uncommitted changes from a
// commit, which archives their review.
func TestScopeKeepsPageOverArchive(t *testing.T) {
	app := newTestApp(t)
	app.rev.Get().Overview = &review.Overview{ID: "ov", Markdown: "x", Files: map[string]string{"gone.go": "x"}}
	app.saveReview()
	app.setScope(gitx.Scope{Kind: gitx.ScopeCommit, Commit: "HEAD"})
	app.goTo(page{kind: kindAll})
	app.setScope(gitx.Scope{Kind: gitx.ScopeUncommitted})
	if count := len(app.reviews.Get().Earlier()); count != 1 {
		t.Fatalf("%d archived reviews, want 1", count)
	}
	if app.page() != (page{kind: kindAll}) {
		t.Errorf("the uncommitted changes opened on %q, want all files", app.page().String())
	}
	if back, ok := app.backPage(); ok {
		t.Errorf("Back opens %q of the scope before", back.String())
	}
}

// TestArrowsKeepPage walks down the list of commits from All files diff.
func TestArrowsKeepPage(t *testing.T) {
	app := newTestApp(t)
	git(t, app.repo.Get().Root, "commit", "-qam", "Lower the cache keys")
	app.refresh()
	app.goTo(page{kind: kindAll})
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	app.focus.Set("uncommitted")
	tt.Frame()
	for _, row := range app.commits.Get().rows {
		tt.Key(0, ui.KeyDown)
		tt.Frame()
		if app.scope.Get().Commit != row.SHA || app.page() != (page{kind: kindAll}) || !tt.Focused("Commits") {
			t.Fatalf("scope %+v, page %q, commits focused %v; want %s", app.scope.Get(), app.page().String(), tt.Focused("Commits"), row.Subject)
		}
	}
	wantSignalsFollowed(t, tt)
	snapshot(t, tt, "all-files-commit")
}

func TestProjectOpensOnOverview(t *testing.T) {
	app := newTestApp(t)
	app.goTo(page{kind: kindAll})
	app.openRepo(fixtureRepo(t))
	if app.page() != overview {
		t.Errorf("the project opened on %q", app.page().String())
	}
}
