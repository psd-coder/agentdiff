package app

import (
	"fmt"
	"path"

	"github.com/egoist/mygo/ui"
)

// page is the page on screen.
func (app *app) page() page { return app.nav.Get().page }

func (app *app) goTo(page page) { app.nav.Update(func(nav *navigation) { nav.goTo(page) }) }

func (app *app) replacePage(page page) {
	app.nav.Update(func(nav *navigation) { nav.replace(page) })
}

func (app *app) goBack() { app.nav.Update(func(nav *navigation) { nav.back(app.pageGone) }) }

func (app *app) goForward() { app.nav.Update(func(nav *navigation) { nav.forward(app.pageGone) }) }

// backPage is the page Back opens.
func (app *app) backPage() (page, bool) {
	nav := app.nav.Get()
	return nav.prev(app.pageGone)
}

// forwardPage is the page Forward opens.
func (app *app) forwardPage() (page, bool) {
	nav := app.nav.Get()
	return nav.next(app.pageGone)
}

// pageGone reports whether the target of p is gone: a deleted walk or
// version of the overview, a file out of the changes, a group that no
// longer exists or a dropped earlier review.
func (app *app) pageGone(page page) bool {
	switch page.kind {
	case kindOverview:
		return page.key != "" && app.rev.Get().OverviewOf(page.key) == nil
	case kindWalk:
		return app.rev.Get().Walk(page.key) == nil
	case kindFile:
		return app.loaded.Get().diffs[page.key] == nil
	case kindArchived:
		return app.reviews.Get().Find(page.key) == nil
	case kindGroup:
		_, found := app.groupIndex(page.key)
		return !found
	case kindThreads, kindFeedback, kindAll:
	}
	return false
}

// carriedPage is the page another scope opens on. It is the page on
// screen, or the Overview for a page that belongs to one review: a walk,
// an earlier review or a version of the overview.
func (app *app) carriedPage() page {
	switch current := app.page(); current.kind {
	case kindThreads, kindFeedback, kindAll, kindFile, kindGroup:
		return current
	case kindOverview, kindWalk, kindArchived:
	}
	return overview
}

// landOn shows the carried page once the changes of the scope are read.
// All files diff stands in for a file or a group the scope does not have.
func (app *app) landOn(carried page) {
	if (carried.kind == kindFile || carried.kind == kindGroup) && app.pageGone(carried) {
		carried = page{kind: kindAll}
	}
	app.replacePage(carried)
}

// leaveGone forgets the gone pages in Back and Forward, and replaces a
// gone page on screen with the Overview.
func (app *app) leaveGone() {
	app.nav.Update(func(nav *navigation) { nav.forget(app.pageGone) })
	if app.pageGone(app.page()) {
		app.replacePage(overview)
	}
}

// openPage goes to the page and puts the keyboard focus on it.
func (app *app) openPage(page page) {
	app.goTo(page)
	app.pageFocus.Set(true)
}

// pageScroll is the scroll of a page, which keeps its place. It takes the
// keyboard focus that Focus Page and Cmd+1 to Cmd+4 move to the page, so
// that the arrows and Page Up and Page Down scroll it.
func (app *app) pageScroll(page page) ui.Element {
	scroll := ui.ScrollView().TrackScroll(app.scrollOf(page.String())).Focusable().FocusRing(false)
	app.takePageFocus(func() { scroll.Focus() })
	return scroll
}

// takePageFocus calls focus when the keyboard focus moves to the page.
func (app *app) takePageFocus(focus func()) {
	ui.Watch(app.pageFocus.Get, func(wanted, _ bool) {
		if wanted {
			app.pageFocus.Set(false)
			focus()
		}
	})
}

// scrollOf is the scroll place of a page or a panel, by its key, so that
// a page opened again shows where the reviewer left it.
func (app *app) scrollOf(key string) *ui.ScrollState {
	scroll := app.scrolls[key]
	if scroll == nil {
		scroll = ui.NewScrollState()
		app.scrolls[key] = scroll
	}
	return scroll
}

func (app *app) pageLabel(page page) string {
	switch page.kind {
	case kindOverview:
		if ov := app.rev.Get().OverviewOf(page.key); ov != nil && ov != app.rev.Get().Overview {
			return fmt.Sprintf("Overview v%d", ov.Version)
		}
		return "Overview"
	case kindThreads:
		return "Comments"
	case kindFeedback:
		return "Feedback"
	case kindAll:
		return "All files diff"
	case kindArchived:
		return "Earlier review"
	case kindWalk:
		if walk := app.rev.Get().Walk(page.key); walk != nil {
			return excerpt(app.rev.Get().WalkTitle(walk), 48)
		}
	case kindFile:
		return path.Base(page.key)
	case kindGroup:
		if index, ok := app.groupIndex(page.key); ok {
			return app.groups()[index].Title
		}
	}
	return "previous page"
}

// navTip is the tooltip of the Back or Forward button: it names the page
// the button opens.
func (app *app) navTip(label string, to page, ok bool) string {
	if !ok {
		return label
	}
	return label + " to " + app.pageLabel(to)
}
