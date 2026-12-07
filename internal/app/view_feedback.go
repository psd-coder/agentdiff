package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/review"
)

const feedbackFile = "agentdiff-feedback.md"

func (app *app) exportOptions() review.ExportOptions {
	return review.ExportOptions{Agent: app.exportAgent, Resolved: app.exportDone}
}

func (app *app) feedback() string {
	return review.Export(app.rev, app.scope.Describe(), app.exportOptions())
}

func agentPrompt(path string) string {
	return fmt.Sprintf("Read the code review feedback in %s and address each item. If you disagree with an item, say why instead of changing the code.", path)
}

func (app *app) feedbackPage() {
	option := func(label string, value func() *bool) {
		checked := bound(app, func() bool { return *value() })
		ui.Checkbox(checked, label).OnChange(app.do(func() { *value() = checked.Peek() }))
	}
	intro := func() string {
		count := len(review.ExportedThreads(app.rev, app.exportOptions()))
		return fmt.Sprintf("%d threads go into the feedback. Exclude a thread in its panel. Give the text to your coding agent: paste it, or save it to a file and paste the prompt that points to it.", count)
	}
	ui.Column().Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
		ui.Column().Style(style.Gap(space(2.5)), style.Padding(space(5), space(6)), style.BorderColor(style.Palette.Border), style.BorderWidth(0, 0, 1, 0)).Children(func() {
			pageTitle("Feedback for the coding agent")
			ui.Text(live(app, intro)).Style(style.TextColor(style.Palette.TextMuted))
			ui.Row().Style(style.Gap(space(4)), style.Align(style.Center)).Children(func() {
				option("Include agent replies", func() *bool { return &app.exportAgent })
				option("Include resolved threads", func() *bool { return &app.exportDone })
			})
			ui.Row().Style(style.Gap(space(2))).Children(func() {
				app.cmdPrimaryButton("copy-feedback", "", "Copy feedback")
				app.cmdButton("save-feedback", "", "Save to file…")
				app.cmdButton("copy-agent-prompt", "", "Copy prompt for agent")
			})
			part(app, func() string { return app.savedPath }, func(path string) {
				if path != "" {
					caption("Saved to " + path).Selectable()
				}
			})
		})
		app.pageScroll(page{kind: kindFeedback}).Style(style.Grow(1), style.MinHeight(0), style.Width(style.Fill)).Children(func() {
			codeText(live(app, app.feedback)).Style(style.Padding(space(4), space(6))).Selectable()
		})
	})
}

// saveFeedback saves into the git directory by default: the agent working
// in the repository can read it, and it never shows up as a change.
func (app *app) saveFeedback() {
	ctx := ui.Current()
	text, repo, rev := app.feedback(), app.repo, app.rev
	go func() {
		def := filepath.Join(repo.Root, feedbackFile)
		if dir, err := repo.GitDir(context.Background()); err == nil {
			def = filepath.Join(dir, feedbackFile)
		}
		path, err := mygo.Dialog.Save(mygo.SaveDialogOptions{Parent: app.win, Title: "Save feedback", DefaultPath: def})
		if err != nil || path == "" {
			return
		}
		if err := os.WriteFile(path, []byte(text), 0o644); err != nil {
			app.showError("Could not save the feedback", err)
			return
		}
		app.update(func() {
			if app.rev == rev {
				app.savedPath, app.handedOver = path, text
			}
			ctx.WriteClipboard(agentPrompt(path))
		})
	}()
}
