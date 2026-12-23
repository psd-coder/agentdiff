package app

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
)

// The sizes of the panes, which a double click on a divider brings back.
const (
	sidebarWidth = 280
	scopePercent = 34
	mainPercent  = 62
	logPercent   = 50
)

// view is the main window. It hides while the welcome window shows, which
// is while no repository is open.
func (app *app) view() {
	ctx := ui.Current()
	ctx.Root().Style(style.When(func() bool { return ctx.Vibrancy().Get() }, style.Background(style.Transparent)))
	ui.Watch(app.shownTargets, app.markSeen)
	if app.win != nil {
		ui.Watch(app.windowState, app.showState)
	}
	ui.Show(func() bool { return app.repo.Get() != nil }, func() {
		app.keys()
		ui.Split(app.sidebarW, app.sidebar, func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
				app.toolbar()
				app.saveNotice()
				app.content()
			})
		}).Reset(sidebarWidth).Style(style.Width(style.Fill), style.Height(style.Fill))
		app.compareModal()
		app.shortcutsModal()
		app.paletteModal()
	})
}

// sideKey is what shows beside the page: the thread or question panel, the
// agent log, or both.
type sideKey struct{ panel, log bool }

// content makes the page, with the thread, question or log panel beside
// it when one is open. The page keeps its elements as a panel opens and
// closes, so it lies over the empty first pane of the split.
func (app *app) content() {
	side := func() sideKey { return sideKey{panel: app.threadOpen() || app.questionOpen(), log: app.logOpen.Get()} }
	open := func() bool { return side() != sideKey{} }
	const divider = 1
	ui.Box().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill), style.Padding(0), style.When(open, style.PaddingRight(divider))).Children(func() {
		ui.Column().Style(style.Height(style.Fill), style.ZIndex(1), style.Width(func() style.Length {
			if !open() {
				return style.Fill
			}
			return style.Percent(app.mainPct.Get())
		})).Children(app.main)
		ui.Show(open, func() {
			ui.SplitPercent(app.mainPct, func() {}, func() { app.beside(side) }).Reset(mainPercent).
				Style(style.Position(style.Absolute), style.Left(0), style.Top(0), style.Right(0), style.Bottom(0))
		})
	})
}

// beside makes the panels beside the page.
func (app *app) beside(side func() sideKey) {
	ui.DynamicOn(side, func(key sideKey) {
		switch {
		case key.panel && key.log:
			ui.SplitVerticalPercent(app.logPct, app.sidePanel, app.logPanel).Reset(logPercent).Style(style.Width(style.Fill), style.Height(style.Fill))
		case key.panel:
			app.sidePanel()
		case key.log:
			app.logPanel()
		}
	})
}

func (app *app) threadOpen() bool {
	id := app.threadID()
	return id != "" && app.rev.Get().Thread(id) != nil
}

// panelKey is what the thread or question panel shows, of which review.
type panelKey struct {
	rev   *review.Review
	panel sidePanel
}

func (app *app) sidePanel() {
	ui.DynamicOn(func() panelKey { return panelKey{app.rev.Get(), app.panel.Get()} }, func(key panelKey) {
		switch panel := key.panel.(type) {
		case panelThread:
			if thread := key.rev.Thread(string(panel)); thread != nil {
				app.threadPanel(thread)
			}
		case panelQuestion:
			if walk := key.rev.Walk(string(panel)); walk != nil {
				app.questionPanel(walk.ID, askTarget{walk.Parent, walk.StepID})
			}
		case panelAsk:
			app.questionPanel("", askTarget(panel))
		}
	})
}

// sidebarBackground is the background of the sidebar: none where the
// window shows its material, which then shows through.
func sidebarBackground() style.Attr {
	ctx := ui.Current()
	return style.Background(func() style.Color {
		if ctx.Vibrancy().Get() {
			return style.Transparent
		}
		return style.Palette.Surface
	})
}

// materialTheme is the theme of the sidebar over the window's material,
// on which the opaque grays of controls, lines and hovered and chosen rows
// stand out, so here they darken it.
func materialTheme(base *ui.Theme) *ui.Theme {
	over := *base
	over.Surface, over.Border = base.Text.Alpha(0.07), base.Text.Alpha(0.1)
	over.SurfaceHover, over.SurfacePressed = base.Text.Alpha(0.06), base.Text.Alpha(0.1)
	if !base.Dark {
		// The gray of secondary text reads at 3.1:1 on a light material;
		// this one at 4.9:1.
		over.TextMuted = style.Hex("#52525b")
	}
	return &over
}

func (app *app) sidebar() {
	ctx := ui.Current()
	ui.Themed(func() *ui.Theme {
		if ctx.Vibrancy().Get() {
			return materialTheme(ctx.Theme())
		}
		return nil
	}).Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Transparent)).Children(func() {
		if app.platform.mac {
			// The traffic lights sit here, beside the toolbar.
			ui.Box().Style(style.Height(titleBarHeight), style.NoShrink(true), style.Width(style.Fill), sidebarBackground()).DragWindow()
		}
		ui.SplitVerticalPercent(app.scopePct, func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), sidebarBackground()).Children(app.scopeList)
		}, func() {
			ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), sidebarBackground(), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0)).Children(func() {
				app.scopeHeader()
				app.tabs()
			})
		}).Reset(scopePercent).Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill))
	})
}

// sidebarHeading names a part of a sidebar, above its sections, with the
// controls end makes after the title, if any.
func sidebarHeading(title string, end func()) {
	ui.Row().Style(style.Gap(space(1.5)), style.Padding(space(2.5), space(2), space(1), space(2)), style.Align(style.Center)).Children(func() {
		smallLabel(title).Style(style.Grow(1), style.SingleLine(true))
		if end != nil {
			end()
		}
	})
}

// scopeList lists the changes to review: the uncommitted ones under the
// heading Changes, and under the title of the commits, all the changes
// of the branch or range and its commits. The headings stay out of the
// lists, so they are not rows: the pointer and the keys pass them by.
func (app *app) scopeList() {
	ctx := ui.Current()
	ui.Show(func() bool { return app.cmpr.Get().uncommittedShown() }, func() {
		ui.Column().Style(style.Gap(space(0.5)), style.Padding(space(2.5), space(2.5), 0, space(2.5)), style.NoShrink(true)).Children(func() {
			sidebarHeading("Changes", nil)
			app.uncommittedRow()
		})
	})
	ui.Text(app.commitsTitle).Style(style.FontSize(func() float32 { return ctx.Theme().FontSize - 1 }), style.FontWeight(600), style.TextColor(style.Palette.TextMuted), style.SingleLine(true), style.NoShrink(true), style.Padding(space(4.5), space(4.5), space(1), space(4.5)))
	app.commitList()
}

// changesList is a list of rows that open a scope. The row of the open
// scope shows in the accent color while the list has the focus, and in
// gray without it.
func (app *app) changesList(rows func() []changeRow) *ui.ListElement[changeRow, string] {
	chosen := bound(func() string { return app.chosen.Get().Key() })
	focused := ui.NewSignal(false)
	list := ui.List(rows, func(row changeRow) string { return row.key }, func(row changeRow, lr ui.ListRow) {
		app.changeItem(row, lr, func() bool { return focused.Get() && lr.Selected() })
	}).Select(chosen).RowLabel(func(row changeRow) string { return row.text }).
		Header(func(row changeRow) bool { return row.kind == noteRow }).
		RowStyle(style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Gap(space(2)), style.Padding(space(1.5), space(2)), style.Radius(radiusControl)))
	list.OnFocus(func(in bool) { focused.Set(in) })
	list.OnChange(func() {
		all := rows()
		index := slices.IndexFunc(all, func(row changeRow) bool { return row.key == chosen.Peek() })
		if index >= 0 && chosen.Peek() != app.chosen.Get().Key() {
			app.setScope(all[index].scope)
		}
	})
	return list
}

// uncommittedRow is the row of the uncommitted changes, above the list of
// commits. Down and End go on into the commits.
func (app *app) uncommittedRow() {
	scope := gitx.Scope{Kind: gitx.ScopeUncommitted}
	row := changeRow{kind: scopeRow, key: scope.Key(), text: "Uncommitted changes", icon: editIcon, scope: scope}
	list := app.changesList(func() []changeRow { return []changeRow{row} })
	list.Label("Uncommitted changes").FocusRing(false).FocusBind(app.focus, "uncommitted").OnKey(func(ev ui.KeyEvent) bool {
		if ev.Mods != 0 || ev.Key != ui.KeyDown && ev.Key != ui.KeyEnd {
			return false
		}
		rows := slices.DeleteFunc(app.changeRows(), func(row changeRow) bool { return row.kind == noteRow })
		if len(rows) == 0 {
			return true
		}
		to := rows[0]
		if ev.Key == ui.KeyEnd {
			to = rows[len(rows)-1]
		}
		app.setScope(to.scope)
		app.focus.Set("commits")
		return true
	})
}

// commitList lists all the changes of the branch or range and its
// commits. It makes only the rows in view, and reads the next page of
// commits as the list scrolls near the last one read.
func (app *app) commitList() {
	list := app.changesList(app.changeRows).NearEnd(commitsAhead).MoveAnimation(ui.Snappy).EndReached(func(last int) {
		if last -= len(app.changesAbove()); app.commits.Get().more(last) {
			app.readCommitPage(last)
		}
	}).Style(style.Grow(1), style.Shrink(1), style.MinHeight(0), style.Width(style.Fill), style.Padding(space(0.5), space(2.5), space(2.5), space(2.5)), style.Gap(space(0.5)))
	list.Label("Commits").FocusRing(false).FocusBind(app.focus, "commits")
	ui.Watch(func() string { return app.commits.Get().key }, func(_, _ string) { list.ScrollTo(0, style.Start) })
}

// changeItem makes the content of a row that opens a scope, in the look of
// a sidebar item: the icon, the label, then its marks. accent tells
// whether the list paints the row in the accent color.
func (app *app) changeItem(row changeRow, lr ui.ListRow, accent func() bool) {
	if row.kind == noteRow {
		app.noteItem(row)
		return
	}
	ui.Icon(row.icon).Style(style.FontSize(iconTool), style.TextColor(style.Palette.Accent), style.When(accent, style.TextColor(style.Palette.AccentText)))
	ui.Text(row.text).Style(style.Grow(1), style.SingleLine(true))
	rowEnd(accent, func() {
		app.scopeMark(row.scope)
		if row.badge != "" {
			badge(row.badge)
		}
		if !row.when.IsZero() {
			ageText(row.when).Style(style.SingleLine(true), style.NoShrink(true))
		}
	})
	if row.tooltip != "" {
		lr.Element().Tooltip(row.tooltip)
	}
	if row.kind == commitRow {
		lr.Element().ContextMenu(func(m *ui.Menu) {
			app.menuItem(m, "Copy Commit Hash", func() { ui.Current().WriteClipboard(row.scope.Commit) })
			app.menuItem(m, "Copy Subject", func() { ui.Current().WriteClipboard(row.text) })
		})
	}
}

func (app *app) noteItem(row changeRow) {
	if !row.failed {
		caption(row.text)
		return
	}
	ui.Column().Style(style.Gap(space(1)), style.Shrink(1)).Children(func() {
		errorText(row.text)
		if row.retry {
			textLink("Try again", style.FontSize(fontSmall)).Style(style.AlignSelf(style.Start)).OnClick(func() { app.readCommitPage(app.commits.Get().failedAt) })
		}
	})
}

// scopeMark shows in the row of scope s in the list of changes what its
// review has new: a spinner while the agent writes the overview, and a dot
// while a run ended that the user did not see.
func (app *app) scopeMark(scope gitx.Scope) {
	type marks struct {
		overview targetState
		unseen   bool
	}
	read := func() marks {
		rev := app.reviews.Get().Kept(app.repo.Get().Root, scope)
		if rev == nil {
			return marks{}
		}
		return marks{app.targets.state(rev, review.TargetOverview), app.targets.unseenIn(rev)}
	}
	ui.DynamicOn(read, func(m marks) {
		switch {
		case m.overview.status == targetRunning:
			smallSpinner().Tooltip("Writing the overview")
		case m.overview.unseen && m.overview.status == targetFailed:
			unseenDot(style.Palette.Danger, "The overview failed")
		case m.overview.unseen:
			unseenDot(style.Palette.Accent, "The overview is ready")
		case m.unseen:
			unseenDot(style.Palette.Accent, "New answers")
		}
	})
}

func unseenDot(color style.Color, tip string) {
	const size = 8
	ui.Box().Style(style.Width(size), style.Height(size), style.NoShrink(true), style.Radius(float32(size)/2), style.Background(color)).Tooltip(tip)
}

// targetMark shows the state of a run target in a row that links to it:
// a spinner while the agent writes it, "failed" or "stopped" when its
// latest answer did not come, and a dot while the user did not see the end
// of its run.
func (app *app) targetMark(target string) {
	ui.DynamicOn(func() targetState { return app.state(target) }, func(state targetState) {
		switch state.status {
		case targetQueued, targetRunning:
			smallSpinner()
			return
		case targetFailed:
			ui.Text("failed").Style(style.FontSize(fontTiny), style.TextColor(style.Palette.Danger))
		case targetStopped:
			smallCaption("stopped")
		case targetIdle, targetAnswered:
		}
		if state.unseen {
			unseenDot(style.Palette.Accent, "New answer")
		}
	})
}

// changeKind is what a row of the list of changes shows.
type changeKind uint8

const (
	scopeRow changeKind = iota
	commitRow
	// noteRow is under the commits: that there are none, or an error.
	noteRow
)

// changeRow is a row of the list of changes.
type changeRow struct {
	kind    changeKind
	key     string
	text    string
	icon    *ui.SVG
	scope   gitx.Scope
	tooltip string
	badge   string
	// when is the time of a commit, zero for the other rows.
	when time.Time
	// failed is set on a note that tells an error, and retry when the
	// reader can try again.
	failed, retry bool
}

// changeRows are the rows of the list of commits: those above the
// commits, the commits, and the note under them.
func (app *app) changeRows() []changeRow {
	rows := app.changesAbove()
	for _, cm := range app.commits.Get().rows {
		scope := gitx.Scope{Kind: gitx.ScopeCommit, Commit: cm.SHA}
		rows = append(rows, changeRow{
			kind: commitRow, key: scope.Key(), text: cm.Subject, icon: commitIcon, scope: scope, when: cm.Time,
			tooltip: cm.Short + "  " + cm.Subject + "\n" + cm.Author + ", " + cm.Time.Format("2006-01-02 15:04"),
		})
	}
	return append(rows, app.commitsNote()...)
}

// changesAbove are the rows of the list of changes above the commits.
func (app *app) changesAbove() []changeRow {
	if scope, ok := app.cmpr.Get().allScope(); ok && len(app.commits.Get().rows) > 0 {
		return []changeRow{{kind: scopeRow, key: scope.Key(), text: "All changes", icon: layersIcon, scope: scope, tooltip: scope.Label(), badge: fmt.Sprint(app.commits.Get().total)}}
	}
	return nil
}

// commitsNote is the row under the commits, if any.
func (app *app) commitsNote() []changeRow {
	switch {
	case app.commits.Get().err != "" && len(app.commits.Get().rows) > 0:
		return []changeRow{{kind: noteRow, key: "note", text: "Could not list more commits: " + app.commits.Get().err, failed: true, retry: true}}
	case app.commits.Get().err != "":
		return []changeRow{{kind: noteRow, key: "note", text: "Could not list the commits: " + app.commits.Get().err, failed: true}}
	case len(app.commits.Get().rows) == 0:
		return []changeRow{{kind: noteRow, key: "note", text: "No commits"}}
	}
	return nil
}

// commitsTitle names the commit list.
func (app *app) commitsTitle() string {
	switch {
	case app.cmpr.Get().rng != nil:
		return "Commits in " + app.cmpr.Get().rng.Label()
	case app.cmpr.Get().commitBase() != "":
		return "Commits on " + app.cmpr.Get().headBranch()
	}
	return "Recent commits on " + app.cmpr.Get().headBranch()
}

// scopeHeader names the changes under review, above their review.
func (app *app) scopeHeader() {
	label := app.scopeLabel
	ui.Column().Style(style.Gap(space(0.5)), style.Padding(space(2.5), space(4)), style.NoShrink(true), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
		ui.Row().Style(style.Gap(space(1.5)), style.Align(style.Center)).Children(func() {
			ui.Text(label).Style(style.FontWeight(style.Bold), style.SingleLine(true), style.Shrink(1)).Tooltip(label)
			ui.Show(app.loader.switching, func() { smallSpinner().Label("Reading changes") })
		})
		ui.DynamicOn(app.changeTotals, func(totals changeTotals) {
			if totals.files == 0 {
				return
			}
			ui.ButtonBase().Style(style.Gap(space(2)), style.Radius(radiusSmall), style.Justify(style.Start), style.Hover(style.Background(style.Palette.SurfaceHover))).
				Label("Changed files").Tooltip("Open all files diff").OnClick(func() { app.openPage(page{kind: kindAll}) }).Children(func() {
				smallCaption(plural(totals.files, "file"))
				diffStat(totals.additions, totals.deletions).Style(style.FontSize(fontTiny))
				smallCaption(fmt.Sprintf("%d of %d viewed", totals.viewed, totals.files))
			})
		})
	})
}

// navSidebar is a sidebar whose items open pages. items makes its items
// with end, which makes what follows the label of the item of a page.
func (app *app) navSidebar(items func(end func(item page, fn func()))) ui.Element {
	chosen := bound(func() string {
		// A file is a row of the Code tab only. The other tabs keep the row
		// it was opened from.
		here := app.nav.Get()
		if here.tab == tabCode {
			return here.page.String()
		}
		return here.from.String()
	})
	focused := ui.NewSignal(false)
	end := func(item page, fn func()) {
		rowEnd(func() bool { return focused.Get() && chosen.Get() == item.String() }, fn)
	}
	bar := ui.Sidebar(chosen, func() { items(end) })
	// The sidebar hears OnFocus itself, for the color of the chosen row.
	ui.Watch(bar.Focused, func(in, _ bool) { focused.Set(in) })
	return bar.Style(sidebarBackground()).
		OnChange(func() { app.goTo(parsePage(chosen.Peek())) })
}

// tabs are the tabs of the sidebar, under the changes they are about.
func (app *app) tabs() {
	chosen := bound(func() int { return int(app.nav.Get().tab) })
	names := []string{"Walkthrough", "Code", "Comments"}
	ui.Row().Style(style.Padding(space(2.5), space(2.5), 0, space(2.5)), style.NoShrink(true)).Children(func() {
		bar := ui.Segmented(chosen, names...)
		bar.Label("Sidebar").Style(style.Width(style.Fill), style.FontSize(fontSmall)).
			OnChange(func() { app.openTab(tab(chosen.Peek())) })
		for index, id := range []string{"go-overview", "go-all", "go-threads"} {
			bar.Choice(index).Style(style.Basis(style.Auto), style.Grow(1), style.Shrink(1), style.Padding(space(1), space(1.5)), style.Gap(space(1))).
				Tooltip(func() string { return app.keyTip(names[index], id) })
		}
		bar.Choice(int(tabWalkthrough)).Children(func() { app.targetMark(review.TargetOverview) })
		bar.Choice(int(tabComments)).Children(func() { countBadge(app.openComments) })
	})
	ui.DynamicOn(func() tab { return app.nav.Get().tab }, func(tab tab) {
		switch tab {
		case tabWalkthrough:
			app.walkNav()
		case tabCode:
			app.fileNav()
		case tabComments:
			app.commentNav()
		}
	})
}

func (app *app) walkNav() {
	app.navSidebar(func(end func(page, func())) {
		ui.SidebarItem(overview.String(), overviewIcon, "Overview").Children(func() {
			end(overview, func() { app.targetMark(review.TargetOverview) })
		}).ContextMenu(func(m *ui.Menu) {
			app.cmdMenu(m, "", "explain", "stop-overview", "regenerate-overview", "overview-log", "", "start-over")
		})
		ui.For(app.walkItems, func(item walkItem) string { return item.id }, func(item walkItem) {
			to := page{kindWalk, item.id}
			ui.SidebarItem(to.String(), nil, strings.Repeat("    ", item.depth)+excerpt(item.title, 36)).Tooltip(item.title).Children(func() {
				end(to, func() { app.targetMark(item.id) })
			}).ContextMenu(func(m *ui.Menu) {
				app.cmdMenu(m, item.id, "stop-walk", "regenerate-walk", "walk-log", "", "delete-walk")
			})
		})
	}).Style(style.Grow(1), style.Shrink(1), style.MinHeight(0)).Label("Walkthrough")
}

func (app *app) commentNav() {
	app.navSidebar(func(end func(page, func())) {
		threads := page{kind: kindThreads}
		ui.SidebarItem(threads.String(), messageIcon, "Questions & comments").Children(func() {
			end(threads, func() { countBadge(func() int { return len(app.rev.Get().Threads) }) })
		})
		feedback := page{kind: kindFeedback}
		ui.SidebarItem(feedback.String(), sendIcon, "Feedback").Children(func() {
			end(feedback, func() { countBadge(app.feedbackCount) })
		})
	}).Style(style.Grow(1), style.Shrink(1), style.MinHeight(0)).Label("Comments")
}

// openComments counts the comments that are not resolved.
func (app *app) openComments() int {
	count := 0
	for _, thread := range app.rev.Get().Threads {
		if !thread.Resolved && len(thread.Messages) > 0 {
			count++
		}
	}
	return count
}

func (app *app) feedbackCount() int {
	return len(review.ExportedThreads(app.rev.Get(), review.ExportOptions{}))
}

// walkItem is a walk in the sidebar, indented under the one it goes
// deeper into.
type walkItem struct {
	id, title string
	depth     int
}

// walkItems are the walks of the overview version on screen, in the order
// the sidebar lists them.
func (app *app) walkItems() []walkItem {
	var items []walkItem
	var under func(parent string, depth int)
	under = func(parent string, depth int) {
		for _, w := range app.rev.Get().Walks {
			if w.Parent != parent || w.Question != "" {
				continue
			}
			items = append(items, walkItem{w.ID, app.rev.Get().WalkTitle(w), depth})
			if depth < 8 {
				under(w.ID, depth+1)
			}
		}
	}
	top := ""
	if ov := app.versionOn(app.nav.Get().from); ov != nil {
		top = ov.ID
	}
	under(top, 1)
	return items
}

// groupItem is a group of files in the sidebar. The flat list has one
// group without an id.
type groupItem struct {
	id, title string
	files     int
	first     bool
}

// groupItems are the groups of files the sidebar lists.
func (app *app) groupItems() []groupItem {
	if app.cfg.Get().FlatFiles {
		return []groupItem{{first: true}}
	}
	var items []groupItem
	for gi, g := range app.groups() {
		item := groupItem{id: app.groupID(gi), title: g.Title, first: gi == 0}
		for _, f := range g.Files {
			if app.listed(f) {
				item.files++
			}
		}
		if item.files > 0 {
			items = append(items, item)
		}
	}
	return items
}

// fileItem is a file in the sidebar.
type fileItem struct {
	path                          string
	threads, additions, deletions int
	viewed                        bool
	// folder is set where the folder shows under the name, in the flat
	// list.
	folder bool
}

// fileItems are the files the sidebar lists in the group, all the files
// for the flat list.
func (app *app) fileItems(group string) []fileItem {
	files := app.groupFiles(group)
	if group == "" {
		files = app.fileNames()
	}
	threads := app.rev.Get().ThreadCounts()
	var items []fileItem
	for _, f := range files {
		if !app.listed(f) {
			continue
		}
		item := app.fileItem(f, threads)
		item.folder = group == "" && path.Dir(f) != "."
		items = append(items, item)
	}
	return items
}

func (app *app) fileItem(file string, threads map[string]int) fileItem {
	item := fileItem{path: file, threads: threads[file], viewed: app.rev.Get().Viewed[file]}
	if diff := app.loaded.Get().diffs[file]; diff != nil {
		item.additions, item.deletions = diff.change.Additions, diff.change.Deletions
	}
	return item
}

// fileNav lists the files, by path or in their groups, under the switches
// that choose how.
func (app *app) fileNav() {
	ui.Column().Style(style.Padding(0, space(2.5)), style.NoShrink(true)).Children(func() {
		sidebarHeading("Files", func() {
			app.cmdSegmented([]string{"flat-files", "grouped-files"}, "Flat", "Grouped").Label("List files").Style(style.FontSize(fontTiny))
		})
		ui.Row().Style(style.Padding(0, space(2), space(1), space(2))).Children(func() {
			app.cmdCheckbox("hide-viewed", "show-viewed", "", "Hide viewed files").Style(style.FontSize(fontSmall))
		})
	})
	app.navSidebar(func(end func(page, func())) {
		ui.SidebarItem(page{kind: kindAll}.String(), filesIcon, "All files diff")
		ui.For(app.groupItems, func(g groupItem) string { return g.id }, func(g groupItem) {
			files := func() {
				ui.For(func() []fileItem { return app.fileItems(g.id) }, func(f fileItem) string { return f.path }, func(f fileItem) {
					item := app.fileNavItem(f, end)
					if g.id != "" {
						item.Level(2)
					}
				})
			}
			if g.id == "" {
				files()
				return
			}
			if !g.first {
				ui.Box().Style(style.Height(space(1.5)), style.NoShrink(true))
			}
			app.groupNavItem(g, end)
			ui.Show(func() bool { return !app.groupsFolded.Has(g.id) }, files)
		})
		ui.Show(func() bool {
			return len(app.loaded.Get().files) > 0 && !slices.ContainsFunc(app.loaded.Get().files, func(f gitx.FileChange) bool { return app.listed(f.Path) })
		}, func() { caption("All files are viewed.").Style(style.Padding(space(1), space(3))) })
		ui.Show(app.loader.firstLoad, func() { activityLine("Reading changes…").Style(style.Padding(space(2), space(3))) })
	}).Style(style.Grow(1), style.Shrink(1), style.MinHeight(0)).Label("Files").FocusBind(app.focus, "files").OnKey(app.foldKey)
}

// foldKey closes and opens the group chosen with Left and Right, as in a
// tree.
func (app *app) foldKey(ev ui.KeyEvent) bool {
	id, ok := app.targetGroup()
	if !ok || ev.Mods != 0 || ev.Key != ui.KeyLeft && ev.Key != ui.KeyRight {
		return false
	}
	app.groupsFolded.Set(id, ev.Key == ui.KeyLeft)
	return true
}

// groupNavItem is the title of a group in the sidebar. Choosing it opens
// the group page, and its chevron shows and hides the group's files.
func (app *app) groupNavItem(group groupItem, end func(page, func())) {
	to := page{kindGroup, group.id}
	open := func() bool { return !app.groupsFolded.Has(group.id) }
	label := func() string {
		if open() {
			return "Hide files"
		}
		return "Show files"
	}
	ui.SidebarItem(to.String(), nil, group.title).Tooltip(group.title).Style(style.FontSize(fontSmall), style.FontWeight(style.Bold)).Expanded(open).
		ContextMenu(func(m *ui.Menu) { app.cmdMenu(m, group.id, "mark-group-viewed", "mark-group-not-viewed") }).
		Children(func() {
			end(to, func() {
				smallCaption(fmt.Sprint(group.files))
				ghostButton().Style(style.Padding(space(0.5))).Label(label).Tooltip(label).
					OnClick(func() { app.groupsFolded.Toggle(group.id) }).
					Children(func() { disclosureArrow(open) })
			})
		})
}

// fileMenu is the context menu of a file: the commands on it, and the
// items that copy its path and show it in the file manager.
func (app *app) fileMenu(menu *ui.Menu, file string) {
	app.cmdMenu(menu, file, "comment-file", "mark-viewed", "mark-not-viewed")
	menu.Separator()
	app.menuItem(menu, "Copy Path", func() { ui.Current().WriteClipboard(file) })
	abs := filepath.Join(app.repo.Get().Root, file)
	// A deleted file is not on disk to show.
	if _, err := os.Stat(abs); err == nil {
		app.menuItem(menu, "Show in "+app.platform.fileManager, func() { mygo.Shell.ShowItemInFolder(abs) })
	}
}

// fileNavItem is a file in the sidebar, with the number of threads on it.
// In the flat list, the file's folder shows on a second line under its
// name.
func (app *app) fileNavItem(file fileItem, end func(page, func())) ui.Element {
	to := page{kindFile, file.path}
	item := ui.SidebarItem(to.String(), nil, path.Base(file.path)).Tooltip(file.path).ContextMenu(func(m *ui.Menu) { app.fileMenu(m, file.path) })
	if file.viewed {
		item.Style(style.When(func() bool { return app.page() != to }, style.TextColor(style.Palette.TextMuted)))
	}
	marks := func() {
		if file.threads > 0 {
			badge(fmt.Sprint(file.threads))
		}
		if file.additions+file.deletions > 0 {
			diffStat(file.additions, file.deletions).Style(style.FontSize(fontTiny))
		}
		if file.viewed {
			ui.Icon(checkIcon).Style(style.FontSize(iconSmall), style.TextColor(style.Palette.Success)).Label("Viewed")
		}
	}
	if file.folder {
		// SidebarItem makes the name first, so the name takes the first
		// cell and the marks after it the second. The marks keep their
		// width, and the name is cut only when the row is too narrow.
		item.Style(style.Columns(style.Tracks(style.Fr(1), style.FitContent())), style.Align(style.Center), style.GapY(space(0.25)))
	}
	return item.Children(func() {
		end(to, marks)
		if file.folder {
			// Opacity keeps the row's text color, so the folder stays
			// readable on the accent of the chosen row.
			ui.Text(path.Dir(file.path)).TruncateStart().Style(style.FontSize(fontTiny), style.Opacity(0.7), style.SingleLine(true), style.ColumnStart(1), style.RowStart(2))
		}
	})
}

// mainKey is what the main part of the window shows: a page of a review,
// or why the changes could not be read.
type mainKey struct {
	rev     *review.Review
	page    page
	loadErr string
}

func (app *app) main() {
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.DynamicOn(func() mainKey { return mainKey{app.rev.Get(), app.page(), app.loaded.Get().loadErr} }, func(key mainKey) {
			if key.loadErr != "" {
				errorState("Could not read the changes", key.loadErr)
				return
			}
			switch key.page.kind {
			case kindOverview:
				app.overviewPage(key.page.key)
			case kindThreads:
				app.threadsPage()
			case kindFeedback:
				app.feedbackPage()
			case kindAll:
				app.allPage()
			case kindArchived:
				app.archivedPage(key.page.key)
			case kindFile:
				app.filePage(key.page.key)
			case kindWalk:
				app.walkPage(key.page.key)
			case kindGroup:
				app.groupPage(key.page.key)
			}
		})
	})
}

// saveNotice says that the review or the settings could not be saved,
// above every page, until a later save works.
func (app *app) saveNotice() {
	ui.Show(func() bool { return app.saveErr.Get() != "" }, func() {
		ui.Column().Style(style.Gap(space(0.5)), style.Padding(space(2), space(3.5)), style.Background(style.Palette.Danger.Alpha(tintFill)), style.BorderColor(style.Palette.Danger), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			ui.Text("Could not save your changes. AgentDiff tries again on the next change.").Style(style.FontWeight(style.Bold))
			caption(app.saveErr).Selectable()
		})
	})
}

// ageText shows how long ago when was, and keeps it up to date.
func ageText(when time.Time) ui.Element {
	ctx := ui.Current()
	now := ui.NewSignal(ctx.Now())
	var cancel, tick func()
	tick = func() {
		now.Set(ctx.Now())
		cancel = ctx.After(time.Minute, tick)
	}
	cancel = ctx.After(time.Minute, tick)
	ui.OnCleanup(func() { cancel() })
	return smallCaption(func() string { return age(when, now.Get()) })
}

// age is how long before now when was, in a few characters.
func age(when, now time.Time) string {
	elapsed := now.Sub(when)
	switch {
	case elapsed < time.Minute:
		return "now"
	case elapsed < time.Hour:
		return fmt.Sprintf("%dm", int(elapsed.Minutes()))
	case elapsed < 24*time.Hour:
		return fmt.Sprintf("%dh", int(elapsed.Hours()))
	case elapsed < 30*24*time.Hour:
		return fmt.Sprintf("%dd", int(elapsed.Hours()/24))
	case elapsed < 365*24*time.Hour:
		return when.Format("Jan 2")
	}
	return when.Format("Jan 2006")
}

func plural(count int, noun string) string {
	if count == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", count, noun)
}
