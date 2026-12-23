package app

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

// stamp is the date and time of an answer or a review, as "Nov 3 14:05".
func stamp(at time.Time) string {
	return at.Format("Jan 2 15:04")
}

// pageTitle is the title at the top of a page.
func pageTitle[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.FontSize(fontTitle), style.FontWeight(style.Bold))
}

// heading is the title of a dialog, or of a part of a page.
func heading[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.FontSize(fontHeading), style.FontWeight(style.Bold))
}

// sectionHeading names a part of a page, above its cards.
func sectionHeading[Value ui.StringValue](text Value) {
	heading(text).Style(style.Margin(space(2), 0, 0, 0))
}

// cardTitle is the title of a card or of a note in the middle of a page.
func cardTitle[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.FontSize(fontCard), style.FontWeight(style.Bold))
}

// leadText is the first lines of a page under its title: a summary, a
// commit subject.
func leadText[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.FontSize(fontLead))
}

// codeText is code, a path or a key, in a small monospace font.
func codeText[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.Font(monoFont), style.FontSize(fontSmall))
}

// caption is a line of secondary text: a note under a title, a meta line,
// what a run does now.
func caption[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.FontSize(fontSmall), style.TextColor(style.Palette.TextMuted))
}

// smallCaption is the secondary text of a dense row: a time, a count, a
// key hint.
func smallCaption[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.FontSize(fontTiny), style.TextColor(style.Palette.TextMuted))
}

// smallLabel names a group of rows, or who wrote a message.
func smallLabel[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.FontSize(fontTiny), style.FontWeight(style.Bold), style.TextColor(style.Palette.TextMuted))
}

// anchorLabel names the place a thread is about.
func anchorLabel(label string) {
	codeText(label).Style(style.TextColor(style.Palette.Accent), style.SingleLine(true))
}

// messageHeader names who wrote a message of a thread, and when.
func messageHeader(who string, at time.Time) {
	ui.Row().Style(style.Gap(space(1.5))).Children(func() {
		smallLabel(who)
		if !at.IsZero() {
			smallCaption(at.Format("15:04"))
		}
	})
}

// bubble is a message the user wrote in a conversation.
func bubble(text string) {
	ui.Text(text).Selectable().Style(style.Padding(space(2), space(2.5)), style.Radius(radiusBox), style.Background(style.Palette.Surface))
}

// codeQuote shows lines of code or of a prompt in a gray box. Callers set
// the font size.
func codeQuote[Value ui.StringValue](text Value) ui.Element {
	return ui.Text(text).Style(style.Font(monoFont), style.Padding(space(1.5), space(2.5)), style.Radius(radiusControl), style.Background(style.Palette.Surface)).Selectable()
}

// errorText shows why an answer did not come: the agent's error, or
// Stopped in gray for a run the user stopped.
func errorText(err string) ui.Element {
	if err == review.Stopped {
		return caption(err)
	}
	return ui.Text(err).Style(style.FontSize(fontSmall), style.TextColor(style.Palette.Danger)).Selectable()
}

// activityLine is a spinner with what the agent or the app does now.
func activityLine[Value ui.StringValue](text Value) ui.Element {
	return ui.Row().Style(style.Gap(space(1.5)), style.Align(style.Center)).Children(func() {
		smallSpinner()
		caption(text).Style(style.SingleLine(true), style.Shrink(1))
	})
}

// smallSpinner is a spinner as high as a line of small text.
func smallSpinner() ui.Element {
	return ui.Spinner().Style(style.Width(12), style.Height(12), style.NoShrink(true))
}

// pageColumn holds the content of a page that scrolls. Callers set its
// gap and children.
func pageColumn() ui.Element {
	return ui.Column().Style(style.Padding(space(6), space(8)), style.MaxWidth(980))
}

func cardBase() ui.Element {
	return ui.Column().Style(style.Radius(radiusCard), style.BorderWidth(1), style.BorderColor(style.Palette.Border))
}

// card holds a main part of a page: a step, a section of the overview.
// Callers set its gap and children.
func card() ui.Element {
	return cardBase().Style(style.Padding(space(4), space(5)), style.Background(style.Palette.Surface))
}

// outlineCard holds a smaller part of a page: an item of a section, a
// group of files, a follow-up. Callers set its gap and children.
func outlineCard() ui.Element {
	return cardBase().Style(style.Padding(space(3), space(4)))
}

// linkRow is a bordered row that opens what it shows. Callers set its
// padding, direction, children and OnClick.
func linkRow() ui.Element {
	return ui.ButtonBase().Style(style.Radius(radiusBox), style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.Hover(style.Background(style.Palette.SurfaceHover)))
}

// ghostButton is a small borderless button inside another control, as a
// chevron or the ⋯ button. Its hover tints what is under it, so it shows
// on a row that is itself hovered or chosen. Callers set its label,
// children and OnClick.
func ghostButton() ui.Element {
	return ui.ButtonBase().Style(style.Padding(space(1)), style.Radius(radiusSmall), style.Hover(style.Background(style.Palette.Text.Alpha(tintHover))))
}

// disclosureArrow is the chevron of something that folds: it points down
// while open, and right while folded.
func disclosureArrow[Value style.BoolValue](open Value) ui.Element {
	return ui.Icon(chevronIcon).Style(style.FontSize(iconSmall), style.TextColor(style.Palette.TextMuted), style.Rotate(-90), style.When(open, style.Rotate(0)))
}

// diffStat counts the added and the deleted lines, in green and red. A
// count of zero does not show. Callers set the font size.
func diffStat(additions, deletions int) ui.Element {
	return ui.Row().Style(style.Gap(space(1))).Children(func() {
		if additions > 0 {
			ui.Textf("+%d", additions).Style(style.TextColor(addedColor))
		}
		if deletions > 0 {
			ui.Textf("−%d", deletions).Style(style.TextColor(deletedColor))
		}
	})
}

// The colors of the counts of a diffStat. The Success and Danger of a
// light theme are too faint for small text on the sidebar's material, as
// low as 2.1:1 for the green, so a light theme takes darker shades of
// them, of 4.5:1 and more.
var (
	addedColor   = style.LightDark(style.Hex("#166534"), style.Palette.Success)
	deletedColor = style.LightDark(style.Hex("#b91c1c"), style.Palette.Danger)
)

// badge is a short text in a pill, as a count. Its pill is a shade
// darker than MyGo's, so it still shows on a gray chosen row.
func badge[Value ui.StringValue](text Value) {
	ui.Badge(text).Style(style.Background(style.Palette.Text.Alpha(tintFill)))
}

// countBadge shows a count in a badge, and nothing for zero.
func countBadge(count func() int) {
	ui.Show(func() bool { return count() > 0 }, func() {
		badge(func() string { return fmt.Sprint(count()) })
	})
}

// onAccent is the theme of a row painted in the accent color, as the
// chosen row of a focused list: its texts, marks and badges take the
// accent's text color. It is dark, as the accent is, so that the colors of
// a diffStat are its Success and Danger.
func onAccent(base *ui.Theme) *ui.Theme {
	over := *base
	over.Dark = true
	over.Text, over.TextMuted = base.AccentText, base.AccentText.Alpha(0.75)
	over.Accent, over.Success, over.Danger = base.AccentText, base.AccentText, base.AccentText
	return &over
}

// rowEnd makes what follows the label of a row, in the theme onAccent
// while the row is painted in the accent color.
func rowEnd(accent func() bool, fn func()) {
	ctx := ui.Current()
	ui.Themed(func() *ui.Theme {
		if accent() {
			return onAccent(ctx.Theme())
		}
		return nil
	}).Style(style.Direction(style.Horizontal), style.Align(style.Center), style.NoShrink(true), style.Gap(space(2)), style.Background(style.Transparent)).Children(fn)
}

// twoLineItem gives an item of a sidebar room for a secondLine. The item
// makes its label first, so the label takes the first cell and the marks
// after it the second. The marks keep their width, and the label is cut
// only when the row is too narrow.
func twoLineItem(item ui.Element) ui.Element {
	return item.Style(style.Columns(style.Tracks(style.Fr(1), style.FitContent())), style.Align(style.Center), style.GapY(space(0.25)))
}

// secondLine is the line under the label of a twoLineItem. Its opacity
// keeps the text color of the row, so it stays readable on the accent of
// the chosen row.
func secondLine(text string) {
	ui.Text(text).TruncateStart().Style(style.FontSize(fontTiny), style.Opacity(0.7), style.SingleLine(true), style.ColumnStart(1), style.RowStart(2))
}

// noMatch tells that a filter left nothing in a list, as "No commands
// match".
func noMatch(things string) ui.Element {
	return caption("No " + things + " match").Style(style.Padding(space(1.5), space(2)))
}

// linkCard is a linkRow that stacks lines: what it is about, an excerpt,
// a meta line.
func linkCard() ui.Element {
	return linkRow().Style(style.Padding(space(2.5), space(3)), style.Gap(space(1)), style.Direction(style.Vertical), style.Align(style.Stretch))
}

// textLink is a text that leads to another place in the app. It takes
// the focus with Tab, and Enter or Space follows it, as a click does.
// attrs style the text.
func textLink[Value ui.StringValue](label Value, attrs ...style.Attr) ui.Element {
	return ui.ButtonBase().Role(ui.RoleLink).Style(style.Cursor(style.CursorPointer), style.Shrink(1), style.Radius(radiusSmall)).Children(func() {
		ui.Text(label).Style(style.TextColor(style.Palette.Accent), style.SingleLine(true)).Style(attrs...)
	})
}

// copyText puts text on the clipboard and tells it in a toast.
func copyText(text, toast string) {
	ctx := ui.Current()
	ctx.WriteClipboard(text)
	ctx.Toast(toast)
}

// iconButton is a square ghostButton showing an icon, named label for
// assistive technology, with the tooltip tip. Padding on all sides keeps it
// square: Padding(8) makes it as high as a button with text.
func iconButton(svg *ui.SVG, label, tip string) ui.Element {
	return ghostButton().Label(label).Tooltip(tip).Children(func() {
		ui.Icon(svg).Style(style.FontSize(iconRow))
	})
}

// failureBox shows the error of a page's answer in a red box, or Stopped
// in gray for a run the user stopped.
func failureBox(err string) {
	if err == review.Stopped {
		errorText(err)
		return
	}
	ui.Column().Style(style.Gap(space(1)), style.Padding(space(3)), style.Radius(radiusBox), style.BorderWidth(1), style.BorderColor(style.Palette.Danger)).Children(func() {
		ui.Text("The agent failed").Style(style.FontWeight(style.Bold), style.TextColor(style.Palette.Danger))
		codeText(err).Selectable()
	})
}

// warningBox is the yellow box of a warning or a note the reader should
// not miss. Callers set its gap and children.
func warningBox() ui.Element {
	return ui.Column().Style(style.Padding(space(2.5), space(3.5)), style.Radius(radiusBox), style.Background(style.Palette.Warning.Alpha(tintFill)), style.BorderWidth(1), style.BorderColor(style.Palette.Warning))
}

// centerNote fills the page with a title and the detail builds, in its
// middle.
func centerNote(title string, detail func()) {
	ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(space(2)), style.Padding(space(6))).Children(func() {
		cardTitle(title)
		detail()
	})
}

func errorState(title, detail string) {
	centerNote(title, func() {
		ui.Text(detail).Style(style.TextColor(style.Palette.TextMuted), style.MaxWidth(600)).Selectable()
	})
}

func emptyState(title, detail string) {
	centerNote(title, func() {
		ui.Text(detail).Style(style.TextColor(style.Palette.TextMuted), style.MaxWidth(520), style.TextAlign(style.Center))
	})
}

// panelFrame is the column of a side panel, on the right of the page.
// Callers set its children: a panelBar, the content, a panelFooter.
func panelFrame() ui.Element {
	return ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 0, 1))
}

// panelBar is the bar at the top of a side panel, with its title and its
// controls.
func panelBar() ui.Element {
	return ui.Row().Style(style.Gap(space(2)), style.Padding(space(2), space(3)), style.Align(style.Center), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0))
}

// panelFooter is the bar at the foot of a side panel, with the actions on
// what the panel shows.
func panelFooter() ui.Element {
	return ui.Row().Style(style.Gap(space(3)), style.Padding(space(1.5), space(3)), style.Align(style.Center), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0))
}

// draft is the unsent text of a thread or a question, by its key.
func (app *app) draft(key string) *ui.Signal[string] {
	draft := app.drafts[key]
	if draft == nil {
		draft = ui.NewSignal("")
		app.drafts[key] = draft
	}
	return draft
}

// composer is the text box at the foot of a side panel, with the draft
// named key. Cmd+Enter calls send with the text, and send returns false
// when the panel cannot take it now, which keeps the text. buttons makes
// the controls after the key hint, with the draft and a submit that sends
// it.
func (app *app) composer[Value ui.StringValue](key string, placeholder Value, send func(text string) bool, buttons func(draft *ui.Signal[string], submit func())) {
	draft := app.draft(key)
	submit := func() {
		if text := draft.Peek(); strings.TrimSpace(text) != "" && send(text) {
			draft.Set("")
		}
	}
	ui.Column().Style(style.Gap(space(2)), style.Padding(space(2.5), space(3)), style.BorderColor(style.Palette.Border), style.BorderWidth(1, 0, 0, 0)).Children(func() {
		text := ui.TextArea(draft).Lines(3, 10).Placeholder(placeholder).OnSubmit(submit).Key("draft-" + key)
		if app.replyFocus {
			text.AutoFocus()
		}
		ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
			smallCaption(app.platform.cmdEnter() + " asks the agent").Style(style.Grow(1))
			buttons(draft, submit)
		})
	})
}

// bound is the signal of a control that shows a value of the state. The
// control writes the user's choice to it, and an OnChange passes it on.
func bound[Value comparable](read func() Value) *ui.Signal[Value] {
	value := ui.NewSignal(ui.Untrack(read))
	ui.Watch(read, func(now, _ Value) { value.Set(now) })
	return value
}

// itself is the key of a list item that is its own key.
func itself[Item comparable](item Item) Item { return item }
