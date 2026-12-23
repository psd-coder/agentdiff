package app

import (
	"image"
	"testing"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// TestStatColors darkens the counts of a diff stat in a light theme only,
// and paints them white on a row in the accent color.
func TestStatColors(t *testing.T) {
	darkTheme := ui.DarkTheme()
	white := ui.LightTheme().AccentText
	for _, c := range []struct {
		name           string
		dark, accent   bool
		added, deleted style.Color
	}{
		{"light", false, false, style.Hex("#166534"), style.Hex("#b91c1c")},
		{"dark", true, false, darkTheme.Success, darkTheme.Danger},
		{"accent row", false, true, white, white},
	} {
		// The text is large, so that some pixels are all inside a glyph.
		stat := func(additions, deletions int) func() {
			return func() {
				ui.Box().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Hex("#888888"))).Children(func() {
					rowEnd(func() bool { return c.accent }, func() { diffStat(additions, deletions).Style(style.FontSize(90)) })
				})
			}
		}
		for _, side := range []struct {
			name string
			view func()
			want style.Color
		}{{"added", stat(1, 0), c.added}, {"deleted", stat(0, 1), c.deleted}} {
			tt := ui.NewTester(side.view, 300, 150)
			tt.SetDark(c.dark)
			tt.Frame()
			if !hasColor(tt.Image(), side.want) {
				t.Errorf("%s: the %s count is not %v", c.name, side.name, side.want)
			}
		}
	}
}

func hasColor(img *image.RGBA, want style.Color) bool {
	for at := 0; at < len(img.Pix); at += 4 {
		if img.Pix[at] == want.R && img.Pix[at+1] == want.G && img.Pix[at+2] == want.B {
			return true
		}
	}
	return false
}

// TestComponentGallery builds every component on one page, in the light
// and the dark theme. With AGENTDIFF_SNAPSHOTS it writes the pages as
// gallery-light.png and gallery-dark.png.
func TestComponentGallery(t *testing.T) {
	for _, dark := range []bool{false, true} {
		tt := ui.NewTester(gallery, 900, 1360)
		tt.SetDark(dark)
		tt.Frame()
		for _, want := range []string{"Page title", "Card title", "A link row", "The agent failed", "+12"} {
			if !tt.HasText(want) {
				t.Errorf("dark %v: the gallery lacks %q", dark, want)
			}
		}
		name := "gallery-light"
		if dark {
			name = "gallery-dark"
		}
		snapshot(t, tt, name)
	}
}

func gallery() {
	section := func(title string, fn func()) {
		ui.Column().Key(title).Style(style.Gap(space(2))).Children(func() {
			smallLabel(title)
			fn()
		})
	}
	row := func(fn func()) {
		ui.Row().Style(style.Gap(space(3)), style.Align(style.Center), style.Wrap(true)).Children(fn)
	}
	ui.ScrollView().Style(style.Width(style.Fill), style.Height(style.Fill), style.Background(style.Palette.Background)).Children(func() {
		pageColumn().Style(style.Gap(space(6))).Children(func() {
			section("Text", func() {
				pageTitle("Page title")
				heading("Heading")
				cardTitle("Card title")
				leadText("Lead text: the summary under a title.")
				ui.Text("Body text in the theme's font size.")
				caption("Caption: a note or a meta line")
				smallCaption("Small caption: 14:05 · 3 files")
				codeText("internal/app/components.go")
				row(func() {
					anchorLabel("view.go:120")
					textLink("Text link")
					errorText("Error text")
					errorText("Stopped")
				})
			})
			section("Messages", func() {
				messageHeader("You", time.Date(2026, 11, 4, 14, 5, 0, 0, time.UTC))
				bubble("A message the user wrote.")
				codeQuote("func main() {\n\tfmt.Println(\"hi\")\n}").Style(style.FontSize(fontSmall))
				activityLine("Writing the overview…")
			})
			section("Containers", func() {
				card().Style(style.Gap(space(2))).Children(func() { cardTitle("card"); caption("A main part of a page") })
				outlineCard().Style(style.Gap(space(2))).Children(func() { ui.Text("outlineCard").Style(style.FontWeight(style.Bold)); caption("A smaller part") })
				linkRow().Style(style.Padding(space(2), space(3))).Children(func() { ui.Text("A link row") })
				linkCard().Children(func() {
					ui.Text("A link card").Style(style.FontWeight(style.Bold))
					caption("An excerpt · a meta line")
				})
				warningBox().Children(func() { ui.Text("A warning box") })
				failureBox("exit status 1")
			})
			section("Controls", func() {
				row(func() {
					ui.Button("Button")
					ui.PrimaryButton("Primary")
					ghostButton().Label("Ghost").Children(func() { disclosureArrow(true) })
					ghostButton().Label("Folded").Children(func() { disclosureArrow(false) })
					iconButton(trashIcon, "Delete", "Delete")
					iconButton(trashIcon, "Delete beside a field", "Delete").Style(style.Padding(space(2)))
				})
			})
			section("Marks", func() {
				row(func() {
					diffStat(12, 3).Style(style.FontSize(fontTiny))
					diffStat(7, 0).Style(style.FontSize(fontSmall))
					badge("new")
					countBadge(func() int { return 4 })
				})
				ui.Row().Style(style.Gap(space(2)), style.Padding(space(1.5), space(2.5)), style.Radius(radiusControl), style.Background(style.Palette.Accent)).Children(func() {
					ui.Text("A chosen row").Style(style.TextColor(style.Palette.AccentText), style.Grow(1))
					rowEnd(func() bool { return true }, func() {
						diffStat(12, 3).Style(style.FontSize(fontTiny))
						countBadge(func() int { return 4 })
					})
				})
				noMatch("files")
			})
			section("Sidebar rows", func() {
				ui.Sidebar(ui.NewSignal("chosen"), func() {
					for _, id := range []string{"plain", "chosen"} {
						twoLineItem(ui.SidebarItem(id, nil, "A two-line item, "+id)).Children(func() {
							badge("2")
							secondLine("internal/app/components.go")
						})
					}
				}).Style(style.Width(space(70)))
			})
			section("Panel bars", func() {
				panelBar().Children(func() { ui.Text("panelBar").Style(style.FontWeight(style.Bold)) })
				panelFooter().Children(func() { caption("panelFooter") })
			})
		})
	})
}
