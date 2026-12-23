package app

import (
	"slices"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

// menu is the menu bar. Its shortcuts work wherever the keyboard focus
// is, and the menus show them.
func (app *app) menu() *mygo.Menu { return app.menuBar(app.keymap().of) }

// menuBar is the menu bar with the keys of each command from keys. On
// macOS, Settings is in the app menu. Windows and Linux have no app menu
// and no Help menu of the system, so Settings goes in File, after the
// file commands, and Exit or Quit ends File.
func (app *app) menuBar(keys func(id string) string) *mygo.Menu {
	item := func(id string) *mygo.MenuItem {
		cm := app.cmd(id)
		return &mygo.MenuItem{ID: id, Label: cm.title, Accelerator: keys(id), Click: func(*mygo.MenuItem, *mygo.Window) { app.menuCommand(id) }}
	}
	file := []*mygo.MenuItem{
		item("open-repo"),
		{Role: mygo.RoleOpenRecent},
		item("switch-project"),
		item("switch-branch"),
		item("compare"),
		item("refresh"),
		mygo.Separator(),
	}
	var menus []*mygo.MenuItem
	help := &mygo.MenuItem{Label: "Help", Submenu: []*mygo.MenuItem{item("shortcuts")}}
	if app.platform.mac {
		help.Label, help.Role = "", mygo.RoleHelp
		menus = append(menus, &mygo.MenuItem{Role: mygo.RoleAppMenu, Submenu: []*mygo.MenuItem{
			{Role: mygo.RoleAbout},
			mygo.Separator(),
			item("settings"),
			mygo.Separator(),
			{Role: mygo.RoleServices},
			mygo.Separator(),
			{Role: mygo.RoleHide},
			{Role: mygo.RoleHideOthers},
			{Role: mygo.RoleUnhide},
			mygo.Separator(),
			{Role: mygo.RoleQuit},
		}})
		file = append(file, &mygo.MenuItem{Role: mygo.RoleClose})
	} else {
		file = append(file, item("settings"), mygo.Separator(), &mygo.MenuItem{Role: mygo.RoleClose}, &mygo.MenuItem{Role: mygo.RoleQuit})
	}
	return mygo.NewMenu(append(menus,
		&mygo.MenuItem{Label: "File", Submenu: file},
		&mygo.MenuItem{Role: mygo.RoleEditMenu},
		&mygo.MenuItem{Label: "View", Submenu: []*mygo.MenuItem{
			item("palette"),
			mygo.Separator(),
			item("focus-changes"),
			item("focus-files"),
			item("focus-page"),
			mygo.Separator(),
			item("agent-log"),
			mygo.Separator(),
			{Role: mygo.RoleToggleFullScreen},
		}},
		&mygo.MenuItem{Label: "Go", Submenu: []*mygo.MenuItem{
			item("back"),
			item("forward"),
			mygo.Separator(),
			item("go-overview"),
			item("go-all"),
			item("go-threads"),
			item("go-feedback"),
			mygo.Separator(),
			item("next-file"),
			item("previous-file"),
		}},
		&mygo.MenuItem{Role: mygo.RoleWindowMenu},
		help,
	))
}

// menuIDs are the commands the menu bar holds.
func (app *app) menuIDs() map[string]bool {
	if app.inMenu != nil {
		return app.inMenu
	}
	ids := map[string]bool{}
	var walk func(items []*mygo.MenuItem)
	walk = func(items []*mygo.MenuItem) {
		for _, it := range items {
			if it.ID != "" {
				ids[it.ID] = true
			}
			walk(it.Submenu)
		}
	}
	walk(app.menu().Items())
	app.inMenu = ids
	return ids
}

// keys handles the keys that stay out of the menu: Escape, which dialogs
// and text fields also use, and the back and forward buttons of a mouse.
func (app *app) keys() {
	ui.For(app.keyCommands, func(cm keyCommand) string { return cm.id }, func(cm keyCommand) {
		ui.Shortcut(cm.mods, cm.key, func() { app.runHere(cm.id) })
	})
	ui.Shortcut(0, ui.KeyEscape, app.escape)
	ui.Shortcut(0, ui.KeyBack, app.goBack)
	ui.Shortcut(0, ui.KeyForward, app.goForward)
}

// escape closes the side panel on top: a thread or question, then the
// agent log. With no panel open it leaves the field the user types in, or
// goes back a page. A held key does one of these, once.
func (app *app) escape() {
	switch {
	case ui.Current().ShortcutRepeated():
	case app.threadID() != "":
		app.closeThread()
	case app.questionOpen():
		app.closeQuestion()
	case app.logOpen.Get():
		app.logOpen.Set(false)
	case ui.Current().FocusTakesText():
		ui.Current().Blur()
	default:
		app.goBack()
	}
}

func (app *app) toggleLog() {
	if app.logOpen.Get() && app.logTarget.Get() == "" {
		app.logOpen.Set(false)
		return
	}
	app.showLog("")
}

// stepFile opens the next or the previous file in review order, or the
// first one from a page that shows no file.
func (app *app) stepFile(delta int) {
	files := app.fileOrder()
	index := -1
	if openPage := app.page(); openPage.kind == kindFile {
		index = slices.Index(files, openPage.key)
	}
	if index < 0 {
		// From before the first file, the next one is the first listed.
		delta = 1
	}
	// The open file can be hidden, so the step starts from its place in
	// the full order and skips the files the sidebar hides.
	for index += delta; index >= 0 && index < len(files); index += delta {
		if app.listed(files[index]) {
			app.openInCode(page{kindFile, files[index]})
			return
		}
	}
}
