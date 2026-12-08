package app

import (
	"cmp"
	"context"
	"fmt"
	"math"
	"slices"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/store"
)

var providers = agent.Providers()

const (
	defaultEffort = "CLI default"
	sameEffort    = "Same as above"
)

// agentForm holds the fields of one agent.
type agentForm struct {
	model      *ui.Signal[string]
	effort     *ui.Signal[string]
	autoModel  *ui.Signal[string]
	autoEffort *ui.Signal[string]
	command    *ui.Signal[string]
	extraArgs  *ui.Signal[string]
	userSetup  *ui.Signal[bool]
}

func newAgentForm(cfg agent.Config) agentForm {
	return agentForm{
		model: ui.NewSignal(cfg.Model), effort: ui.NewSignal(cmp.Or(cfg.Effort, defaultEffort)),
		autoModel: ui.NewSignal(cfg.AutoModel), autoEffort: ui.NewSignal(cmp.Or(cfg.AutoEffort, sameEffort)),
		command: ui.NewSignal(agent.JoinWords(cfg.Command)), extraArgs: ui.NewSignal(strings.Join(cfg.ExtraArgs, " ")),
		userSetup: ui.NewSignal(cfg.UserSetup),
	}
}

func (form agentForm) config(provider agent.Provider) agent.Config {
	return agent.Config{
		Provider:   provider,
		Model:      strings.TrimSpace(form.model.Peek()),
		Effort:     effortOf(provider, form.effort.Peek()),
		AutoModel:  strings.TrimSpace(form.autoModel.Peek()),
		AutoEffort: effortOf(provider, form.autoEffort.Peek()),
		Command:    agent.SplitWords(form.command.Peek()),
		ExtraArgs:  strings.Fields(form.extraArgs.Peek()),
		UserSetup:  form.userSetup.Peek(),
	}
}

// effortOf is the effort picked in the form, empty when it is the
// default choice or a level the provider's CLI does not take.
func effortOf(provider agent.Provider, picked string) string {
	if slices.Contains(provider.Efforts(), picked) {
		return picked
	}
	return ""
}

type settingsForm struct {
	tab    *ui.Signal[int]
	status map[agent.Provider]*ui.Signal[string]
	// checks counts the checks of each agent's CLI, so only the result of
	// the last one shows.
	checks  map[agent.Provider]int
	prompts promptForm
}

// The tabs of the settings.
const (
	appearanceTab = iota
	agentTab
	promptsTab
	shortcutsTab
)

var themes = []mygo.ThemeSource{mygo.ThemeSystem, mygo.ThemeLight, mygo.ThemeDark}

// themeIndex is the place of the saved theme in themes, the system one
// when the config holds none or one the app does not know.
func themeIndex(saved string) int {
	return max(0, slices.Index(themes, mygo.ThemeSource(saved)))
}

// applyTheme gives the window the saved theme.
func (app *app) applyTheme() {
	mygo.Theme.SetSource(themes[themeIndex(app.cfg.Peek().Theme)])
}

// The width of the settings window, and the heights it can take: it is
// as tall as the open tab needs, between the two.
const (
	settingsWidth     = 720
	settingsMinHeight = 240
	settingsMaxHeight = 680
)

// openSettings opens the settings window, or brings it to the front.
func (app *app) openSettings() {
	if app.settings != nil {
		if app.settingsWin != nil {
			app.settingsWin.Focus()
		}
		return
	}
	form := &settingsForm{
		tab:     ui.NewSignal(appearanceTab),
		status:  map[agent.Provider]*ui.Signal[string]{},
		checks:  map[agent.Provider]int{},
		prompts: app.newPromptForm(),
	}
	for _, provider := range providers {
		form.status[provider] = ui.NewSignal("")
	}
	app.settings = form
	if app.win == nil {
		return
	}
	app.settingsWin = mygo.NewWindow(mygo.WindowOptions{
		Title:             settingsTabs[form.tab.Peek()].name,
		Width:             settingsWidth,
		Height:            settingsMaxHeight,
		StateKey:          "settings",
		TitleBarStyle:     app.platform.titleBar(mygo.TitleBarHidden),
		AutoHideMenuBar:   true,
		DisableResize:     true,
		DisableMinimize:   true,
		DisableMaximize:   true,
		DisableFullScreen: true,
		Content:           ui.View(app.settingsView),
	})
	app.settingsWin.OnClosed(func() { app.update(app.settingsClosed) })
	// The window stays invisible until it has the height of its tab, so
	// it does not show at another height first. If it never settles, it
	// shows anyway.
	app.settingsWin.SetOpacity(0)
	time.AfterFunc(300*time.Millisecond, func() { app.update(app.revealSettings) })
	for _, p := range providers {
		app.checkAgent(form, app.cfg.Peek().AgentOf(p), 0)
	}
}

// commandCheckDelay is how long a changed command stays the same before
// the settings check it, so they do not run a command half typed.
const commandCheckDelay = 800 * time.Millisecond

// checkAgent shows under the tab of the agent the version of the CLI that
// cfg runs, checked after delay. A later check of the agent replaces it.
func (app *app) checkAgent(form *settingsForm, cfg agent.Config, delay time.Duration) {
	provider := cfg.Provider
	form.checks[provider]++
	check := form.checks[provider]
	form.status[provider].Set("Checking…")
	current := func() bool { return app.settings == form && form.checks[provider] == check }
	start := func() {
		go func() {
			path, version, err := agent.Available(context.Background(), cfg)
			msg := fmt.Sprintf("%s (%s)", version, path)
			if err != nil {
				msg = "Not found: " + err.Error()
			}
			app.update(func() {
				if current() {
					form.status[provider].Set(msg)
				}
			})
		}()
	}
	if delay == 0 {
		start()
		return
	}
	time.AfterFunc(delay, func() {
		app.update(func() {
			if current() {
				start()
			}
		})
	})
}

// openSettingsTab opens the settings window on a tab.
func (app *app) openSettingsTab(tab int) {
	app.openSettings()
	app.settings.tab.Set(tab)
}

// closeSettings closes the settings window.
func (app *app) closeSettings() {
	if app.settingsWin != nil {
		app.settingsWin.Close()
		return
	}
	app.settingsClosed()
}

// settingsClosed forgets the settings once their window closed.
func (app *app) settingsClosed() {
	app.settings, app.settingsWin = nil, nil
	app.recording.Set("")
	app.settingsShown = false
}

// revealSettings makes the settings window visible, once.
func (app *app) revealSettings() {
	if app.settingsWin != nil && !app.settingsShown {
		app.settingsShown = true
		app.settingsWin.SetOpacity(1)
	}
}

// settingsTabs are the names and icons of the tabs, in the order of
// their constants.
var settingsTabs = []struct {
	name string
	icon *ui.SVG
}{
	{"Appearance", paletteIcon},
	{"Agent", botIcon},
	{"Prompts", textIcon},
	{"Shortcuts", keyboardIcon},
}

// settingsView is the settings window: the tabs as its toolbar, under its
// title, and the open tab. Changes save as the user makes them.
func (app *app) settingsView() {
	ctx := ui.Current()
	form := app.settings
	if form == nil {
		return
	}
	top := space(2)
	if app.platform.mac {
		top = 0
	}
	ui.Watch(form.tab.Get, func(tab, _ int) {
		if app.settingsWin != nil {
			app.settingsWin.SetTitle(settingsTabs[tab].name)
		}
	})
	header := ui.Column().Style(style.Align(style.Center), style.Gap(space(1)), style.Padding(top, space(4), space(2), space(4)), style.Background(style.Palette.Surface)).DragWindow().Children(func() {
		// On Windows and Linux the title bar of the system shows the title.
		if app.platform.mac {
			ui.Row().Style(style.Height(func() float32 { return max(ctx.TitleBar().Get().Height, 28) }), style.Align(style.Center)).Children(func() {
				ui.Text(func() string { return settingsTabs[form.tab.Get()].name }).Style(style.FontWeight(style.Bold))
			})
		}
		settingsToolbar(form)
	})
	ui.Divider()
	ui.DynamicOn(form.tab.Get, func(tab int) {
		if tab == shortcutsTab {
			// The list scrolls under the filter, which stays in place.
			ui.Column().Style(style.Gap(space(3.5)), style.Padding(space(5), 0), style.Grow(1), style.MinHeight(0)).Children(app.shortcutsTab)
			app.fitSettings(form, func() float32 { return settingsMaxHeight })
			return
		}
		// The scroll spans the window, so its bar shows at the window's
		// edge, outside the padding of the tab.
		ui.ScrollView().Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			body := ui.Column().Style(style.Gap(space(3.5)), style.Padding(space(5), space(6))).Children(func() {
				switch tab {
				case agentTab:
					app.agentTab(form)
				case promptsTab:
					app.promptsTab(&form.prompts)
				case appearanceTab:
					app.appearanceTab()
				}
			})
			headerSize, bodySize := header.Size(), body.Size()
			app.fitSettings(form, func() float32 {
				content := bodySize.Get().Height
				if content == 0 {
					return 0
				}
				return min(max(headerSize.Get().Height+1+content, settingsMinHeight), settingsMaxHeight)
			})
		})
	})
}

// fitSettings makes the settings window as tall as the open tab needs,
// which height gives, or 0 before it is known, as the settings windows of
// Mac apps do. Its top edge stays in place.
func (app *app) fitSettings(form *settingsForm, height func() float32) {
	if app.win == nil {
		return
	}
	ui.Watch(height, func(now, _ float32) {
		if now == 0 {
			return
		}
		// A window must not change its size while it lays out.
		app.win.Update(func() {
			if app.settings == form && app.settingsWin != nil {
				app.settingsWin.SetContentSize(settingsWidth, int(math.Ceil(float64(now))))
				app.revealSettings()
			}
		})
	})
}

// settingsToolbar shows the tabs as the toolbar of a macOS settings
// window: an icon over each name, the chosen one in the accent color.
func settingsToolbar(form *settingsForm) {
	tabs := ui.TabsBase(form.tab)
	tabs.List.Style(style.Direction(style.Horizontal), style.Gap(space(0.5))).Label("Settings").Children(func() {
		for _, tab := range settingsTabs {
			tabs.Tab().Label(tab.name).Style(
				style.Padding(space(1.25), space(2.5), space(1), space(2.5)), style.Radius(radiusControl), style.TextColor(style.Palette.TextMuted), style.Hover(style.TextColor(style.Palette.Text)),
				style.Checked(style.TextColor(style.Palette.Accent), style.Background(style.Palette.Text.Alpha(tintHover))),
			).Children(func() {
				ui.Column().Style(style.Align(style.Center), style.Gap(space(0.75))).Children(func() {
					ui.Icon(tab.icon).Style(style.FontSize(iconTab))
					ui.Text(tab.name).Style(style.SingleLine(true))
				})
			})
		}
	})
}

// settingsLabels are the labels of the fields of every tab.
var settingsLabels = []string{
	"Theme:", "Code theme:",
	"Agent:", "Model:", "Effort:", "Automatic model:", "Automatic effort:", "Write ahead:", "Command:", "Extra arguments:", "Your setup:",
	"Prompt:", "Text:", "Blocks:",
}

// labeledForm is a form whose labels are as wide as the widest label of
// every tab, so the controls stay in place as the tab changes.
func labeledForm(fields func()) {
	ui.Form(func() {
		// A form makes its labels as wide as its widest, and these fields
		// show nothing but give their labels.
		ui.Box().Style(style.Position(style.Absolute), style.Invisible(true)).Children(func() {
			for _, label := range settingsLabels {
				ui.Field(label, func() {}).Key("width " + label)
			}
		})
		fields()
	})
}

// codePreview is the code the Appearance tab shows in the chosen code
// theme.
const codePreview = "```go\n// greet says hello to each name.\nfunc greet(names []string) int {\n\tfor i, n := range names {\n\t\tfmt.Printf(\"%d: hello, %s\\n\", i, n)\n\t}\n\treturn len(names)\n}\n```"

func (app *app) pickCodeTheme(name string) {
	if name == codeThemes[0].name {
		name = ""
	}
	app.editConfig(func(cfg *store.Config) { cfg.CodeTheme = name })
}

func (app *app) appearanceTab() {
	ctx := ui.Current()
	labeledForm(func() {
		ui.Field("Theme:", func() {
			picked := ui.NewSignal(themeIndex(app.cfg.Peek().Theme))
			ui.Segmented(picked, "System", "Light", "Dark").Label("Theme").Style(style.AlignSelf(style.Start)).OnChange(app.do(func() {
				app.editConfig(func(cfg *store.Config) {
					cfg.Theme = ""
					if index := picked.Peek(); index > 0 {
						cfg.Theme = string(themes[index])
					}
				})
				if app.win != nil {
					app.applyTheme()
				}
			}))
		})
		ui.Field("Code theme:", func() {
			picked := ui.NewSignal(codeThemeNamed(app.cfg.Peek().CodeTheme).name)
			popUp(picked, codeThemeNames()).Label("Code theme").OnChange(app.do(func() { app.pickCodeTheme(picked.Peek()) }))
			ui.Text("Colors code in diffs and in answers. A theme with only dark colors, as Dracula, also brings its own background.").Style(style.FontSize(func() float32 { return ctx.Theme().FontSize - 1 }), style.TextColor(style.Palette.TextMuted))
			app.markdown(codePreview)
		})
	})
}

// commandHelp says what the Command field takes. For an agent that needs
// the macOS sandbox to stay read-only, it warns when the system has no such
// sandbox, or when the sandbox does not reach a CLI that a launcher starts.
func commandHelp(sys platform, provider agent.Provider, command []string) string {
	help := fmt.Sprintf("The name or path of the CLI. To run it in a container, put the command that runs it there in front, as dev %[1]s or devcontainer exec --workspace-folder . %[1]s.", provider)
	switch {
	case !provider.Sandboxed():
	case !sys.mac:
		help += fmt.Sprintf(" %s runs without a sandbox on this system, so only its permission rules keep it read-only. A shell redirect in a pipeline gets past them.", provider.Name())
	case len(command) > 1:
		help += fmt.Sprintf(" The macOS sandbox does not reach into the container, so only the permission rules keep %s read-only there. A shell redirect in a pipeline gets past them.", provider.Name())
	}
	return help
}

func (app *app) agentTab(form *settingsForm) {
	provider := func() int { return max(slices.Index(providers, app.cfg.Get().Provider), 0) }
	names := make([]string, len(providers))
	for i, p := range providers {
		names[i] = p.Name()
	}
	labeledForm(func() {
		ui.Field("Agent:", func() {
			picked := ui.NewSignal(ui.Untrack(provider))
			ui.Segmented(picked, names...).Label("Agent").Style(style.AlignSelf(style.Start)).OnChange(app.do(func() {
				app.editConfig(func(cfg *store.Config) { cfg.Provider = providers[picked.Peek()] })
			}))
		}).Description(func() string { return form.status[providers[provider()]].Get() })
		ui.DynamicOn(provider, func(index int) { app.agentFields(form, providers[index]) })
	})
}

// agentFields are the fields of the agent form, for the chosen provider.
func (app *app) agentFields(settings *settingsForm, provider agent.Provider) {
	form, efforts := newAgentForm(app.cfg.Peek().AgentOf(provider)), provider.Efforts()
	save := app.do(func() { app.editConfig(func(cfg *store.Config) { cfg.SetAgent(form.config(provider)) }) })
	text := func(value *ui.Signal[string], placeholder, label string, save func()) func() {
		return func() { ui.TextInput(value).Placeholder(placeholder).Label(label).OnChange(save) }
	}
	effort := func(value *ui.Signal[string], first, label string) func() {
		return func() { popUp(value, append([]string{first}, efforts...)).Label(label).OnChange(save) }
	}
	check := func(value *ui.Signal[bool], label string, save func()) func() {
		return func() { ui.Checkbox(value, label).OnChange(save) }
	}
	ahead := ui.NewSignal(app.cfg.Peek().DeeperAhead)
	saveAhead := app.do(func() { app.editConfig(func(cfg *store.Config) { cfg.DeeperAhead = ahead.Peek() }) })
	saveCommand := func() {
		save()
		if app.settingsWin != nil {
			app.checkAgent(settings, form.config(provider), commandCheckDelay)
		}
	}
	ui.Field("Model:", text(form.model, cmp.Or(provider.ModelExample(), "CLI default"), "Model", save)).Description(provider.ModelHelp())
	ui.Field("Effort:", effort(form.effort, defaultEffort, "Effort"))
	ui.Divider()
	ui.Field("Automatic model:", text(form.autoModel, "Same as above", "Model for automatic runs", save))
	ui.Field("Automatic effort:", effort(form.autoEffort, sameEffort, "Effort for automatic runs")).
		Description("Automatic runs are the ones the app starts by itself: the overview and the deeper walkthroughs it writes ahead. Your questions and Go deeper use the model and effort above.")
	ui.Field("Write ahead:", check(ahead, "Write the deeper walkthrough of every step with the overview", saveAhead)).
		Description(fmt.Sprintf("Go deeper then opens at once. It costs one agent run per step, %d at a time.", maxAhead))
	ui.Divider()
	ui.Field("Command:", text(form.command, string(provider)+", found on your shell's PATH", "Command", saveCommand)).
		Description(func() string { return commandHelp(app.platform, provider, agent.SplitWords(form.command.Get())) })
	ui.Field("Extra arguments:", text(form.extraArgs, "Passed to the CLI as they are, split at spaces", "Extra arguments", save))
	ui.Field("Your setup:", check(form.userSetup, "Load my own instructions, skills, hooks and MCP servers", save)).
		Description(func() string {
			if form.userSetup.Get() {
				return "The agent gets your own setup, as in a run you start yourself. Your hooks run outside the read-only rules of the app."
			}
			return provider.WithoutUserSetup() + " The Prompts tab holds the instructions it gets."
		})
}
