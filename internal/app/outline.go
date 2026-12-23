package app

import (
	"cmp"
	"fmt"
	"path"
	"strings"

	"github.com/psd-coder/agentdiff/internal/review"
)

// outlineItem names a part of the overview: a step, an item of a section,
// or one of the code references in it. The numbers start at 1, so the zero
// value names nothing. Section is 0 for a step, and ref is 0 for the step
// or the item itself.
type outlineItem struct{ section, index, ref int }

// whole is the step or the item that a reference is in.
func (item outlineItem) whole() outlineItem { return outlineItem{item.section, item.index, 0} }

func (item outlineItem) String() string {
	return fmt.Sprintf("item:%d.%d.%d", item.section, item.index, item.ref)
}

type outlineKind uint8

const (
	outlineHeading outlineKind = iota
	outlinePart
	outlineRef
	outlineWalk
)

// outlineRow is a row of the sidebar of the Walkthrough tab.
type outlineRow struct {
	kind  outlineKind
	id    string
	title string
	// tip is the whole text of a title that the row can cut.
	tip  string
	item outlineItem
	// walk is the deeper walkthrough whose state the row shows, or "".
	walk    string
	depth   int
	threads int
}

// openWalkthrough is the walkthrough of the overview version that the
// Walkthrough tab shows, or nil while there is none to read.
func (app *app) openWalkthrough() (*review.Overview, *review.Walkthrough) {
	ov := app.versionOn(app.nav.Get().from)
	return ov, app.overviewBody(ov).walk
}

// outline lists the steps and the sections of the overview. The part
// chosen also shows its code and its deeper walkthroughs. A walkthrough
// into a step the overview does not show comes at the end.
func (app *app) outline() []outlineRow {
	ov, walkthrough := app.openWalkthrough()
	top := ""
	if ov != nil {
		top = ov.ID
	}
	var rows []outlineRow
	listed := map[string]bool{}
	if walkthrough != nil {
		if len(walkthrough.Steps) > 0 {
			rows = append(rows, outlineRow{kind: outlineHeading, id: "heading:0", title: "Steps"})
		}
		for i, step := range walkthrough.Steps {
			walk := app.stepLinks(top, step.ID).deeper
			listed[walk] = true
			rows = append(rows, app.partRows(outlineItem{0, i + 1, 0}, fmt.Sprintf("%d. %s", i+1, step.Title), step.Title, step, walk)...)
		}
		for i, section := range walkthrough.Sections {
			if section.Title != "" {
				rows = append(rows, outlineRow{kind: outlineHeading, id: fmt.Sprintf("heading:%d", i+1), title: section.Title})
			}
			for j, it := range section.Items {
				title := itemTitle(it, j)
				rows = append(rows, app.partRows(outlineItem{i + 1, j + 1, 0}, title, app.pathLabel(top, section.Title, title), it, "")...)
			}
		}
	}
	for _, walk := range app.rev.Get().Walks {
		if walk.Parent == top && walk.Question == "" && !listed[walk.ID] {
			rows = append(rows, app.walkRows(walk.ID, app.rev.Get().WalkTitle(walk), 0)...)
		}
	}
	return rows
}

// itemTitle is the title of the item at index of a section.
func itemTitle(item review.Step, index int) string {
	return cmp.Or(item.Title, fmt.Sprintf("Item %d", index+1))
}

// partRows are the rows of a step or an item of a section. label names it
// for its threads, and walk is its deeper walkthrough.
func (app *app) partRows(item outlineItem, title, label string, part review.Step, walk string) []outlineRow {
	row := outlineRow{kind: outlinePart, id: item.String(), title: title, tip: title, item: item, walk: walk, threads: len(app.rev.Get().ThreadsOnSection(label))}
	if app.chosenPart() != item {
		return []outlineRow{row}
	}
	row.walk = ""
	rows := []outlineRow{row}
	for i, ref := range part.Refs {
		if diff := app.loaded.Get().diffs[ref.File]; diff == nil || diff.body.Get().state == nil {
			continue
		}
		to := outlineItem{item.section, item.index, i + 1}
		rows = append(rows, outlineRow{kind: outlineRef, id: to.String(), title: strings.TrimSuffix(path.Base(ref.Label()), " (+)"), tip: ref.Label(), item: to, depth: 1})
	}
	if walk != "" {
		rows = append(rows, app.walkRows(walk, "Deeper walkthrough", 1)...)
	}
	return rows
}

// walkRows are the rows of a deeper walkthrough and of the ones under it.
func (app *app) walkRows(id, title string, depth int) []outlineRow {
	rows := []outlineRow{{kind: outlineWalk, id: page{kindWalk, id}.String(), title: title, tip: title, walk: id, depth: depth}}
	for _, walk := range app.rev.Get().Walks {
		if walk.Parent == id && walk.Question == "" {
			rows = append(rows, app.walkRows(walk.ID, app.rev.Get().WalkTitle(walk), depth+1)...)
		}
	}
	return rows
}

// chosenPart is the step or the item of a section the reader is in: the
// one chosen, or the step above the deeper walkthrough on screen.
func (app *app) chosenPart() outlineItem {
	here := app.nav.Get().place
	if here.from.kind != kindWalk {
		return here.item.whole()
	}
	_, walkthrough := app.openWalkthrough()
	path := app.rev.Get().WalkPath(here.from.key)
	if walkthrough == nil || len(path) == 0 {
		return outlineItem{}
	}
	for i, step := range walkthrough.Steps {
		if step.ID == path[0].StepID {
			return outlineItem{0, i + 1, 0}
		}
	}
	return outlineItem{}
}

// openRow opens what a row of a sidebar leads to: a part of the overview,
// its code, or a page.
func (app *app) openRow(id string) {
	for _, row := range app.outline() {
		if row.id != id {
			continue
		}
		switch row.kind {
		case outlinePart:
			app.openPart(row.item)
			return
		case outlineRef:
			app.openPartRef(row.item)
			return
		case outlineHeading, outlineWalk:
		}
	}
	if app.openComment(id) {
		return
	}
	to := parsePage(id)
	if to.kind == kindFeedback {
		// A thread beside the feedback would keep its own row chosen.
		app.closeThread()
	}
	if to == overview && app.page() == overview {
		app.scrollOf(overview.String()).ScrollTo(0, 0)
	}
	app.goTo(to)
}

// openPart shows a step or an item of a section on the overview page.
func (app *app) openPart(item outlineItem) {
	ov, _ := app.openWalkthrough()
	app.goTo(app.versionPage(ov))
	app.choosePart(item)
	app.jump.Set(item)
}

// openPartRef opens the diff of a code reference of the overview, and
// keeps the part it is in beside the diff.
func (app *app) openPartRef(item outlineItem) {
	_, walkthrough := app.openWalkthrough()
	parts := walkthrough.Steps
	if item.section > 0 {
		parts = walkthrough.Sections[item.section-1].Items
	}
	app.openRef(parts[item.index-1].Refs[item.ref-1])
	app.choosePart(item)
}

func (app *app) choosePart(item outlineItem) {
	app.nav.Update(func(nav *navigation) {
		here := nav.place
		here.item = item
		nav.replace(here)
	})
}
