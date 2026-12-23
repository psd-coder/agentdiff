package app

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/psd-coder/agentdiff/internal/continuity"
	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
	"github.com/psd-coder/agentdiff/internal/store"
)

// staleBanner warns when a version of the overview was written for other
// changes. For the latest, it names the commit that holds those changes
// now.
func (app *app) staleBanner(version func() *review.Overview) {
	type stale struct{ text, moved string }
	read := func() stale {
		ov := version()
		if app.freshnessOf(ov) != overviewStale {
			return stale{}
		}
		out := stale{text: staleText(ov.Drift(app.loaded.Get().fp.Files))}
		if ov == app.rev.Get().Overview {
			out.moved = app.loaded.Get().movedTo.Get()
		}
		return out
	}
	ui.DynamicOn(read, func(m stale) {
		if m.text == "" {
			return
		}
		warningBox().Style(style.Gap(space(2.5))).Children(func() {
			ui.Text(m.text)
			if m.moved != "" {
				ui.Row().Style(style.Gap(space(2.5)), style.Align(style.Center)).Children(func() {
					ui.Text("Those changes are now commit "+shortSHA(m.moved)+". The review moves there when you open it.").Style(style.Grow(1), style.Shrink(1))
					app.cmdPrimaryButton("open-moved-commit", "", "Open commit")
				})
			}
		})
	})
}

// repoPromptsNote names the prompt files of the repository that the runs
// send in place of the prompts in the settings.
func (app *app) repoPromptsNote() {
	files := func() []string {
		var files []string
		for _, t := range review.Templates {
			if _, ok := app.repoPrompts.Get()[t.Name]; ok {
				files = append(files, repoPromptFile(t.Name))
			}
		}
		return files
	}
	ui.Show(func() bool { return len(files()) > 0 }, func() {
		warningBox().Children(func() {
			ui.Text(func() string {
				return "The agent runs use the prompts of this repository: " + strings.Join(files(), ", ")
			}).Selectable()
		})
	})
}

// promptBanner warns about the prompt files of the repository that the
// runs leave out.
func (app *app) promptBanner() {
	ui.Show(func() bool { return len(app.promptProblems.Get()) > 0 }, func() {
		warningBox().Style(style.Gap(space(1.5))).Children(func() {
			ui.Text("The agent runs use the prompts from the settings in place of these files of the repository:")
			ui.For(app.promptProblems, itself, func(problem string) {
				ui.Text(problem).Style(style.FontSize(fontSmall)).Selectable()
			})
		})
	})
}

// staleText warns that an overview was written for other changes, and
// says how its files differ from the changed ones.
func staleText(drift review.Drift) string {
	const tail = "Its code snippets can show the wrong lines. Regenerate the overview, or start over."
	var parts []string
	if drift.Changed > 0 {
		parts = append(parts, fmt.Sprintf("%d changed", drift.Changed))
	}
	if drift.Gone > 0 {
		parts = append(parts, fmt.Sprintf("%d %s no longer in the changes", drift.Gone, isAre(drift.Gone)))
	}
	if drift.New > 0 {
		parts = append(parts, fmt.Sprintf("%s %s not in it", plural(drift.New, "new file"), isAre(drift.New)))
	}
	if len(parts) == 0 {
		return "This overview was written for other changes than the ones here now. " + tail
	}
	list := parts[0]
	if count := len(parts); count > 1 {
		list = strings.Join(parts[:count-1], ", ") + " and " + parts[count-1]
	}
	return fmt.Sprintf("This overview was written for %s. Since then, %s. %s", plural(drift.Written, "file"), list, tail)
}

func isAre(count int) string {
	if count == 1 {
		return "is"
	}
	return "are"
}

// earlierItem is an archived review in the list of them.
type earlierItem struct{ id, title, meta string }

// earlierItems are the archived reviews of the uncommitted changes, none
// for another scope.
func (app *app) earlierItems() []earlierItem {
	if app.scope.Get().Kind != gitx.ScopeUncommitted || app.loader.firstLoad() {
		return nil
	}
	var items []earlierItem
	for _, e := range app.reviews.Get().Earlier() {
		items = append(items, earlierItem{e.ID(), earlierTitle(e.Rev), strings.Join(app.earlierMeta(e), " · ")})
	}
	return items
}

// earlierList lists the archived reviews of the uncommitted changes.
// Each one opens on its own page.
func (app *app) earlierList() {
	ui.Show(func() bool { return len(app.earlierItems()) > 0 }, func() {
		sectionHeading("Earlier reviews")
		ui.Text("Reviews of uncommitted changes that are no longer in the working tree. A review comes back here by itself when its changes do.").
			Style(style.FontSize(fontSmall), style.TextColor(style.Palette.TextMuted))
		ui.For(app.earlierItems, func(item earlierItem) string { return item.id }, func(item earlierItem) {
			ui.Row().Style(
				style.Gap(space(2)), style.Padding(0, space(2.5), 0, 0), style.Radius(radiusBox), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
				style.Align(style.Center), style.Hover(style.Background(style.Palette.SurfaceHover)),
			).Children(func() {
				ui.ButtonBase().Style(style.Grow(1), style.Shrink(1), style.Padding(space(2.5), space(3.5)), style.Gap(space(1)), style.Direction(style.Vertical), style.Align(style.Stretch)).
					OnClick(func() { app.goTo(page{kindArchived, item.id}) }).
					Children(func() {
						ui.Text(item.title).Style(style.FontWeight(style.Bold), style.MaxLines(2))
						caption(item.meta).Style(style.SingleLine(true))
					})
				app.cmdButton("delete-archived", item.id, "Delete")
			})
		})
	})
}

// earlierTitle is what an archived review is about: the summary of its
// overview, or the start of an overview from before walkthroughs.
func earlierTitle(rev *review.Review) string {
	ov := rev.Overview
	if ov.Walk != nil && ov.Walk.Summary != "" {
		return ov.Walk.Summary
	}
	if ov.Markdown != "" {
		return excerpt(ov.Markdown, 160)
	}
	return "Review without an overview"
}

func (app *app) earlierMeta(earlier *continuity.Earlier) []string {
	ov := earlier.Rev.Overview
	meta := []string{stamp(ov.Generated)}
	if ov.Walk != nil {
		meta = append(meta, plural(len(ov.Walk.Steps), "step"))
	}
	if count := len(earlier.Rev.Threads); count > 0 {
		meta = append(meta, plural(count, "comment"))
	}
	switch {
	case earlier.MovedTo != "":
		meta = append(meta, "now commit "+shortSHA(earlier.MovedTo))
	case earlier.Probably != "":
		meta = append(meta, "probably in commit "+shortSHA(earlier.Probably))
	}
	return meta
}

func shortSHA(sha string) string { return sha[:min(len(sha), 7)] }

// commitName names a commit by its short hash and, when the commit list
// has it, its subject.
func (app *app) commitName(sha string) string {
	for _, cm := range app.commits.Get().rows {
		if cm.SHA == sha {
			return cm.Short + " (" + cm.Subject + ")"
		}
	}
	return shortSHA(sha)
}

// overviewPage shows a version of the overview: the latest for an empty
// key.
func (app *app) overviewPage(key string) {
	here := page{kindOverview, key}
	version := func() *review.Overview { return app.versionOn(here) }
	scroll := app.pageScroll(here)
	parts := &partCards{app: app, scroll: scroll, state: app.scrollOf(here.String())}
	// Watch also calls its function here, before the page has cards. The
	// page keeps the part it was left with until the reader scrolls.
	built := false
	ui.Watch(parts.state.Y, func(_, _ float32) {
		if built {
			parts.follow()
		}
	})
	built = true
	scroll.Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
		pageColumn().Style(style.Gap(space(4))).Children(func() {
			ui.Row().Style(style.Gap(space(3)), style.Align(style.Center)).Children(func() {
				pageTitle("Overview")
				ui.Spacer()
				app.versionSwitcher(version)
				// The id of an earlier version, "" for the latest.
				ui.DynamicOn(func() string { return app.earlierVersionID(version()) }, func(id string) {
					if id == "" {
						app.cmdButton("stop-overview", "", "Stop")
						app.moreButton("", "regenerate-overview", "overview-log", "", "start-over")
						return
					}
					app.moreButton(id, "regenerate-overview", "overview-log", "", "delete-overview-version")
				})
			})
			app.commitMessage()
			app.summaryLine()
			app.noteLine(app.adoptedNote)
			app.repoPromptsNote()
			app.aheadBanner()
			app.staleBanner(version)
			app.promptBanner()
			ui.DynamicOn(func() overviewBody { return app.overviewBody(version()) }, func(body overviewBody) { app.showOverview(body, parts) })
			ui.DynamicOn(func() string { return app.overviewFailure(version()) }, func(err string) {
				if err != "" {
					failureBox(err)
				}
			})
			ui.Show(func() bool { return len(app.loaded.Get().files) > 0 && !app.loader.firstLoad() }, func() {
				app.groupCards()
				ui.DynamicOn(func() string {
					if ov := version(); ov != nil {
						return ov.ID
					}
					return ""
				}, app.askWalk)
				ui.Column().Style(style.Gap(space(1.5))).Children(func() {
					// The questions about the whole change set from before
					// the walkthrough answered them.
					app.generalThreads()
				})
			})
			app.earlierList()
		})
	})
}

// earlierVersionID is the id of ov when it is not the latest version, else
// "".
func (app *app) earlierVersionID(ov *review.Overview) string {
	if ov == nil || ov == app.rev.Get().Overview {
		return ""
	}
	return ov.ID
}

// overviewFailure is why the latest overview did not come, or "".
func (app *app) overviewFailure(ov *review.Overview) string {
	status := app.state(review.TargetOverview).status
	if ov == nil || ov != app.rev.Get().Overview || status != targetFailed && status != targetStopped {
		return ""
	}
	return ov.Err
}

type overviewKind uint8

const (
	overviewReading overviewKind = iota
	overviewNoChanges
	overviewRunning
	overviewMissing
	overviewWalk
	overviewMarkdown
)

// overviewBody is what the main part of the overview page shows.
type overviewBody struct {
	kind overviewKind
	// name is the scope without changes, or the agent to ask.
	name string
	// id, by, walk and markdown are the version of the overview.
	id, by   string
	walk     *review.Walkthrough
	markdown string
}

func (app *app) overviewBody(ov *review.Overview) overviewBody {
	switch {
	case app.loader.firstLoad():
		return overviewBody{kind: overviewReading}
	case len(app.loaded.Get().files) == 0:
		return overviewBody{kind: overviewNoChanges, name: strings.ToLower(app.scope.Get().Label())}
	case ov == app.rev.Get().Overview && app.runner.run(app.rev.Get(), store.TargetOverview) != nil:
		return overviewBody{kind: overviewRunning}
	case !ov.Done():
		return overviewBody{kind: overviewMissing, name: app.cfg.Get().Agent().Provider.Name()}
	case ov.Walk != nil:
		return overviewBody{kind: overviewWalk, id: ov.ID, by: overviewBy(ov), walk: ov.Walk}
	}
	return overviewBody{kind: overviewMarkdown, by: overviewBy(ov), markdown: ov.Markdown}
}

func (app *app) showOverview(body overviewBody, parts *partCards) {
	parts.cards = nil
	switch body.kind {
	case overviewReading:
		activityLine("Reading changes…")
	case overviewNoChanges:
		emptyState("No changes", "There is nothing to review in "+body.name+". Pick another scope on the left.")
	case overviewRunning:
		app.streamingOverview()
	case overviewMissing:
		app.overviewIntro(body.name)
	case overviewWalk:
		caption(body.by)
		app.walkthrough(body.id, body.walk, parts)
	case overviewMarkdown:
		caption(body.by)
		app.overviewSections(body.markdown)
	}
}

// adoptedNote tells where the review came from, when it moved or was
// copied to this scope, else "".
func (app *app) adoptedNote() string {
	from := app.reviews.Get().AdoptedFrom()
	if from == nil {
		return ""
	}
	verb := "Copied"
	if from.Kind == gitx.ScopeUncommitted || from.Kind == gitx.ScopeArchived {
		verb = "Moved"
	}
	return verb + " here from " + strings.ToLower(from.Label()) + ", which had the same changes."
}

// versionChoice is the versions of the overview to pick from, the latest
// first.
type versionChoice struct {
	labels []string
	pages  []page
	picked int
}

// versionSwitcher picks a version of the overview to show, once there is
// more than one.
func (app *app) versionSwitcher(shown func() *review.Overview) {
	choice := func() versionChoice {
		versions := app.rev.Get().Versions()
		if len(versions) < 2 || shown() == nil {
			return versionChoice{}
		}
		slices.Reverse(versions)
		choice := versionChoice{labels: versionLabels(versions, app.rev.Get().Overview), picked: slices.Index(versions, shown())}
		for _, ov := range versions {
			choice.pages = append(choice.pages, app.versionPage(ov))
		}
		return choice
	}
	labels := func() []string { return choice().labels }
	ui.Show(func() bool { return len(labels()) > 0 }, func() {
		picked := bound(func() string {
			if now := choice(); len(now.labels) > 0 {
				return now.labels[now.picked]
			}
			return ""
		})
		popUp(picked, labels).Label("Overview version").Style(
			style.FontSize(fontSmall), style.TextColor(style.Palette.TextMuted), style.Background(style.Transparent), style.BorderWidth(0),
			style.Hover(style.Background(style.Palette.SurfaceHover)),
		).OnChange(func() {
			now := choice()
			if index := slices.Index(now.labels, picked.Peek()); index >= 0 {
				app.goTo(now.pages[index])
			}
		})
	})
}

// aheadBanner lists the earlier versions of the overview whose deeper
// walkthroughs the app still writes ahead, each with a Stop button.
func (app *app) aheadBanner() {
	type ahead struct{ id, text string }
	versions := func() []ahead {
		var out []ahead
		for _, ov := range app.versionsAhead() {
			out = append(out, ahead{ov.ID, fmt.Sprintf("Overview v%d still writes %s ahead.", ov.Version, plural(len(app.aheadOf(ov.ID)), "deeper walkthrough"))})
		}
		return out
	}
	ui.Show(func() bool { return len(versions()) > 0 }, func() {
		warningBox().Style(style.Gap(space(2))).Children(func() {
			ui.For(versions, func(v ahead) string { return v.id }, func(v ahead) {
				ui.Row().Style(style.Gap(space(2.5)), style.Align(style.Center)).Children(func() {
					ui.Text(v.text).Style(style.Grow(1), style.Shrink(1))
					app.cmdButton("stop-ahead", v.id, "Stop")
				})
			})
		})
	})
}

// commitMessage shows the subject and the body of the commit under review.
func (app *app) commitMessage() {
	ui.DynamicOn(func() *gitx.Commit { return app.loaded.Get().commit }, func(cm *gitx.Commit) {
		if cm == nil {
			return
		}
		ui.Column().Style(style.Gap(space(1.5))).Children(func() {
			leadText(cm.Subject).Style(style.FontWeight(style.Bold)).Selectable()
			if cm.Body != "" {
				ui.Text(cm.Body).Selectable()
			}
			caption(cm.Short + " by " + cm.Author + ", " + cm.Time.Format("Jan 2 2006 15:04")).Selectable()
		})
	})
}

// changeTotals counts the files of the scope, their added and deleted
// lines, and the files the user marked as viewed.
type changeTotals struct{ files, additions, deletions, viewed int }

func (app *app) changeTotals() changeTotals {
	totals := changeTotals{files: len(app.loaded.Get().files)}
	for _, f := range app.loaded.Get().files {
		totals.additions += f.Additions
		totals.deletions += f.Deletions
		if app.rev.Get().Viewed[f.Path] {
			totals.viewed++
		}
	}
	return totals
}

func (app *app) summaryLine() {
	ui.DynamicOn(app.changeTotals, func(totals changeTotals) {
		if totals.files == 0 {
			return
		}
		ui.Row().Style(style.Gap(space(3))).Children(func() {
			ui.Text(plural(totals.files, "file")).Style(style.TextColor(style.Palette.TextMuted))
			diffStat(totals.additions, totals.deletions)
			ui.Textf("%d of %d viewed", totals.viewed, totals.files).Style(style.TextColor(style.Palette.TextMuted))
		})
	})
}

func (app *app) overviewIntro(agentName string) {
	card().Style(style.Gap(space(3))).Children(func() {
		cardTitle("Get a walkthrough of these changes")
		ui.Text(agentName + " reads the changes in read-only mode and walks you through them in a few short steps, each with the code that shows it. Go deeper into any step, or ask about it, and you get a walkthrough one level closer to the code. It also answers your checklist and groups the files in the order to review them.").Style(style.TextColor(style.Palette.TextMuted))
		caption("It runs with your own subscription, through the CLI on this Mac. Change the agent and the prompts in Settings.")
		ui.Row().Children(func() {
			app.cmdPrimaryButton("explain", "", "Explain changes with "+agentName)
		})
	})
}

func (app *app) streamingOverview() {
	activity := app.activityOf(store.TargetOverview)
	activityLine(func() string { return cmp.Or(activity(), "Writing…") })
	prose := func() string {
		run := app.runner.run(app.rev.Get(), store.TargetOverview)
		if run == nil {
			return ""
		}
		if start := strings.TrimSpace(run.text.Get()); strings.HasPrefix(start, "{") || strings.HasPrefix(start, "```") {
			return ""
		}
		return run.text.Get()
	}
	ui.Show(func() bool { return prose() != "" }, func() {
		ui.Column().Children(func() { markdown.Stream(prose, false, app.md.Peek()) })
	})
}

func (app *app) overviewSections(text string) {
	for _, s := range review.Sections(text) {
		title := cmp.Or(s.Title, "Summary")
		card := card().Style(style.Gap(space(2)))
		app.discussMenu(card, title, s.Body)
		card.Children(func() {
			ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
				cardTitle(title).Style(style.Grow(1))
				app.sectionThreads(title, s.Body)
			})
			app.markdown(s.Body)
		})
	}
}

// discussMenu gives the card of a part a context menu that starts a
// thread about it.
func (app *app) discussMenu(card ui.Element, title, body string) {
	card.ContextMenu(func(menu *ui.Menu) { app.discussItem(menu, title, body) })
}

// discussPart starts a thread about a part of a page: a step, a section or
// one of its items.
func (app *app) discussPart(title, body string) {
	app.newThread(review.Anchor{Kind: review.AnchorSection, Section: title, Quote: body})
}

// discussItem adds the menu item that starts a thread about a part.
func (app *app) discussItem(menu *ui.Menu, title, body string) {
	app.menuItem(menu, "Discuss", func() { app.discussPart(title, body) })
}

func (app *app) sectionThreads(title, body string) {
	type link struct{ id, label string }
	links := func() []link {
		var links []link
		for _, th := range app.rev.Get().ThreadsOnSection(title) {
			label := "Thread"
			if app.busy(th.ID) {
				label = "Answering…"
			} else if first := firstMessage(th); first != "" {
				label = excerpt(first, 24)
			}
			links = append(links, link{th.ID, label})
		}
		return links
	}
	ui.For(links, func(l link) string { return l.id }, func(l link) {
		ui.Button(l.label).Key("t-" + l.id).Tooltip("Open the thread").OnClick(func() { app.openThread(l.id) })
	})
	ui.Button("Discuss").Key("discuss-" + title).Tooltip("Start a thread about this part").OnClick(func() { app.discussPart(title, body) })
}

// groupCard is a group of files on the overview page.
type groupCard struct {
	id, title, summary string
	files              []fileItem
}

// groupCards lists the groups of files in the order to review them.
func (app *app) groupCards() {
	ui.Show(func() bool { return len(app.groups()) > 0 }, func() {
		sectionHeading(func() string {
			if app.rev.Get().Overview != nil && len(app.rev.Get().Overview.Groups) > 0 {
				return "Review order"
			}
			return "Files by directory"
		})
	})
	cards := func() []groupCard {
		threads := app.rev.Get().ThreadCounts()
		var cards []groupCard
		for gi, g := range app.groups() {
			card := groupCard{id: app.groupID(gi), title: fmt.Sprintf("%d. %s", gi+1, g.Title), summary: g.Summary}
			for _, f := range g.Files {
				card.files = append(card.files, app.fileItem(f, threads))
			}
			cards = append(cards, card)
		}
		return cards
	}
	ui.For(cards, func(card groupCard) string { return card.id }, func(card groupCard) {
		outlineCard().Group().Style(style.Gap(space(1.5))).Children(func() {
			ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
				ui.Text(card.title).Style(style.FontWeight(style.Bold), style.Grow(1))
				// Shown while the pointer is over the card, or the focus in
				// it; hidden, it keeps its room and its stop of Tab.
				ui.Button("Review group").OnClick(func() { app.goTo(page{kindGroup, card.id}) }).
					Style(style.Opacity(0), style.GroupHover(style.Opacity(1)), style.GroupFocusWithin(style.Opacity(1)))
			})
			if card.summary != "" {
				ui.Text(card.summary).Style(style.TextColor(style.Palette.TextMuted))
			}
			for _, f := range card.files {
				ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
					mark := " "
					if f.viewed {
						mark = "✓"
					}
					ui.Text(mark).Style(style.Width(14), style.TextColor(style.Palette.Success))
					textLink(f.path, style.Font(monoFont), style.FontSize(fontSmall)).OnClick(func() { app.goTo(page{kindFile, f.path}) })
					diffStat(f.additions, f.deletions).Style(style.FontSize(fontTiny))
				})
			}
		})
	})
}

func excerpt(text string, limit int) string {
	text = strings.Join(strings.Fields(text), " ")
	runes := []rune(text)
	if len(runes) <= limit {
		return text
	}
	return string(runes[:limit]) + "…"
}
