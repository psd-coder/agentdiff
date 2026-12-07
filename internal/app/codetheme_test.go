package app

import (
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
)

func TestCodeThemeFollowsTheWindow(t *testing.T) {
	got := codeThemeNamed("One").colors()
	if got.Background.IsSet() {
		t.Errorf("background = %v, want the window's", got.Background)
	}
	if want := style.LightDark(style.Hex("#a626a4"), style.Hex("#c678dd")); got.Tokens[editor.TokenKeyword].Color != want {
		t.Errorf("keyword = %v, want the colors of One Light and One Dark", got.Tokens[editor.TokenKeyword].Color)
	}
	if want := style.LightDark(ui.LightTheme().Text, ui.DarkTheme().Text); got.Tokens[editor.TokenText].Color != want {
		t.Errorf("a token the theme leaves out = %v, want the window's text", got.Tokens[editor.TokenText].Color)
	}
}

func TestDarkOnlyCodeThemeBringsItsBackground(t *testing.T) {
	got := codeThemeNamed("Dracula").colors()
	if want := style.Hex("#282a36"); got.Background != want {
		t.Errorf("background = %v, want %v", got.Background, want)
	}
	if want := style.Hex("#f8f8f2"); got.Tokens[editor.TokenText].Color != want {
		t.Errorf("text = %v, want %v", got.Tokens[editor.TokenText].Color, want)
	}
}

func TestCodeThemeKeepsMarkupStyles(t *testing.T) {
	got := codeThemeNamed("One").colors()
	if !got.Tokens[editor.TokenEmphasis].Italic || !got.Tokens[editor.TokenStrong].Bold {
		t.Errorf("emphasis italic = %v, strong bold = %v", got.Tokens[editor.TokenEmphasis].Italic, got.Tokens[editor.TokenStrong].Bold)
	}
}

func TestCodeThemeNamedFallsBackToGitHub(t *testing.T) {
	for _, name := range []string{"", "Sepia"} {
		if got := codeThemeNamed(name).name; got != "GitHub" {
			t.Errorf("codeThemeNamed(%q) = %q, want GitHub", name, got)
		}
	}
}

func TestCodeThemeSetting(t *testing.T) {
	app := newTestApp(t)
	app.openSettings()
	app.settings.codeTheme = "Dracula"
	app.saveSettings()
	if got := app.store.LoadConfig().CodeTheme; got != "Dracula" {
		t.Errorf("saved code theme = %q, want Dracula", got)
	}
	want := style.Hex("#282a36")
	if app.codeColors.Background != want || app.md.Theme.CodeBlockBackground != want {
		t.Errorf("diff background %v, code block %v, want %v", app.codeColors.Background, app.md.Theme.CodeBlockBackground, want)
	}

	app.settings.codeTheme = "GitHub"
	app.saveSettings()
	if got := app.store.LoadConfig().CodeTheme; got != "" {
		t.Errorf("saved code theme = %q, want the default", got)
	}
}
