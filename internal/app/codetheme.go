package app

import (
	"maps"
	"slices"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"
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

// applyCodeTheme makes the code colors of the chosen code theme. Markdown
// views read their options as they are made, so the options are new too.
func (app *app) applyCodeTheme() {
	ct := codeThemeNamed(app.cfg.CodeTheme)
	app.codeColors = ct.colors()
	code := &markdown.CodeColors{Text: style.Palette.Text}
	if ct.ownBackground() {
		code.Text = app.codeColors.Text
	}
	for k, tok := range app.codeColors.Tokens {
		code.Tokens[k] = markdown.TokenStyle{Color: tok.Color, Italic: tok.Italic, Bold: tok.Bold}
	}
	app.md = &markdown.Options{
		Theme:  &markdown.Theme{CodeColors: code, CodeBlockBackground: app.codeColors.Background},
		OnLink: app.followLink,
		CodeLink: func(code string) (string, bool) {
			_, ok := app.codeLink(code)
			return code, ok
		},
	}
}

// markdown shows text written in Markdown. It is made anew as the changed
// files change, because the code in it links to them.
func (app *app) markdown(text string) {
	type model struct {
		options *markdown.Options
		files   []string
	}
	read := func() model { return model{app.md, slices.Sorted(maps.Keys(app.diffs))} }
	part(app, read, func(now model) { markdown.View(text, now.options) })
}
