package app

import (
	"errors"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/review"
	"github.com/psd-coder/agentdiff/internal/store"
)

const sessionsAnswer = "```json\n" + `{"summary": "s", "steps": [{"title": "A", "text": "a"}, {"title": "B", "text": "b"}], "groups": []}` + "\n```"

// useAgent makes the next runs go to provider, in a new session id.
func useAgent(app *app, fake *fakeAgent, provider agent.Provider, id string) {
	app.cfg.Update(func(cfg *store.Config) { cfg.SetAgent(agent.Config{Provider: provider}) })
	fake.answer(id, sessionsAnswer)
}

func sessionsApp(t *testing.T) (*app, *fakeAgent) {
	t.Helper()
	app := newTestApp(t)
	app.cfg.Update(func(cfg *store.Config) { cfg.DeeperAhead = false })
	app.queue = make(chan func(), 256)
	return app, newFakeAgent(t, app)
}

// idle waits until no run of the review is left.
func idle(t *testing.T, app *app, what string) {
	t.Helper()
	pump(t, app, what, func() bool {
		for _, r := range app.logsOf(app.rev.Get()) {
			if r.running {
				return false
			}
		}
		return true
	})
}

// lastResumed is the session the latest run resumed or forked, empty for a
// new session.
func lastResumed(app *app) string { return app.logsOf(app.rev.Get())[0].info.Resumed }

// goDeeper starts the walkthrough of a step as Go deeper does.
func goDeeper(app *app, parent string, step int) {
	app.runWalk(app.rev.Get(), addWalk(app.rev.Get(), parent, step, ""))
}

func withRootOverview(app *app) {
	app.rev.Get().Overview = &review.Overview{ID: "ov", Agent: agent.Claude, Sessions: review.Sessions{agent.Claude: "root"}, Generated: time.Now(), Walk: &review.Walkthrough{
		Summary: "s", Steps: []review.Step{{ID: "s1", Title: "A", Text: "a"}},
	}}
}

// TestSessionsPerProvider runs an item with claude, then codex, then claude
// again. The codex run starts a new session, and the second claude run
// continues the first claude session.
func TestSessionsPerProvider(t *testing.T) {
	t.Run("overview", func(t *testing.T) {
		app, fake := sessionsApp(t)
		useAgent(app, fake, agent.Claude, "c1")
		app.generateOverview()
		idle(t, app, "the claude overview")
		useAgent(app, fake, agent.Codex, "x1")
		app.generateOverview()
		idle(t, app, "the codex overview")
		if got := lastResumed(app); got != "" {
			t.Errorf("codex overview resumed %q", got)
		}
		useAgent(app, fake, agent.Claude, "c2")
		goDeeper(app, "", 0)
		idle(t, app, "the deeper walkthrough")
		if got := lastResumed(app); got != "c1" {
			t.Errorf("claude walkthrough of the overview forked %q, want c1", got)
		}
	})

	t.Run("deeper walk", func(t *testing.T) {
		app, fake := sessionsApp(t)
		withRootOverview(app)
		useAgent(app, fake, agent.Claude, "c1")
		goDeeper(app, "", 0)
		idle(t, app, "the first walkthrough")
		parent := app.rev.Get().Walks[0]
		useAgent(app, fake, agent.Codex, "x1")
		goDeeper(app, parent.ID, 0)
		idle(t, app, "the codex walkthrough")
		if got := lastResumed(app); got != "" {
			t.Errorf("codex walkthrough forked %q", got)
		}
		useAgent(app, fake, agent.Claude, "c2")
		goDeeper(app, parent.ID, 1)
		idle(t, app, "the claude walkthrough")
		if got := lastResumed(app); got != "c1" {
			t.Errorf("claude walkthrough forked %q, want c1", got)
		}
	})

	t.Run("follow-up question", func(t *testing.T) {
		app, fake := sessionsApp(t)
		useAgent(app, fake, agent.Claude, "c1")
		app.askQuestion(parentOf(app.rev.Get(), ""), stepAt(app.rev.Get(), "", -1), "Why?")
		idle(t, app, "the question")
		walk := app.rev.Get().Walks[0]
		useAgent(app, fake, agent.Codex, "x1")
		app.askMore(app.rev.Get(), walk, "And codex?")
		idle(t, app, "the codex follow-up")
		if got := lastResumed(app); got != "" {
			t.Errorf("codex follow-up resumed %q", got)
		}
		if walk.Agent != agent.Claude {
			t.Errorf("written by %q after a codex follow-up, want claude, which wrote the first answer", walk.Agent)
		}
		useAgent(app, fake, agent.Claude, "c2")
		app.askMore(app.rev.Get(), walk, "And claude?")
		idle(t, app, "the claude follow-up")
		if got := lastResumed(app); got != "c1" {
			t.Errorf("claude follow-up resumed %q, want c1", got)
		}
		useAgent(app, fake, agent.Codex, "x2")
		app.askMore(app.rev.Get(), walk, "And codex again?")
		idle(t, app, "the second codex follow-up")
		if got := lastResumed(app); got != "x1" {
			t.Errorf("second codex follow-up resumed %q, want x1", got)
		}
	})

	t.Run("thread", func(t *testing.T) {
		app, fake := sessionsApp(t)
		withRootOverview(app)
		th := app.rev.Get().AddThread(review.Anchor{Kind: review.AnchorGeneral})
		useAgent(app, fake, agent.Claude, "c1")
		app.ask(app.rev.Get(), th, "Why?")
		idle(t, app, "the first answer")
		if got := lastResumed(app); got != "root" {
			t.Errorf("first question forked %q, want the overview session", got)
		}
		useAgent(app, fake, agent.Codex, "x1")
		app.ask(app.rev.Get(), th, "And codex?")
		idle(t, app, "the codex answer")
		if got := lastResumed(app); got != "" {
			t.Errorf("codex question resumed %q", got)
		}
		useAgent(app, fake, agent.Claude, "c2")
		app.ask(app.rev.Get(), th, "And claude?")
		idle(t, app, "the claude answer")
		if got := lastResumed(app); got != "c1" {
			t.Errorf("claude question resumed %q, want c1", got)
		}
	})
}

// TestFailedStartKeepsSessions runs codex that cannot start after a
// claude run. The failed run stores no session, so the next codex run
// starts a new session, and the overview keeps its claude label.
func TestFailedStartKeepsSessions(t *testing.T) {
	app, fake := sessionsApp(t)
	useAgent(app, fake, agent.Claude, "c1")
	app.generateOverview()
	th := app.rev.Get().AddThread(review.Anchor{Kind: review.AnchorGeneral})
	app.ask(app.rev.Get(), th, "Why?")
	app.askQuestion(parentOf(app.rev.Get(), ""), stepAt(app.rev.Get(), "", -1), "What?")
	idle(t, app, "the claude runs")
	walk := app.rev.Get().Walks[0]

	app.cfg.Update(func(cfg *store.Config) { cfg.SetAgent(agent.Config{Provider: agent.Codex}) })
	fake.fail(errors.New("codex: executable file not found in $PATH"))
	app.generateOverview()
	app.ask(app.rev.Get(), th, "And codex?")
	app.askMore(app.rev.Get(), walk, "And codex?")
	idle(t, app, "the failed codex runs")
	ov := app.rev.Get().Overview
	if ov.Err == "" || ov.Sessions[agent.Codex] != "" || th.Sessions[agent.Codex] != "" || walk.Sessions[agent.Codex] != "" {
		t.Fatalf("after the failed runs: overview %+v, thread %v, walk %v", ov.Sessions, th.Sessions, walk.Sessions)
	}
	if ov.Walk == nil || ov.Walk.Summary != "s" {
		t.Errorf("the failed overview lost its walkthrough: %+v", ov.Walk)
	}
	if ov.Agent != agent.Claude || walk.Agent != agent.Claude {
		t.Errorf("written by: overview %q, walk %q, want claude", ov.Agent, walk.Agent)
	}
	tt := ui.NewTester(app.view, 1300, 900)
	tt.Frame()
	if label := "By Claude Code, " + ov.Generated.Format("Jan 2 15:04"); !tt.HasText(label) {
		t.Errorf("overview lacks %q", label)
	}

	useAgent(app, fake, agent.Codex, "x1")
	app.ask(app.rev.Get(), th, "And now?")
	idle(t, app, "the codex answer")
	if got := lastResumed(app); got != "" {
		t.Errorf("codex question resumed %q", got)
	}
	app.askMore(app.rev.Get(), walk, "And now?")
	idle(t, app, "the codex follow-up")
	if got := lastResumed(app); got != "" {
		t.Errorf("codex follow-up resumed %q", got)
	}
}
