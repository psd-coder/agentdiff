package app

import (
	"slices"
	"strings"
	"unicode"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/store"
)

// maxRecentCommands is how many commands the palette keeps as used last.
const maxRecentCommands = 5

// usedCommand puts the command first among the ones run last from the
// palette.
func (app *app) usedCommand(id string) {
	app.editConfig(func(cfg *store.Config) {
		recent := slices.DeleteFunc(slices.Clone(cfg.RecentCommands), func(r string) bool { return r == id })
		recent = append([]string{id}, recent...)
		cfg.RecentCommands = recent[:min(len(recent), maxRecentCommands)]
	})
}

// paletteCommands are the commands that apply here and match the query:
// first those whose title holds it, then those whose title holds its
// letters in the same order. While the query is empty, the commands used
// last come first.
func (app *app) paletteCommands() []*command {
	query := strings.ToLower(strings.TrimSpace(app.paletteQuery.Get()))
	var exact, loose []*command
	for _, cm := range app.cachedCommands() {
		if _, ok := app.here(cm); !ok || cm.id == "palette" {
			continue
		}
		switch title := strings.ToLower(cm.title); {
		case strings.Contains(title, query):
			exact = append(exact, cm)
		case hasLetters(title, query):
			loose = append(loose, cm)
		}
	}
	found := slices.Concat(exact, loose)
	if query == "" {
		rank := func(cm *command) int {
			if index := slices.Index(app.cfg.Get().RecentCommands, cm.id); index >= 0 {
				return index
			}
			return maxRecentCommands
		}
		slices.SortStableFunc(found, func(x, y *command) int { return rank(x) - rank(y) })
	}
	return found
}

// hasLetters reports whether text holds the letters of query in their
// order, with any others between them.
func hasLetters(text, query string) bool {
	for _, letter := range query {
		if unicode.IsSpace(letter) {
			continue
		}
		_, rest, found := strings.Cut(text, string(letter))
		if !found {
			return false
		}
		text = rest
	}
	return true
}

func (app *app) openPalette() {
	app.paletteQuery.Set("")
	app.paletteOpen.Set(true)
}

func (app *app) paletteModal() {
	ui.DialogBase(app.paletteOpen, func(backdrop, panel ui.Element) {
		// At the top of the window, so the field stays in place as the
		// filter shortens the list.
		backdrop.Style(style.Background(style.RGBA(0, 0, 0, 0.2)), style.Justify(style.Start), style.Padding(space(16), space(4), space(4), space(4)))
		panel.Label("Command palette").Style(
			style.Width(600), style.MaxWidth(style.Percent(100)), style.MaxHeight(style.Percent(100)), style.Padding(space(2)), style.Gap(space(1.5)),
			style.Radius(radiusCard), style.Background(style.Palette.Background), style.BorderWidth(1), style.BorderColor(style.Palette.Border),
			style.Shadow(style.BoxShadow{Y: 10, Blur: 30, Color: style.RGBA(0, 0, 0, 0.3)}),
		)
		app.commandList()
	})
}

func (app *app) commandList() {
	first := func() string {
		if found := app.paletteCommands(); len(found) > 0 {
			return found[0].id
		}
		return ""
	}
	highlight := ui.NewSignal(ui.Untrack(first))
	choose := func(cm *command) { app.runFromPalette(cm.id) }
	var list *ui.ListElement[*command, string]
	field := searchField(app.paletteQuery, "Type a command", func(k ui.TextKey) bool {
		if k.Mods != 0 {
			return false
		}
		found := app.paletteCommands()
		ids := make([]string, len(found))
		for i, cm := range found {
			ids[i] = cm.id
		}
		if moveHighlight(list, ids, highlight, k.Key) {
			return true
		}
		if index := slices.Index(ids, highlight.Peek()); k.Key == ui.KeyEnter && index >= 0 {
			choose(found[index])
		}
		return k.Key == ui.KeyEnter
	})
	field.OnChange(func() {
		highlight.Set(first())
		list.ScrollTo(0, style.Start)
	})
	list = pickList(app.paletteCommands, func(cm *command) string { return cm.id }, highlight, choose, func(cm *command, lr ui.ListRow) {
		ui.Effect(func() {
			if lr.Selected() {
				field.ActiveDescendant(lr.Element())
			}
		})
		app.commandItem(cm, lr)
	}).EstimatedRowHeight(pickRowHeight).KeepFocus().Style(style.MaxHeight(360), style.Shrink(1))
	list.Label("Commands")
	ui.Show(func() bool { return len(app.paletteCommands()) == 0 }, func() { noMatch("commands") })
}

func (app *app) commandItem(cm *command, lr ui.ListRow) {
	keys := func() string { return app.platform.keyLabel(app.keymap().of(cm.id)) }
	lr.Element().Label(func() string {
		if keys() == "" {
			return cm.title
		}
		return cm.title + ", " + keys()
	})
	pickBody(func() {
		ui.Text(cm.title).Style(style.SingleLine(true), style.Shrink(1), style.Grow(1))
		ui.Show(func() bool { return keys() != "" }, func() { codeText(keys).Style(style.TextColor(style.Palette.TextMuted)) })
	})
}

func (app *app) runFromPalette(id string) {
	app.paletteOpen.Set(false)
	app.runHere(id)
	app.usedCommand(id)
}
