package app

import (
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// The size of the welcome window.
const welcomeWidth, welcomeHeight = 760, 460

// appIcon is the icon of the app, which the welcome window shows. Nil
// shows none.
var appIcon *ui.Bitmap

// showWelcome shows the welcome window in place of the main window, which
// hides until a repository opens. The hidden main window still runs the
// updates of the app. The windows change after the frame that asked, as
// a window must not close while it builds.
func (app *app) showWelcome() {
	if app.win == nil {
		return
	}
	app.win.Update(func() {
		if app.repo.Get() != nil {
			return
		}
		app.win.Hide()
		if app.welcomeWin != nil {
			app.welcomeWin.Focus()
			return
		}
		welcome := mygo.NewWindow(mygo.WindowOptions{
			Title:             "Welcome to AgentDiff",
			Width:             welcomeWidth,
			Height:            welcomeHeight,
			TitleBarStyle:     app.platform.titleBar(mygo.TitleBarHidden),
			AutoHideMenuBar:   true,
			DisableResize:     true,
			DisableMinimize:   true,
			DisableMaximize:   true,
			DisableFullScreen: true,
			Vibrancy:          mygo.VibrancySidebar,
			Content:           ui.View(app.welcomeView),
		})
		app.welcomeWin = welcome
		welcome.OnClosed(func() {
			app.update(func() {
				if app.welcomeWin == welcome {
					app.welcomeWin = nil
				}
				// Without a repository, only the hidden main window is
				// left, and the app has nothing to show.
				if app.repo.Get() == nil {
					mygo.App.Quit()
				}
			})
		})
	})
}

// hideWelcome closes the welcome window and shows the main window.
func (app *app) hideWelcome() {
	if app.win == nil {
		return
	}
	app.win.Update(func() {
		if app.repo.Get() == nil {
			return
		}
		app.win.Show()
		if welcome := app.welcomeWin; welcome != nil {
			app.welcomeWin = nil
			welcome.Close()
		}
	})
}

// frontWindow is the window that dialogs belong to: the welcome window
// while it shows, else the main window.
func (app *app) frontWindow() *mygo.Window {
	if app.welcomeWin != nil {
		return app.welcomeWin
	}
	return app.win
}

func (app *app) chooseRepo() {
	parent := app.frontWindow()
	go func() {
		paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{Parent: parent, Title: "Open a git repository", Directory: true})
		if err != nil || len(paths) == 0 {
			return
		}
		app.update(func() { app.openRepo(paths[0]) })
	}()
}

// welcomeView is the welcome window, as the one of Xcode: the app and the
// button that opens a repository on the left, the recent repositories on
// the right, over the window's material.
func (app *app) welcomeView() {
	ctx := ui.Current()
	ctx.Root().Style(style.When(func() bool { return ctx.Vibrancy().Get() }, style.Background(style.Transparent)))
	problem := func(read func() string) {
		part(app, read, func(text string) {
			if text != "" {
				ui.Text(text).Style(style.TextColor(style.Palette.Danger), style.MaxWidth(340)).Selectable()
			}
		})
	}
	ui.Row().Style(style.Width(style.Fill), style.Height(style.Fill), style.Align(style.Stretch)).Children(func() {
		ui.Column().Style(style.Grow(1), style.Align(style.Center), style.Justify(style.Center), style.Gap(space(2)), style.Padding(space(8)), style.Background(style.Palette.Background)).DragWindow().Children(func() {
			if appIcon != nil {
				ui.Image(appIcon).Style(style.Width(128), style.Height(128))
			}
			ui.Text("AgentDiff").Style(style.FontSize(fontHero), style.FontWeight(style.Bold))
			if version := mygo.App.Version(); version != "" && app.win != nil {
				ui.Text("Version " + version).Style(style.TextColor(style.Palette.TextMuted))
			}
			ui.Text("Review what your coding agent changed: an explanation first, then the diff, grouped, with comments you send back.").
				Style(style.TextColor(style.Palette.TextMuted), style.MaxWidth(340), style.TextAlign(style.Center), style.Margin(space(2), 0, 0, 0))
			ui.PrimaryButton("Open repository…").Style(style.Margin(space(4), 0, 0, 0)).Tooltip(func() string { return app.keyTip("Open a repository", "open-repo") }).OnClick(app.chooseRepo)
			problem(app.repoErr.Get)
			problem(func() string {
				if app.saveErr.Get() == "" {
					return ""
				}
				return "Could not save the settings: " + app.saveErr.Get()
			})
		})
		top := space(2.5)
		if app.platform.mac {
			top = titleBarHeight
		}
		ui.Column().Style(
			style.Width(320), style.NoShrink(true), style.Padding(top, space(2.5), space(2.5), space(2.5)), style.Gap(space(1)),
			sidebarBackground(), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 0, 1),
		).DragWindow().Children(func() {
			ui.Show(live(app, func() bool { return len(app.cfg.Get().Recent) > 0 }), func() {
				smallLabel("Recent").Style(style.Padding(0, space(2), space(1), space(2)))
				app.projectList(false, func(path string) {
					app.openRepo(path)
					app.changed()
				}).Style(style.Grow(1), style.MinHeight(0))
			}, func() {
				ui.Text("No recent repositories").Style(style.TextColor(style.Palette.TextMuted), style.AlignSelf(style.Center), style.Margin(space(6), 0, 0, 0))
			})
		})
	})
}
