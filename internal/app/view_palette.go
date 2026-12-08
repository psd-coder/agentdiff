package app

import (
	"slices"

	"github.com/egoist/mygo/ui"
	uicommand "github.com/egoist/mygo/ui/command"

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

// paletteCommands are the commands that apply here, the ones used last
// first.
func (app *app) paletteCommands() []*command {
	var out []*command
	for _, cm := range app.cachedCommands() {
		if _, ok := app.here(cm); ok && cm.id != "palette" {
			out = append(out, cm)
		}
	}
	rank := func(cm *command) int {
		if index := slices.Index(app.cfg.Get().RecentCommands, cm.id); index >= 0 {
			return index
		}
		return maxRecentCommands
	}
	slices.SortStableFunc(out, func(x, y *command) int { return rank(x) - rank(y) })
	return out
}

func (app *app) paletteModal() {
	uicommand.Palette(app.palette, live(app, app.paletteItems), app.runFromPalette)
}

func (app *app) paletteItems() []uicommand.Item {
	var items []uicommand.Item
	for _, cm := range app.paletteCommands() {
		item := uicommand.Item{ID: cm.id, Title: cm.title}
		if mods, key, ok := app.platform.parseAccelerator(app.keymap().of(cm.id)); ok {
			item.Shortcut = ui.KeyShortcut{Mods: mods, Key: key}
		}
		items = append(items, item)
	}
	return items
}

func (app *app) runFromPalette(id string) {
	app.palette.Open.Set(false)
	app.runHere(id)
	app.usedCommand(id)
}
