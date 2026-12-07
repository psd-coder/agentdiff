package app

import (
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The insets of a picker row line its icon and text up with those of
// the search field above the list, which has an iconMenu magnifier.
const (
	menuInset = 9
	menuGap   = 7
)

// pickPage is how many rows Page Up and Page Down move the highlight.
const pickPage = 10

// pickList is a list in a dropdown. Up and Down move its highlight, which
// the pointer moves too as it moves over the rows, and a click on a row
// chooses it. make makes the content of a row.
func pickList[Row any](rows func() []Row, key func(Row) string, highlight *ui.Signal[string], choose func(Row), make func(Row, ui.ListRow)) *ui.ListElement[Row, string] {
	list := ui.List(rows, key, func(item Row, row ui.ListRow) {
		row.Element().OnClick(func() { choose(item) }).OnPointerMove(func(float32, float32) { highlight.Set(key(item)) })
		make(item, row)
	}).Select(highlight).SelectionColor(style.Palette.Surface).RowStyle(style.Of(style.Direction(style.Horizontal), style.Align(style.Center), style.Radius(radiusControl)))
	index := ui.Untrack(func() int {
		return slices.IndexFunc(rows(), func(row Row) bool { return key(row) == highlight.Peek() })
	})
	list.ScrollTo(max(index, 0), 0)
	return list
}

// pickBody holds the main content of a row of a pickList.
func pickBody(fn func()) {
	ui.Row().Style(style.Grow(1), style.Shrink(1), style.Gap(menuGap), style.Padding(space(1.5), menuInset), style.Align(style.Center)).Children(fn)
}

// moveHighlight moves the highlight of a pickList whose search field has
// the focus, among keys, and reports whether it took the key pressed.
func moveHighlight[Row any](list *ui.ListElement[Row, string], keys []string, highlight *ui.Signal[string], pressed ui.Key) bool {
	index := slices.Index(keys, highlight.Peek())
	switch pressed {
	case ui.KeyDown:
		index++
	case ui.KeyUp:
		index--
	case ui.KeyPageDown:
		index += pickPage
	case ui.KeyPageUp:
		index -= pickPage
	default:
		return false
	}
	if len(keys) > 0 {
		index = max(0, min(index, len(keys)-1))
		highlight.Set(keys[index])
		list.ScrollTo(index, 0)
	}
	return true
}

// searchField is the field filtering a pickList, which takes the keys
// onKey does not.
func searchField(query *ui.Signal[string], label string, onKey func(key ui.TextKey) bool) *ui.TextInputElement {
	var in *ui.TextInputElement
	ui.Row().Style(
		style.Align(style.Center), style.Gap(menuGap), style.Padding(space(1.5), menuInset-1), style.Radius(radiusControl), style.Background(style.Palette.Surface),
		style.BorderWidth(1), style.BorderColor(style.Palette.Border), style.FocusWithin(style.BorderColor(style.Palette.Accent)), style.Cursor(style.CursorText),
	).Children(func() {
		ui.Icon(searchIcon).Style(style.FontSize(iconMenu), style.TextColor(style.Palette.TextMuted))
		in = ui.TextInputBase(query).Placeholder(label).OnTextKey(onKey)
		in.Style(style.Grow(1)).Label(label).AutoFocus()
	}).OnClick(func() { in.Focus() })
	return in
}

// pickerButton is the face of a button that opens a list below it.
func pickerButton(svg *ui.SVG, label, detail func() string, open *ui.Signal[bool]) ui.Element {
	return ui.Button("").Role(ui.RoleMenuButton).Children(func() {
		ui.Icon(svg).Style(style.TextColor(style.Palette.TextMuted))
		ui.Text(label).Style(style.FontWeight(style.Bold), style.SingleLine(true))
		ui.Show(func() bool { return detail() != "" }, func() {
			ui.Text(detail).Style(style.TextColor(style.Palette.TextMuted), style.SingleLine(true))
		})
		ui.Icon(chevronIcon).Style(style.FontSize(iconSmall), style.TextColor(style.Palette.TextMuted))
	}).Expanded(open)
}
