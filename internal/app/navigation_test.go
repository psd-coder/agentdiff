package app

import (
	"slices"
	"testing"
)

func TestPageStringRoundTrip(t *testing.T) {
	for _, tc := range []struct {
		page page
		text string
	}{
		{overview, "overview"},
		{page{kind: kindThreads}, "threads"},
		{page{kind: kindFeedback}, "feedback"},
		{page{kind: kindAll}, "all"},
		{page{kindWalk, "w3"}, "walk:w3"},
		{page{kindFile, "docs/a:b.md"}, "file:docs/a:b.md"},
		{page{kindGroup, "Tests: unit #2"}, "group:Tests: unit #2"},
		{page{kindArchived, "p1"}, "archived:p1"},
	} {
		if got := tc.page.String(); got != tc.text {
			t.Errorf("%+v.String() = %q, want %q", tc.page, got, tc.text)
		}
		if got := parsePage(tc.text); got != tc.page {
			t.Errorf("parsePage(%q) = %+v, want %+v", tc.text, got, tc.page)
		}
	}
}

func TestParsePageOfUnknownStringIsOverview(t *testing.T) {
	for _, s := range []string{"", "overviews", "walks:w1"} {
		if got := parsePage(s); got != overview {
			t.Errorf("parsePage(%q) = %+v", s, got)
		}
	}
}

var (
	pageA = page{kindFile, "a.go"}
	pageB = page{kindFile, "b.go"}
	pageC = page{kindWalk, "w1"}
)

func goneOf(pages ...page) func(page) bool {
	return func(p page) bool { return slices.Contains(pages, p) }
}

var noneGone = goneOf()

// visit opens the pages in turn from the Overview.
func visit(pages ...page) *navigation {
	navigation := &navigation{}
	for _, p := range pages {
		navigation.goTo(p)
	}
	return navigation
}

func pagesOf(places []place) []page {
	var pages []page
	for _, p := range places {
		pages = append(pages, p.page)
	}
	return pages
}

func TestBackAndForwardReturnThroughThePages(t *testing.T) {
	navigation := visit(pageA, pageB)
	navigation.back(noneGone)
	if navigation.page != pageA {
		t.Fatalf("back = %+v", navigation.page)
	}
	navigation.forward(noneGone)
	if navigation.page != pageB {
		t.Fatalf("forward = %+v", navigation.page)
	}
	navigation.back(noneGone)
	navigation.back(noneGone)
	navigation.back(noneGone)
	if navigation.page != overview {
		t.Errorf("back past the first page = %+v", navigation.page)
	}
}

func TestGoToDropsForward(t *testing.T) {
	navigation := visit(pageA, pageB)
	navigation.back(noneGone)
	navigation.goTo(pageC)
	navigation.forward(noneGone)
	if navigation.page != pageC {
		t.Errorf("forward after a new page = %+v", navigation.page)
	}
}

func TestGoToTheSamePageAddsNoEntry(t *testing.T) {
	navigation := visit(pageA, pageA)
	navigation.back(noneGone)
	if navigation.page != overview {
		t.Errorf("back = %+v", navigation.page)
	}
}

func TestBackSkipsGonePages(t *testing.T) {
	navigation := visit(pageA, pageB, pageC)
	navigation.back(goneOf(pageB))
	if navigation.page != pageA {
		t.Errorf("back = %+v", navigation.page)
	}
}

func TestForwardSkipsGonePages(t *testing.T) {
	navigation := visit(pageA, pageB, pageC)
	navigation.back(noneGone)
	navigation.back(noneGone)
	navigation.forward(goneOf(pageB))
	if navigation.page != pageC {
		t.Errorf("forward = %+v", navigation.page)
	}
}

func TestBackWithOnlyGonePagesStays(t *testing.T) {
	navigation := &navigation{page: pageB, history: []place{{page: pageA}}}
	navigation.back(goneOf(pageA))
	if navigation.page != pageB {
		t.Errorf("back = %+v", navigation.page)
	}
}

func TestReplaceAddsNoEntry(t *testing.T) {
	navigation := visit(pageA, pageB)
	navigation.back(noneGone)
	navigation.replace(navigation.follow(pageC))
	navigation.back(noneGone)
	if navigation.page != overview {
		t.Errorf("back = %+v", navigation.page)
	}
	navigation.forward(noneGone)
	navigation.forward(noneGone)
	if navigation.page != pageB {
		t.Errorf("forward after replace = %+v", navigation.page)
	}
}

func TestForgetRemovesGonePagesFromBackAndForward(t *testing.T) {
	navigation := visit(pageC, pageA, pageB, pageC)
	navigation.back(noneGone)
	navigation.back(noneGone)
	navigation.forget(goneOf(pageC))
	if slices.Contains(pagesOf(navigation.history), pageC) || slices.Contains(pagesOf(navigation.ahead), pageC) {
		t.Errorf("history %+v, ahead %+v", navigation.history, navigation.ahead)
	}
	navigation.forward(noneGone)
	if navigation.page != pageB {
		t.Errorf("forward = %+v", navigation.page)
	}
}

func TestBackSkipsTheTopEqualToThePageAfterReplace(t *testing.T) {
	navigation := visit(pageA, pageC)
	navigation.replace(navigation.follow(pageA))
	if previous, _ := navigation.prev(noneGone); previous != overview {
		t.Errorf("prev = %+v", previous)
	}
	navigation.back(noneGone)
	if navigation.page != overview {
		t.Errorf("back = %+v", navigation.page)
	}
}

func TestPrevNamesThePageBackOpens(t *testing.T) {
	for _, tc := range []struct {
		name  string
		nav   *navigation
		gone  func(page) bool
		found bool
	}{
		{"plain", visit(pageA, pageB), noneGone, true},
		{"gone top", visit(pageA, pageB, pageC), goneOf(pageB), true},
		{"all gone", &navigation{page: pageC, history: []place{{page: pageA}, {page: pageB}}}, goneOf(pageA, pageB), false},
		{"empty", &navigation{}, noneGone, false},
	} {
		prev, ok := tc.nav.prev(tc.gone)
		before := tc.nav.page
		tc.nav.back(tc.gone)
		if ok != tc.found {
			t.Errorf("%s: prev found %v", tc.name, ok)
		}
		if ok && tc.nav.page != prev {
			t.Errorf("%s: prev %+v, back opened %+v", tc.name, prev, tc.nav.page)
		}
		if !ok && tc.nav.page != before {
			t.Errorf("%s: back moved to %+v without a previous page", tc.name, tc.nav.page)
		}
	}
}

func TestNextNamesThePageForwardOpens(t *testing.T) {
	backed := func(pages ...page) *navigation {
		nav := visit(pages...)
		nav.back(noneGone)
		nav.back(noneGone)
		return nav
	}
	for _, tc := range []struct {
		name string
		nav  *navigation
		gone func(page) bool
		want page
		ok   bool
	}{
		{"plain", backed(pageA, pageB, pageC), noneGone, pageB, true},
		{"gone top", backed(pageA, pageB, pageC), goneOf(pageB), pageC, true},
		{"nothing ahead", visit(pageA, pageB), noneGone, page{}, false},
	} {
		next, ok := tc.nav.next(tc.gone)
		if ok != tc.ok || next != tc.want {
			t.Errorf("%s: next = %+v, %v; want %+v, %v", tc.name, next, ok, tc.want, tc.ok)
		}
	}
}

func TestHistoryKeepsTheLastPages(t *testing.T) {
	navigation := &navigation{}
	for i := range maxHistory + 5 {
		navigation.goTo(page{kindWalk, string(rune('a' + i))})
	}
	if len(navigation.history) != maxHistory {
		t.Errorf("history holds %d pages", len(navigation.history))
	}
}

func TestFileOpensInTheTabOnScreen(t *testing.T) {
	navigation := visit(pageC, pageA)
	if navigation.tab != tabWalkthrough || navigation.from != pageC {
		t.Errorf("a file opened from a walk is in tab %d, from %+v", navigation.tab, navigation.from)
	}
	navigation = visit(page{kind: kindAll}, pageA)
	if navigation.tab != tabCode {
		t.Errorf("a file opened from all files is in tab %d", navigation.tab)
	}
}

func TestTabOpensItsLastPage(t *testing.T) {
	all := page{kind: kindAll}
	navigation := visit(pageC, all, pageA)
	navigation.openTab(tabWalkthrough, noneGone)
	if navigation.page != pageC {
		t.Fatalf("the walkthrough tab opened %+v, want its walk", navigation.page)
	}
	navigation.openTab(tabCode, noneGone)
	if navigation.page != pageA {
		t.Fatalf("the code tab opened %+v, want its file", navigation.page)
	}
	navigation.openTab(tabCode, noneGone)
	if navigation.page != all {
		t.Fatalf("the code tab on screen opened %+v, want all files", navigation.page)
	}
	navigation.openTab(tabWalkthrough, goneOf(pageC))
	if navigation.page != overview {
		t.Errorf("the walkthrough tab opened %+v, want the overview for a gone walk", navigation.page)
	}
}

func TestCommentsTabOpensOnItsFirstPage(t *testing.T) {
	navigation := visit(page{kind: kindThreads}, pageA, overview)
	navigation.openTab(tabComments, noneGone)
	if navigation.page != (page{kind: kindThreads}) {
		t.Errorf("the comments tab opened %+v", navigation.page)
	}
}

func TestBackReturnsToTheTab(t *testing.T) {
	navigation := visit(pageA)
	navigation.openTab(tabCode, noneGone)
	navigation.goTo(pageA)
	navigation.back(noneGone)
	navigation.back(noneGone)
	if navigation.page != pageA || navigation.tab != tabWalkthrough {
		t.Errorf("back opened %+v in tab %d, want the file in the walkthrough tab", navigation.page, navigation.tab)
	}
}
