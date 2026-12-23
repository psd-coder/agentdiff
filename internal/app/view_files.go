package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
	"github.com/psd-coder/agentdiff/internal/store"
)

const (
	threadCardHeight = 58
	// diffLineHeight makes the lines of a diff 20 DIPs high at the font size
	// of the editor, 13. MyGo takes the height of a card's diff from lines
	// rounded to whole pixels of a 1x screen, so a height with a fraction
	// leaves a gap at the end of the card on a Retina screen.
	diffLineHeight = 20.0 / 13
	cardBorder     = 1
	cardRadius     = 8
	cardGap        = 24
	// pageInset is how far the content of a page is from its sides.
	pageInset = 12
	// wideHeader is the width from which the header of a file page has room
	// for the whitespace button next to the button that comments on the
	// selected lines.
	wideHeader = 740
	// bigFileLines is how many changed lines fold a card from the start:
	// an open card lays out all its lines in each frame.
	bigFileLines = 1000
)

func (app *app) filePage(file string) {
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.DynamicOn(func() *fileDiff { return app.loaded.Get().diffs[file] }, func(diff *fileDiff) {
			if diff == nil {
				emptyState("File not in this scope", file)
				return
			}
			app.fileHeader(diff, true)
			app.fileThreads(file)
			app.diffBody(diff, false)
		})
	})
}

func (app *app) groupPage(id string) {
	type groupModel struct {
		title, summary string
	}
	read := func() groupModel {
		index, ok := app.groupIndex(id)
		if !ok {
			return groupModel{}
		}
		group := app.groups()[index]
		return groupModel{fmt.Sprintf("%d. %s", index+1, group.Title), group.Summary}
	}
	rows := func() []pageRow { return app.cardRows([]pageRow{{kind: titleRow}}, app.groupFiles(id)) }
	app.cardList(page{kindGroup, id}, rows, func(pageRow) {
		diffPageHeader().Style(style.Align(style.Start)).Children(func() {
			ui.Column().Style(style.Gap(space(1.5)), style.Grow(1), style.Shrink(1)).Children(func() {
				ui.DynamicOn(read, func(group groupModel) {
					heading(group.title)
					if group.summary != "" {
						ui.Text(group.summary).Style(style.TextColor(style.Palette.TextMuted))
					}
				})
			})
			app.cmdButton("mark-group-viewed", id, "Mark all as viewed")
			app.cmdButton("mark-group-not-viewed", id, "Mark all as not viewed")
			app.diffOptions()
		})
	})
}

// allPage shows the diff of every file of the scope, in the order the
// sidebar lists them.
func (app *app) allPage() {
	rows := func() []pageRow {
		rows := []pageRow{{kind: titleRow}}
		if app.cfg.Get().FlatFiles {
			return app.cardRows(rows, app.fileNames())
		}
		for i, g := range app.groups() {
			rows = app.cardRows(append(rows, pageRow{kind: groupRow, title: fmt.Sprintf("%d. %s", i+1, g.Title)}), g.Files)
		}
		return rows
	}
	app.cardList(page{kind: kindAll}, rows, func(r pageRow) {
		if r.kind == groupRow {
			cardTitle(r.title).Style(style.Padding(space(1), space(5), cardGap/2, space(5)))
			return
		}
		diffPageHeader().Style(style.Align(style.Center)).Children(func() {
			heading("All files diff")
			ui.DynamicOn(app.changeTotals, func(totals changeTotals) {
				ui.Textf("%d files", totals.files).Style(style.TextColor(style.Palette.TextMuted))
				diffStat(totals.additions, totals.deletions)
			})
			ui.Spacer()
			app.cmdButton("mark-all-viewed", "", "Mark all as viewed")
			app.cmdButton("mark-all-not-viewed", "", "Mark all as not viewed")
			app.diffOptions()
		})
	})
}

func diffPageHeader() ui.Element {
	return ui.Row().Style(style.Gap(space(3)), style.Padding(space(4), space(5)), style.Margin(0, 0, cardGap/2, 0), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0))
}

type rowKind uint8

const (
	titleRow rowKind = iota
	groupRow
	headRow
	bodyRow
	gapRow
)

// pageRow is a row of a page of file cards. A card is two rows, its header
// and its diff, so that the list can pin the header while the diff
// scrolls under it. A gap row after each card is a header as well, so
// that it pushes the pinned header away at the end of its card.
type pageRow struct {
	kind  rowKind
	title string
	file  string
	diff  *fileDiff
}

// cardRows adds the rows of the cards of the files to rows: a header, the
// diff of a file not folded, and a gap.
func (app *app) cardRows(rows []pageRow, files []string) []pageRow {
	for _, f := range files {
		diff := app.loaded.Get().diffs[f]
		if diff == nil {
			continue
		}
		rows = append(rows, pageRow{kind: headRow, file: f, diff: diff})
		if !app.isFolded(f) {
			rows = append(rows, pageRow{kind: bodyRow, file: f, diff: diff})
		}
		rows = append(rows, pageRow{kind: gapRow, file: f})
	}
	return rows
}

// cardKey names a row of a page of file cards, for the list to keep it.
type cardKey struct {
	kind        rowKind
	title, file string
}

// cardList shows the cards of a page, making only the rows in view, as a
// page with thousands of changed lines lays out slowly. other makes the
// rows that are not cards.
func (app *app) cardList(page page, rows func() []pageRow, other func(pageRow)) {
	var list *ui.ListElement[pageRow, cardKey]
	scroll := app.scrollOf(page.String())
	key := func(r pageRow) cardKey { return cardKey{r.kind, r.title, r.file} }
	list = ui.List(rows, key, func(r pageRow, lr ui.ListRow) {
		switch r.kind {
		case headRow:
			head := lr.Element()
			app.cardHead(r, ui.NewMemo(func() headPlace {
				// The place of the header changes with these two.
				scroll.Y()
				height := head.Size().Get().Height
				above := list.LayoutBounds().Y - head.LayoutBounds().Y
				return headPlace{pinned: height > 0 && above >= 0, pushed: height > 0 && above > 0}
			}))
			app.keepFoldedInView(r.file, func() {
				if lr.Element().LayoutBounds().Y <= list.LayoutBounds().Y {
					list.ScrollTo(lr.Index(), style.Start)
				}
			})
		case bodyRow:
			ui.Column().Style(style.Padding(0, pageInset)).Children(func() {
				ui.Column().Style(style.BorderColor(style.Palette.Border), style.BorderWidth(0, cardBorder, cardBorder, cardBorder), style.Radius(0, 0, cardRadius, cardRadius), style.Overflow(style.Clip)).Children(func() {
					app.fileThreads(r.file)
					app.diffBody(r.diff, true)
				})
			})
		case gapRow:
			ui.Box().Style(style.Height(cardGap), style.Background(style.Palette.Background))
		default:
			other(r)
		}
	}).Header(func(r pageRow) bool { return r.kind == headRow || r.kind == gapRow }).Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill))
	list.TrackScroll(scroll).Focusable().FocusRing(false)
	app.takePageFocus(func() { list.Focus() })
}

// keepFoldedInView calls show as the card of the file folds. A card folded
// under its pinned header would leave the page where its diff ended.
func (app *app) keepFoldedInView(file string, show func()) {
	first := true
	ui.Watch(func() bool { return app.isFolded(file) }, func(folded, _ bool) {
		if folded && !first {
			show()
		}
		first = false
	})
}

// headPlace is where the header of a card is. The list pins a header at
// its top, and pushes it up at the end of its card.
type headPlace struct{ pinned, pushed bool }

// cardHead is the header of a card. It is square at its top while the list
// pins it, and at its bottom while its diff shows under it. The background
// keeps the diff that scrolls under it out of its rounded corners.
func (app *app) cardHead(row pageRow, place *ui.Memo[headPlace]) {
	ui.Column().Style(style.Padding(0, pageInset), style.Background(style.Palette.Background)).Children(func() {
		head := app.fileHeader(row.diff, false)
		head.Style(
			style.BorderWidth(cardBorder), style.BorderColor(style.Palette.Border),
			style.Dynamic(func() style.Attr {
				var top, bottom float32
				if !place.Get().pinned {
					top = cardRadius
				}
				if place.Get().pushed || app.isFolded(row.file) {
					bottom = cardRadius
				}
				return style.Radius(top, top, bottom, bottom)
			}),
			// The line under the top bar of the page is the top border of a
			// pinned header.
			style.When(func() bool { return place.Get().pinned }, style.BorderWidth(0, cardBorder, cardBorder, cardBorder), style.PaddingTop(space(2)+cardBorder)),
		)
	})
}

func statusLabel(fileChange gitx.FileChange) string {
	switch {
	case fileChange.Untracked:
		return "new, untracked"
	case fileChange.Status == gitx.StatusRenamed:
		return "renamed from " + fileChange.OldPath
	case fileChange.Status == gitx.StatusCopied:
		return "copied from " + fileChange.OldPath
	}
	return string(fileChange.Status)
}

func (app *app) fileHeader(diff *fileDiff, onPage bool) ui.Element {
	change := diff.change
	head := ui.Row().Style(style.Gap(space(2.5)), style.Padding(space(2), space(3)), style.Align(style.Center), style.Background(style.Palette.Surface))
	if onPage {
		head.Style(style.BorderWidth(0, 0, 1, 0), style.BorderColor(style.Palette.Border))
	}
	return head.Children(func() {
		if onPage {
			ui.Text(change.Path).TruncateStart().Style(style.Font(monoFont), style.FontWeight(style.Bold), style.SingleLine(true), style.Shrink(1)).Selectable()
		} else {
			app.foldButton(change.Path)
			textLink(change.Path, style.Font(monoFont), style.FontWeight(style.Bold), style.TextColor(style.Palette.Text)).Tooltip("Open the file on its own page").
				OnClick(func() { app.goTo(page{kindFile, change.Path}) })
		}
		ui.Badge(statusLabel(change))
		diffStat(change.Additions, change.Deletions).Style(style.FontSize(fontSmall))
		// The hint takes the room the rest leaves, so it never cuts the path.
		ui.Show(func() bool { return diff.state() != nil && !diff.selected.Get().any }, func() {
			smallCaption("Click a line number, then Shift+click another to select a range").Style(style.SingleLine(true), style.Grow(1), style.Width(0))
		}, func() { ui.Spacer() })
		ui.DynamicOn(diff.selected.Get, func(sel selectedLines) {
			if !sel.any {
				return
			}
			label := fmt.Sprintf("Comment on line %d", sel.lines.Start+1)
			if sel.lines.End > sel.lines.Start {
				label = fmt.Sprintf("Comment on lines %d–%d", sel.lines.Start+1, sel.lines.End+1)
			}
			app.cmdButton("comment-lines", change.Path, label)
		})
		app.cmdButton("comment-file", change.Path, "Comment on file")
		if onPage {
			ui.Show(func() bool { return !diff.selected.Get().any || head.Size().Get().Width >= wideHeader }, app.whitespaceToggle)
			app.layoutSwitch()
		}
		app.cmdCheckbox("mark-viewed", "mark-not-viewed", change.Path, "Viewed")
	})
}

// foldButton folds the card of the file to its header, or unfolds it.
func (app *app) foldButton(file string) {
	named := func(open, folded string) func() string {
		return func() string {
			if app.isFolded(file) {
				return folded
			}
			return open
		}
	}
	open := func() bool { return !app.isFolded(file) }
	ghostButton().Expanded(open).Label(named("Fold", "Unfold")).Tooltip(named("Fold the diff", "Unfold the diff")).
		OnClick(func() { app.setFolded(file, !app.isFolded(file)) }).
		Children(func() { disclosureArrow(open) })
}

// diffOptions set how every diff in the app shows its changes.
func (app *app) diffOptions() {
	app.whitespaceToggle()
	app.layoutSwitch()
}

func (app *app) whitespaceToggle() {
	app.cmdToggle("ignore-whitespace", "show-whitespace", whitespaceIcon, "Ignore whitespace")
}

// layoutSwitch picks split or unified diffs, for every diff in the app.
func (app *app) layoutSwitch() {
	app.cmdSegmented([]string{"split-diffs", "unified-diffs"}, "Split", "Unified").Label("Diff layout")
}

func (app *app) fileThreads(file string) {
	ids := func() []string {
		var ids []string
		for _, th := range app.rev.Get().ThreadsOn(file) {
			if th.Anchor.Kind == review.AnchorFile && (len(th.Messages) > 0 || th.ID == app.threadID()) {
				ids = append(ids, th.ID)
			}
		}
		return ids
	}
	ui.Show(func() bool { return len(ids()) > 0 }, func() {
		ui.Column().Style(style.Gap(space(1.5)), style.Padding(space(2), space(3))).Children(func() {
			ui.For(ids, itself, app.threadCard)
		})
	})
}

func (app *app) lineThread(file string, lines editor.DiffLineRange) {
	side := sideOf(lines.Side)
	start, end := lines.Start+1, lines.End+1
	app.newThread(review.Anchor{
		Kind: review.AnchorLines, File: file, Side: side, Start: start, End: end,
		Quote: app.quoteLines(file, side, start, end),
	})
}

// bodyModel is what the body of a file shows, in a layout.
type bodyModel struct {
	fileBody
	unified bool
}

func (app *app) diffBody(diff *fileDiff, fit bool) {
	ui.DynamicOn(func() bodyModel { return bodyModel{diff.body.Get(), app.cfg.Get().Unified} }, func(body bodyModel) {
		switch {
		case body.loading:
			activityLine("Loading…").Style(style.Padding(space(4)))
		case body.err != "":
			ui.Text(body.err).Style(style.Padding(space(4)), style.TextColor(style.Palette.TextMuted))
		case body.state != nil:
			app.diffView(diff, body, fit)
		}
	})
}

func (app *app) diffView(diff *fileDiff, body bodyModel, fit bool) {
	state, file := body.state, diff.change.Path
	state.FitContent, state.ScrollPastEnd = fit, !fit
	state.Layout = editor.DiffSplit
	if body.unified {
		state.Layout = editor.DiffUnified
	}
	state.SplitPercent = app.cfg.Peek().DiffSplit
	state.OnGutterButton = func(r editor.DiffLineRange) {
		if sel, ok := state.SelectedLines(); ok && sel.Side == r.Side && sel.Start <= r.Start && r.Start <= sel.End {
			r = sel
		}
		app.lineThread(file, r)
		diff.selectLines(selectedLines{})
	}
	state.OnLineSelection = func(lines editor.DiffLineRange) {
		_, any := state.SelectedLines()
		diff.selected.Set(selectedLines{lines, any})
	}
	state.RenderAnnotation = func(an editor.DiffAnnotation) {
		ui.Column().Style(style.Padding(space(1), space(3))).Children(func() { app.threadCard(an.Key.(string)) })
	}
	ui.Watch(app.codeColors.Get, func(colors, _ *editor.Theme) {
		state.Theme = colors
		state.Refresh()
	})
	ui.WatchFunc(func() []editor.DiffAnnotation { return app.annotations(file) }, func(now, _ []editor.DiffAnnotation) {
		state.Annotations = now
		state.Refresh()
	}, slices.Equal)
	view := editor.DiffView(state).Style(style.Width(style.Fill)).ObserveInput(func(ev ui.InputEvent) {
		if ev.Kind == ui.InputPointerUp || ev.Kind == ui.InputKeyUp {
			app.keepSplit(state.SplitPercent)
		}
	})
	if fit {
		return
	}
	view.Style(style.Grow(1), style.MinHeight(0))
	app.takePageFocus(state.Focus)
	ui.Watch(app.reveal.Get, func(request, _ *reveal) {
		if request != nil && request.file == file {
			app.reveal.Set(nil)
			state.GoToHunk(request.hunk)
		}
	})
}

// annotations are the cards of the threads on lines of the file.
func (app *app) annotations(file string) []editor.DiffAnnotation {
	var out []editor.DiffAnnotation
	for _, th := range app.rev.Get().ThreadsOn(file) {
		if th.Anchor.Kind != review.AnchorLines || (len(th.Messages) == 0 && th.ID != app.threadID()) {
			continue
		}
		out = append(out, editor.DiffAnnotation{
			Side: diffSide(th.Anchor.Side), Line: th.Anchor.End - 1, Height: threadCardHeight + 8, Key: th.ID,
		})
	}
	return out
}

// keepSplit saves where the reader moved the divider of a split diff, for
// every diff.
func (app *app) keepSplit(percent float32) {
	if percent == app.cfg.Get().DiffSplit {
		return
	}
	app.editConfig(func(cfg *store.Config) { cfg.DiffSplit = percent })
	for _, diff := range app.loaded.Get().diffs {
		if state := diff.state(); state != nil && state.SplitPercent != percent {
			state.SplitPercent = percent
			state.Refresh()
		}
	}
}

// cardModel is what the card of a thread shows.
type cardModel struct {
	text, meta string
	open       bool
}

// threadCard is a thread in short, where it is anchored: a click opens it
// in the panel.
func (app *app) threadCard(id string) {
	read := func() cardModel {
		th := app.rev.Get().Thread(id)
		if th == nil {
			return cardModel{}
		}
		return cardModel{excerpt(cmp.Or(firstMessage(th), "New comment"), 160), app.threadMeta(th), id == app.threadID()}
	}
	open := func() bool { return read().open }
	linkRow().Style(
		style.Height(threadCardHeight), style.Padding(space(1.5), space(2.5)), style.Gap(space(2.5)), style.Align(style.Center),
		style.Background(style.Palette.Background), style.When(open, style.BorderWidth(2), style.BorderColor(style.Palette.Accent)),
	).OnClick(func() { app.openThread(id) }).Children(func() {
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.Gap(space(0.5))).Children(func() {
			ui.Text(func() string { return read().text }).Style(style.MaxLines(1))
			smallCaption(func() string { return read().meta }).Style(style.SingleLine(true))
		})
		app.targetMark(id)
	})
}

// firstMessage is the text that starts the thread, or "" before it has
// one.
func firstMessage(th *review.Thread) string {
	if len(th.Messages) == 0 {
		return ""
	}
	return th.Messages[0].Text
}

func (app *app) threadMeta(th *review.Thread) string {
	var parts []string
	if th.Anchor.Kind == review.AnchorLines {
		parts = append(parts, th.Anchor.Label())
	}
	replies := 0
	for _, m := range th.Messages {
		if m.Role == review.RoleAgent {
			replies++
		}
	}
	switch {
	case app.busy(th.ID):
		parts = append(parts, "agent is answering…")
	case replies > 0:
		parts = append(parts, fmt.Sprintf("%d agent replies", replies))
	case len(th.Messages) > 0:
		parts = append(parts, "comment")
	}
	if th.Resolved {
		parts = append(parts, "resolved")
	}
	if th.Excluded {
		parts = append(parts, "not in feedback")
	}
	return strings.Join(parts, " · ")
}
