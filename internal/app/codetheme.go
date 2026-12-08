package app

import (
	"maps"
	"slices"
	"strings"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/psd-coder/agentdiff/internal/store"
)

type codeToken struct {
	color        string
	italic, bold bool
}

// codeVariant holds the colors of a code theme for one appearance. Only a
// theme with one variant sets the colors beside the tokens.
type codeVariant struct {
	dark                                                      bool
	background, text, lineNumber, activeLineNumber, selection string
	tokens                                                    map[editor.TokenKind]codeToken
}

// codeTheme colors code in diffs and in Markdown. A theme with both
// variants follows the window's appearance and colors only the tokens. A
// theme with one variant also paints its own background, because its
// colors only read well on it.
type codeTheme struct {
	name        string
	light, dark *codeVariant
}

// codeThemeNamed returns the theme with that name, or the default one,
// GitHub, for an empty or unknown name.
func codeThemeNamed(name string) codeTheme {
	for _, ct := range codeThemes {
		if ct.name == name {
			return ct
		}
	}
	return codeThemes[0]
}

func codeThemeNames() []string {
	names := make([]string, len(codeThemes))
	for i, ct := range codeThemes {
		names[i] = ct.name
	}
	return names
}

// ownBackground reports whether the theme paints its own background.
func (ct codeTheme) ownBackground() bool {
	return (ct.light == nil) != (ct.dark == nil)
}

// colors returns the editor theme of ct. A theme that follows the window
// leaves the colors beside the tokens unset, which the editor takes from
// the window's theme.
func (ct codeTheme) colors() *editor.Theme {
	if ct.ownBackground() {
		return ct.fixedColors()
	}
	light, dark := ct.light.tokenStyles(ui.LightTheme()), ct.dark.tokenStyles(ui.DarkTheme())
	out := &editor.Theme{}
	for k := range out.Tokens {
		entry := light[k]
		entry.Color = style.LightDark(light[k].Color, dark[k].Color)
		out.Tokens[k] = entry
	}
	return out
}

// fixedColors are the colors of a theme with one variant.
func (ct codeTheme) fixedColors() *editor.Theme {
	variant := ct.light
	if variant == nil {
		variant = ct.dark
	}
	base := ui.LightTheme()
	if variant.dark {
		base = ui.DarkTheme()
	}
	out := editor.DefaultTheme(base)
	set := func(c *style.Color, hex string) {
		if hex != "" {
			*c = style.Hex(hex)
		}
	}
	set(&out.Background, variant.background)
	set(&out.Text, variant.text)
	set(&out.LineNumber, variant.lineNumber)
	set(&out.ActiveLineNumber, variant.activeLineNumber)
	set(&out.Selection, variant.selection)
	out.InactiveSelection = out.Selection.Alpha(0.55)
	base.Text = out.Text
	copy(out.Tokens[:], variant.tokenStyles(base))
	return out
}

// tokenStyles are the styles of the tokens over a window theme. A token
// the variant leaves out shows as text, as in VS Code. No variant gives
// the default colors, GitHub's.
func (variant *codeVariant) tokenStyles(base *ui.Theme) []editor.TokenStyle {
	tokens := editor.DefaultTheme(base).Tokens
	if variant == nil {
		for k := range tokens {
			if !tokens[k].Color.IsSet() {
				tokens[k].Color = base.Text
			}
		}
		return tokens[:]
	}
	for k := range tokens {
		tokens[k].Color = base.Text
	}
	for k, tok := range variant.tokens {
		entry := &tokens[k]
		entry.Color = style.Hex(tok.color)
		entry.Italic = entry.Italic || tok.italic
		entry.Bold = entry.Bold || tok.bold
	}
	return tokens[:]
}

// codeTheme gives the colors of the chosen code theme, and the options of
// the Markdown views, which read them as they are made.
func (app *app) codeTheme() (*ui.Memo[*editor.Theme], *ui.Memo[*markdown.Options]) {
	name := app.cfg.Select(func(cfg *store.Config) string { return cfg.CodeTheme })
	files := ui.NewMemo(func() string { return strings.Join(slices.Sorted(maps.Keys(app.loaded.Get().diffs)), "\n") })
	colors := ui.NewMemo(func() *editor.Theme { return codeThemeNamed(name.Get()).colors() })
	options := ui.NewMemo(func() *markdown.Options {
		// The code in a text links to the changed files, so the texts are
		// made anew as those change.
		files.Get()
		colors := colors.Get()
		code := &markdown.CodeColors{Text: style.Palette.Text}
		if codeThemeNamed(name.Get()).ownBackground() {
			code.Text = colors.Text
		}
		for k, tok := range colors.Tokens {
			code.Tokens[k] = markdown.TokenStyle{Color: tok.Color, Italic: tok.Italic, Bold: tok.Bold}
		}
		return &markdown.Options{
			Theme:  &markdown.Theme{CodeColors: code, CodeBlockBackground: colors.Background},
			OnLink: app.followLink,
			CodeLink: func(code string) (string, bool) {
				return code, ui.Untrack(func() bool {
					_, ok := app.codeLink(code)
					return ok
				})
			},
		}
	})
	return colors, options
}

// markdown shows text written in Markdown.
func (app *app) markdown(text string) {
	ui.DynamicOn(app.md.Get, func(options *markdown.Options) { markdown.View(text, options) })
}
