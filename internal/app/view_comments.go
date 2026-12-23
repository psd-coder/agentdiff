package app

import (
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

// The ids of the rows of the Comments tab, before the ID of their target.
const (
	threadRowID   = "thread:"
	questionRowID = "question:"
)

type commentKind uint8

const (
	commentHeading commentKind = iota
	commentThread
	commentQuestion
)

// commentRow is a row of the sidebar of the Comments tab. about is the
// second line of a thread or a question: the place it is about.
type commentRow struct {
	kind              commentKind
	id, target        string
	title, tip, about string
	resolved          bool
}

// commentRows lists the comments to handle, the questions and the resolved
// comments, each under its heading.
func (app *app) commentRows() []commentRow {
	var open, asked, resolved []commentRow
	for _, thread := range app.rev.Get().Threads {
		if len(thread.Messages) == 0 {
			continue
		}
		text := firstMessage(thread)
		row := commentRow{kind: commentThread, id: threadRowID + thread.ID, target: thread.ID, title: excerpt(text, 80), tip: excerpt(text, 300), about: thread.Anchor.Label(), resolved: thread.Resolved}
		if thread.Excluded {
			row.about += ", not in feedback"
		}
		if thread.Resolved {
			resolved = append(resolved, row)
		} else {
			open = append(open, row)
		}
	}
	for _, walk := range app.rev.Get().Walks {
		if walk.Question != "" {
			asked = append(asked, commentRow{kind: commentQuestion, id: questionRowID + walk.ID, target: walk.ID, title: excerpt(walk.Question, 80), tip: walk.Question, about: app.targetLabel(walk.Parent, walk.StepID)})
		}
	}
	var rows []commentRow
	for _, part := range []struct {
		title string
		rows  []commentRow
	}{{"Open", open}, {"Questions", asked}, {"Resolved", resolved}} {
		if len(part.rows) > 0 {
			rows = append(append(rows, commentRow{id: part.title, title: part.title}), part.rows...)
		}
	}
	return rows
}

// commentNav is the sidebar of the Comments tab: the feedback made from the
// comments, then every comment and question.
func (app *app) commentNav() {
	app.navSidebar(func(end rowMarks) {
		feedback := tabComments.home().page.String()
		ui.SidebarItem(feedback, sendIcon, "Feedback").Children(func() {
			end(feedback, func() { countBadge(app.feedbackCount) })
		})
		ui.For(app.commentRows, func(row commentRow) string { return row.id }, func(row commentRow) { app.commentRowView(row, end) })
		ui.Show(func() bool { return len(app.commentRows()) == 0 }, func() {
			caption("No comments yet. Click + next to a line in a diff, select line numbers, or use Discuss on the overview. The questions you ask the agent show here too.").Style(style.Padding(space(2)))
		})
	}).Style(style.Grow(1), style.Shrink(1), style.MinHeight(0)).Label("Comments")
}

func (app *app) commentRowView(row commentRow, end rowMarks) {
	if row.kind == commentHeading {
		sidebarHeading(row.title, nil)
		return
	}
	item := twoLineItem(ui.SidebarItem(row.id, nil, row.title)).Tooltip(row.tip).
		OnClick(func() { app.openRow(row.id) })
	if row.resolved {
		item.Style(style.When(func() bool { return app.chosenRow() != row.id }, style.TextColor(style.Palette.TextMuted)))
	}
	if row.kind == commentThread {
		item.ContextMenu(func(m *ui.Menu) {
			app.cmdMenu(m, row.target, "resolve-thread", "reopen-thread", "include-thread", "exclude-thread",
				"", "stop-thread", "thread-log", "", "delete-thread")
		})
	}
	item.Children(func() {
		end(row.id, func() { app.targetMark(row.target) })
		secondLine(row.about)
	})
}

// openComment opens the thread or the question of a row of the Comments
// tab. It reports false for a row that has none.
func (app *app) openComment(id string) bool {
	if question, ok := strings.CutPrefix(id, questionRowID); ok {
		app.openQuestion(question)
		return true
	}
	threadID, ok := strings.CutPrefix(id, threadRowID)
	if !ok {
		return false
	}
	app.openThread(threadID)
	anchor := app.rev.Get().Thread(threadID).Anchor
	diff := app.loaded.Get().diffs[anchor.File]
	if diff == nil {
		return true
	}
	app.goTo(page{kindFile, anchor.File})
	if state := diff.state(); state != nil && anchor.Kind == review.AnchorLines {
		app.reveal.Set(&reveal{file: anchor.File, hunk: nearestHunk(state.Hunks(), review.Ref{Side: anchor.Side, Start: anchor.Start, End: anchor.End})})
	}
	return true
}

// chosenRow is the id of the row the sidebar shows chosen. In the Comments
// tab it is the thread or the question in the side panel.
func (app *app) chosenRow() string {
	here := app.nav.Get()
	if here.tab == tabComments {
		if id := app.threadID(); id != "" {
			return threadRowID + id
		}
		if id := app.questionID(); id != "" {
			return questionRowID + id
		}
	}
	return here.row()
}
