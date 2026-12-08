package app

import (
	"fmt"
	"slices"
	"unicode/utf8"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/review"
)

// logDetailMax keeps a huge tool output from slowing every frame; the
// file holds all of it.
const logDetailMax = 20000

func (app *app) logTargetLabel() string {
	if app.logTarget.Get() == "" {
		return "All runs"
	}
	switch kind, ok := app.rev.Resolve(app.logTarget.Get()); {
	case !ok:
		return "Thread"
	case kind == review.KindOverview:
		versions := app.rev.Versions()
		if len(versions) < 2 {
			return "Overview"
		}
		index := slices.IndexFunc(versions, func(ov *review.Overview) bool { return ov.ID == app.logVersion.Get() })
		if index < 0 {
			index = len(versions) - 1
		}
		return "Overview: " + versionLabels(versions, app.rev.Overview)[index]
	case kind == review.KindWalk:
		return app.rev.WalkTitle(app.rev.Walk(app.logTarget.Get()))
	}
	return app.rev.Thread(app.logTarget.Get()).Anchor.Label()
}

// usageLabel is what the runs in the log panel spent, and its tooltip.
type usageLabel struct{ label, tip string }

func (app *app) usageLabel() usageLabel {
	total, ok := app.logUsage()
	if !ok {
		return usageLabel{}
	}
	label, tip := agent.Count(total.Total())+" tokens processed", total.String()
	if spent, ok := spentContext(app.logsOf(app.rev), app.inLog); ok {
		label = agent.Count(spent) + " tokens of context"
		tip = "The context the runs built up. A run that resumes or forks an earlier session starts with its context, so it counts only what it added.\n" + tip
	}
	return usageLabel{label, tip}
}

func (app *app) logPanel() {
	runs := live(app, func() []*logRun {
		var shown []*logRun
		for _, r := range app.logsOf(app.rev) {
			if app.inLog(r) {
				shown = append(shown, r)
			}
		}
		return shown
	})
	panelFrame().Children(func() {
		panelBar().Children(func() {
			ui.Text("Agent log").Style(style.FontWeight(style.Bold))
			caption(live(app, app.logTargetLabel)).Style(style.SingleLine(true), style.Shrink(1), style.Grow(1))
			part(app, app.usageLabel, func(usage usageLabel) {
				if usage.label != "" {
					caption(usage.label).Tooltip(usage.tip)
				}
			})
			app.cmdButton("log-show-all", "", "Show all")
			app.cmdButton("close-log", "", "Close")
		})
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Gap(space(1.5)), style.Padding(space(2.5), space(3))).Children(func() {
				ui.For(runs, func(run *logRun) *logRun { return run }, app.runView)
				ui.Show(func() bool { return len(runs()) == 0 }, func() {
					ui.Text("No agent runs yet. Every overview and every question to the agent adds a run here, with the command, the prompt and all the agent's steps.").Style(style.TextColor(style.Palette.TextMuted))
				})
			})
		})
	})
}

// logUsage is what the runs in the log panel spent, as far as known. The
// context sizes and sessions of separate runs do not add up, so the total
// has none.
func (app *app) logUsage() (agent.Usage, bool) {
	var total agent.Usage
	known := false
	for _, r := range app.logsOf(app.rev) {
		if r.info.Usage != nil && app.inLog(r) {
			total.Add(*r.info.Usage)
			known = true
		}
	}
	total.Context, total.Session, total.SessionCost = 0, "", 0
	return total, known
}

// inLog reports whether the log panel shows run r.
func (app *app) inLog(run *logRun) bool {
	switch {
	case app.logTarget.Get() == "":
		return true
	case run.info.Target != app.logTarget.Get():
		return false
	case app.logTarget.Get() == review.TargetOverview:
		return app.runOfVersion(run.info.Started, app.logVersion.Get())
	}
	return true
}

// spentContext adds up the context the runs that keep reports built. A run
// that resumed or forked a session starts with the context of the run
// that ended in it, so it counts only what it added. It reports false when
// none of those runs knows its context size.
func spentContext(runs []*logRun, keep func(*logRun) bool) (int, bool) {
	total, known := 0, false
	for _, r := range runs {
		usage := r.info.Usage
		if !keep(r) || usage == nil || usage.Context == 0 {
			continue
		}
		known = true
		base := 0
		if resumed := resumedRun(runs, r); resumed != nil {
			base = resumed.info.Usage.Context
		}
		total += max(0, usage.Context-base)
	}
	return total, known
}

// resumedRun is the run that ended in the session r resumed or forked:
// the latest of them that started before r.
func resumedRun(runs []*logRun, run *logRun) *logRun {
	var found *logRun
	for _, p := range runs {
		usage := p.info.Usage
		if p == run || usage == nil || run.info.Resumed == "" || usage.Session != run.info.Resumed || !p.info.Started.Before(run.info.Started) {
			continue
		}
		if found == nil || p.info.Started.After(found.info.Started) {
			found = p
		}
	}
	return found
}

func (app *app) runView(run *logRun) {
	rev := app.rev
	open := bound(app, func() bool { return run.open })
	ui.Watch(open.Get, func(now, _ bool) {
		run.open = now
		if now && !run.loaded && !run.loading {
			app.loadRun(rev, run)
			app.changed()
		}
	})
	label := live(app, run.label)
	fold := ui.CollapsibleBase(open)
	fold.Trigger.Label(label).Style(style.Gap(space(1.5)), style.Padding(space(1), 0), style.Align(style.Center)).Children(func() {
		disclosureArrow(open)
		ui.Text(label).Style(style.SingleLine(true), style.Shrink(1))
	})
	fold.Panel(func(panel ui.Element) {
		panel.Style(style.Gap(space(2)), style.Padding(space(1), 0, space(2), space(5)))
		if run.info.Note != "" {
			caption(run.info.Note).Style(style.MaxLines(2))
		}
		app.noteLine(func() string {
			if usage := run.info.Usage; usage != nil {
				return usage.String()
			}
			return ""
		})
		ui.Row().Style(style.Gap(space(2))).Children(func() {
			ui.Button("Copy").Disabled(live(app, func() bool { return !run.loaded })).OnClick(func() {
				copyText(run.text(), "Run log copied")
			})
			if app.win != nil {
				path := app.store.RunPath(rev.Repo, rev.Scope, run.info.ID)
				ui.Button("Show file").Tooltip(path).OnClick(func() { mygo.Shell.ShowItemInFolder(path) })
			}
		})
		part(app, func() string { return run.err }, func(err string) {
			if err != "" {
				errorText(err)
			}
		})
		ui.Show(live(app, func() bool { return run.loading }), func() { smallSpinner() })
		// The items of a run only grow, so the place of one is its key.
		places := live(app, func() []int {
			places := make([]int, len(run.items))
			for i := range places {
				places[i] = i
			}
			return places
		})
		ui.For(places, func(i int) int { return i }, func(i int) { logItemView(run, i) })
		ui.Show(live(app, func() bool { return run.running }), func() { activityLine("Running…") })
	})
}

// logItemView shows an entry of a run as its title, which opens its
// detail.
func logItemView(run *logRun, index int) {
	it := run.items[index]
	open := ui.NewSignal(it.expanded)
	ui.Column().Style(style.Gap(space(0.5))).Children(func() {
		head := ui.Row().Style(style.Align(style.Center))
		if it.Detail != "" {
			head = ghostButton().Style(style.Justify(style.Start)).Expanded(open).Label(it.Title).OnClick(func() {
				open.Set(!open.Peek())
				run.items[index].expanded = open.Peek()
			})
		}
		head.Style(style.Gap(space(2)), style.Padding(space(0.5), space(1))).Children(func() {
			disclosureArrow(open).Style(style.Invisible(it.Detail == ""))
			ui.Text(it.time.Format("15:04:05")).Style(style.Font(monoFont), style.FontSize(fontTiny), style.TextColor(style.Palette.TextMuted))
			title := ui.Text(it.Title).Style(style.FontSize(fontSmall), style.FontWeight(style.Bold), style.SingleLine(true), style.Shrink(1), style.Grow(1))
			if it.Failed {
				title.Style(style.TextColor(style.Palette.Danger))
			}
		})
		ui.Show(open, func() { codeQuote(clip(it.Detail)).Style(style.FontSize(fontTiny)) })
	})
}

func clip(text string) string {
	if len(text) <= logDetailMax {
		return text
	}
	end := logDetailMax
	for end > 0 && !utf8.RuneStart(text[end]) {
		end--
	}
	return text[:end] + fmt.Sprintf("\n… %d more characters in the log file", len(text)-end)
}
