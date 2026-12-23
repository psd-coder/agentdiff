package app

import (
	"cmp"
	"fmt"

	"github.com/psd-coder/agentdiff/internal/review"
)

// outlineItem names a part of the overview: a step, or an item of a
// section. The numbers start at 1, so the zero value names nothing.
// Section is 0 for a step.
type outlineItem struct{ section, index int }

func (item outlineItem) String() string { return fmt.Sprintf("item:%d.%d", item.section, item.index) }

type outlineKind uint8

const (
	outlineHeading outlineKind = iota
	outlinePart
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

// outline lists the steps and the sections of the overview. The deeper
// walkthroughs of a step only show while one of them is open. A
// walkthrough into a step the overview does not show comes at the end.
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
		open := app.openStep()
		for i, step := range walkthrough.Steps {
			row := app.partRow(outlineItem{0, i + 1}, fmt.Sprintf("%d. %s", i+1, step.Title), step.Title)
			walk := app.stepLinks(top, step.ID).deeper
			listed[walk] = true
			if walk == "" || step.ID != open {
				row.walk = walk
				rows = append(rows, row)
				continue
			}
			rows = append(append(rows, row), app.walkRows(walk, "Deeper walkthrough", 1)...)
		}
		for i, section := range walkthrough.Sections {
			if section.Title != "" {
				rows = append(rows, outlineRow{kind: outlineHeading, id: fmt.Sprintf("heading:%d", i+1), title: section.Title})
			}
			for j, it := range section.Items {
				title := itemTitle(it, j)
				rows = append(rows, app.partRow(outlineItem{i + 1, j + 1}, title, app.pathLabel(top, section.Title, title)))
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

// partRow is the row of a step or an item of a section. label names it for
// its threads.
func (app *app) partRow(item outlineItem, title, label string) outlineRow {
	return outlineRow{kind: outlinePart, id: item.String(), title: title, tip: title, item: item, threads: len(app.rev.Get().ThreadsOnSection(label))}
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

// openStep is the id of the step above the deeper walkthrough on screen,
// or "".
func (app *app) openStep() string {
	here := app.nav.Get().from
	if here.kind != kindWalk {
		return ""
	}
	if path := app.rev.Get().WalkPath(here.key); len(path) > 0 {
		return path[0].StepID
	}
	return ""
}

// openRow opens what a row of a sidebar leads to: a part of the overview,
// a comment, or a page.
func (app *app) openRow(id string) {
	for _, row := range app.outline() {
		if row.id == id && row.kind == outlinePart {
			app.openPart(row.item)
			return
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

func (app *app) choosePart(item outlineItem) {
	app.nav.Update(func(nav *navigation) {
		here := nav.place
		here.item = item
		nav.replace(here)
	})
}
