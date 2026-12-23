package app

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

// walkNav is the sidebar of the Walkthrough tab: the overview, its steps
// and sections, and the deeper walkthroughs of the step being read.
func (app *app) walkNav() {
	app.navSidebar(func(end rowMarks) {
		ui.SidebarItem(overview.String(), overviewIcon, "Overview").Children(func() {
			end(overview.String(), func() { app.targetMark(review.TargetOverview) })
		}).ContextMenu(func(m *ui.Menu) {
			app.cmdMenu(m, "", "explain", "stop-overview", "regenerate-overview", "overview-log", "", "start-over")
		})
		ui.For(app.outline, func(row outlineRow) string { return row.id }, func(row outlineRow) { app.outlineRowView(row, end) })
		ui.Show(func() bool { return app.applies(app.cmd("explain"), "") }, func() {
			ui.Column().Style(style.Gap(space(2)), style.Padding(space(2)), style.Align(style.Start)).Children(func() {
				caption("The steps show here once an agent has explained the changes.")
				app.cmdButton("explain", "", "Explain")
			})
		})
	}).Style(style.Grow(1), style.Shrink(1), style.MinHeight(0)).Label("Walkthrough")
}

func (app *app) outlineRowView(row outlineRow, end rowMarks) {
	if row.kind == outlineHeading {
		sidebarHeading(row.title, nil)
		return
	}
	item := ui.SidebarItem(row.id, nil, row.title).Tooltip(row.tip).Level(row.depth + 1).
		Style(style.PaddingLeft(space(2 + 3*float32(row.depth)))).Children(func() {
		end(row.id, func() {
			if row.threads > 0 {
				badge(fmt.Sprint(row.threads))
			}
			if row.walk != "" {
				app.targetMark(row.walk)
			}
		})
	})
	if row.walk != "" {
		item.ContextMenu(func(m *ui.Menu) {
			app.cmdMenu(m, row.walk, "stop-walk", "regenerate-walk", "walk-log", "", "delete-walk")
		})
	}
	if row.kind != outlinePart {
		return
	}
	// A click on the part already chosen scrolls back to it.
	item.OnClick(func() { app.openPart(row.item) })
	ui.Watch(func() bool { return app.chosenRow() == row.id }, func(chosen, _ bool) {
		if chosen {
			item.ScrollIntoView(ui.ScrollIntoViewOptions{NearestContainer: true})
		}
	})
}

// partLead is how far below the top of the page a part may start and
// still be the one being read.
const partLead = 80

type partCard struct {
	part outlineItem
	card ui.Element
}

// partCards are the cards of the steps and the section items on the
// overview page, in order. They scroll the page to the part chosen in the
// sidebar, and choose the part the reader scrolls to.
type partCards struct {
	app    *app
	scroll ui.Element
	state  *ui.ScrollState
	cards  []partCard
	// jumped is the card the sidebar scrolled the page to, until the
	// reader scrolls away from there.
	jumped partCard
}

func (parts *partCards) add(card ui.Element, part outlineItem) {
	if parts == nil {
		return
	}
	added := partCard{part, card}
	parts.cards = append(parts.cards, added)
	ui.Watch(parts.app.jump.Get, func(wanted, _ outlineItem) {
		if wanted == part {
			parts.app.jump.Set(outlineItem{})
			parts.jumped = added
			card.ScrollIntoView(ui.ScrollIntoViewOptions{Align: style.Start})
		}
	})
}

// follow chooses the part at the place the page is scrolled to.
func (parts *partCards) follow() {
	if parts.atJump() {
		return
	}
	parts.jumped = partCard{}
	if part := parts.reading(); part != parts.app.nav.Peek().item {
		parts.app.choosePart(part)
	}
}

// atJump reports whether the page is where the jump put it: with the card
// at its top, or at the end of the page when the card cannot get there.
func (parts *partCards) atJump() bool {
	if parts.jumped.part == (outlineItem{}) {
		return false
	}
	below := parts.jumped.card.Bounds().Y - parts.scroll.Bounds().Y
	return below > -1 && (below < 1 || parts.state.Y() >= parts.state.MaxY()-1)
}

// reading is the last part that starts above a line near the top of the
// page. Over the last screen the line moves down to the bottom, because
// the parts there never reach the top.
func (parts *partCards) reading() outlineItem {
	scrolled, end := parts.state.Y(), parts.state.MaxY()
	if scrolled <= 0 {
		return outlineItem{}
	}
	view := parts.scroll.Bounds()
	last := min(view.H, end)
	line := view.Y + partLead + (view.H-partLead)*(1-min(end-scrolled, last)/last)
	var reading outlineItem
	for _, card := range parts.cards {
		if card.card.Bounds().Y > line {
			break
		}
		reading = card.part
	}
	return reading
}
