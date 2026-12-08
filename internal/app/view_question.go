package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

// askTarget is what a new question in the side panel is about: a step of
// parent, or parent as a whole for an empty stepID.
type askTarget struct {
	parent string
	stepID string
}

func (app *app) openQuestion(id string) {
	app.closeEmptyThread("")
	app.panel.Set(panelQuestion(id))
}

// askAbout opens the side panel for a new question about a step.
func (app *app) askAbout(parent, stepID string) {
	app.closeEmptyThread("")
	app.panel.Set(panelAsk{parent, stepID})
}

// closeQuestion closes the side panel while it shows a question or asks
// one.
func (app *app) closeQuestion() {
	switch app.panel.Get().(type) {
	case panelQuestion, panelAsk:
		app.panel.Set(nil)
	}
}

// closeGoneQuestion closes the side panel when the walk or the step it
// asks about, or the question it shows, was deleted.
func (app *app) closeGoneQuestion() {
	if target := app.asking(); target != nil && app.askGone(*target) || app.questionID() != "" && app.rev.Get().Walk(app.questionID()) == nil {
		app.closeQuestion()
	}
}

// askGone reports whether the parent of a new question, or its step, is
// no longer in the review.
func (app *app) askGone(target askTarget) bool {
	if app.rev.Get().Walk(target.parent) == nil && app.rev.Get().OverviewOf(target.parent) == nil {
		return true
	}
	_, ok := app.rev.Get().FindStep(target.parent, target.stepID)
	return target.stepID != "" && !ok
}

// questionDraftKey names the unsent text of a question in drafts: a
// follow-up in the conversation of walk, or a new question about target
// in the review the window shows when walk is nil.
func (app *app) questionDraftKey(walk *review.Walk, target askTarget) string {
	if walk != nil {
		return "question:" + walk.ID
	}
	return fmt.Sprintf("ask:%s\x00%s:%s:%s", app.rev.Peek().Repo, app.rev.Peek().Scope.Key(), target.parent, target.stepID)
}

func (app *app) questionOpen() bool {
	id := app.questionID()
	return app.asking() != nil || (id != "" && app.rev.Get().Walk(id) != nil)
}

// targetLabel names what a question is about. A question on an earlier
// version of the overview names the version first.
func (app *app) targetLabel(parent, stepID string) string {
	label := "the whole change set"
	if step, ok := app.rev.Get().FindStep(parent, stepID); ok {
		label = step.Title
	} else if walk := app.rev.Get().Walk(parent); walk != nil {
		label = app.rev.Get().WalkTitle(walk)
	}
	version := parent
	if app.rev.Get().Walk(parent) != nil {
		version = app.rev.Get().VersionOf(parent)
	}
	if ov := app.rev.Get().OverviewOf(version); ov != nil && ov != app.rev.Get().Overview {
		return fmt.Sprintf("Overview v%d › %s", ov.Version, label)
	}
	return label
}

// questionPanel shows the conversation of the question walk id about
// target, or asks a new question for "".
func (app *app) questionPanel(id string, target askTarget) {
	title := live(app, func() string {
		if walk := app.rev.Get().Walk(id); walk != nil {
			return app.rev.Get().WalkTitle(walk)
		}
		return "New question"
	})
	panelFrame().Children(func() {
		panelBar().Children(func() {
			ui.Text(title).Style(style.FontWeight(style.Bold), style.SingleLine(true), style.Shrink(1), style.Grow(1)).Tooltip(title)
			if id != "" {
				app.cmdButton("question-log", id, "Log")
				app.cmdButton("question-page", id, "Open as page")
			}
			app.cmdButton("close-question", "", "Close")
		})
		caption(live(app, func() string { return "About: " + app.targetLabel(target.parent, target.stepID) })).
			Style(style.SingleLine(true), style.Padding(space(1.5), space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0))
		ui.ScrollView().TrackScroll(app.scrollOf("question:"+id)).Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Gap(space(3.5)), style.Padding(space(3))).Children(func() {
				if id == "" {
					app.earlierQuestions(target)
					return
				}
				ui.For(live(app, func() []turnItem { return app.turnItems(id) }), func(item turnItem) int { return item.index }, func(item turnItem) {
					if item.index > 0 {
						ui.Divider()
					}
					ui.Column().Style(style.Gap(space(2))).Children(func() {
						bubble(item.turn.Question)
						if item.pending {
							activityLine(app.activityOf(id))
							return
						}
						app.answerView(item.turn)
					})
				})
			})
		})
		app.questionComposer(id, target)
		if id != "" {
			panelFooter().Children(func() {
				smallCaption(live(app, func() string {
					walk := app.rev.Get().Walk(id)
					return writtenBy(walk.Agent, walk.Model, walk.Generated)
				})).Style(style.Grow(1))
				app.cmdButton("delete-question", id, "Delete")
			})
		}
	})
}

// turnItem is a question of a conversation with its answer, which the
// agent writes while pending.
type turnItem struct {
	index   int
	turn    review.Turn
	pending bool
}

func (app *app) turnItems(id string) []turnItem {
	walk := app.rev.Get().Walk(id)
	turns := walk.Turns()
	running := app.runner.run(app.rev.Get(), id) != nil
	items := make([]turnItem, len(turns))
	for i, turn := range turns {
		items[i] = turnItem{i, turn, running && i == len(turns)-1}
	}
	return items
}

// earlierQuestions lists the questions asked before about the same
// thing, for a new question.
func (app *app) earlierQuestions(target askTarget) {
	read := func() []string {
		var ids []string
		for _, w := range app.rev.Get().WalksOn(target.parent, target.stepID) {
			if w.Question != "" {
				ids = append(ids, w.ID)
			}
		}
		return ids
	}
	part(app, read, func(ids []string) {
		if len(ids) == 0 {
			ui.Text("Ask the review agent anything about this. The answer is a short walkthrough with the code that shows it, and you can ask follow-up questions in the same conversation.").Style(style.TextColor(style.Palette.TextMuted))
			return
		}
		smallLabel("Asked before")
		for _, id := range ids {
			app.walkRow(id)
		}
	})
}

func (app *app) answerView(turn review.Turn) {
	switch {
	case turn.Content != nil:
		app.compactWalk(turn.Content)
	case turn.Markdown != "":
		app.markdown(turn.Markdown)
	}
	if turn.Err != "" {
		errorText(turn.Err)
	}
}

// compactWalk shows a walkthrough in a narrow place: its steps and its
// sections without the buttons that lead deeper.
func (app *app) compactWalk(walkthrough *review.Walkthrough) {
	if walkthrough.Summary != "" {
		ui.Text(walkthrough.Summary).Selectable()
	}
	for i, s := range walkthrough.Steps {
		app.compactStep(fmt.Sprintf("%d. %s", i+1, s.Title), s)
	}
	for _, sec := range walkthrough.Sections {
		if sec.Title != "" {
			leadText(sec.Title).Style(style.FontWeight(style.Bold))
		}
		for _, it := range sec.Items {
			app.compactStep(it.Title, it)
		}
	}
}

func (app *app) compactStep(title string, step review.Step) {
	ui.Column().Style(style.Gap(space(1.5))).Children(func() {
		if title != "" {
			ui.Text(title).Style(style.FontWeight(style.Bold))
		}
		if step.Text != "" {
			app.markdown(step.Text)
		}
		for _, r := range step.Refs {
			app.refView(r, nil)
		}
	})
}

// questionComposer asks a follow-up in the conversation of the walk id, or
// a new question about target for an empty id.
func (app *app) questionComposer(id string, target askTarget) {
	placeholder := "Follow-up question"
	if id == "" {
		placeholder = "What do you want to know?"
	}
	busy := func() bool { return id != "" && app.busy(id) }
	send := func(text string) bool {
		switch {
		case busy():
			return false
		case id == "":
			app.askQuestion(target.parent, target.stepID, text)
		default:
			app.askMore(app.rev.Get(), app.rev.Get().Walk(id), text)
		}
		return true
	}
	app.composer(app.questionDraftKey(app.rev.Peek().Walk(id), target), placeholder, send, func(draft *ui.Signal[string], submit func()) {
		if id != "" {
			app.cmdButton("stop-walk", id, "Stop")
		}
		ui.PrimaryButton("Ask").Disabled(live(app, func() bool { return strings.TrimSpace(draft.Get()) == "" || busy() })).
			Tooltip("Ask (" + app.platform.keyLabel("CmdOrCtrl+Enter") + ")").OnClick(submit)
	})
}

// questionItem is a question in the list of all questions.
type questionItem struct {
	id, about, question, meta string
}

func (app *app) questionItems() []questionItem {
	var items []questionItem
	for _, w := range app.rev.Get().Walks {
		if w.Question == "" {
			continue
		}
		meta := stamp(w.Generated)
		if len(w.More) > 0 {
			meta += fmt.Sprintf(", %d follow-ups", len(w.More))
		}
		items = append(items, questionItem{w.ID, "About: " + app.targetLabel(w.Parent, w.StepID), w.Question, meta})
	}
	return items
}

// questionsList lists every question of the review, for the Comments
// page.
func (app *app) questionsList() {
	part(app, app.questionItems, func(items []questionItem) {
		for _, item := range items {
			linkCard().OnClick(app.do(func() { app.openQuestion(item.id) })).Children(func() {
				ui.Text(item.about).Style(style.FontSize(fontSmall), style.TextColor(style.Palette.Accent), style.SingleLine(true))
				ui.Text(item.question).Style(style.MaxLines(2))
				smallCaption(item.meta)
			})
		}
		if len(items) == 0 {
			ui.Text("No questions yet. Use Ask about this step, or the question box under a walkthrough.").Style(style.TextColor(style.Palette.TextMuted))
		}
	})
}
