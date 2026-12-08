package app

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

// archivedPage shows an archived review as it was written, read-only:
// its walkthroughs with the code they saved, its questions and comments.
func (app *app) archivedPage(id string) {
	earlier := app.reviews.Peek().Find(id)
	if earlier == nil {
		emptyState("Earlier review not found", "It was restored, moved or deleted.")
		return
	}
	rev, ov := earlier.Rev, earlier.Rev.Overview
	app.pageScroll(page{kindArchived, id}).Style(style.Grow(1), style.Width(style.Fill)).Children(func() {
		pageColumn().Style(style.Gap(space(4))).Children(func() {
			ui.Row().Style(style.Gap(space(3)), style.Align(style.Center)).Children(func() {
				pageTitle("Earlier review")
				ui.Spacer()
				app.cmdPrimaryButton("open-archived-commit", id, "Open commit")
				app.cmdPrimaryButton("move-archived", id, "Move review to the commit")
				app.cmdButton("restore-archived", id, "Restore")
				app.cmdButton("delete-archived", id, "Delete")
			})
			caption(overviewBy(ov))
			caption(live(app, func() string { return app.earlierStatus(id) }))
			seen := map[string]bool{}
			switch {
			case ov.Walk != nil:
				app.savedWalkthrough(rev, ov.ID, true, ov.Walk, seen)
			case ov.Markdown != "":
				app.markdown(ov.Markdown)
			}
			app.savedGroups(ov.Groups)
			app.savedThreads(rev.Threads)
		})
	})
}

// earlierStatus says where the changes of an archived review are now.
func (app *app) earlierStatus(id string) string {
	earlier := app.reviews.Get().Find(id)
	if earlier == nil {
		return ""
	}
	text := "It was written for uncommitted changes that are no longer in the working tree. It comes back by itself when those changes do."
	switch {
	case earlier.MovedTo != "":
		text = "It was written for changes that are now commit " + app.commitName(earlier.MovedTo) + ". The review moves there when you open the commit."
	case earlier.Probably != "":
		text = "Its files were probably committed in " + app.commitName(earlier.Probably) + ", which changes all of them. The commit has other changes too, so the review does not move there by itself."
	}
	if !app.rev.Get().Empty() {
		text += " Restore works while the uncommitted changes have no review of their own."
	}
	return text
}

// savedWalkthrough shows a walkthrough of an archived review. With
// nested, the walks under its steps show inside them. parent is the walk
// or the overview version it belongs to. seen keeps a walk from showing
// twice.
func (app *app) savedWalkthrough(rev *review.Review, parent string, nested bool, walkthrough *review.Walkthrough, seen map[string]bool) {
	if walkthrough.Summary != "" {
		leadText(walkthrough.Summary).Selectable()
	}
	for i, s := range walkthrough.Steps {
		card().Style(style.Gap(space(2.5))).Children(func() {
			cardTitle(fmt.Sprintf("%d. %s", i+1, s.Title))
			if s.Text != "" {
				app.markdown(s.Text)
			}
			for _, r := range s.Refs {
				app.snippetView(r, savedSnippet(r), nil)
			}
			if !nested {
				return
			}
			for _, sub := range rev.WalksOn(parent, s.ID) {
				app.savedWalk(rev, sub, seen)
			}
		})
	}
	for _, sec := range walkthrough.Sections {
		if sec.Title != "" {
			sectionHeading(sec.Title)
		}
		for _, it := range sec.Items {
			outlineCard().Style(style.Gap(space(1.5))).Children(func() {
				if it.Title != "" {
					ui.Text(it.Title).Style(style.FontWeight(style.Bold))
				}
				if it.Text != "" {
					app.markdown(it.Text)
				}
				for _, r := range it.Refs {
					app.snippetView(r, savedSnippet(r), nil)
				}
			})
		}
	}
	if !nested {
		return
	}
	for _, q := range rev.WalksOn(parent, "") {
		app.savedWalk(rev, q, seen)
	}
}

// savedWalk shows a deeper walkthrough, or a question with its answers,
// inside the step or the page it belongs to.
func (app *app) savedWalk(rev *review.Review, walk *review.Walk, seen map[string]bool) {
	if seen[walk.ID] {
		return
	}
	seen[walk.ID] = true
	ui.Column().Key("walk-"+walk.ID).Style(style.Gap(space(2.5)), style.Padding(0, 0, 0, space(4)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 0, 2)).Children(func() {
		if walk.Question == "" {
			ui.Text("Deeper: "+rev.WalkTitle(walk)).Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
		}
		for i, turn := range walk.Turns() {
			ui.Column().Key(fmt.Sprintf("turn-%d", i)).Style(style.Gap(space(2.5))).Children(func() {
				if turn.Question != "" {
					ui.Text("Question: " + turn.Question).Style(style.FontWeight(style.Bold)).Selectable()
				}
				switch {
				case turn.Content != nil:
					// Walks go deeper from the first answer only.
					app.savedWalkthrough(rev, walk.ID, i == 0, turn.Content, seen)
				case turn.Markdown != "":
					app.markdown(turn.Markdown)
				case turn.Err != "":
					errorText(turn.Err)
				}
			})
		}
	})
}

func (app *app) savedGroups(groups []review.Group) {
	if len(groups) == 0 {
		return
	}
	sectionHeading("Review order")
	for gi, g := range groups {
		outlineCard().Style(style.Gap(space(1.5))).Children(func() {
			ui.Textf("%d. %s", gi+1, g.Title).Style(style.FontWeight(style.Bold))
			if g.Summary != "" {
				ui.Text(g.Summary).Style(style.TextColor(style.Palette.TextMuted))
			}
			for _, f := range g.Files {
				codeText(f).Selectable()
			}
		})
	}
}

func (app *app) savedThreads(threads []*review.Thread) {
	var shown []*review.Thread
	for _, th := range threads {
		if len(th.Messages) > 0 {
			shown = append(shown, th)
		}
	}
	if len(shown) == 0 {
		return
	}
	sectionHeading("Comments")
	for _, th := range shown {
		outlineCard().Style(style.Gap(space(2))).Children(func() {
			anchorLabel(th.Anchor.Label())
			if th.Anchor.Quote != "" && th.Anchor.Kind != review.AnchorSection {
				codeQuote(strings.ReplaceAll(strings.TrimRight(th.Anchor.Quote, "\n"), "\t", "    ")).Style(style.FontSize(fontSmall))
			}
			for i, m := range th.Messages {
				ui.Column().Key(i).Style(style.Gap(space(1))).Children(func() {
					if m.Role == review.RoleUser {
						messageHeader("You", m.Time)
						bubble(m.Text)
						return
					}
					messageHeader(th.Agent.Name(), m.Time)
					app.markdown(m.Text)
				})
			}
		})
	}
}
