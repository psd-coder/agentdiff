package app

import (
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
	"github.com/psd-coder/agentdiff/internal/store"
)

// promptForm holds the prompts of the settings while they are open.
type promptForm struct {
	// picked is the title of the prompt the tab shows.
	picked *ui.Signal[string]
	// texts are the texts of the prompts, by their place in
	// review.Templates. A blank text sends the default prompt.
	texts []*ui.Signal[string]
	// blocks tells which blocks show their text, by prompt and block.
	blocks map[string]*ui.Signal[bool]
	// repo holds the prompts that the open repository gives in place of
	// the ones in the settings.
	repo review.Prompts
}

func (app *app) newPromptForm() promptForm {
	form := promptForm{picked: ui.NewSignal(review.Templates[0].Title), blocks: map[string]*ui.Signal[bool]{}}
	for _, t := range review.Templates {
		text := app.cfg.Get().Prompts[t.Name]
		if strings.TrimSpace(text) == "" {
			text = t.Default
		}
		form.texts = append(form.texts, ui.NewSignal(text))
	}
	if app.repo.Get() != nil {
		repo, problems := readRepoPrompts(app.repo.Get().Root)
		form.repo = repo
		app.repoPrompts.Set(repo)
		app.promptProblems.Set(problems)
	}
	return form
}

// savePrompts saves the prompts of the form that work. A blank text or
// the default one leaves the prompt out of the config. A text with a
// problem keeps the prompt the config holds.
func (app *app) savePrompts(form *promptForm) {
	next := review.Prompts{}
	for i, t := range review.Templates {
		text := form.texts[i].Peek()
		switch {
		case strings.TrimSpace(text) == "" || text == t.Default:
		case t.Check(text) == nil:
			next[t.Name] = text
		case app.cfg.Get().Prompts[t.Name] != "":
			next[t.Name] = app.cfg.Get().Prompts[t.Name]
		}
	}
	if maps.Equal(next, app.cfg.Get().Prompts) {
		return
	}
	if len(next) == 0 {
		next = nil
	}
	app.editConfig(func(cfg *store.Config) { cfg.Prompts = next })
}

func (app *app) promptsTab(form *promptForm) {
	titles := make([]string, len(review.Templates))
	for i, tpl := range review.Templates {
		titles[i] = tpl.Title
	}
	picked := func() int { return max(slices.Index(titles, form.picked.Get()), 0) }
	labeledForm(func() {
		ui.Field("Prompt:", func() {
			popUp(form.picked, titles).Label("Prompt")
		}).Description(func() string { return review.Templates[picked()].About })
		ui.DynamicOn(picked, func(index int) { app.promptFields(form, review.Templates[index], form.texts[index]) })
	})
}

// promptFields edit the text of a prompt, and show its blocks.
func (app *app) promptFields(form *promptForm, tpl review.Template, text *ui.Signal[string]) {
	save := app.do(func() { app.savePrompts(form) })
	if _, ok := form.repo[tpl.Name]; ok {
		ui.Field("", func() {
			warningBox().Children(func() {
				ui.Text("This repository gives its own prompt in " + repoPromptFile(tpl.Name) + ", so its runs use that file. The text below goes to the runs in other repositories.").Style(style.FontSize(fontSmall))
			})
		})
	}
	ui.Field("Text:", func() {
		ui.TextArea(text).Lines(8, 16).Style(style.Font(monoFont), style.FontSize(fontSmall)).Label(tpl.Title + " prompt").OnChange(save)
		ui.Row().Style(style.Gap(space(2)), style.Justify(style.End)).Children(func() {
			ui.Button("Copy default").Tooltip("Copy the default text of this prompt, as a start for " + repoPromptFile(tpl.Name)).OnClick(func() {
				copyText(tpl.Default, "Default prompt copied")
			})
			ui.Button("Reset").Disabled(func() bool { return text.Get() == tpl.Default }).OnClick(func() {
				text.Set(tpl.Default)
				save()
			})
		})
	}).Error(func() string {
		if strings.TrimSpace(text.Get()) == "" {
			return ""
		}
		if err := tpl.Check(text.Get()); err != nil {
			return "Not saved. " + err.Error()
		}
		return ""
	}).Description("An empty prompt sends the default one. Changes are saved while the prompt has no problems.")
	ui.Field("Blocks:", func() {
		if len(tpl.Blocks) == 0 {
			ui.Text("This prompt has no blocks.").Style(style.TextColor(style.Palette.TextMuted))
			return
		}
		ui.Text("The app puts its own text in place of each block. A prompt must keep its required blocks.").Style(style.TextColor(style.Palette.TextMuted))
		for _, b := range tpl.Blocks {
			app.blockView(form, tpl.Name, b)
		}
	})
}

// blockView shows a block of a prompt, and the text the app puts in its
// place where the open review gives it one.
func (app *app) blockView(form *promptForm, name review.PromptName, block review.Block) {
	need := "optional"
	if block.Required {
		need = "required"
	}
	ui.Column().Style(style.Gap(space(1)), style.Padding(space(2), space(3)), style.Radius(radiusBox), style.BorderWidth(1), style.BorderColor(style.Palette.Border)).Children(func() {
		ui.Row().Style(style.Gap(space(2)), style.Align(style.Center)).Children(func() {
			codeText("{{" + block.Name + "}}").Style(style.FontWeight(style.Bold)).Selectable()
			smallCaption(need)
		})
		ui.Text(block.About).Style(style.FontSize(fontSmall))
		key := string(name) + "/" + block.Name
		if form.blocks[key] == nil {
			form.blocks[key] = ui.NewSignal(false)
		}
		ui.Show(live(app, func() bool { _, ok := app.blockText(name, block.Name); return ok }), func() {
			ui.Collapsible("Show the text", form.blocks[key], func() {
				codeQuote(live(app, func() string { text, _ := app.blockText(name, block.Name); return text })).Style(style.FontSize(fontTiny))
			})
		})
	})
}

// blockText is the text the app puts in place of a block: the format of
// the answer, or a value of the review on screen.
func (app *app) blockText(name review.PromptName, block string) (string, bool) {
	newRev := ""
	if app.repo.Get() != nil {
		newRev = app.scope.Get().NewRev()
	}
	switch {
	case block == "format":
		return review.FormatText(name, newRev), true
	case app.repo.Get() == nil:
		return "", false
	case block == "scope":
		return app.scope.Get().Describe(), true
	case block == "diffstat" && app.loaded.Get().diffstat != "":
		return app.loaded.Get().diffstat, true
	case block == "files" && len(app.loaded.Get().files) > 0:
		return review.FileList(app.fileNames()), true
	}
	return "", false
}
