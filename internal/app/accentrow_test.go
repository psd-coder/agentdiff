package app

import (
	"image/color"
	"testing"

	"github.com/egoist/mygo/ui"
)

// TestCountsOnTheFocusedRow checks that the line counts of the chosen file
// turn white while the sidebar has the focus and its row is blue.
func TestCountsOnTheFocusedRow(t *testing.T) {
	app := newTestApp(t)
	app.openInCode(page{kindFile, "cache/cache.go"})
	tt := ui.NewTester(app.view, 1300, 800)
	tt.SetScale(2)
	tt.Frame()
	app.focus.Set("files")
	tt.Frame()
	count, ok := tt.Find("+3")
	if !ok {
		t.Fatal("no line count in the sidebar")
	}
	img := tt.Image()
	accent := ui.LightTheme().Accent
	if at := img.RGBAAt(int(count.X-4)*2, int(count.Y+count.H/2)*2); at != (color.RGBA{R: accent.R, G: accent.G, B: accent.B, A: 255}) {
		t.Fatalf("the row of the chosen file is %v, want the accent color", at)
	}
	for y := int(count.Y) * 2; y < int(count.Y+count.H)*2; y++ {
		for x := int(count.X) * 2; x < int(count.X+count.W)*2; x++ {
			if at := img.RGBAAt(x, y); at.B < accent.B-10 {
				t.Fatalf("the count has the dark color %v on the accent color", at)
			}
		}
	}
}
