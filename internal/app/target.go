package app

import (
	"slices"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

// targetStatus is where a run target of a review stands: its run, or how
// its latest answer ended.
type targetStatus uint8

const (
	targetIdle targetStatus = iota
	targetQueued
	targetRunning
	targetAnswered
	targetFailed
	targetStopped
)

// targetState is what the views show for a run target. unseen marks a
// run that ended while the target was not on screen, until the user
// opens it.
type targetState struct {
	status targetStatus
	unseen bool
}

// busy reports whether a run writes into the target or waits in the
// queue to.
func (state targetState) busy() bool {
	return state.status == targetQueued || state.status == targetRunning
}

// targets tells the state of every run target from the runner and the
// saved outcome, and keeps the targets with an unseen result.
type targets struct {
	runner *runner
	unseen *ui.Set[runKey]
}

// newTargets follows the runs of r: a run the user started that ends
// while onScreen is false for its target marks the target unseen. A write-ahead
// walk and a run the user stopped do not.
func newTargets(agentRunner *runner, onScreen func(*review.Review, string) bool) *targets {
	targetSet := &targets{runner: agentRunner, unseen: ui.NewSet[runKey]()}
	agentRunner.onEnd = func(key runKey, ahead bool) {
		if ahead || onScreen(key.rev, key.target) || key.rev.Outcome(key.target) == review.OutcomeStopped {
			return
		}
		targetSet.unseen.Add(key)
	}
	return targetSet
}

// state is the state of target of rev. A run beats the saved outcome.
func (targetSet *targets) state(rev *review.Review, target string) targetState {
	state := targetState{unseen: targetSet.unseen.Has(runKey{rev, target})}
	switch {
	case targetSet.runner.run(rev, target) != nil:
		state.status = targetRunning
	case targetSet.runner.queued(rev, target):
		state.status = targetQueued
	default:
		switch rev.Outcome(target) {
		case review.OutcomeAnswered:
			state.status = targetAnswered
		case review.OutcomeFailed:
			state.status = targetFailed
		case review.OutcomeStopped:
			state.status = targetStopped
		case review.OutcomeNone:
		}
	}
	return state
}

// unseenIn reports whether rev has a target with an unseen result.
func (targetSet *targets) unseenIn(rev *review.Review) bool {
	return slices.ContainsFunc(targetSet.unseen.Keys(), func(key runKey) bool { return key.rev == rev && key.exists() })
}

// count is the number of targets with an unseen result, in every review.
func (targetSet *targets) count() int {
	total := 0
	for _, key := range targetSet.unseen.Keys() {
		if key.exists() {
			total++
		}
	}
	return total
}

// seen clears the unseen mark of target of rev.
func (targetSet *targets) seen(rev *review.Review, target string) {
	targetSet.unseen.Delete(runKey{rev, target})
}

// forget drops the unseen marks of rev.
func (targetSet *targets) forget(rev *review.Review) {
	for _, key := range targetSet.unseen.PeekKeys() {
		if key.rev == rev {
			targetSet.unseen.Delete(key)
		}
	}
}

// onScreen reports whether the user sees target of rev: the overview of the
// review on screen, the walk on the page or in the side panel, or the
// thread in the side panel, while AgentDiff is the active app.
func (app *app) onScreen(rev *review.Review, target string) bool {
	if rev != app.rev.Get() || app.inactive.Get() {
		return false
	}
	return target == review.TargetOverview || app.page() == (page{kindWalk, target}) ||
		app.questionID() == target || app.threadID() == target
}

// shownTargets are the targets on screen.
type shownTargets struct {
	rev                    *review.Review
	walk, question, thread string
}

// shownTargets are none while another app is in front.
func (app *app) shownTargets() shownTargets {
	if app.inactive.Get() {
		return shownTargets{}
	}
	shown := shownTargets{rev: app.rev.Get(), question: app.questionID(), thread: app.threadID()}
	if app.page().kind == kindWalk {
		shown.walk = app.page().key
	}
	return shown
}

// markSeen clears the unseen marks of the targets shown.
func (app *app) markSeen(shown, _ shownTargets) {
	if shown.rev == nil {
		return
	}
	for _, target := range []string{review.TargetOverview, shown.walk, shown.question, shown.thread} {
		app.targets.seen(shown.rev, target)
	}
}
