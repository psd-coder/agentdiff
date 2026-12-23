package app

import (
	"slices"
	"strings"
)

type pageKind int

const (
	kindOverview pageKind = iota
	kindThreads
	kindFeedback
	kindAll
	kindWalk
	kindFile
	kindGroup
	kindArchived
)

// page is a page of the main area. key names its target: the id of a
// walk or an earlier review, the path of a file or the id of a group.
type page struct {
	kind pageKind
	key  string
}

var overview = page{kind: kindOverview}

// pageNames are the string forms of the pages, without the key. The
// string form is the widget key of the page and its sidebar id.
var pageNames = map[pageKind]string{
	kindOverview: "overview",
	kindThreads:  "threads",
	kindFeedback: "feedback",
	kindAll:      "all",
	kindWalk:     "walk:",
	kindFile:     "file:",
	kindGroup:    "group:",
	kindArchived: "archived:",
}

func (page page) String() string { return pageNames[page.kind] + page.key }

// parsePage reads the string form of a page. A string that names no page
// is the Overview.
func parsePage(text string) page {
	for kind, name := range pageNames {
		if !strings.HasSuffix(name, ":") {
			if text == name {
				return page{kind: kind}
			}
			continue
		}
		if key, ok := strings.CutPrefix(text, name); ok {
			return page{kind, key}
		}
	}
	return overview
}

// tab is a tab of the sidebar: what it lists under the changes to review.
type tab int

const (
	tabWalkthrough tab = iota
	tabCode
	tabComments
)

const tabCount = 3

// tab is the tab whose sidebar leads to the page. It reports false for a
// file, which opens in every tab.
func (page page) tab() (tab, bool) {
	switch page.kind {
	case kindOverview, kindWalk, kindArchived:
		return tabWalkthrough, true
	case kindAll, kindGroup:
		return tabCode, true
	case kindThreads, kindFeedback:
		return tabComments, true
	case kindFile:
	}
	return 0, false
}

// place is a page in the tab that shows it.
type place struct {
	page page
	tab  tab
	// from is the page itself, or the page of the tab that a file was
	// opened from.
	from page
	// item is the part of the overview chosen in the sidebar, if any.
	item outlineItem
}

// home is the first page of the tab.
func (tab tab) home() place {
	first := [tabCount]page{tabWalkthrough: overview, tabCode: {kind: kindAll}, tabComments: {kind: kindThreads}}[tab]
	return place{page: first, tab: tab, from: first}
}

// follow is the place that a link to the page opens from here. A file
// stays in the tab, so that the list it was opened from stays beside it.
func (here place) follow(to page) place {
	if tab, ok := to.tab(); ok {
		return place{page: to, tab: tab, from: to}
	}
	here.page, here.item = to, here.item.whole()
	return here
}

// row is the id of the row that the sidebar shows chosen. A file only has
// a row in the Code tab. The other tabs keep the row it was opened from.
func (here place) row() string {
	switch {
	case here.tab == tabCode:
		return here.page.String()
	case here.item != outlineItem{}:
		return here.item.String()
	}
	return here.from.String()
}

// carried is the place where another scope opens: the same page of the
// Code tab, as the reviewer reads the code of one commit after the other.
// The pages of the other tabs belong to one review, so the tab opens on
// its first page.
func (here place) carried() place {
	if here.tab == tabCode || here.page.kind == kindFeedback {
		return here
	}
	return here.tab.home()
}

func (here place) same(other place) bool { return here.page == other.page && here.tab == other.tab }

// maxHistory is how many places Back can return through.
const maxHistory = 50

// navigation is the place on screen with the places Back and Forward open.
// Back and Forward skip the places whose page gone reports, and those the
// same as the place on screen.
type navigation struct {
	place
	history []place
	ahead   []place
	// last is the last place shown in each tab.
	last [tabCount]place
}

// goTo opens the page and remembers the place it leaves, for Back.
func (navigation *navigation) goTo(page page) { navigation.open(navigation.follow(page)) }

func (navigation *navigation) open(to place) {
	if !to.same(navigation.place) {
		navigation.history = push(navigation.history, navigation.place)
		navigation.ahead = nil
	}
	navigation.replace(to)
}

// openTab opens the place last shown in the tab. It opens the first page
// of the tab on screen, and of the comments, where the thread that was
// beside a file can be closed.
func (navigation *navigation) openTab(tab tab, gone func(page) bool) {
	last := navigation.last[tab]
	if tab == navigation.tab || tab == tabComments || last.tab != tab || gone(last.page) {
		last = tab.home()
	}
	navigation.open(last)
}

// replace shows the place instead of the one on screen, which Back does
// not return to.
func (navigation *navigation) replace(to place) {
	navigation.place = to
	navigation.last[to.tab] = to
}

// forget removes the gone pages from Back and Forward.
func (navigation *navigation) forget(gone func(page) bool) {
	navigation.history = deleteGone(navigation.history, gone)
	navigation.ahead = deleteGone(navigation.ahead, gone)
}

// prev is the page back opens.
func (navigation *navigation) prev(gone func(page) bool) (page, bool) {
	return navigation.peek(navigation.history, gone)
}

// next is the page forward opens.
func (navigation *navigation) next(gone func(page) bool) (page, bool) {
	return navigation.peek(navigation.ahead, gone)
}

func (navigation *navigation) peek(places []place, gone func(page) bool) (page, bool) {
	index := navigation.lastOpen(places, gone)
	if index < 0 {
		return page{}, false
	}
	return places[index].page, true
}

func (navigation *navigation) back(gone func(page) bool) {
	navigation.history, navigation.ahead = navigation.step(navigation.history, navigation.ahead, gone)
}

func (navigation *navigation) forward(gone func(page) bool) {
	navigation.ahead, navigation.history = navigation.step(navigation.ahead, navigation.history, gone)
}

// step opens the last place of from that Back or Forward can open, drops
// the places after it, and remembers the place it leaves in to.
func (navigation *navigation) step(from, to []place, gone func(page) bool) ([]place, []place) {
	index := navigation.lastOpen(from, gone)
	if index < 0 {
		return from, to
	}
	to = push(to, navigation.place)
	navigation.replace(from[index])
	return from[:index], to
}

// lastOpen is the index of the last place that Back or Forward can open,
// or -1.
func (navigation *navigation) lastOpen(places []place, gone func(page) bool) int {
	for i, p := range slices.Backward(places) {
		if !p.same(navigation.place) && !gone(p.page) {
			return i
		}
	}
	return -1
}

func push(places []place, left place) []place {
	places = append(places, left)
	if len(places) > maxHistory {
		places = places[1:]
	}
	return places
}

func deleteGone(places []place, gone func(page) bool) []place {
	var kept []place
	for _, p := range places {
		if !gone(p.page) {
			kept = append(kept, p)
		}
	}
	return kept
}
