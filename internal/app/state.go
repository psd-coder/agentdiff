package app

import (
	"reflect"

	"github.com/egoist/mygo/ui"
)

// changed shows the state of the app after a change of it. The views read
// the state through part and live, which read it again after each call.
func (app *app) changed() {
	app.markSeen()
	app.updateMenu()
	app.syncWindow()
	app.version.Update(func(n int) int { return n + 1 })
}

// do returns the handler of a control that changes the state with fn.
func (app *app) do(fn func()) func() {
	return func() {
		fn()
		app.changed()
	}
}

// live is the value of read for a property of an element, which follows
// the state of the app.
func live[Value any](app *app, read func() Value) func() Value {
	return func() Value {
		app.version.Get()
		return read()
	}
}

// part makes a part of a view with render from what read returns, and
// makes it anew when that changes. render shows its argument alone, so
// what it shows is never older than the state. Focus and typed text do not
// outlast a change, so an input stays outside of a part that changes while
// the user types in it. read returns copies: a change behind a pointer is
// not seen.
func part[Model any](app *app, read func() Model, render func(model Model)) {
	model := ui.NewMemoFunc(live(app, read), func(a, b Model) bool { return reflect.DeepEqual(a, b) })
	ui.Dynamic(func() { render(model.Get()) })
}

// bound is the signal of a control that shows a value of the state. The
// control writes the user's choice to it, and an OnChange passes it on.
func bound[Value comparable](app *app, read func() Value) *ui.Signal[Value] {
	value := ui.NewSignal(ui.Untrack(read))
	ui.Watch(live(app, read), func(now, _ Value) { value.Set(now) })
	return value
}
