package app

import (
	"context"
	"slices"
	"time"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/review"
	"github.com/psd-coder/agentdiff/internal/store"
)

// runKey names an agent run: the review it writes into, and its target,
// see review.Exchange.Target.
type runKey struct {
	rev    *review.Review
	target string
}

// exists reports whether the review still has the target.
func (key runKey) exists() bool {
	_, ok := key.rev.Resolve(key.target)
	return ok
}

// agentRun is an answer the agent writes for the overview, a walk or a
// thread. text and activity are what it streamed so far.
type agentRun struct {
	text     *ui.Signal[string]
	activity *ui.Signal[string]
	started  time.Time
	ex       *review.Exchange
	// ahead marks a walk the app writes ahead of the reviewer. Only
	// these runs count toward maxAhead.
	ahead  bool
	cancel context.CancelFunc
	ended  func(answered bool)
}

// maxAhead is how many walkthroughs the app writes at once ahead of the
// reviewer, over all reviews.
const maxAhead = 3

// streamFunc starts the agent for req and hands its events to onEvent on
// the main thread.
type streamFunc func(ctx context.Context, cfg agent.Config, req agent.Request, rev *review.Review, info store.RunInfo, onEvent func(agent.Event))

// buildFunc builds a write-ahead run when it leaves the queue, from the
// review as it is then. ok is false when there is nothing to write any
// more.
type buildFunc func() (ex *review.Exchange, title string, ok bool)

// runner holds every agent run and the write-ahead walks that wait for a
// free slot. A run belongs to the review it was started for, so switching
// scopes leaves it running. At most one run writes into a target of a
// review, and a run writes its events into its exchange until it ends.
//
// A run ends once: the runner forgets it, writes the result into the
// exchange, saves the review, calls onEnd and the run's ended and starts
// the queued walks that now have a slot. A run that a new run of the same
// target replaces, or that release drops, ends without a write, onEnd and
// ended, and its later events change nothing.
//
// All methods and the events run on the main thread, so the runner has
// no locks. ended may call the runner again.
type runner struct {
	stream streamFunc
	save   func(*review.Review)
	// onEnd runs after every run that ends with a write, nil for none.
	// ahead marks a write-ahead walk.
	onEnd func(key runKey, ahead bool)
	runs  *ui.Store[map[runKey]*agentRun]
	// waiting is oldest first.
	waiting *ui.Store[[]waitingRun]
}

type waitingRun struct {
	key   runKey
	build buildFunc
}

func newRunner(stream streamFunc, save func(*review.Review)) *runner {
	return &runner{stream: stream, save: save, runs: ui.NewStore(map[runKey]*agentRun{}), waiting: ui.NewStore([]waitingRun{})}
}

// run is the run that writes into rev for target, nil when there is none.
func (runner *runner) run(rev *review.Review, target string) *agentRun {
	return runner.runs.Get()[runKey{rev, target}]
}

// busy reports whether a run writes into rev for target, or waits in the
// queue to.
func (runner *runner) busy(rev *review.Review, target string) bool {
	return runner.run(rev, target) != nil || runner.queued(rev, target)
}

// queued reports whether a write-ahead run waits for its slot.
func (runner *runner) queued(rev *review.Review, target string) bool {
	return slices.ContainsFunc(runner.waiting.Get(), func(q waitingRun) bool { return q.key == runKey{rev, target} })
}

// reviewBusy reports whether an agent run writes into rev or waits to.
func (runner *runner) reviewBusy(rev *review.Review) bool {
	for key := range runner.runs.Get() {
		if key.rev == rev {
			return true
		}
	}
	return slices.ContainsFunc(runner.waiting.Get(), func(q waitingRun) bool { return q.key.rev == rev })
}

// aheadTargets returns the write-ahead targets of rev: the running ones,
// then the queued ones in queue order.
func (runner *runner) aheadTargets(rev *review.Review) []string {
	var targets []string
	for key, run := range runner.runs.Get() {
		if key.rev == rev && run.ahead {
			targets = append(targets, key.target)
		}
	}
	slices.Sort(targets)
	for _, q := range runner.waiting.Get() {
		if q.key.rev == rev {
			targets = append(targets, q.key.target)
		}
	}
	return targets
}

// start asks the agent for ex at once, in place of a run or a queued
// walk of the same target. title and note go to the run log. ended runs
// after the run wrote its result, nil for none.
func (runner *runner) start(ex *review.Exchange, title, note string, ended func(answered bool)) {
	runner.launch(&agentRun{ex: ex, ended: ended}, title, note)
}

// ahead puts a write-ahead run for target at the end of the queue. build
// makes it when a slot is free. A run that build declines takes no slot.
func (runner *runner) ahead(rev *review.Review, target string, build buildFunc) {
	runner.waiting.Set(append(slices.Clone(runner.waiting.Get()), waitingRun{runKey{rev, target}, build}))
	runner.startWaiting()
}

func (runner *runner) startWaiting() {
	for len(runner.waiting.Get()) > 0 && runner.aheadCount() < maxAhead {
		waiting := runner.waiting.Get()
		runner.waiting.Set(waiting[1:])
		runner.launchAhead(waiting[0])
	}
}

// startNow starts the queued walk of rev for target at once, past the
// limit of slots.
func (runner *runner) startNow(rev *review.Review, target string) {
	waiting := runner.waiting.Get()
	index := slices.IndexFunc(waiting, func(q waitingRun) bool { return q.key == runKey{rev, target} })
	if index < 0 {
		return
	}
	next := waiting[index]
	runner.unqueue(rev, []string{target})
	runner.launchAhead(next)
}

func (runner *runner) launchAhead(waitingRun waitingRun) {
	if ex, title, ok := waitingRun.build(); ok {
		runner.launch(&agentRun{ex: ex, ahead: true}, title, "")
	}
}

func (runner *runner) aheadCount() int {
	count := 0
	for _, run := range runner.runs.Get() {
		if run.ahead {
			count++
		}
	}
	return count
}

func (runner *runner) launch(run *agentRun, title, note string) {
	rev, cfg, target := run.ex.Review(), run.ex.Config(), run.ex.Target()
	key := runKey{rev, target}
	runner.unqueue(rev, []string{target})
	old := runner.runs.Get()[key]
	if old != nil {
		old.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	run.cancel = cancel
	run.started = time.Now()
	activity := "Starting " + cfg.Provider.Name() + "…"
	if run.ex.Kind() == review.KindThread {
		activity = "Thinking…"
	}
	run.text, run.activity = ui.NewSignal(""), ui.NewSignal(activity)
	runner.runs.Update(func(runs *map[runKey]*agentRun) { (*runs)[key] = run })
	runner.save(rev)
	info := store.RunInfo{
		ID: store.NewRunID(run.started), Target: target, Title: title, Note: note,
		Agent: cfg.Provider, Model: cfg.Model, Effort: cfg.Effort, Started: run.started,
	}
	runner.stream(ctx, cfg, run.ex.Request, rev, info, func(ev agent.Event) {
		if runner.runs.Get()[key] != run {
			return
		}
		switch ev.Kind {
		case agent.EventSession:
			run.ex.Started(ev.SessionID)
		case agent.EventText:
			run.text.Set(run.text.Get() + ev.Text)
			activity := ""
			if run.ex.Kind() == review.KindWalk {
				activity = "Writing the walkthrough…"
			}
			run.activity.Set(activity)
		case agent.EventActivity:
			run.activity.Set(ev.Text)
		case agent.EventDone:
			runner.end(key, run, true, func(at time.Time) { run.ex.Answered(answer(ev.Text, run.text.Get()), at) })
		case agent.EventError:
			runner.end(key, run, false, func(at time.Time) { run.ex.Failed(ev.Err.Error(), at) })
		}
	})
	// A user's run in place of a write-ahead walk frees its slot.
	if old != nil && old.ahead {
		runner.startWaiting()
	}
}

// stop ends the runs of rev for targets at once with "Stopped". A target
// that waits in the queue leaves it without a trace. All of them leave
// the queue first, so that a stop does not start a waiting one among them.
func (runner *runner) stop(rev *review.Review, targets ...string) {
	runner.unqueue(rev, targets)
	for _, target := range targets {
		key := runKey{rev, target}
		if run := runner.runs.Get()[key]; run != nil {
			runner.end(key, run, false, run.ex.Stopped)
		}
	}
}

func (runner *runner) unqueue(rev *review.Review, targets []string) {
	runner.waiting.Set(slices.DeleteFunc(slices.Clone(runner.waiting.Get()), func(q waitingRun) bool {
		return q.key.rev == rev && slices.Contains(targets, q.key.target)
	}))
}

// release stops every run of rev and the walks queued for it without
// writing into rev. Queued walks of other reviews take the free slots.
func (runner *runner) release(rev *review.Review) {
	runner.runs.Update(func(runs *map[runKey]*agentRun) {
		for key, run := range *runs {
			if key.rev == rev {
				run.cancel()
				delete(*runs, key)
			}
		}
	})
	runner.waiting.Set(slices.DeleteFunc(slices.Clone(runner.waiting.Get()), func(q waitingRun) bool { return q.key.rev == rev }))
	runner.startWaiting()
}

// end forgets the run before anything else, so that ended, which may
// start runs, finds its slot free.
func (runner *runner) end(key runKey, run *agentRun, answered bool, write func(time.Time)) {
	runner.runs.Update(func(runs *map[runKey]*agentRun) { delete(*runs, key) })
	run.cancel()
	write(time.Now())
	runner.save(key.rev)
	if runner.onEnd != nil {
		runner.onEnd(key, run.ahead)
	}
	if run.ended != nil {
		run.ended(answered)
	}
	if run.ahead {
		runner.startWaiting()
	}
}
