package app

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/review"
)

// extraFile is a file a walkthrough points into that the changes leave
// alone, read when a snippet first needs it.
type extraFile struct {
	lines   []string
	code    editor.Highlighter
	err     string
	loading bool
}

// reveal is a hunk to scroll to once the file's diff is on screen.
type reveal struct {
	file string
	hunk int
}

// walkthrough shows a summary, its steps and its sections. parent is the
// walk they belong to, empty for the overview.
func (app *app) walkthrough(parent string, walkthrough *review.Walkthrough) {
	if walkthrough.Summary != "" {
		leadText(walkthrough.Summary).Selectable()
	}
	inOutline := app.rev.Peek().Walk(parent) == nil
	part := func(section, index int) outlineItem {
		if !inOutline {
			return outlineItem{}
		}
		return outlineItem{section, index + 1, 0}
	}
	for i, step := range walkthrough.Steps {
		app.stepCard(parent, i, step, part(0, i))
	}
	for s, sec := range walkthrough.Sections {
		if sec.Title != "" {
			sectionHeading(sec.Title)
		}
		for i, it := range sec.Items {
			label := app.pathLabel(parent, sec.Title, itemTitle(it, i))
			discuss := func(menu *ui.Menu) { app.discussItem(menu, label, it.Text) }
			card := outlineCard().Style(style.Gap(space(1.5)))
			app.scrollToPart(card, part(s+1, i))
			app.discussMenu(card, label, it.Text)
			card.Children(func() {
				ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
					ui.Text(it.Title).Style(style.FontWeight(style.Bold), style.Grow(1))
					app.sectionThreads(label, it.Text)
				})
				if it.Text != "" {
					app.markdown(it.Text)
				}
				app.refViews(it.Refs, part(s+1, i), discuss)
			})
		}
	}
}

// stepLinks are the walks into a step: the deeper walkthrough, "" for
// none, and the questions asked about it.
type stepLinks struct {
	deeper string
	asked  []string
}

func (app *app) stepLinks(parent, step string) stepLinks {
	var links stepLinks
	for _, w := range app.rev.Get().WalksOn(parent, step) {
		if w.Question == "" && links.deeper == "" {
			links.deeper = w.ID
		} else {
			links.asked = append(links.asked, w.ID)
		}
	}
	return links
}

// scrollToPart scrolls the page to the card of a part of the overview once
// the part is chosen in the sidebar.
func (app *app) scrollToPart(card ui.Element, part outlineItem) {
	if part == (outlineItem{}) {
		return
	}
	ui.Watch(app.jump.Get, func(wanted, _ outlineItem) {
		if wanted == part {
			app.jump.Set(outlineItem{})
			card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Start})
		}
	})
}

// refViews shows the snippets of a part of a page. A snippet of a part of
// the overview keeps that part chosen in the sidebar beside its diff.
func (app *app) refViews(refs []review.Ref, part outlineItem, discuss func(*ui.Menu)) {
	for i, ref := range refs {
		app.refView(ref, discuss, func() {
			app.openRef(ref)
			if part != (outlineItem{}) {
				app.choosePart(outlineItem{part.section, part.index, i + 1})
			}
		})
	}
}

// stepCard shows a step of parent. part is the step in the sidebar, none
// for a step of a deeper walkthrough.
func (app *app) stepCard(parent string, index int, step review.Step, part outlineItem) {
	card := card().Style(style.Gap(space(2.5)))
	app.scrollToPart(card, part)
	label := app.pathLabel(parent, step.Title)
	app.discussMenu(card, label, step.Text)
	discuss := func(menu *ui.Menu) { app.discussItem(menu, label, step.Text) }
	card.Children(func() {
		ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
			cardTitle(fmt.Sprintf("%d. %s", index+1, step.Title)).Style(style.Grow(1))
			app.sectionThreads(label, step.Text)
		})
		if step.Text != "" {
			app.markdown(step.Text)
		}
		app.refViews(step.Refs, part, discuss)
		ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
			ui.DynamicOn(func() string { return app.stepLinks(parent, step.ID).deeper }, func(deeper string) {
				if deeper != "" {
					ui.Button("Deeper ›").Tooltip("Open the deeper walkthrough of this step").OnClick(func() { app.goTo(page{kindWalk, deeper}) })
					ui.Show(func() bool { return app.busy(deeper) }, func() { smallSpinner() })
				} else {
					ui.PrimaryButton("Go deeper").Tooltip("A walkthrough of this step, one level closer to the code").OnClick(func() { app.deeper(parent, step.ID) })
				}
			})
			ui.Button("Ask about this step").Tooltip("Ask in the side panel").OnClick(func() { app.askAbout(parent, step.ID) })
		})
		ui.For(func() []string { return app.stepLinks(parent, step.ID).asked }, itself, app.walkRow)
	})
}

// walkRow links to a walk from the page above it.
func (app *app) walkRow(id string) {
	linkRow().Style(style.Padding(space(2), space(3)), style.Gap(space(2)), style.Align(style.Center)).OnClick(func() {
		if app.rev.Get().Walk(id).Question != "" {
			app.openQuestion(id)
		} else {
			app.goTo(page{kindWalk, id})
		}
	}).Children(func() {
		ui.Text("›").Style(style.TextColor(style.Palette.Accent))
		ui.Text(func() string {
			if walk := app.rev.Get().Walk(id); walk != nil {
				return app.rev.Get().WalkTitle(walk)
			}
			return ""
		}).Style(style.SingleLine(true), style.Shrink(1), style.Grow(1))
		app.targetMark(id)
	})
}

// pathLabel names a step or an item of a section for the threads about
// it: the titles of the walks above it, then its own titles. For an item
// of the overview, this is the section title and the item title.
func (app *app) pathLabel(parent string, titles ...string) string {
	var parts []string
	rev := app.rev.Peek()
	for _, w := range rev.WalkPath(parent) {
		parts = append(parts, rev.WalkTitle(w))
	}
	return strings.Join(append(parts, titles...), " › ")
}

// snippet is the lines a reference shows, with the ones the change
// touched marked.
type snippet struct {
	lines   []string
	changed []bool
	// code highlights the text the lines come from, where the first of
	// them is line first. It is nil for a file without a known language.
	code    editor.Highlighter
	first   int
	inDiff  bool
	loading bool
	missing string
}

// loadedSnippet is the snippet of a reference from the files read so
// far. It reports false when its file is not read yet.
func (app *app) loadedSnippet(ref review.Ref) (snippet, bool) {
	if diff := app.loaded.Get().diffs[ref.File]; diff != nil {
		body := diff.body.Get()
		if body.state == nil {
			return snippet{loading: body.loading, missing: body.err}, true
		}
		buf, code := body.state.New, diff.newCode
		if ref.Side == review.SideOld {
			buf, code = body.state.Old, diff.oldCode
		}
		lineCount := buf.LineCount()
		if lineCount > 0 && buf.Line(lineCount-1) == "" {
			lineCount--
		}
		snippet := cut(lineCount, buf.Line, ref)
		snippet.code, snippet.inDiff = code, true
		if snippet.missing == "" {
			hunks := body.state.Hunks()
			for i := range snippet.lines {
				snippet.changed[i] = inHunk(hunks, ref.Side, ref.Start-1+i)
			}
		}
		return snippet, true
	}
	file := app.loaded.Get().extra.Get()[ref.File]
	if file == nil {
		return snippet{}, false
	}
	if file.loading || file.err != "" {
		return snippet{loading: file.loading, missing: file.err}, true
	}
	snippet := cut(len(file.lines), func(i int) string { return file.lines[i] }, ref)
	snippet.code = file.code
	return snippet, true
}

// savedSnippet is the snippet of a reference from the code the review
// saved, for a review whose changes are gone.
func savedSnippet(ref review.Ref) snippet {
	if len(ref.Code) == 0 {
		return snippet{missing: "The code of this snippet was not saved with the review."}
	}
	var snippet snippet
	for _, l := range ref.Code {
		snippet.lines = append(snippet.lines, l.Text)
		snippet.changed = append(snippet.changed, l.Changed)
	}
	snippet.code = codeHighlighter(ref.File, strings.Join(snippet.lines, "\n"))
	return snippet
}

func cut(count int, line func(int) string, ref review.Ref) snippet {
	if ref.Start > count {
		return snippet{missing: fmt.Sprintf("The file has %d lines", count)}
	}
	snippet := snippet{first: ref.Start - 1}
	for i := ref.Start - 1; i < min(ref.End, count); i++ {
		snippet.lines = append(snippet.lines, line(i))
	}
	snippet.changed = make([]bool, len(snippet.lines))
	return snippet
}

func inHunk(hunks []editor.DiffHunk, side review.Side, line int) bool {
	for _, h := range hunks {
		lo, hi := h.NewStart, h.NewEnd
		if side == review.SideOld {
			lo, hi = h.OldStart, h.OldEnd
		}
		if line >= lo && line < hi {
			return true
		}
	}
	return false
}

// readExtra reads a file outside the changes on its first use. The
// first load has no snapshot yet, and the view asks again once it shows.
func (app *app) readExtra(path string) {
	if !app.needsExtra(path) {
		return
	}
	app.setExtra(path, &extraFile{loading: true})
	app.loader.readFile(app.loaded.Get().snap, path)
}

func (app *app) needsExtra(path string) bool {
	loaded := app.loaded.Get()
	return loaded.diffs[path] == nil && loaded.extra.Get()[path] == nil && loaded.snap != nil
}

func (app *app) setExtra(path string, file *extraFile) {
	app.loaded.Get().extra.Update(func(files *map[string]*extraFile) { (*files)[path] = file })
}

// newExtraFile is a file outside the changes, read as text, or failing
// with err.
func newExtraFile(path, text string, err error) *extraFile {
	if err != nil {
		return &extraFile{err: err.Error()}
	}
	return &extraFile{lines: strings.Split(strings.TrimSuffix(text, "\n"), "\n"), code: codeHighlighter(path, text)}
}

// refView shows the snippet of a reference. discuss adds the items of the
// part the snippet is in to the menu of its lines, when the part has any.
// open opens the lines in the diff.
func (app *app) refView(ref review.Ref, discuss func(*ui.Menu), open func()) {
	ui.Watch(func() bool { return app.needsExtra(ref.File) }, func(needs, _ bool) {
		if needs {
			app.readExtra(ref.File)
		}
	})
	// The pointer stays the same while the snippet does.
	shown := ui.NewMemoFunc(func() *snippet {
		snippet, _ := app.loadedSnippet(ref)
		return &snippet
	}, func(a, b *snippet) bool { return reflect.DeepEqual(a, b) })
	ui.DynamicOn(shown.Get, func(snippet *snippet) { app.snippetView(ref, *snippet, discuss, open) })
}

// snippetView shows the lines of a reference under its label. The label
// calls open when the lines are in the diff.
func (app *app) snippetView(ref review.Ref, snippet snippet, discuss func(*ui.Menu), open func()) {
	ui.Column().Style(style.Radius(radiusBox), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Overflow(style.Clip)).Children(func() {
		ui.Row().Style(style.Gap(space(2.5)), style.Padding(space(1.5), space(2.5)), style.Align(style.Center), style.Background(style.Palette.Surface)).Children(func() {
			if snippet.inDiff {
				textLink(ref.Label(), style.Font(monoFont), style.FontSize(fontSmall)).Style(style.NoShrink(true)).Tooltip("Open in the diff").OnClick(open)
			} else {
				codeText(ref.Label()).Style(style.SingleLine(true), style.NoShrink(true))
			}
			if ref.Why != "" {
				caption(ref.Why).Style(style.SingleLine(true), style.Shrink(1))
			}
		})
		switch {
		case snippet.loading:
			smallSpinner().Style(style.Margin(space(2), space(2.5)))
		case snippet.missing != "":
			caption(snippet.missing).Style(style.Padding(space(1.5), space(2.5)))
		}
		if len(snippet.lines) > 0 {
			ui.DynamicOn(app.codeColors.Get, func(colors *editor.Theme) {
				snippetLines(ref, snippet, colors, discuss)
			})
		}
	})
}

// highlightBudget is how long a snippet waits for the lines above it to
// be tokenized. The highlighter keeps the states of the lines it
// tokenized, so a file is only tokenized once.
const highlightBudget = 100 * time.Millisecond

// tokens are the tokens of each line of the snippet, tokenized from the
// top of its text, or nil for plain text.
func (snippet snippet) tokens() [][]editor.Token {
	out := make([][]editor.Token, len(snippet.lines))
	if snippet.code == nil {
		return out
	}
	snippet.code.Highlight(snippet.first+len(snippet.lines)-1, highlightBudget)
	for i, line := range snippet.lines {
		out[i], _ = snippet.code.Tokens(snippet.first+i, line, nil)
	}
	return out
}

// snippetLines shows the highlighted lines of a snippet. Their text is
// selectable, and their numbers are not.
func snippetLines(ref review.Ref, snippet snippet, colors *editor.Theme, discuss func(*ui.Menu)) {
	numberColor := style.Palette.TextMuted
	lines := ui.Column().Selectable()
	if colors.Background.IsSet() {
		lines.Style(style.Background(colors.Background))
		numberColor = colors.LineNumber
	}
	if discuss != nil {
		// The menu of selectable text replaces the menu of the card around
		// it, so it repeats the card's items.
		lines.ContextMenu(func(menu *ui.Menu) {
			discuss(menu)
			menu.Separator()
			menu.EditItems()
		})
	}
	tokens := snippet.tokens()
	mark := style.Palette.Success.Alpha(0.14)
	if ref.Side == review.SideOld {
		mark = style.Palette.Danger.Alpha(0.14)
	}
	lines.Children(func() {
		for i, line := range snippet.lines {
			row := ui.Row().Style(style.Gap(space(2.5)), style.Padding(space(0.25), space(2.5)))
			if snippet.changed[i] {
				row.Style(style.Background(mark))
			}
			row.Children(func() {
				codeText(fmt.Sprint(ref.Start+i)).Style(style.TextColor(numberColor), style.Width(32), style.TextAlign(style.End)).Unselectable()
				ui.Spans(codeSpans(codeRuns(line, tokens[i]), colors)).Style(style.Font(monoFont), style.FontSize(fontSmall), style.SingleLine(true), style.Shrink(1))
			})
		}
	})
}

// codeRun is a part of a line of code of one token kind.
type codeRun struct {
	text string
	kind editor.TokenKind
}

// codeRuns splits a line of code at its tokens. Tabs show as four spaces,
// and the text after the last token is plain.
func codeRuns(line string, tokens []editor.Token) []codeRun {
	runs := make([]codeRun, 0, len(tokens)+1)
	add := func(text string, kind editor.TokenKind) {
		runs = append(runs, codeRun{strings.ReplaceAll(text, "\t", "    "), kind})
	}
	start := 0
	for _, tok := range tokens {
		end := min(tok.End, len(line))
		if end > start {
			add(line[start:end], tok.Kind)
			start = end
		}
	}
	if start < len(line) || len(runs) == 0 {
		add(line[start:], editor.TokenText)
	}
	return runs
}

// codeSpans colors the parts of a line of code.
func codeSpans(runs []codeRun, colors *editor.Theme) []ui.Span {
	spans := make([]ui.Span, len(runs))
	for i, run := range runs {
		look := colors.Tokens[run.kind]
		attrs := []style.Attr{style.TextColor(look.Color)}
		if look.Italic {
			attrs = append(attrs, style.Italic(true))
		}
		if look.Bold {
			attrs = append(attrs, style.FontWeight(style.Bold))
		}
		spans[i] = ui.Span{Text: run.text, Style: style.Of(attrs...)}
	}
	return spans
}

// openRef shows a reference in its file's diff, with its lines selected.
func (app *app) openRef(ref review.Ref) {
	diff := app.loaded.Get().diffs[ref.File]
	if diff == nil || diff.state() == nil {
		return
	}
	app.goTo(page{kindFile, ref.File})
	diff.selectLines(selectedLines{editor.DiffLineRange{Side: diffSide(ref.Side), Start: ref.Start - 1, End: ref.End - 1}, true})
	app.reveal.Set(&reveal{file: ref.File, hunk: nearestHunk(diff.state().Hunks(), ref)})
}

// nearestHunk is the hunk holding the reference's first line, or the
// closest one to it.
func nearestHunk(hunks []editor.DiffHunk, ref review.Ref) int {
	best, dist := -1, 0
	line := ref.Start - 1
	for i, h := range hunks {
		lo, hi := h.NewStart, h.NewEnd
		if ref.Side == review.SideOld {
			lo, hi = h.OldStart, h.OldEnd
		}
		hunkDistance := 0
		switch {
		case line < lo:
			hunkDistance = lo - line
		case line >= hi:
			hunkDistance = line - hi + 1
		}
		if best < 0 || hunkDistance < dist {
			best, dist = i, hunkDistance
		}
	}
	return best
}

// crumb is a page above a walk, in the trail at the top of its page.
type crumb struct {
	label string
	page  page
}

// crumbs are the pages above the walk.
func (app *app) crumbs(id string) []crumb {
	version := app.versionPage(app.versionOn(page{kindWalk, id}))
	crumbs := []crumb{{app.pageLabel(version), version}}
	path := app.rev.Get().WalkPath(id)
	for _, w := range path[:len(path)-1] {
		crumbs = append(crumbs, crumb{app.rev.Get().WalkTitle(w), page{kindWalk, w.ID}})
	}
	return crumbs
}

// walkBody is what the main part of the page of a walk shows.
type walkBody struct {
	running, queued bool
	content         *review.Walkthrough
	markdown        string
}

func (app *app) walkBody(id string) walkBody {
	walk := app.rev.Get().Walk(id)
	switch {
	case app.runner.run(app.rev.Get(), id) != nil && len(walk.More) == 0:
		return walkBody{running: true}
	case app.state(id).status == targetQueued:
		return walkBody{queued: true}
	}
	return walkBody{content: walk.Content, markdown: walk.Markdown}
}

func (app *app) walkPage(id string) {
	title := func() string { return app.rev.Get().WalkTitle(app.rev.Get().Walk(id)) }
	running := func() bool { return app.runner.run(app.rev.Get(), id) != nil }
	app.pageScroll(page{kindWalk, id}).Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
		pageColumn().Style(style.Gap(space(4))).Children(func() {
			ui.Row().Style(style.Gap(space(1.5)), style.Align(style.Center), style.Wrap(true)).Children(func() {
				ui.For(func() []crumb { return app.crumbs(id) }, func(c crumb) page { return c.page }, func(c crumb) {
					textLink(excerpt(c.label, 40), style.FontSize(fontSmall)).Tooltip(c.label).OnClick(func() { app.goTo(c.page) })
					caption("›")
				})
				caption(func() string { return excerpt(title(), 40) })
			})
			ui.Row().Style(style.Gap(space(3)), style.Align(style.Center)).Children(func() {
				pageTitle(title).Style(style.Grow(1), style.Shrink(1))
				app.cmdButton("stop-walk", id, "Stop")
				app.moreButton(id, "regenerate-walk", "walk-log", "", "delete-walk")
			})
			app.noteLine(func() string {
				walk := app.rev.Get().Walk(id)
				if step, ok := app.rev.Get().StepOf(walk); ok && walk.Question != "" {
					return "About the step: " + step.Title
				}
				return ""
			})
			app.staleBanner(func() *review.Overview { return app.versionOn(page{kindWalk, id}) })
			ui.DynamicOn(func() walkBody { return app.walkBody(id) }, func(body walkBody) { app.showWalk(id, body) })
			ui.For(func() []turnItem { return app.turnItems(id)[1:] }, func(item turnItem) int { return item.index }, func(item turnItem) {
				outlineCard().Style(style.Gap(space(2.5))).Children(func() {
					cardTitle("Follow-up: " + item.turn.Question)
					if item.pending {
						smallSpinner()
					} else {
						app.answerView(item.turn)
					}
				})
			})
			ui.Show(func() bool { return app.rev.Get().Walk(id).Question != "" && !app.state(id).busy() }, func() {
				ui.Button("Ask a follow-up").Tooltip("Continue this conversation in the side panel").OnClick(func() { app.openQuestion(id) })
			})
			ui.DynamicOn(func() string {
				if running() {
					return ""
				}
				return app.rev.Get().Walk(id).Err
			}, func(err string) {
				if err != "" {
					failureBox(err)
				}
			})
			app.noteLine(func() string {
				walk := app.rev.Get().Walk(id)
				if running() || walk.Agent == "" {
					return ""
				}
				return writtenBy(walk.Agent, walk.Model, walk.Generated)
			})
			app.askWalk(id)
		})
	})
}

// noteLine is a caption with the text read gives, and nothing for none.
func (app *app) noteLine(read func() string) {
	ui.Show(func() bool { return read() != "" }, func() { caption(read) })
}

func (app *app) showWalk(id string, body walkBody) {
	switch {
	case body.running:
		activityLine(app.activityOf(id))
	case body.queued:
		ui.Row().Style(style.Gap(space(1.5)), style.Align(style.Center)).Children(func() {
			smallSpinner()
			caption(fmt.Sprintf("Waiting: the app writes %d walkthroughs at a time.", maxAhead))
			ui.Button("Start now").OnClick(func() { app.runner.startNow(app.rev.Get(), id) })
		})
	case body.content != nil:
		app.walkthrough(id, body.content)
	case body.markdown != "":
		app.markdown(body.markdown)
	}
}

func writtenBy(provider agent.Provider, model string, at time.Time) string {
	byline := "By " + provider.Name()
	if model != "" {
		byline += " (" + model + ")"
	}
	return byline + ", " + stamp(at)
}

// overviewBy says who wrote the overview, when, and with which prompt.
func overviewBy(ov *review.Overview) string {
	byline := writtenBy(ov.Agent, ov.Model, ov.Generated)
	if from := promptFrom(ov.Prompt); from != "" {
		byline += ", " + from
	}
	return byline
}

// askWalk asks a question about a walkthrough as a whole, and lists the
// questions asked before.
func (app *app) askWalk(parent string) {
	draft := app.draft(app.questionDraftKey(nil, askTarget{parent, ""}))
	empty := func() bool { return strings.TrimSpace(draft.Get()) == "" }
	submit := func() {
		if question := strings.TrimSpace(draft.Peek()); question != "" {
			draft.Set("")
			app.askQuestion(parent, "", question)
		}
	}
	ui.Column().Style(style.Gap(space(2)), style.Margin(space(2), 0, 0, 0)).Children(func() {
		heading("Ask about the changes")
		caption("The answer opens in the side panel, as a short walkthrough. The agent starts from what it learned for this page, and you can ask follow-up questions there.")
		ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
			ui.TextInput(draft).Placeholder("Why did the agent change the cache key?").OnSubmit(submit).Key("ask").Style(style.Grow(1))
			ui.PrimaryButton("Ask").Disabled(empty).OnClick(submit)
		})
		ui.For(func() []string {
			links := app.stepLinks(parent, "")
			if links.deeper == "" {
				return links.asked
			}
			return append([]string{links.deeper}, links.asked...)
		}, itself, app.walkRow)
	})
}
