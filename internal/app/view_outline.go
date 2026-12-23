package app

import (
	"fmt"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

// walkNav is the sidebar of the Walkthrough tab: the overview, its steps
// and sections, and the code and deeper walkthroughs of the part chosen.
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
	switch row.kind {
	case outlinePart:
		// A click on the part already chosen scrolls back to it.
		item.OnClick(func() { app.openPart(row.item) })
	case outlineRef:
		item.Style(style.Font(monoFont), style.FontSize(fontSmall))
	case outlineWalk:
		item.ContextMenu(func(m *ui.Menu) {
			app.cmdMenu(m, row.walk, "stop-walk", "regenerate-walk", "walk-log", "", "delete-walk")
		})
	case outlineHeading:
	}
}
