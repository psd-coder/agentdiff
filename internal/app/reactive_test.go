package app

import (
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/review"
)

// TestViewsFollowTheirSignals opens the pages and the dialogs, and fails
// when a view reads a signal that it never reads again, watches nothing, or
// writes a signal while it is made. The views of MyGo do not count.
func TestViewsFollowTheirSignals(t *testing.T) {
	app := newTestApp(t)
	step := review.Step{ID: "s1", Title: "Keys", Text: "See `cache.go:6`.", Refs: []review.Ref{{File: "cache/cache.go", Side: review.SideNew, Start: 5, End: 7}}}
	app.rev.Get().Overview = &review.Overview{ID: "ov", Agent: agent.Claude, Generated: time.Now(), Walk: &review.Walkthrough{Summary: "s", Steps: []review.Step{step}}}
	app.rev.Get().Overview.Groups = []review.Group{{Title: "Cache", Files: []string{"cache/cache.go"}}}
	deeper := app.rev.Get().AddWalk("ov", "s1", "")
	deeper.Content = &review.Walkthrough{Steps: []review.Step{step}}
	question := app.rev.Get().AddWalk("ov", "s1", "Why?")
	question.Markdown, question.More = "Because.", []review.Turn{{Question: "And?", Markdown: "Also."}}
	thread := app.rev.Get().AddThread(review.Anchor{Kind: review.AnchorFile, File: "cache/cache.go"})
	app.comment(thread, "Why?")
	tt := ui.NewTester(app.view, 1300, 800)
	for _, to := range []page{overview, {kind: kindAll}, {kindFile, "cache/cache.go"}, {kindGroup, "Cache"}, {kindWalk, deeper.ID}, {kindWalk, question.ID}, {kind: kindThreads}, {kind: kindFeedback}} {
		app.goTo(to)
		tt.Frame()
	}
	app.showLog("")
	for _, open := range []func(){
		func() { app.openThread(thread.ID) },
		func() { app.openQuestion(question.ID) },
		func() { app.askAbout("ov", "s1") },
	} {
		open()
		tt.Frame()
	}
	for _, open := range []*ui.Signal[bool]{app.projectsOpen, app.branchesOpen, app.compareForm.open, app.palette.Open, app.shortcutsOpen} {
		open.Set(true)
		tt.Frame()
		open.Set(false)
		tt.Frame()
	}
	app.openSettings()
	settings := ui.NewTester(app.settingsView, settingsWidth, settingsMaxHeight)
	for tab := range settingsTabs {
		app.settings.tab.Set(tab)
		settings.Frame()
	}
	wantSignalsFollowed(t, tt)
	wantSignalsFollowed(t, settings)
}

func wantSignalsFollowed(t *testing.T, view *ui.Tester) {
	t.Helper()
	for problem, places := range map[string][]string{"reads once": view.Untracked(), "watches nothing": view.StaticEffects(), "writes while made": view.OwnedWrites(), "changes a store it read": view.StoreWrites()} {
		for _, place := range places {
			if strings.Contains(place, "internal/app/") {
				t.Errorf("%s: %s", problem, place)
			}
		}
	}
}
