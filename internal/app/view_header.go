package app

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/store"
)

// titleBarHeight is the height of the toolbar, which the window's title
// bar shares on macOS, as in Mac apps with a unified toolbar.
const titleBarHeight = 52

// toolbar is the title bar of the window on macOS, over the page. It drags
// the window, as a title bar does.
func (app *app) toolbar() {
	ctx := ui.Current()
	ui.Row().Style(
		style.Height(titleBarHeight), style.NoShrink(true), style.Gap(space(2)), style.Align(style.Center), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0),
		style.PaddingLeft(space(2)), style.PaddingRight(func() float32 { return ctx.TitleBar().Get().Right + space(2) }),
	).DragWindow().Children(func() {
		ui.Toolbar(func() {
			app.toolButton("back", backIcon, "Back", func() string {
				to, ok := app.backPage()
				return app.navTip("Back", to, ok)
			}, nil)
			app.toolButton("forward", forwardIcon, "Forward", func() string {
				to, ok := app.forwardPage()
				return app.navTip("Forward", to, ok)
			}, nil)
			app.projectPicker()
			app.branchPicker()
		}).Style(style.Shrink(1)).Label("Changes")
		ui.Spacer()
		ui.Toolbar(func() {
			label := live(app, func() string { label, _ := agentLabel(app.cfg.Get().Agent()); return label })
			tip := live(app, func() string { _, tip := agentLabel(app.cfg.Get().Agent()); return tip })
			ui.Button("").Key("agent-settings").Label(label).Tooltip(tip).OnClick(app.do(func() { app.openSettingsTab(agentTab) })).Children(func() {
				caption(label).Style(style.SingleLine(true))
			})
			app.toolButton("agent-log", logIcon, "Agent log", func() string { return "Agent log" }, nil)
			app.toolButton("go-feedback", sendIcon, "Feedback", func() string { return "Feedback" }, app.feedbackCount)
		}).Style(style.NoShrink(true)).Label("Actions")
	})
}

// agentLabel names the agent, model and effort of the runs the user
// starts, and the tooltip names those of the automatic runs when they
// differ.
func agentLabel(cfg agent.Config) (label, tip string) {
	tip = "Agent settings"
	if auto := cfg.Auto(); auto.Model != cfg.Model || auto.Effort != cfg.Effort {
		tip = fmt.Sprintf("Automatic runs use model: %s, effort: %s\n%s", orDefault(auto.Model), orDefault(auto.Effort), tip)
	}
	return cfg.Provider.Name() + " · " + orDefault(cfg.Model) + " | " + orDefault(cfg.Effort), tip
}

func orDefault(value string) string { return cmp.Or(value, "default") }

// toolButton is a button of the toolbar that runs the command id, named
// label. It shows the icon, and what count gives as a badge when it is
// above zero. Its tooltip shows tip and the shortcut.
func (app *app) toolButton(id string, svg *ui.SVG, label string, tip func() string, count func() int) {
	cm := app.cmd(id)
	ui.Button("").Key(id).Label(label).
		Tooltip(live(app, func() string { return cmp.Or(app.keyTip(tip(), id), tip()) })).
		Disabled(live(app, func() bool { return !app.applies(cm, "") })).
		OnClick(func() { app.runOn(id, "") }).
		Children(func() {
			ui.Icon(svg).Style(style.FontSize(iconTool))
			if count != nil {
				countBadge(live(app, count))
			}
		})
}

func (app *app) projectPicker() {
	anchor := pickerButton(folderIcon, live(app, func() string { return app.repo.Get().Name() }), func() string { return "" }, app.projectsOpen).
		Tooltip(live(app, func() string { return app.repo.Get().Root + "\n" + app.tooltip(app.cmd("switch-project")) })).Label("Project").
		FocusBind(app.focus, "project").OnClick(func() { app.runOn("switch-project", "") })
	anchor.OnKey(opensList(app.projectsOpen, func() { app.runOn("switch-project", "") }))
	ui.Popover(anchor, app.projectsOpen, func(panel ui.Element) {
		choose := func(path string) {
			app.projectsOpen.Set(false)
			switch path {
			case addProject:
				app.chooseRepo()
			case app.repo.Get().Root:
			default:
				app.openRepo(path)
			}
			app.changed()
		}
		panel.Style(style.Width(480), style.Gap(space(0.5)))
		smallLabel("Projects").Style(style.Padding(space(1), space(2)))
		app.projectList(true, choose).Style(style.MaxHeight(420))
	})
}

// opensList is the OnKey of a button that opens a list below it, which
// Down opens too.
func opensList(open *ui.Signal[bool], toggle func()) func(ui.KeyEvent) bool {
	return func(ev ui.KeyEvent) bool {
		if ev.Key != ui.KeyDown || ev.Mods != 0 || open.Peek() {
			return false
		}
		toggle()
		return true
	}
}

// The heights of the rows of the lists in popovers. A popover takes the
// height of its list from them, before the list has measured its rows.
const (
	projectRowHeight = 40
	branchRowHeight  = 29
)

// addProject is the key of the last row of the list of projects, which
// adds one.
const addProject = "add"

// projectList lists the recent projects, the open one marked, and with
// add, a last row to add one. Up, Down, Home and End move the highlight,
// Return or Space calls choose with its path, addProject for the add row,
// and CmdOrCtrl+Backspace or Delete removes the highlighted project.
func (app *app) projectList(add bool, choose func(path string)) ui.Element {
	rows := live(app, func() []string {
		rows := slices.Clone(app.cfg.Get().Recent)
		if add {
			rows = append(rows, addProject)
		}
		return rows
	})
	open := ""
	if repo := app.repo.Peek(); repo != nil {
		open = repo.Root
	}
	highlight := ui.NewSignal(open)
	if recent := app.cfg.Peek().Recent; open == "" && len(recent) > 0 {
		highlight = ui.NewSignal(recent[0])
	}
	list := pickList(rows, func(path string) string { return path }, highlight, choose, func(path string, row ui.ListRow) {
		if path == addProject {
			row.Element().Label("Add project…")
			pickBody(func() {
				ui.Icon(plusIcon).Style(style.FontSize(iconMenu), style.TextColor(style.Palette.TextMuted))
				ui.Text("Add project…")
			})
			ui.Divider().Style(style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0))
			return
		}
		row.Element().Label(filepath.Base(path) + ", " + path).ContextMenu(func(m *ui.Menu) {
			app.menuItem(m, "Show in "+app.platform.fileManager, func() { mygo.Shell.ShowItemInFolder(path) })
			app.menuItem(m, "Copy Path", func() { ui.Current().WriteClipboard(path) })
			m.Separator()
			app.menuItem(m, "Remove from List…", func() { app.confirmRemoveProject(path) })
		})
		pickBody(func() {
			ui.Icon(folderIcon).Style(style.FontSize(iconMenu), style.TextColor(style.Palette.TextMuted))
			ui.Column().Style(style.Grow(1), style.Shrink(1)).Children(func() {
				ui.Text(filepath.Base(path)).Style(style.FontWeight(style.Bold), style.SingleLine(true))
				smallCaption(path).TruncateStart().Style(style.SingleLine(true))
			})
			if path == open {
				ui.Icon(checkIcon).Style(style.FontSize(iconMenu), style.TextColor(style.Palette.Accent)).Label("Open")
			}
		})
	}).EstimatedRowHeight(projectRowHeight).OnActivate(choose).RowLabel(func(path string) string {
		if path == addProject {
			return "Add project…"
		}
		return filepath.Base(path)
	})
	return list.Label("Projects").FocusRing(false).AutoFocus().OnKey(func(ev ui.KeyEvent) bool {
		picked := highlight.Peek()
		switch {
		case ev.Key == ui.KeySpace && ev.Mods == 0:
			choose(picked)
		case ev.Key == ui.KeyBackspace && ev.Mods == ui.Cmd, ev.Key == ui.KeyDelete && ev.Mods == 0:
			if picked != addProject {
				app.confirmRemoveProject(picked)
				app.changed()
			}
		default:
			return false
		}
		return true
	})
}

func (app *app) toggleProjects() { app.projectsOpen.Set(!app.projectsOpen.Peek()) }

func (app *app) confirmRemoveProject(path string) {
	detail := "AgentDiff forgets the folder. Its saved reviews stay and come back when you open it again."
	app.confirm("Remove "+filepath.Base(path)+" from the list?", detail, "Remove", func() {
		app.editConfig(func(cfg *store.Config) { cfg.RemoveRecent(path) })
		if app.repo.Get() != nil && path == app.repo.Get().Root {
			app.closeRepo()
		}
	})
}

func (app *app) branchPicker() {
	ui.Row().Style(style.Align(style.Stretch), style.Gap(space(1))).Children(func() {
		label := live(app, func() string { label, _ := app.cmpr.Get().label(); return label })
		detail := live(app, func() string { _, detail := app.cmpr.Get().label(); return detail })
		anchor := pickerButton(branchIcon, label, detail, app.branchesOpen).Label("Branch").
			Tooltip(live(app, func() string { return app.tooltip(app.cmd("switch-branch")) })).
			FocusBind(app.focus, "branch").OnClick(func() { app.runOn("switch-branch", "") })
		anchor.OnKey(opensList(app.branchesOpen, func() { app.runOn("switch-branch", "") }))
		app.toolButton("compare", compareIcon, "Compare", func() string { return app.cmd("compare").tip }, nil)
		ui.Popover(anchor, app.branchesOpen, func(panel ui.Element) {
			panel.Style(style.MinWidth(340), style.MaxWidth(560), style.Gap(space(1)))
			app.branchList()
		})
	})
}

func (app *app) toggleBranches() {
	app.branchQuery.Set("")
	app.branchesOpen.Set(!app.branchesOpen.Peek())
}

func (app *app) branchList() {
	rows := func() []branchRow { return app.cmpr.Get().branchRows(app.branchQuery.Get(), app.repo.Get().Root) }
	highlight := ui.NewSignal(app.cmpr.Peek().headBranch())
	choose := func(row branchRow) {
		app.branchesOpen.Set(false)
		app.pickBranch(row.name)
		app.changed()
	}
	openTree := func(tree string) {
		app.branchesOpen.Set(false)
		app.openRepo(tree)
		app.changed()
	}
	var list *ui.ListElement[branchRow, string]
	field := searchField(app.branchQuery, "Filter branches", func(k ui.TextKey) bool {
		names := make([]string, 0, len(app.cmpr.Get().branches))
		for _, row := range rows() {
			names = append(names, row.name)
		}
		if k.Mods == 0 && moveHighlight(list, names, highlight, k.Key) {
			return true
		}
		index := slices.Index(names, highlight.Peek())
		if k.Key != ui.KeyEnter || index < 0 {
			return k.Key == ui.KeyEnter
		}
		row := rows()[index]
		switch {
		case k.Mods == ui.Cmd && row.tree != "":
			openTree(row.tree)
		case k.Mods == 0:
			choose(row)
		}
		return true
	})
	field.OnChange(func() {
		highlight.Set("")
		if found := rows(); len(found) > 0 {
			highlight.Set(found[0].name)
		}
	})
	list = pickList(live(app, rows), func(row branchRow) string { return row.name }, highlight, choose, func(row branchRow, lr ui.ListRow) {
		ui.Effect(func() {
			if lr.Selected() {
				field.ActiveDescendant(lr.Element())
			}
		})
		app.branchItem(row, lr, openTree)
	}).EstimatedRowHeight(branchRowHeight).KeepFocus().Style(style.MaxHeight(380), style.Shrink(1))
	list.Label("Branches")
	part(app, func() string { return app.cmpr.Get().err }, func(err string) {
		if err != "" {
			errorText("Could not list the branches: " + err).Style(style.Padding(space(1.5), space(2)))
		}
	})
	ui.Show(live(app, func() bool { return app.cmpr.Get().err == "" && len(rows()) == 0 }), func() { noMatch("branches") })
}

func (app *app) branchItem(row branchRow, lr ui.ListRow, openTree func(string)) {
	lr.Element().Label(row.label())
	pickBody(func() {
		ui.Icon(checkIcon).Style(style.FontSize(iconMenu), style.TextColor(style.Palette.Accent), style.Invisible(!row.chosen))
		ui.Text(row.name).Style(style.SingleLine(true), style.Shrink(1), style.Grow(1))
		if tag := row.tag(); tag != "" {
			text := smallCaption(tag)
			if !row.checkedOut {
				text.Tooltip(row.tree)
			}
		}
	})
	if row.tree == "" {
		return
	}
	tip := "Open the worktree " + row.tree
	ui.Row().Style(style.PaddingEnd(space(1)), style.Invisible(func() bool { return !lr.Selected() })).Children(func() {
		iconButton(worktreeIcon, tip, tip+" ("+app.platform.keyLabel("CmdOrCtrl+Enter")+")").OnClick(func() { openTree(row.tree) })
	})
}

// compareForm is what the Compare dialog holds.
type compareForm struct {
	open         *ui.Signal[bool]
	mode         *ui.Signal[int]
	branch, base *ui.Signal[string]
	from, to     *ui.Signal[string]
}

const (
	compareBranches = iota
	compareRange
)

func newCompareForm() *compareForm {
	return &compareForm{
		open: ui.NewSignal(false), mode: ui.NewSignal(compareBranches),
		branch: ui.NewSignal(""), base: ui.NewSignal(""), from: ui.NewSignal(""), to: ui.NewSignal(""),
	}
}

func (app *app) openCompare() {
	form := app.compareForm
	form.mode.Set(compareBranches)
	form.branch.Set(app.cmpr.Get().headBranch())
	form.base.Set(app.cmpr.Get().base)
	form.from.Set("")
	form.to.Set("HEAD")
	if app.cmpr.Get().rng != nil {
		form.mode.Set(compareRange)
		form.from.Set(app.cmpr.Get().rng.From)
		form.to.Set(app.cmpr.Get().rng.To)
	} else if base := app.cmpr.Get().commitBase(); base != "" {
		form.from.Set(base)
	}
	form.open.Set(true)
}

func (form *compareForm) valid() bool {
	if form.mode.Get() == compareRange {
		return strings.TrimSpace(form.from.Get()) != "" && strings.TrimSpace(form.to.Get()) != ""
	}
	branch, base := form.branch.Get(), form.base.Get()
	return branch != "" && base != "" && branch != base
}

func (app *app) applyCompare() {
	form := app.compareForm
	if !form.valid() {
		return
	}
	form.open.Set(false)
	if form.mode.Peek() == compareRange {
		app.setRange(strings.TrimSpace(form.from.Peek()), strings.TrimSpace(form.to.Peek()))
		return
	}
	app.compare(form.branch.Peek(), form.base.Peek())
}

func (app *app) compareModal() {
	form, apply := app.compareForm, app.do(app.applyCompare)
	ui.Dialog(form.open, func(panel ui.Element) {
		panel.Label("Compare").Style(style.Width(460), style.Gap(space(3)))
		heading("Compare")
		ui.Segmented(form.mode, "Branches", "Range").Label("Compare")
		ui.Show(func() bool { return form.mode.Get() == compareBranches }, func() {
			branches := live(app, func() []string { return app.cmpr.Get().branches })
			caption("Review the commits of a branch since it left its base. The branch does not have to be checked out.")
			ui.Field("Branch", func() { ui.Combobox(form.branch, branches).Key("branch").AutoFocus() })
			ui.Field("Base", func() { ui.Combobox(form.base, branches).Key("base") }).Error(func() string {
				if branch := form.branch.Get(); branch != "" && branch == form.base.Get() {
					return "Pick two different branches."
				}
				return ""
			})
		}, func() {
			caption("Review the changes between two commits, branches or tags, as git diff from..to shows them.")
			ui.TextInput(form.from).Placeholder("From, e.g. main or abc1234").OnSubmit(apply).Key("from").Label("From").AutoFocus()
			ui.TextInput(form.to).Placeholder("To, e.g. HEAD").OnSubmit(apply).Key("to").Label("To")
		})
		ui.Row().Style(style.Gap(space(2)), style.Justify(style.End)).Children(func() {
			ui.Button("Cancel").OnClick(func() { form.open.Set(false) })
			ui.PrimaryButton("Show changes").Disabled(func() bool { return !form.valid() }).OnClick(apply)
		})
	})
}
