package app

import (
	"slices"
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/review"
	"github.com/psd-coder/agentdiff/internal/store"
)

func firstKind(t *testing.T, tokens []editor.Token) editor.TokenKind {
	t.Helper()
	if len(tokens) == 0 {
		t.Fatal("line has no tokens")
	}
	return tokens[0].Kind
}

func TestSnippetOfAFileOutsideTheChangesTokenizesFromItsTop(t *testing.T) {
	app := newApp(store.Store{Dir: t.TempDir()})
	app.setExtra("notes/a.go", newExtraFile("notes/a.go", "package a\n\n/*\nstill a comment\n*/\nvar x = 1\n", nil))
	snippet, ok := app.loadedSnippet(review.Ref{File: "notes/a.go", Side: review.SideNew, Start: 4, End: 6})
	if !ok {
		t.Fatal("snippet not loaded")
	}
	tokens := snippet.tokens()
	if kind := firstKind(t, tokens[0]); kind != editor.TokenComment {
		t.Errorf("line inside the comment above the snippet: kind %v, want comment", kind)
	}
	if kind := firstKind(t, tokens[2]); kind != editor.TokenKeyword {
		t.Errorf("var after the comment: kind %v, want keyword", kind)
	}
}

func TestSnippetOfAChangedFileUsesTheTextOfItsSide(t *testing.T) {
	app := newTestApp(t)
	change := app.loaded.Get().diffs["cache/cache.go"].change
	app.setContents(change, "/*\nx := 1\n*/\n", "x := 1\nx := 1\n", nil)

	old, _ := app.loadedSnippet(review.Ref{File: "cache/cache.go", Side: review.SideOld, Start: 2, End: 2})
	if kind := firstKind(t, old.tokens()[0]); kind != editor.TokenComment {
		t.Errorf("old line 2: kind %v, want comment", kind)
	}
	updated, _ := app.loadedSnippet(review.Ref{File: "cache/cache.go", Side: review.SideNew, Start: 2, End: 2})
	if kind := firstKind(t, updated.tokens()[0]); kind == editor.TokenComment {
		t.Error("new line 2 is a comment, want code")
	}
}

func TestSavedSnippetIsHighlighted(t *testing.T) {
	snippet := savedSnippet(review.Ref{File: "a.go", Side: review.SideNew, Start: 3, End: 3, Code: []review.CodeLine{{Text: "func Get() {}"}}})
	if kind := firstKind(t, snippet.tokens()[0]); kind != editor.TokenKeyword {
		t.Errorf("func: kind %v, want keyword", kind)
	}
}

func TestSnippetOfAnUnknownLanguageIsPlain(t *testing.T) {
	app := newApp(store.Store{Dir: t.TempDir()})
	app.setExtra("notes.unknown", newExtraFile("notes.unknown", "var x\n", nil))
	snippet, _ := app.loadedSnippet(review.Ref{File: "notes.unknown", Side: review.SideNew, Start: 1, End: 1})
	if tokens := snippet.tokens(); len(tokens) != 1 || tokens[0] != nil {
		t.Errorf("tokens %v, want one plain line", tokens)
	}
}

func TestCodeRuns(t *testing.T) {
	tests := []struct {
		name   string
		line   string
		tokens []editor.Token
		want   []codeRun
	}{
		{
			"splits at each token, and leaves the text after the last one plain", "var\tx // c",
			[]editor.Token{{End: 3, Kind: editor.TokenKeyword}, {End: 4, Kind: editor.TokenText}, {End: 6, Kind: editor.TokenComment}},
			[]codeRun{{"var", editor.TokenKeyword}, {"    ", editor.TokenText}, {"x ", editor.TokenComment}, {"// c", editor.TokenText}},
		},
		{
			"cuts a token at the end of the line", "/* a",
			[]editor.Token{{End: 99, Kind: editor.TokenComment}}, []codeRun{{"/* a", editor.TokenComment}},
		},
		{"keeps one run for an empty line", "", nil, []codeRun{{"", editor.TokenText}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := codeRuns(tc.line, tc.tokens); !slices.Equal(got, tc.want) {
				t.Errorf("runs %+v, want %+v", got, tc.want)
			}
		})
	}
}

func TestSnippetCopiesItsCodeWithoutLineNumbers(t *testing.T) {
	app := newTestApp(t)
	app.rev.Get().Overview = &review.Overview{ID: "ov", Agent: agent.Claude, Generated: time.Now(), Walk: &review.Walkthrough{Summary: "s", Steps: []review.Step{
		{ID: "s1", Title: "Lower-case keys", Text: "t", Refs: []review.Ref{{File: "cache/cache.go", Side: review.SideNew, Start: 5, End: 7}}},
	}}}
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	first, ok := tt.Find("func Get(key string) string {")
	second, ok2 := tt.Find("    return strings.ToLower(key)")
	if !ok || !ok2 {
		t.Fatalf("snippet lines not shown: %q", tt.Texts())
	}
	tt.Press(ui.Point{X: first.X + 1, Y: first.Y + first.H/2}, 0)
	end := ui.Point{X: second.X + second.W - 1, Y: second.Y + second.H/2}
	tt.MoveTo(end)
	tt.Release(end)
	tt.Key(ui.Cmd, ui.KeyC)
	if got, want := tt.Clipboard(), "func Get(key string) string {\n    return strings.ToLower(key)"; got != want {
		t.Errorf("copied %q, want %q", got, want)
	}
}

func TestSnippetLineKeepsTheDiscussMenuOfItsStep(t *testing.T) {
	app := newTestApp(t)
	app.rev.Get().Overview = &review.Overview{ID: "ov", Agent: agent.Claude, Generated: time.Now(), Walk: &review.Walkthrough{Summary: "s", Steps: []review.Step{
		{ID: "s1", Title: "Lower-case keys", Text: "t", Refs: []review.Ref{{File: "cache/cache.go", Side: review.SideNew, Start: 5, End: 7}}},
	}}}
	tt := ui.NewTester(app.view, 1300, 800)
	tt.Frame()
	if err := tt.RightClick("func Get(key string) string {"); err != nil {
		t.Fatal(err)
	}
	if got := tt.Menu(); !slices.Contains(got, "Copy") {
		t.Errorf("menu %q, want Copy", got)
	}
	if err := tt.ChooseMenuItem("Discuss"); err != nil {
		t.Fatalf("%v; menu %q", err, tt.Menu())
	}
	tt.Frame()
	th := app.rev.Get().Thread(app.threadID())
	if th == nil || th.Anchor.Kind != review.AnchorSection || th.Anchor.Section != "Lower-case keys" {
		t.Errorf("thread = %+v", th)
	}
}
