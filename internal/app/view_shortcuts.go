package app

import (
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// shortcut is a key, or keys, and what they do.
type shortcut struct{ keys, does string }

// otherKeys are the keys that work outside the menu bar, in a part of
// the window.
func (app *app) otherKeys() []shortcut {
	sys := app.platform
	return []shortcut{
		{"Escape", "Closes the side panel on top, a dialog or a list, or goes back a page"},
		{"Tab", "Moves the focus to the next part of the window"},
		{"↑ ↓, Home, End", "Chooses an item of the sidebar that has the focus"},
		{"← →", "Hides and shows the files of the group chosen in the sidebar"},
		{"↓, " + sys.enter + ", Space", "Opens the list of the project or branch button"},
		{sys.enter, "Opens the project or branch highlighted in the list"},
		{sys.cmdEnter(), "Opens the worktree of the branch highlighted in the list, or sends the question or comment you are typing"},
		{sys.keyLabel("CmdOrCtrl+Backspace"), "Removes the project highlighted in the list, after you confirm"},
		{"Click, " + sys.modsLabel(ui.Shift) + "Click", "Selects a range of lines on their numbers in a diff"},
	}
}

// menuShortcuts are the shortcuts of the app's own items of the menu
// bar, by menu. Items with a role, as Copy, work as in every app.
func (app *app) menuShortcuts(menu *mygo.Menu) (menus []string, keys [][]shortcut) {
	for _, m := range menu.Items() {
		var list []shortcut
		for _, it := range m.Submenu {
			if it.Accelerator != "" && it.Role == "" {
				list = append(list, shortcut{app.platform.keyLabel(it.Accelerator), strings.TrimSuffix(it.Label, "…")})
			}
		}
		if len(list) == 0 {
			continue
		}
		name := m.Label
		if m.Role == mygo.RoleHelp {
			name = "Help"
		}
		menus, keys = append(menus, name), append(keys, list)
	}
	return menus, keys
}

// moreShortcuts are the shortcuts of the commands the menu bar does not
// hold, which they run where they apply.
func (app *app) moreShortcuts() []shortcut {
	inMenu := app.menuIDs()
	var out []shortcut
	for _, cm := range app.cachedCommands() {
		if keys := app.keymap().of(cm.id); keys != "" && !inMenu[cm.id] {
			out = append(out, shortcut{app.platform.keyLabel(keys), strings.TrimSuffix(cm.title, "…")})
		}
	}
	return out
}

func (app *app) shortcutsModal() {
	section := func(title string, list []shortcut) {
		ui.Column().Style(style.Gap(space(1.5))).Children(func() {
			smallLabel(title)
			for _, s := range list {
				ui.Row().Style(style.Gap(space(4)), style.Align(style.Start)).Children(func() {
					ui.Text(s.does).Style(style.Grow(1), style.Shrink(1))
					codeText(s.keys).Style(style.NoShrink(true))
				})
			}
		})
	}
	ui.Dialog(app.shortcutsOpen, func(panel ui.Element) {
		panel.Label("Keyboard shortcuts").Style(style.Width(600), style.MaxWidth(style.Percent(100)), style.MaxHeight(style.Percent(100)))
		heading("Keyboard shortcuts")
		ui.ScrollView().Style(style.Shrink(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			ui.Column().Style(style.Gap(space(4.5)), style.PaddingEnd(space(1))).Children(func() {
				ui.Dynamic(func() {
					menus, keys := app.menuShortcuts(app.menu())
					for i, m := range menus {
						section(m+" menu", keys[i])
					}
					if more := app.moreShortcuts(); len(more) > 0 {
						section("Other commands", more)
					}
				})
				section("In the window", app.otherKeys())
			})
		})
		ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
			ui.Button("Change shortcuts…").OnClick(func() {
				app.shortcutsOpen.Set(false)
				app.openSettingsTab(shortcutsTab)
			})
			ui.Spacer()
			ui.PrimaryButton("Done").AutoFocus().OnClick(func() { app.shortcutsOpen.Set(false) })
		})
	})
}
