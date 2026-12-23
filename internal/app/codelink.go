package app

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
)

// codeLinkPattern reads a file with optional lines and an optional column,
// as "cache.go", "cache.go:6", "cache.go:6-9", "cache.go:6:12" or
// "cache.go#L6-L9".
var codeLinkPattern = regexp.MustCompile(`^([^\s:#]+)(?:[:#]L?(\d+)(?:[-–]L?(\d+)|:\d+)?)?$`)

// codeLink is the place in the changes that code in an agent's text names.
// Its Start is 0 when the code names no lines.
func (app *app) codeLink(code string) (review.Ref, bool) {
	match := codeLinkPattern.FindStringSubmatch(code)
	if match == nil {
		return review.Ref{}, false
	}
	file, ok := app.changedFile(match[1])
	if !ok {
		return review.Ref{}, false
	}
	ref := review.Ref{File: file, Side: review.SideNew}
	if app.loaded.Get().diffs[file].change.Status == gitx.StatusDeleted {
		ref.Side = review.SideOld
	}
	ref.Start, _ = strconv.Atoi(match[2])
	last, _ := strconv.Atoi(match[3])
	ref.End = max(ref.Start, last)
	return ref, true
}

// changedFile is the changed file at the path, or the only one whose path
// ends with it.
func (app *app) changedFile(path string) (string, bool) {
	if app.loaded.Get().diffs[path] != nil {
		return path, true
	}
	found := ""
	for file := range app.loaded.Get().diffs {
		if !strings.HasSuffix(file, "/"+path) {
			continue
		}
		if found != "" {
			return "", false
		}
		found = file
	}
	return found, found != ""
}

// followLink opens the diff of the changed file that a link of an agent's
// text names. It reports false for any other link, which MyGo then opens.
func (app *app) followLink(dest string) bool {
	ref, ok := app.codeLink(dest)
	switch {
	case ok && ref.Start > 0 && app.loaded.Get().diffs[ref.File].state() != nil:
		app.openRef(ref)
	case ok:
		app.goTo(page{kindFile, ref.File})
	}
	return ok
}
