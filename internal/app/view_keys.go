package app

import (
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// startRecording records the next keys pressed as the command's shortcut.
func (app *app) startRecording(id string) {
	app.recording.Set(id)
	app.keysNote.Set("")
}

// recordKeys ends the recording with keys, unless something the user
// cannot change takes them.
func (app *app) recordKeys(keys string) {
	cm := app.cmd(app.recording.Get())
	app.recording.Set("")
	var as assignment
	app.editKeys(func(keymap *keymap) { as = keymap.assign(cm.id, keys) })
	switch as.kind {
	case assignUnchanged:
	case assignTaken:
		app.keysNote.Set(app.platform.keyLabel(keys) + " is taken by " + as.other + ", which you cannot change.")
	case assignMoved:
		app.keysNote.Set(app.platform.keyLabel(keys) + " moved from " + app.cmd(as.other).title + " to " + cm.title + ".")
	default:
		app.keysNote.Set("")
	}
}

// keyInput records a key pressed with Command or Control. The Windows
// key stays out of shortcuts, as the system takes its keys. Escape cancels,
// and other keys, as Tab, do what they do.
func (app *app) keyInput(ev ui.KeyEvent) bool {
	mods := ev.Mods & (ui.Ctrl | ui.Alt | ui.Shift | app.platform.cmd())
	switch {
	case ev.Key == ui.KeyEscape && mods == 0:
		app.recording.Set("")
		return true
	case mods&(ui.Ctrl|app.platform.cmd()) == 0:
		return false
	}
	if keys := app.platform.accelerator(mods, ev.Key); keys != "" {
		app.recordKeys(keys)
	}
	return true
}

// shortcutsTab lists the commands with their shortcuts, which a click
// on the keys records anew.
func (app *app) shortcutsTab() {
	commands := live(app, func() []*command {
		filter := strings.ToLower(strings.TrimSpace(app.keysFilter.Get()))
		var found []*command
		for _, cm := range app.cachedCommands() {
			if strings.Contains(strings.ToLower(cm.title), filter) || filter != "" && strings.Contains(strings.ToLower(app.platform.keyLabel(app.keymap().of(cm.id))), filter) {
				found = append(found, cm)
			}
		}
		slices.SortFunc(found, func(x, y *command) int { return strings.Compare(x.title, y.title) })
		return found
	})
	caption("Click a shortcut and press the new keys, with " + app.platform.shortcutMods() + ". Escape cancels. A shortcut another command has moves to this one.").Style(style.Padding(0, space(6), 0, space(6)))
	ui.TextInput(app.keysFilter).Placeholder("Filter commands").Label("Filter commands").Style(style.Margin(0, space(6), 0, space(6)))
	// The scroll spans the window, so its bar shows at the window's edge.
	ui.ScrollView().Style(style.Shrink(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
		ui.Column().Style(style.Gap(space(0.5)), style.Padding(0, space(6), 0, space(6))).Children(func() {
			ui.For(commands, func(cm *command) string { return cm.id }, app.shortcutRow)
			ui.Show(func() bool { return len(commands()) == 0 }, func() {
				noMatch("commands").Style(style.Padding(space(1.5), 0))
			})
		})
	})
	ui.Row().Style(style.Gap(space(2)), style.Align(style.Center), style.Padding(0, space(6), 0, space(6))).Children(func() {
		caption(app.keysNote).Style(style.Grow(1), style.Shrink(1))
		ui.Button("Reset all shortcuts").Disabled(live(app, func() bool { return len(app.keymap().overrides()) == 0 })).OnClick(app.do(func() {
			app.editKeys(func(keymap *keymap) { keymap.reset() })
			app.keysNote.Set("")
		}))
	})
}

func (app *app) shortcutRow(cm *command) {
	keys := func() string { return app.keymap().of(cm.id) }
	ui.Row().Style(style.Gap(space(2)), style.Padding(space(0.5), 0), style.Align(style.Center)).Children(func() {
		ui.Text(strings.TrimSuffix(cm.title, "…")).Style(style.Grow(1), style.Shrink(1), style.SingleLine(true))
		ui.Show(func() bool { return app.recording.Get() == cm.id },
			func() { app.keyRecorder(cm) },
			func() {
				part(app, keys, func(keys string) {
					label := "None"
					if keys != "" {
						label = app.platform.keyLabel(keys)
					}
					button := ui.Button(label).Style(style.MinWidth(120)).Label("Shortcut for " + cm.title + ": " + label + ". Press to record another").
						OnClick(app.do(func() { app.startRecording(cm.id) }))
					if keys == "" {
						button.Style(style.TextColor(style.Palette.TextMuted))
					} else {
						button.Style(style.Font(monoFont))
					}
				})
			})
		iconButton(trashIcon, "Remove the shortcut of "+cm.title, "Remove the shortcut").
			Style(style.Padding(space(2)), style.Invisible(live(app, func() bool { return keys() == "" }))).
			OnClick(app.do(func() {
				app.editKeys(func(keymap *keymap) { keymap.assign(cm.id, "") })
				app.keysNote.Set("")
			}))
		ui.Button("Reset").Label("Reset the shortcut of " + cm.title).Tooltip("Back to " + app.defaultKeysLabel(cm)).
			Style(style.Invisible(live(app, func() bool { return !app.keymap().changed(cm.id) }))).
			OnClick(app.do(func() {
				app.editKeys(func(keymap *keymap) { keymap.reset(cm.id) })
				app.keysNote.Set("")
			}))
	})
}

// keyRecorder records the keys pressed as the shortcut of the command,
// until the focus moves away.
func (app *app) keyRecorder(cm *command) {
	ctx := ui.Current()
	held := func() string { return app.platform.modsLabel(ctx.Modifiers()) }
	ui.Row().Style(style.Padding(space(1), space(2.5)), style.MinWidth(120), style.Radius(radiusControl), style.BorderWidth(1), style.BorderColor(style.Palette.Accent), style.Background(style.Palette.Surface)).
		Focusable().AutoFocus().Label("Press the new shortcut for " + cm.title + ", or Escape to cancel").
		OnKey(func(ev ui.KeyEvent) bool {
			took := app.keyInput(ev)
			if took {
				app.changed()
			}
			return took
		}).
		OnFocus(func(in bool) {
			if !in && app.recording.Get() == cm.id {
				app.recording.Set("")
				app.changed()
			}
		}).
		Children(func() {
			// The modifiers show as they are held, before the key that
			// ends the recording.
			ui.Show(func() bool { return held() != "" },
				func() { codeText(func() string { return held() + "…" }) },
				func() { caption("Press keys…") })
		})
}

func (app *app) defaultKeysLabel(cm *command) string {
	if cm.keys == "" {
		return "no shortcut"
	}
	return app.platform.keyLabel(cm.keys)
}
