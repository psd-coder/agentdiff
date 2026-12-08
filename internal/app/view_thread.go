package app

import (
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/psd-coder/agentdiff/internal/review"
)

func (app *app) threadPanel(thread *review.Thread) {
	id, anchor := thread.ID, thread.Anchor
	panelFrame().Children(func() {
		panelBar().Children(func() {
			target, linked := overview, true
			switch {
			case anchor.File != "":
				target = page{kindFile, anchor.File}
			case anchor.Kind != review.AnchorSection:
				linked = false
			}
			if linked {
				textLink(anchor.Label(), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text)).Style(style.Grow(1), style.Justify(style.Start)).Tooltip("Go to it").
					OnClick(app.do(func() { app.goTo(target) }))
			} else {
				ui.Text(anchor.Label()).Style(style.FontWeight(style.Bold), style.SingleLine(true), style.Shrink(1), style.Grow(1))
			}
			app.cmdButton("thread-log", id, "Log")
			app.cmdButton("close-thread", id, "Close")
		})
		if anchor.Quote != "" && anchor.Kind == review.AnchorLines {
			codeText(strings.TrimRight(anchor.Quote, "\n")).Style(style.MaxLines(8), style.Padding(space(2), space(3)), style.Background(style.Palette.Surface), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Selectable()
		}
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Gap(space(3)), style.Padding(space(3))).Children(func() {
				entries := live(app, func() []threadEntry { return app.threadEntries(id) })
				ui.Show(func() bool { return len(entries()) == 0 }, func() {
					ui.Text("Write a comment for the coding agent, or ask the review agent a question. Each thread is a separate conversation.").Style(style.TextColor(style.Palette.TextMuted))
				})
				ui.For(entries, func(entry threadEntry) int { return entry.key }, func(entry threadEntry) { app.threadEntry(id, entry) })
			})
		})
		app.threadComposer(id)
		panelFooter().Children(func() {
			app.cmdCheckbox("include-thread", "exclude-thread", id, "In feedback")
			app.cmdCheckbox("resolve-thread", "reopen-thread", id, "Resolved")
			ui.Spacer()
			app.cmdButton("delete-thread", id, "Delete")
		})
	})
}

// pendingEntry is the key of the answer the agent writes now.
const pendingEntry = -1

// threadEntry is a message of a thread, or the answer the agent writes
// now, whose key is pendingEntry.
type threadEntry struct {
	key       int
	who       string
	at        time.Time
	user      bool
	text, err string
}

func (app *app) threadEntries(id string) []threadEntry {
	th := app.rev.Get().Thread(id)
	var entries []threadEntry
	pending := func(at int) {
		if run := app.runner.run(app.rev.Get(), id); run != nil && run.ex.Reply() == at {
			entries = append(entries, threadEntry{key: pendingEntry, who: th.Agent.Name(), at: run.started})
		}
	}
	for i, m := range th.Messages {
		pending(i)
		entry := threadEntry{key: i, who: "You", at: m.Time, user: m.Role == review.RoleUser, text: m.Text, err: m.Err}
		if m.Role == review.RoleAgent {
			entry.who = th.Agent.Name()
		}
		entries = append(entries, entry)
	}
	pending(len(th.Messages))
	return entries
}

func (app *app) threadEntry(id string, entry threadEntry) {
	ui.Column().Style(style.Gap(space(1))).Children(func() {
		messageHeader(entry.who, entry.at)
		switch {
		case entry.key == pendingEntry:
			activityLine(app.activityOf(id))
			app.streamedText(id)
		case entry.user:
			bubble(entry.text)
		default:
			if entry.text != "" {
				app.markdown(entry.text)
			}
			if entry.err != "" {
				errorText(entry.err)
			}
		}
	})
}

// activityOf is what the run of the target does now.
func (app *app) activityOf(target string) func() string {
	return live(app, func() string {
		if run := app.runner.run(app.rev.Get(), target); run != nil {
			return run.activity.Get()
		}
		return ""
	})
}

// streamedText shows the text the run of the target wrote so far.
func (app *app) streamedText(target string) {
	text := live(app, func() string {
		if run := app.runner.run(app.rev.Get(), target); run != nil {
			return run.text.Get()
		}
		return ""
	})
	ui.Show(func() bool { return text() != "" }, func() { markdown.Stream(text, false, app.md.Peek()) })
}

func (app *app) closeThread() {
	app.closeEmptyThread("")
	app.panel.Set(nil)
}

func (app *app) threadComposer(id string) {
	placeholder := live(app, func() string {
		if th := app.rev.Get().Thread(id); th != nil && len(th.Messages) > 0 {
			return "Reply"
		}
		return "Comment, or question for the agent"
	})
	send := func(text string) bool {
		if app.busy(id) {
			return false
		}
		app.ask(app.rev.Get(), app.rev.Get().Thread(id), text)
		return true
	}
	app.composer(id, placeholder, send, func(draft *ui.Signal[string], submit func()) {
		empty := func() bool { return strings.TrimSpace(draft.Get()) == "" }
		app.cmdButton("stop-thread", id, "Stop")
		ui.Button("Comment").Disabled(empty).Tooltip("Add to the feedback without asking the agent").OnClick(app.do(func() {
			app.comment(app.rev.Get().Thread(id), draft.Peek())
			draft.Set("")
		}))
		ui.PrimaryButton("Ask agent").Disabled(live(app, func() bool { return empty() || app.busy(id) })).
			Tooltip("Send to the review agent (" + app.platform.keyLabel("CmdOrCtrl+Enter") + ")").OnClick(submit)
	})
}

func (app *app) threadsPage() {
	app.pageScroll(page{kind: kindThreads}).Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
		pageColumn().Style(style.Gap(space(2.5))).Children(func() {
			pageTitle("Questions")
			app.questionsList()
			pageTitle("Comments").Style(style.Margin(space(4), 0, 0, 0))
			written := func(th *review.Thread) bool { return len(th.Messages) > 0 }
			app.threadRows(written)
			ui.Show(live(app, func() bool { return !slices.ContainsFunc(app.rev.Get().Threads, written) }), func() {
				ui.Text("No comments yet. Click + next to a line in a diff, select line numbers, or use Discuss on the overview.").Style(style.TextColor(style.Palette.TextMuted))
			})
		})
	})
}

// threadItem is a thread in a list of threads.
type threadItem struct {
	id, label, text, meta, file string
}

// threadRows lists the threads of the review that keep reports.
func (app *app) threadRows(keep func(*review.Thread) bool) {
	items := live(app, func() []threadItem {
		var items []threadItem
		for _, th := range app.rev.Get().Threads {
			if keep(th) {
				items = append(items, threadItem{th.ID, th.Anchor.Label(), excerpt(firstMessage(th), 300), app.threadMeta(th), th.Anchor.File})
			}
		}
		return items
	})
	ui.For(items, func(item threadItem) string { return item.id }, func(item threadItem) {
		linkCard().ContextMenu(func(m *ui.Menu) {
			app.cmdMenu(m, item.id, "resolve-thread", "reopen-thread", "include-thread", "exclude-thread",
				"", "stop-thread", "thread-log", "", "delete-thread")
		}).OnClick(app.do(func() {
			app.openThread(item.id)
			if item.file != "" {
				app.goTo(page{kindFile, item.file})
			}
		})).Children(func() {
			anchorLabel(item.label)
			ui.Text(item.text).Style(style.MaxLines(2))
			ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
				smallCaption(item.meta)
				app.targetMark(item.id)
			})
		})
	})
}
