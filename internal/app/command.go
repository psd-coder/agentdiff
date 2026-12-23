package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
	"github.com/psd-coder/agentdiff/internal/store"
)

// command is an action of the app. The menu bar, the command palette and
// the buttons of the window all run it, so it works and shows the same
// way in each.
type command struct {
	id    string
	title string // in the menu bar and the palette
	keys  string // the menu's accelerator, as "CmdOrCtrl+P"
	tip   string // what it does, for the tooltip of its button
	// anywhere runs it without an open repository.
	anywhere bool
	// overlay is set on a command that opens a dialog or a list over the
	// window, which closes the others.
	overlay bool
	// target is what the command acts on from the menu bar or the
	// palette: the file of the page, the open thread. ok is false where
	// there is none. A nil target acts on the app as a whole.
	target func() (target string, ok bool)
	// can tells whether the command applies to target. Nil: it does.
	can func(target string) bool
	run func(target string)
}

// commands lists the app's commands, in the order the palette shows them.
func (app *app) commands() []*command {
	return []*command{
		// Actions on the side panel, the page and the scope.
		{id: "comment-lines", title: "Comment on Selected Lines", target: app.targetFile, can: func(f string) bool {
			_, ok := app.selectedLines(f)
			return ok
		}, run: func(f string) {
			lines, _ := app.selectedLines(f)
			app.lineThread(f, lines)
			app.loaded.Get().diffs[f].selectLines(selectedLines{})
		}},
		{id: "comment-file", title: "Comment on File", target: app.targetFile, run: func(f string) {
			app.newThread(review.Anchor{Kind: review.AnchorFile, File: f})
		}},
		{id: "mark-viewed", title: "Mark File as Viewed", target: app.targetFile,
			can: func(f string) bool { return !app.rev.Get().Viewed[f] },
			run: func(f string) { app.setViewed([]string{f}, true) }},
		{id: "mark-not-viewed", title: "Mark File as Not Viewed", target: app.targetFile,
			can: func(f string) bool { return app.rev.Get().Viewed[f] },
			run: func(f string) { app.setViewed([]string{f}, false) }},
		{id: "mark-group-viewed", title: "Mark All Files of the Group as Viewed", target: app.targetGroup,
			can: func(g string) bool { return !app.groupViewed(g) },
			run: func(g string) { app.setViewed(app.groupFiles(g), true) }},
		{id: "mark-group-not-viewed", title: "Mark All Files of the Group as Not Viewed", target: app.targetGroup,
			can: app.groupViewed,
			run: func(g string) { app.setViewed(app.groupFiles(g), false) }},
		{id: "mark-all-viewed", title: "Mark All Files as Viewed", target: app.targetAll,
			can: func(string) bool { return !app.allViewed() },
			run: func(string) { app.setViewed(app.fileNames(), true) }},
		{id: "mark-all-not-viewed", title: "Mark All Files as Not Viewed", target: app.targetAll,
			can: func(string) bool { return app.allViewed() },
			run: func(string) { app.setViewed(app.fileNames(), false) }},

		{id: "close-thread", title: "Close Thread", tip: "Escape", target: app.targetThread, run: func(string) { app.closeThread() }},
		{id: "resolve-thread", title: "Resolve Thread", target: app.targetThread,
			can: func(id string) bool { return !app.rev.Get().Thread(id).Resolved },
			run: func(id string) { app.setResolved(id, true) }},
		{id: "reopen-thread", title: "Reopen Thread", target: app.targetThread,
			can: func(id string) bool { return app.rev.Get().Thread(id).Resolved },
			run: func(id string) { app.setResolved(id, false) }},
		{id: "include-thread", title: "Include Thread in Feedback", target: app.targetThread,
			can: func(id string) bool { return app.rev.Get().Thread(id).Excluded },
			run: func(id string) { app.setExcluded(id, false) }},
		{id: "exclude-thread", title: "Leave Thread out of Feedback", target: app.targetThread,
			can: func(id string) bool { return !app.rev.Get().Thread(id).Excluded },
			run: func(id string) { app.setExcluded(id, true) }},
		{id: "stop-thread", title: "Stop the Agent in the Thread", target: app.targetThread,
			can: app.busy,
			run: func(id string) { app.runner.stop(app.rev.Get(), id) }},
		{id: "thread-log", title: "Show Log of the Thread", tip: "What the agent did in this thread", target: app.targetThread,
			can: func(id string) bool { return app.rev.Get().Thread(id).Agent != "" },
			run: func(id string) { app.showLog(id) }},
		{id: "delete-thread", title: "Delete Thread", target: app.targetThread, run: func(id string) { app.deleteThread(id) }},

		{id: "close-question", title: "Close Question", tip: "Escape", target: app.targetQuestion, run: func(string) { app.closeQuestion() }},
		{id: "question-page", title: "Open Question as Page", target: app.targetQuestionWalk, run: func(id string) {
			app.closeQuestion()
			app.goTo(page{kindWalk, id})
		}},
		{id: "question-log", title: "Show Log of the Question", target: app.targetQuestionWalk, run: func(id string) { app.showLog(id) }},
		{id: "delete-question", title: "Delete Question", target: app.targetQuestionWalk, run: func(id string) {
			app.runner.stop(app.rev.Get(), id)
			app.rev.Get().DeleteWalk(id)
			app.closeQuestion()
			app.leaveGone()
			app.saveReview()
		}},

		{id: "stop-walk", title: "Stop Walkthrough", target: app.targetWalk, can: app.busy,
			run: func(id string) { app.runner.stop(app.rev.Get(), id) }},
		{id: "regenerate-walk", title: "Regenerate Walkthrough", target: app.targetWalk,
			can: func(id string) bool { return !app.busy(id) },
			run: func(id string) { app.regenerate(id) }},
		{id: "walk-log", title: "Show Log of the Walkthrough", tip: "What the agent did for this walkthrough", target: app.targetWalk,
			run: func(id string) { app.showLog(id) }},
		{id: "delete-walk", title: "Delete Walkthrough", tip: "Delete this walkthrough and the ones under it", target: app.targetWalk,
			run: func(id string) { app.deleteWalk(app.rev.Get().Walk(id)) }},

		{id: "copy-feedback", title: "Copy Feedback", target: app.targetFeedback, can: app.hasFeedback, run: func(_ string) {
			text := app.feedback()
			copyText(text, "Feedback copied")
			app.handedOver.Set(text)
		}},
		{id: "save-feedback", title: "Save Feedback to File…", target: app.targetFeedback, can: app.hasFeedback,
			run: func(string) { app.saveFeedback() }},
		{id: "copy-agent-prompt", title: "Copy Prompt for Agent", tip: "Copy a prompt that tells the agent to read the saved feedback", target: app.targetFeedback,
			can: func(string) bool { return app.savedPath.Get() != "" },
			run: func(_ string) {
				copyText(agentPrompt(app.savedPath.Get()), "Prompt copied")
			}},

		{id: "explain", title: "Explain Changes", can: func(string) bool {
			return !app.busy(store.TargetOverview) && !app.rev.Get().Overview.Done() && len(app.loaded.Get().files) > 0
		}, run: func(string) { app.generateOverview() }},
		{id: "stop-overview", title: "Stop Overview", can: func(string) bool { return app.busy(store.TargetOverview) },
			run: func(string) { app.runner.stop(app.rev.Get(), store.TargetOverview) }},
		{id: "regenerate-overview", title: "Regenerate Overview", can: func(string) bool {
			return !app.busy(store.TargetOverview) && app.rev.Get().Overview.Done() && len(app.loaded.Get().files) > 0
		}, run: func(string) { app.regenerate("") }},
		{id: "overview-log", title: "Show Log of the Overview", tip: "What the agent did to write this version of the overview",
			target: app.targetOverviewLog, can: func(string) bool { return app.busy(store.TargetOverview) || app.rev.Get().Overview != nil },
			run: func(version string) { app.showOverviewLog(version) }},
		{id: "delete-overview-version", title: "Delete Overview Version", tip: "Delete this version of the overview and the walkthroughs under it",
			target: app.targetVersion, can: app.earlierVersion,
			run: func(id string) { app.confirmDeleteVersion(id) }},
		{id: "stop-ahead", title: "Stop Writing Ahead", tip: "Stop the deeper walkthroughs the app writes ahead for this version",
			target: app.targetVersion, can: func(id string) bool { return len(app.aheadOf(id)) > 0 },
			run: func(id string) { app.stopAhead(id) }},
		{id: "start-over", title: "Start Over", tip: "Delete the overview and comments of this scope",
			can: func(string) bool {
				return app.rev.Get().Overview != nil || len(app.rev.Get().Threads) > 0 || len(app.rev.Get().Walks) > 0
			},
			run: func(string) { app.confirmStartOver() }},

		{id: "open-moved-commit", title: "Open Commit That Holds These Changes",
			can: func(string) bool { return app.loaded.Get().movedTo.Get() != "" && app.freshness() == overviewStale },
			run: func(string) { app.setScope(gitx.Scope{Kind: gitx.ScopeCommit, Commit: app.loaded.Get().movedTo.Get()}) }},
		{id: "open-archived-commit", title: "Open Commit of the Earlier Review", target: app.targetArchived,
			can: func(id string) bool { return app.reviews.Get().Find(id).MovedTo != "" },
			run: func(id string) {
				app.setScope(gitx.Scope{Kind: gitx.ScopeCommit, Commit: app.reviews.Get().Find(id).MovedTo})
			}},
		{id: "move-archived", title: "Move Earlier Review to the Commit", target: app.targetArchived,
			can: func(id string) bool {
				earlier := app.reviews.Get().Find(id)
				return earlier.MovedTo == "" && earlier.Probably != ""
			},
			run: func(id string) { app.moveArchived(app.reviews.Get().Find(id)) }},
		{id: "restore-archived", title: "Restore Earlier Review", tip: "Bring the review back to the uncommitted changes, with a warning that it was written for other changes",
			target: app.targetArchived, can: func(string) bool { return app.rev.Get().Empty() },
			run: func(id string) { app.restoreArchived(app.reviews.Get().Find(id)) }},
		{id: "delete-archived", title: "Delete Earlier Review", target: app.targetArchived, run: func(id string) {
			earlier := app.reviews.Get().Find(id)
			app.confirm("Delete the earlier review?", "Its overview, walkthroughs and comments are deleted.", "Delete", func() { app.deleteArchived(earlier) })
		}},

		// How the window shows the changes.
		{id: "split-diffs", title: "Show Split Diffs", can: func(string) bool { return app.cfg.Get().Unified },
			run: func(string) { app.setUnified(false) }},
		{id: "unified-diffs", title: "Show Unified Diffs", can: func(string) bool { return !app.cfg.Get().Unified },
			run: func(string) { app.setUnified(true) }},
		{id: "ignore-whitespace", title: "Ignore Whitespace in Diffs", tip: "Ignore whitespace: show lines that only differ in whitespace as unchanged", can: func(string) bool { return !app.cfg.Get().IgnoreWhitespace },
			run: func(string) { app.setIgnoreWhitespace(true) }},
		{id: "show-whitespace", title: "Show Whitespace Changes in Diffs", tip: "Show whitespace changes", can: func(string) bool { return app.cfg.Get().IgnoreWhitespace },
			run: func(string) { app.setIgnoreWhitespace(false) }},
		{id: "flat-files", title: "List Files by Path", can: func(string) bool { return !app.cfg.Get().FlatFiles },
			run: func(string) { app.setFlatFiles(true) }},
		{id: "grouped-files", title: "List Files by Group", can: func(string) bool { return app.cfg.Get().FlatFiles },
			run: func(string) { app.setFlatFiles(false) }},
		{id: "hide-viewed", title: "Hide Viewed Files", can: func(string) bool { return !app.cfg.Get().HideViewed },
			run: func(string) { app.setHideViewed(true) }},
		{id: "show-viewed", title: "Show Viewed Files", can: func(string) bool { return app.cfg.Get().HideViewed },
			run: func(string) { app.setHideViewed(false) }},
		{id: "close-log", title: "Close Agent Log", can: func(string) bool { return app.logOpen.Get() },
			run: func(string) { app.logOpen.Set(false) }},
		{id: "log-show-all", title: "Show All Runs in Agent Log", can: func(string) bool { return app.logOpen.Get() && app.logTarget.Get() != "" },
			run: func(string) { app.logTarget.Set("") }},

		// The menu bar's commands.
		{id: "open-repo", title: "Open Repository…", keys: "CmdOrCtrl+O", anywhere: true, run: func(string) { app.chooseRepo() }},
		{id: "switch-project", overlay: true, title: "Switch Project…", keys: "CmdOrCtrl+P", tip: "Open another project", run: func(string) { app.toggleProjects() }},
		{id: "switch-branch", overlay: true, title: "Switch Branch…", keys: "CmdOrCtrl+B", tip: "Branch to review", run: func(string) { app.toggleBranches() }},
		{id: "compare", overlay: true, title: "Compare…", keys: "CmdOrCtrl+Shift+B", tip: "Compare with another base, or review a custom range",
			run: func(string) { app.openCompare() }},
		{id: "refresh", title: "Refresh", keys: "CmdOrCtrl+R", tip: "Read the changes again", run: func(string) { app.refresh() }},
		{id: "settings", title: "Settings…", keys: "CmdOrCtrl+,", run: func(string) { app.openSettings() }},
		{id: "focus-changes", title: "Focus Changes", keys: "CmdOrCtrl+Shift+C", run: func(string) { app.focusChanges() }},
		{id: "focus-files", title: "Focus Files", keys: "CmdOrCtrl+Shift+F", run: func(string) { app.focusFiles() }},
		{id: "focus-page", title: "Focus Page", keys: "CmdOrCtrl+0", run: func(string) { app.pageFocus.Set(true) }},
		{id: "palette", overlay: true, title: "Command Palette…", keys: "CmdOrCtrl+Shift+P", run: func(string) { app.openPalette() }},
		{id: "agent-log", title: "Agent Log", keys: "CmdOrCtrl+L", tip: "Every call to the agent: command, prompt, tool calls, tokens",
			run: func(string) { app.toggleLog() }},
		{id: "back", title: "Back", keys: "CmdOrCtrl+[", run: func(string) { app.goBack() },
			can: func(string) bool { _, ok := app.backPage(); return ok }},
		{id: "forward", title: "Forward", keys: "CmdOrCtrl+]", run: func(string) { app.goForward() },
			can: func(string) bool { _, ok := app.forwardPage(); return ok }},
		{id: "go-overview", title: "Walkthrough", keys: "CmdOrCtrl+1", run: func(string) { app.focusTab(tabWalkthrough) }},
		{id: "go-all", title: "Code", keys: "CmdOrCtrl+2", run: func(string) { app.focusTab(tabCode) }},
		{id: "go-threads", title: "Questions & Comments", keys: "CmdOrCtrl+3", run: func(string) { app.openPage(page{kind: kindThreads}) }},
		{id: "go-feedback", title: "Feedback", keys: "CmdOrCtrl+4", run: func(string) { app.openPage(page{kind: kindFeedback}) }},
		{id: "next-file", title: "Next File", keys: "Alt+CmdOrCtrl+Down", run: func(string) { app.stepFile(1) }},
		{id: "previous-file", title: "Previous File", keys: "Alt+CmdOrCtrl+Up", run: func(string) { app.stepFile(-1) }},
		{id: "shortcuts", overlay: true, title: "Keyboard Shortcuts", keys: "CmdOrCtrl+/", run: func(string) { app.shortcutsOpen.Set(true) }},
	}
}

// cachedCommands is commands, built once: a command reads the app's state
// only in its functions, so the list never changes.
func (app *app) cachedCommands() []*command {
	if app.cmdList == nil {
		app.cmdList = app.commands()
		app.cmds = map[string]*command{}
		for _, cm := range app.cmdList {
			app.cmds[cm.id] = cm
		}
	}
	return app.cmdList
}

// cmd is the command id. It panics on an unknown id, which is a bug.
func (app *app) cmd(id string) *command {
	app.cachedCommands()
	cm := app.cmds[id]
	if cm == nil {
		panic("unknown command " + id)
	}
	return cm
}

// applies tells whether the command acts on target now.
func (app *app) applies(cm *command, target string) bool {
	if app.repo.Get() == nil && !cm.anywhere {
		return false
	}
	return cm.can == nil || cm.can(target)
}

// here is the target of the command from the menu bar or the palette, and
// whether the command applies there.
func (app *app) here(cm *command) (string, bool) {
	if app.repo.Get() == nil && !cm.anywhere {
		return "", false
	}
	target := ""
	if cm.target != nil {
		var ok bool
		if target, ok = cm.target(); !ok {
			return "", false
		}
	}
	return target, app.applies(cm, target)
}

// runHere runs the command on its target from the menu bar or the palette.
func (app *app) runHere(id string) {
	cm := app.cmd(id)
	target, ok := app.here(cm)
	if !ok {
		return
	}
	if cm.overlay {
		app.closeOverlays(id)
	} else {
		app.paletteOpen.Set(false)
	}
	cm.run(target)
}

// closeOverlays closes the dialogs and lists over the window, but the one
// of the command keep, which toggles its own.
func (app *app) closeOverlays(keep string) {
	for id, open := range map[string]*ui.Signal[bool]{
		"palette": app.paletteOpen, "switch-project": app.projectsOpen, "switch-branch": app.branchesOpen,
		"shortcuts": app.shortcutsOpen, "compare": app.compareForm.open,
	} {
		if id != keep {
			open.Set(false)
		}
	}
}

// menuCommand runs the command chosen in the menu bar.
func (app *app) menuCommand(id string) {
	app.update(func() {
		if app.recording.Get() != "" {
			// The menu bar takes its keys before the window sees them:
			// they are the keys being recorded.
			app.recordKeys(app.keymap().of(id))
			return
		}
		app.runHere(id)
	})
}

// menuItem adds the item label to the context menu, which runs fn.
func (app *app) menuItem(menu *ui.Menu, label string, fn func()) {
	menu.Item(label).OnClick(fn)
}

// moreButton is the borderless button that opens a menu of the commands
// ids on target, as the ellipsis buttons of Mac apps. It only shows while
// one of them applies, because an empty menu does not open.
func (app *app) moreButton(target string, ids ...string) {
	applies := func(id string) bool { return id != "" && app.applies(app.cmd(id), target) }
	ui.Show(func() bool { return slices.ContainsFunc(ids, applies) }, func() {
		ghostButton().Style(style.Radius(radiusControl), style.TextColor(style.Palette.TextMuted)).Label("More").Tooltip("More").
			Menu(func(menu *ui.Menu) { app.cmdMenu(menu, target, ids...) }).
			Children(func() { ui.Icon(moreIcon).Style(style.FontSize(iconMore)) })
	})
}

// cmdMenu adds to the context menu the commands ids that apply to
// target, by their titles. An empty id is a separator, which shows only
// between items.
func (app *app) cmdMenu(menu *ui.Menu, target string, ids ...string) {
	added, separate := false, false
	for _, id := range ids {
		if id == "" {
			separate = added
			continue
		}
		cm := app.cmd(id)
		if !app.applies(cm, target) {
			continue
		}
		if separate {
			menu.Separator()
			separate = false
		}
		item := menu.Item(cm.title)
		if mods, key, ok := app.platform.parseAccelerator(app.keymap().of(id)); ok {
			item.Shortcut(mods, key)
		}
		item.OnClick(func() { app.runOn(id, target) })
		added = true
	}
}

// tooltip is the tooltip of the command's button: what it does and its
// keys.
func (app *app) tooltip(cm *command) string {
	keys := app.keymap().of(cm.id)
	switch {
	case keys != "" && cm.tip != "":
		return cm.tip + " (" + app.platform.keyLabel(keys) + ")"
	case keys != "":
		return app.platform.keyLabel(keys)
	}
	return cm.tip
}

// keyTip is text followed by the shortcut of the command id, as
// "Overview (⌘1)", or "" when the command has no shortcut.
func (app *app) keyTip(text, id string) string {
	keys := app.keymap().of(id)
	if keys == "" {
		return ""
	}
	return text + " (" + app.platform.keyLabel(keys) + ")"
}

// keyTips joins the keyTip of each command ids, named by labels, one per
// line, and leaves out the commands without a shortcut.
func (app *app) keyTips(ids, labels []string) string {
	var tips []string
	for i, id := range ids {
		if tip := app.keyTip(labels[i], id); tip != "" {
			tips = append(tips, tip)
		}
	}
	return strings.Join(tips, "\n")
}

// runOn runs the command on target from a control of the window.
func (app *app) runOn(id, target string) {
	if cm := app.cmd(id); app.applies(cm, target) {
		cm.run(target)
	}
}

// cmdButton shows the command as a button acting on target, labeled
// label. It shows nothing where the command does not apply.
func (app *app) cmdButton(id, target, label string) {
	app.cmdButtonBase(id, target, func() ui.Element { return ui.Button(label) })
}

// cmdPrimaryButton is cmdButton with the look of the main action.
func (app *app) cmdPrimaryButton(id, target, label string) {
	app.cmdButtonBase(id, target, func() ui.Element { return ui.PrimaryButton(label) })
}

func (app *app) cmdButtonBase(id, target string, button func() ui.Element) {
	cm := app.cmd(id)
	ui.Show(func() bool { return app.applies(cm, target) }, func() {
		button().Key(id + target).Tooltip(func() string { return app.tooltip(cm) }).OnClick(func() { app.runOn(id, target) })
	})
}

// cmdCheckbox shows the commands on and off, a pair of which one applies
// at a time, as a checkbox on target: checked while off applies.
func (app *app) cmdCheckbox(on, off, target, label string) ui.Element {
	return app.cmdPairBase(on, off, target, func(checked *ui.Signal[bool]) ui.Element { return ui.Checkbox(checked, label) })
}

// cmdToggle is cmdCheckbox as a button with an icon, named label for
// assistive technology. Its tooltip tells what a click does.
func (app *app) cmdToggle(on, off string, svg *ui.SVG, label string) {
	app.cmdPairBase(on, off, "", func(checked *ui.Signal[bool]) ui.Element {
		return ui.Toggle(checked, "").Label(label).Children(func() { ui.Icon(svg) })
	}).Tooltip(func() string {
		if app.applies(app.cmd(on), "") {
			return app.tooltip(app.cmd(on))
		}
		return app.tooltip(app.cmd(off))
	})
}

func (app *app) cmdPairBase(on, off, target string, control func(checked *ui.Signal[bool]) ui.Element) ui.Element {
	checked := bound(func() bool { return app.applies(app.cmd(off), target) })
	tip := func() string { return app.keyTips([]string{on, off}, []string{app.cmd(on).title, app.cmd(off).title}) }
	return control(checked).Key(on + target).Tooltip(tip).OnChange(func() {
		id := off
		if checked.Peek() {
			id = on
		}
		app.runOn(id, target)
	})
}

// cmdSegmented shows commands, of which all but the one in effect apply,
// as a segmented control.
func (app *app) cmdSegmented(ids []string, labels ...string) ui.Element {
	chosen := bound(func() int {
		return max(0, slices.IndexFunc(ids, func(id string) bool { return !app.applies(app.cmd(id), "") }))
	})
	tip := func() string { return app.keyTips(ids, labels) }
	return ui.Segmented(chosen, labels...).Tooltip(tip).OnChange(func() { app.runOn(ids[chosen.Peek()], "") })
}

// focusChanges moves the keyboard focus to the list of changes, on the
// scope open.
func (app *app) focusChanges() {
	if app.cmpr.Get().uncommittedShown() && app.chosen.Get().Kind == gitx.ScopeUncommitted {
		app.focus.Set("uncommitted")
		return
	}
	app.focus.Set("commits")
}

// focusFiles moves the keyboard focus to the list of files, on the file
// or group open, or else on the first file listed, which it opens.
func (app *app) focusFiles() {
	app.focus.Set("files")
	if file, ok := app.targetFile(); ok && app.listed(file) {
		app.openInCode(app.page())
		return
	}
	if groupID, ok := app.targetGroup(); ok && !app.cfg.Get().FlatFiles && slices.ContainsFunc(app.groupFiles(groupID), app.listed) {
		return
	}
	for _, f := range app.fileOrder() {
		if app.listed(f) {
			app.openInCode(page{kindFile, f})
			return
		}
	}
}

func (app *app) targetFile() (string, bool) {
	current := app.page()
	return current.key, current.kind == kindFile && !app.pageGone(current)
}

func (app *app) targetGroup() (string, bool) {
	current := app.page()
	return current.key, current.kind == kindGroup && !app.pageGone(current)
}

func (app *app) targetWalk() (string, bool) {
	current := app.page()
	return current.key, current.kind == kindWalk && !app.pageGone(current)
}

func (app *app) targetThread() (string, bool) {
	id := app.threadID()
	return id, id != "" && app.rev.Get().Thread(id) != nil
}

func (app *app) targetQuestion() (string, bool) {
	return "", app.threadID() == "" && app.questionOpen()
}

func (app *app) targetQuestionWalk() (string, bool) {
	_, open := app.targetQuestion()
	id := app.questionID()
	return id, open && app.rev.Get().Walk(id) != nil
}

func (app *app) targetFeedback() (string, bool) { return "", app.page().kind == kindFeedback }

func (app *app) targetAll() (string, bool) {
	return "", app.page().kind == kindAll && len(app.loaded.Get().files) > 0
}

func (app *app) targetArchived() (string, bool) {
	current := app.page()
	return current.key, current.kind == kindArchived && !app.pageGone(current)
}

func (app *app) hasFeedback(string) bool {
	return len(review.ExportedThreads(app.rev.Get(), app.exportOptions())) > 0
}

// groupIndex finds the group with the id g, the part of a group page
// key, and reports whether the group exists.
func (app *app) groupIndex(groupID string) (int, bool) {
	app.groups()
	index := slices.Index(app.grouped.ids, groupID)
	return index, index >= 0
}

// groupFiles are the files of the group with the id g, nil for none.
func (app *app) groupFiles(groupID string) []string {
	index, ok := app.groupIndex(groupID)
	if !ok {
		return nil
	}
	return app.groups()[index].Files
}

func (app *app) groupViewed(groupID string) bool {
	for _, f := range app.groupFiles(groupID) {
		if !app.rev.Get().Viewed[f] {
			return false
		}
	}
	return true
}

func (app *app) allViewed() bool {
	for _, f := range app.loaded.Get().files {
		if !app.rev.Get().Viewed[f.Path] {
			return false
		}
	}
	return true
}

func (app *app) selectedLines(file string) (editor.DiffLineRange, bool) {
	diff := app.loaded.Get().diffs[file]
	if diff == nil {
		return editor.DiffLineRange{}, false
	}
	selected := diff.selected.Get()
	return selected.lines, selected.any
}

func (app *app) setResolved(id string, resolved bool) {
	app.rev.Get().Thread(id).Resolved = resolved
	app.saveReview()
}

func (app *app) setExcluded(id string, excluded bool) {
	app.rev.Get().Thread(id).Excluded = excluded
	app.saveReview()
}

func (app *app) deleteThread(id string) {
	app.runner.stop(app.rev.Get(), id)
	app.rev.Get().DeleteThread(id)
	app.panel.Set(nil)
	app.saveReview()
}

func (app *app) setUnified(on bool) {
	app.editConfig(func(cfg *store.Config) { cfg.Unified = on })
}

func (app *app) setIgnoreWhitespace(on bool) {
	app.editConfig(func(cfg *store.Config) { cfg.IgnoreWhitespace = on })
	for _, diff := range app.loaded.Get().diffs {
		if state := diff.state(); state != nil {
			state.IgnoreWhitespace = on
			state.Refresh()
		}
	}
}

func (app *app) setFlatFiles(on bool) {
	app.editConfig(func(cfg *store.Config) { cfg.FlatFiles = on })
}

func (app *app) setHideViewed(on bool) {
	app.editConfig(func(cfg *store.Config) { cfg.HideViewed = on })
}
