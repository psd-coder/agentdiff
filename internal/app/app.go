package app

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log"
	"maps"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/egoist/mygo/ui/editor"
	"github.com/egoist/mygo/ui/markdown"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/continuity"
	"github.com/psd-coder/agentdiff/internal/gitx"
	"github.com/psd-coder/agentdiff/internal/review"
	"github.com/psd-coder/agentdiff/internal/store"
)

const (
	// commitPage is how many commits the commit list reads at a time.
	commitPage = 50
	// commitsAhead is how close to the last commit read the list scrolls
	// before it reads the next page.
	commitsAhead = 10
)

type fileDiff struct {
	change gitx.FileChange
	body   *ui.Signal[fileBody]
	// selected is the lines the reader selected.
	selected *ui.Signal[selectedLines]
	// oldCode and newCode highlight the code snippets of each side, once
	// the file is read.
	oldCode, newCode editor.Highlighter
}

// fileBody is the diff of a file, or why there is none yet.
type fileBody struct {
	loading bool
	err     string
	state   *editor.DiffState
}

type selectedLines struct {
	lines editor.DiffLineRange
	any   bool
}

func newFileDiff(change gitx.FileChange) *fileDiff {
	return &fileDiff{change: change, body: ui.NewSignal(fileBody{loading: true}), selected: ui.NewSignal(selectedLines{})}
}

// state is the diff of the file, nil until the file is read.
func (diff *fileDiff) state() *editor.DiffState { return diff.body.Get().state }

func (diff *fileDiff) selectLines(selected selectedLines) {
	diff.state().SetSelectedLines(selected.lines, selected.any)
	diff.selected.Set(selected)
}

type app struct {
	win *mygo.Window
	// settingsWin is the settings window while it is open, and
	// settingsShown is set once it has the height of its tab and shows.
	settingsWin   *mygo.Window
	settingsShown bool
	// welcomeWin is the welcome window while it is open, in place of the
	// main window.
	welcomeWin *mygo.Window
	// inactive is set while another app is in front.
	inactive *ui.Signal[bool]
	// queue takes the updates of a window-less app when a test wants to
	// run them on its own goroutine.
	queue chan func()
	store store.Store
	cfg   *ui.Store[store.Config]

	// watchFiles starts the watches that follow the open project, none
	// when nil.
	watchFiles watchFunc
	stopWatch  context.CancelFunc
	// startAgent starts every agent run.
	startAgent agentFunc
	// askConfirm replaces the confirm dialog in tests, when set.
	askConfirm func(message, detail, button string, fn func())

	repo    *ui.Signal[*gitx.Repo]
	repoErr *ui.Signal[string]
	cmpr    *ui.Store[comparison]
	commits *ui.Store[commitList]

	scope *ui.Signal[gitx.Scope]
	// chosen is the scope the user opened last, which the list of
	// changes shows chosen while it loads.
	chosen *ui.Signal[gitx.Scope]
	// picks counts the scopes chosen, so that the scope a project opens
	// on does not replace one the user chose while it was read.
	picks  int
	rev    *ui.Signal[*review.Review]
	loader *scopeLoader
	loaded *ui.Signal[*perLoad]
	// grouped caches groups, which a frame reads several times.
	grouped groupsCache

	// reviews wakes its readers after every change of a review.
	reviews   *ui.Signal[*continuity.Reviews]
	logOpen   *ui.Signal[bool]
	logTarget *ui.Signal[string]
	// logVersion is the overview version whose runs the log shows while
	// logTarget is the overview, empty for the latest.
	logVersion *ui.Signal[string]
	logPct     *ui.Signal[float32]

	perReview
	// drafts holds the unsent text of each thread and question for the
	// session, by questionDraftKey or thread ID.
	drafts map[string]*ui.Signal[string]
	runner *runner
	// streams counts the goroutines that stream agent runs into the store,
	// so a test can wait for them before its store is removed.
	streams sync.WaitGroup
	// logs is the run log of each review, newest first, in memory.
	logs    *ui.Store[map[*review.Review][]*logRun]
	targets *targets

	sidebarW *ui.Signal[float32]
	scopePct *ui.Signal[float32]
	mainPct  *ui.Signal[float32]
	// groupsFolded holds the groups whose files the sidebar hides.
	groupsFolded *ui.Set[string]
	md           *ui.Memo[*markdown.Options]
	codeColors   *ui.Memo[*editor.Theme]
	exportAgent  *ui.Signal[bool]

	settings     *settingsForm
	compareForm  *compareForm
	projectsOpen *ui.Signal[bool]
	branchesOpen *ui.Signal[bool]
	branchQuery  *ui.Signal[string]
	// focus names the place that has the keyboard focus, or that takes it
	// once it shows: a picker button ("project" or "branch") or a list of
	// the sidebars ("uncommitted", "commits" or "files"). pageFocus is set
	// until the page takes the focus.
	pageFocus *ui.Signal[bool]
	// replyFocus is false while the keyboard moves through a sidebar, so
	// that the panel of a row leaves the focus in the list.
	replyFocus    bool
	focus         *ui.Signal[string]
	shortcutsOpen *ui.Signal[bool]

	cmdList      []*command
	cmds         map[string]*command
	inMenu       map[string]bool
	km           *ui.Store[*keymap]
	platform     platform
	paletteOpen  *ui.Signal[bool]
	paletteQuery *ui.Signal[string]
	// recording is the command whose shortcut the settings record.
	recording  *ui.Signal[string]
	keysFilter *ui.Signal[string]
	keysNote   *ui.Signal[string]
	// saveErr is why the last write of a review or the settings failed;
	// it clears once a later write works.
	saveErr *ui.Signal[string]
	// repoPrompts are the prompt files of the open repository that the
	// last run used, and promptProblems the ones it could not use.
	repoPrompts    *ui.Signal[review.Prompts]
	promptProblems *ui.Signal[[]string]
}

// perReview is the state of the window for the review it shows. Leaving
// the review resets all of it, see leaveReview.
type perReview struct {
	nav     *ui.Store[navigation]
	scrolls map[string]*ui.ScrollState
	reveal  *ui.Signal[*reveal]
	// jump is the part of the overview to scroll to once it is on screen.
	jump  *ui.Signal[outlineItem]
	panel *ui.Signal[sidePanel]
	// exportDone includes the resolved threads in the feedback, and
	// savedPath is where the feedback was saved last.
	exportDone *ui.Signal[bool]
	savedPath  *ui.Signal[string]
	// handedOver is the feedback the reviewer last copied or saved.
	handedOver *ui.Signal[string]
	// folded holds the files the reviewer folded or unfolded. The others
	// are folded while they are viewed or big.
	folded *ui.Store[map[string]bool]
}

func newPerReview() perReview {
	return perReview{
		nav:        ui.NewStore(navigation{}),
		scrolls:    map[string]*ui.ScrollState{},
		reveal:     ui.NewSignal[*reveal](nil),
		jump:       ui.NewSignal(outlineItem{}),
		panel:      ui.NewSignal[sidePanel](nil),
		exportDone: ui.NewSignal(false),
		savedPath:  ui.NewSignal(""),
		handedOver: ui.NewSignal(""),
		folded:     ui.NewStore(map[string]bool{}),
	}
}

// reset keeps the signals, which the views follow, and clears their
// values.
func (state *perReview) reset() {
	state.nav.Set(navigation{})
	state.scrolls = map[string]*ui.ScrollState{}
	state.reveal.Set(nil)
	state.jump.Set(outlineItem{})
	state.panel.Set(nil)
	state.exportDone.Set(false)
	state.savedPath.Set("")
	state.handedOver.Set("")
	state.folded.Set(map[string]bool{})
}

// sidePanel is what the side panel shows: a panelThread, a panelQuestion
// or a panelAsk. It is nil while the panel is closed.
type sidePanel interface{ isSidePanel() }

// panelThread is the ID of the thread the panel shows.
type panelThread string

// panelQuestion is the ID of the question walk the panel shows.
type panelQuestion string

// panelAsk is the target of a new question the panel asks.
type panelAsk askTarget

func (panelThread) isSidePanel()   {}
func (panelQuestion) isSidePanel() {}
func (panelAsk) isSidePanel()      {}

// threadID is the thread the side panel shows, or "".
func (app *app) threadID() string {
	id, _ := app.panel.Get().(panelThread)
	return string(id)
}

// questionID is the question walk the side panel shows, or "".
func (app *app) questionID() string {
	id, _ := app.panel.Get().(panelQuestion)
	return string(id)
}

// asking is the target of the new question the side panel asks, or nil.
func (app *app) asking() *askTarget {
	if target, ok := app.panel.Get().(panelAsk); ok {
		return (*askTarget)(&target)
	}
	return nil
}

// perLoad is what a load read about the changes of the scope. A new load
// replaces all of it.
type perLoad struct {
	// snap is the snapshot the load read. Files outside the changes are
	// read from it too.
	snap     *gitx.Snapshot
	files    []gitx.FileChange
	diffstat string
	loadErr  string
	// fp identifies the changes of the scope once patchKnown.
	fp         gitx.Fingerprint
	patchKnown bool
	diffs      map[string]*fileDiff
	// extra holds the files the code snippets show that are not changed.
	extra *ui.Store[map[string]*extraFile]
	// commit is the commit under review, for a commit scope.
	commit *gitx.Commit
	// movedTo is the commit that now holds the changes a stale overview
	// of the uncommitted changes was written for.
	movedTo *ui.Signal[string]
}

func newPerLoad() *perLoad {
	return &perLoad{diffs: map[string]*fileDiff{}, extra: ui.NewStore(map[string]*extraFile{}), movedTo: ui.NewSignal("")}
}

func newApp(storage store.Store) *app {
	app := &app{
		store:          storage,
		cfg:            ui.NewStore(storage.LoadConfig()),
		startAgent:     agent.Run,
		perReview:      newPerReview(),
		reviews:        ui.NewSignal(continuity.New(storage)),
		rev:            ui.NewSignal[*review.Review](nil),
		logPct:         ui.NewSignal[float32](logPercent),
		drafts:         map[string]*ui.Signal[string]{},
		logs:           ui.NewStore(map[*review.Review][]*logRun{}),
		logOpen:        ui.NewSignal(false),
		logTarget:      ui.NewSignal(""),
		logVersion:     ui.NewSignal(""),
		inactive:       ui.NewSignal(false),
		repoErr:        ui.NewSignal(""),
		pageFocus:      ui.NewSignal(false),
		recording:      ui.NewSignal(""),
		keysNote:       ui.NewSignal(""),
		saveErr:        ui.NewSignal(""),
		repo:           ui.NewSignal[*gitx.Repo](nil),
		cmpr:           ui.NewStore(comparison{}),
		commits:        ui.NewStore(commitList{}),
		scope:          ui.NewSignal(gitx.Scope{}),
		chosen:         ui.NewSignal(gitx.Scope{}),
		loaded:         ui.NewSignal(newPerLoad()),
		repoPrompts:    ui.NewSignalFunc(review.Prompts(nil), maps.Equal),
		promptProblems: ui.NewSignalFunc([]string(nil), slices.Equal),
		groupsFolded:   ui.NewSet[string](),
		sidebarW:       ui.NewSignal[float32](sidebarWidth),
		scopePct:       ui.NewSignal[float32](scopePercent),
		mainPct:        ui.NewSignal[float32](mainPercent),
		exportAgent:    ui.NewSignal(true),
		compareForm:    newCompareForm(),
		projectsOpen:   ui.NewSignal(false),
		branchesOpen:   ui.NewSignal(false),
		branchQuery:    ui.NewSignal(""),
		focus:          ui.NewSignal(""),
		shortcutsOpen:  ui.NewSignal(false),
		paletteOpen:    ui.NewSignal(false),
		paletteQuery:   ui.NewSignal(""),
		keysFilter:     ui.NewSignal(""),
		platform:       platformOf(runtime.GOOS),
	}
	app.codeColors, app.md = app.codeTheme()
	app.runner = newRunner(app.stream, app.saveReviewOf)
	app.loader = newScopeLoader(app.reviews.Get(), app.async, app.update, app)
	app.targets = newTargets(app.runner, app.onScreen)
	markUnseen := app.runner.onEnd
	app.runner.onEnd = func(key runKey, ahead bool) {
		markUnseen(key, ahead)
		app.notifyEnd(key, ahead)
	}
	return app
}

// update runs fn on the main thread. Tests have no window and run it at
// once, or put it on queue.
func (app *app) update(fn func()) {
	switch {
	case app.win != nil:
		app.win.Update(fn)
	case app.queue != nil:
		app.queue <- fn
	default:
		fn()
	}
}

func (app *app) async(fn func()) {
	if app.win == nil {
		fn()
		return
	}
	go fn()
}

func (app *app) openRepo(path string) {
	repo, err := gitx.Open(path)
	if err != nil {
		app.repoErr.Set(err.Error())
		return
	}
	app.repo.Set(repo)
	app.repoErr.Set("")
	app.hideWelcome()
	app.prompts(repo.Root)
	app.watch(repo)
	app.editConfig(func(cfg *store.Config) { cfg.AddRecent(repo.Root) })
	if app.win != nil {
		// File > Open Recent and the Dock menu list it.
		go func() {
			if err := mygo.App.AddRecentDocument(repo.Root); err != nil {
				log.Printf("recent repositories: %v", err)
			}
		}()
	}
	app.cmpr.Set(comparison{})
	app.commits.Update((*commitList).reset)
	app.loader.reset()
	app.nav.Set(navigation{})
	// The uncommitted changes show at once, so the window always has a
	// review. A clean working tree leaves them once git answers.
	app.setScope(gitx.Scope{Kind: gitx.ScopeUncommitted})
	picks := app.picks
	app.async(func() {
		ctx := context.Background()
		branch, err := repo.CurrentBranch(ctx)
		base := repo.DefaultBase(ctx)
		branches, trees, lerr := readBranches(ctx, repo)
		err = cmp.Or(err, lerr)
		dirty := hasUncommitted(ctx, repo)
		app.update(func() {
			if app.repo.Get() != repo {
				return
			}
			app.cmpr.Update(func(cmpr *comparison) {
				cmpr.branch, cmpr.base, cmpr.branches, cmpr.worktrees = branch, base, branches, trees
				cmpr.err = errText(err)
			})
			if app.picks == picks && !dirty {
				app.openCheckedOut(false)
			}
			app.loadCommits()
		})
	})
}

// hasUncommitted reports whether the working tree of repo has changes. It
// reports true when git fails, so the uncommitted changes open with the
// error.
func hasUncommitted(ctx context.Context, repo *gitx.Repo) bool {
	snap, err := repo.Snapshot(ctx, gitx.Scope{Kind: gitx.ScopeUncommitted})
	if err != nil {
		return true
	}
	changes, err := snap.Changes(ctx)
	return err != nil || len(changes) > 0
}

// openCheckedOut opens the changes of the checked-out branch: the
// uncommitted ones. When there are none, it opens all the changes of the
// branch since its base, or else its newest commit once the commit list
// lands. The caller reads the commit list next.
func (app *app) openCheckedOut(dirty bool) {
	all, hasAll := app.cmpr.Get().allScope()
	switch {
	case dirty:
		app.setScope(gitx.Scope{Kind: gitx.ScopeUncommitted})
	case hasAll:
		app.setScope(all)
	default:
		// The empty uncommitted changes show until the commit list lands.
		app.setScope(gitx.Scope{Kind: gitx.ScopeUncommitted})
		app.openNewest(true)
	}
}

// closeRepo goes back to the welcome screen.
func (app *app) closeRepo() {
	app.repo.Set(nil)
	app.repoPrompts.Set(nil)
	app.promptProblems.Set(nil)
	app.unwatch()
	app.loader.reset()
	app.loaded.Set(newPerLoad())
	app.projectsOpen.Set(false)
	app.commits.Update((*commitList).reset)
	app.showWelcome()
}

// compare reviews branch against base, as picked in the Compare dialog.
func (app *app) compare(branch, base string) {
	app.cmpr.Update(func(cmpr *comparison) { cmpr.compare(branch, base) })
	app.showComparison()
}

// pickBranch lists the commits of branch and opens all its changes.
// Without a base to compare with, it opens the uncommitted changes of
// the checked-out branch, or its newest commit when it has none, and the
// newest commit of another branch.
func (app *app) pickBranch(branch string) {
	app.cmpr.Update(func(cmpr *comparison) { cmpr.pick(branch) })
	app.showComparison()
}

func (app *app) showComparison() {
	cmpr := app.cmpr.Get()
	scope, all := cmpr.allScope()
	app.openNewest(!all && cmpr.head != "")
	switch {
	case all:
		app.setScope(scope)
	case cmpr.head == "":
		repo, picks := app.repo.Get(), app.picks
		app.async(func() {
			dirty := hasUncommitted(context.Background(), repo)
			app.update(func() {
				if app.repo.Get() == repo && app.picks == picks {
					app.openCheckedOut(dirty)
					app.loadCommits()
				}
			})
		})
		return
	}
	app.loadCommits()
}

// setRange reviews the changes between two revisions.
func (app *app) setRange(from, to string) {
	scope := gitx.Scope{Kind: gitx.ScopeRange, From: from, To: to}
	app.cmpr.Update(func(cmpr *comparison) { cmpr.rng = &scope })
	app.loadCommits()
	app.setScope(scope)
}

// syncBranch reads the checked-out branch again, to follow a checkout
// made outside the app.
func (app *app) syncBranch() {
	repo := app.repo.Get()
	if repo == nil {
		return
	}
	app.async(func() {
		ctx := context.Background()
		branch, err := repo.CurrentBranch(ctx)
		if err != nil {
			app.update(func() {
				if app.repo.Get() == repo {
					app.cmpr.Update(func(cmpr *comparison) { cmpr.err = err.Error() })
				}
			})
			return
		}
		branches, trees, err := readBranches(ctx, repo)
		app.update(func() {
			if app.repo.Get() != repo {
				return
			}
			app.cmpr.Update(func(cmpr *comparison) { cmpr.err, cmpr.worktrees = errText(err), trees })
			if branch != app.cmpr.Get().branch {
				app.checkedOut(branch, branches)
			} else {
				app.cmpr.Update(func(cmpr *comparison) { cmpr.branches = branches })
			}
		})
	})
}

// readBranches lists the branches and the worktrees of r, and returns
// the first error.
func readBranches(ctx context.Context, repo *gitx.Repo) ([]string, []gitx.Worktree, error) {
	branches, err := repo.Branches(ctx)
	trees, terr := repo.Worktrees(ctx)
	return branches, trees, cmp.Or(err, terr)
}

// errText is the message of err, or "" when err is nil.
func errText(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

// checkedOut moves the app to a newly checked-out branch. A branch scope
// keeps reviewing the same branch, so its review stays.
func (app *app) checkedOut(branch string, branches []string) {
	var to gitx.Scope
	var same bool
	app.cmpr.Update(func(cmpr *comparison) { to, same = cmpr.checkedOut(branch, branches, app.scope.Get()) })
	if same && app.reviews.Get().Rescope(app.rev.Get(), to) {
		app.reviewChanged(app.rev.Get())
		app.scope.Set(to)
	}
	app.loadCommits()
	app.reload()
}

func (app *app) refresh() {
	if app.repo.Get() == nil {
		return
	}
	app.reload()
	app.loadCommits()
	app.syncBranch()
}

// loadCommits reads the commit list again, for the range in view.
func (app *app) loadCommits() {
	repo := app.repo.Get()
	base, head := app.cmpr.Get().listRange()
	var gen, limit int
	app.commits.Update(func(list *commitList) {
		gen, limit = list.read(repo.Root + "\x00" + base + ".." + cmp.Or(head, app.cmpr.Get().branch))
	})
	app.async(func() {
		ctx := context.Background()
		cl, err := repo.CommitLog(ctx, base, head)
		total := 0
		var commits []gitx.Commit
		if err == nil {
			total, err = cl.Count(ctx)
		}
		if err == nil {
			commits, err = cl.Page(ctx, 0, limit)
		}
		app.update(func() {
			newest := ""
			app.commits.Update(func(list *commitList) { newest = list.listed(gen, cl, commits, total, err) })
			if newest != "" {
				app.setScope(gitx.Scope{Kind: gitx.ScopeCommit, Commit: newest})
			}
		})
	})
}

// readCommitPage reads the page after the commits read, unless a read
// runs. last is the last commit in view.
func (app *app) readCommitPage(last int) {
	var gen, from int
	var ok bool
	app.commits.Update(func(list *commitList) { gen, from, ok = list.readPage(last) })
	if !ok {
		return
	}
	cl := app.commits.Get().log
	app.async(func() {
		page, err := cl.Page(context.Background(), from, commitPage)
		app.update(func() {
			app.commits.Update(func(list *commitList) { list.paged(gen, page, err) })
		})
	})
}

// openNewest tells whether to open the newest commit once the commit list
// lands.
func (app *app) openNewest(open bool) {
	app.commits.Update(func(list *commitList) { list.newest = open })
}

func (app *app) setScope(scope gitx.Scope) {
	app.picks++
	app.openNewest(false)
	app.chosen.Set(scope)
	app.load(scope, true)
}

// reload reads the changes of the scope again, keeping the review: of
// the scope being loaded, if one is.
func (app *app) reload() {
	loadAgain := app.loader.again(app.scope.Get())
	app.load(loadAgain.scope, loadAgain.fresh)
}

// enterScope makes s, with its review rev, the scope the window shows, in
// the tab the reviewer looks at.
func (app *app) enterScope(scope gitx.Scope, rev *review.Review) {
	carried := app.nav.Get().carried()
	if app.leaveReview() {
		app.saveReview()
	}
	app.replacePlace(carried)
	app.reviews.Get().ClearAdopted()
	app.reviews.Notify()
	app.scope.Set(scope)
	app.rev.Set(rev)
	app.targets.seen(rev, review.TargetOverview)
}

// load reads the changes of s, with the files the first page shows.
// Until they land the window keeps what it shows, under a spinner. A new
// scope opens with its own review.
func (app *app) load(scope gitx.Scope, fresh bool) {
	rev, page := app.rev.Get(), app.page()
	if fresh {
		rev, page = app.reviews.Get().Of(app.repo.Get().Root, scope), app.nav.Get().carried().page
	}
	if !app.loader.shown {
		if fresh {
			app.enterScope(scope, rev)
		}
		app.loaded.Set(newPerLoad())
	}
	app.loader.start(loadRequest{
		repo: app.repo.Get(), scopeLoad: scopeLoad{scope, fresh}, rev: rev,
		first: app.firstPaint(rev, page, fresh),
	})
	app.reviews.Notify()
}

// scopeLanded shows the changes a load read.
func (app *app) scopeLanded(ld landing) {
	if ld.enter {
		app.enterScope(ld.scope, ld.rev)
	}
	app.loaded.Set(ld.perLoad)
	if app.loaded.Get().loadErr != "" {
		return
	}
	app.settle(ld.cont.Decide(app.rev.Get(), app.runner.reviewBusy))
	for p, c := range ld.first {
		if app.loaded.Get().diffs[p] != nil {
			app.setContents(c.change, c.oldText, c.newText, c.err)
		} else {
			app.setExtra(p, newExtraFile(p, c.newText, c.err))
		}
	}
	app.leaveGone()
}

func (app *app) commitsLocated(movedTo string) {
	app.loaded.Get().movedTo.Set(movedTo)
	app.reviews.Notify()
}

// fileRead shows a file a load read after it landed: a changed file, or
// a file outside the changes that a code snippet shows.
func (app *app) fileRead(fileRead contents) {
	if app.loaded.Get().diffs[fileRead.change.Path] != nil {
		app.setContents(fileRead.change, fileRead.oldText, fileRead.newText, fileRead.err)
		return
	}
	app.setExtra(fileRead.change.Path, newExtraFile(fileRead.change.Path, fileRead.newText, fileRead.err))
	if app.keepSnippets() {
		app.saveReview()
	}
}

// firstPaint are the files the page shows first: the code snippets of
// an overview or a walkthrough, the file of a file page, the files of a
// group page.
func (app *app) firstPaint(rev *review.Review, page page, fresh bool) []string {
	var paths []string
	walk := func(w *review.Walkthrough) {
		if w == nil {
			return
		}
		for _, s := range w.Steps {
			for _, r := range s.Refs {
				paths = append(paths, r.File)
			}
		}
		for _, sec := range w.Sections {
			for _, it := range sec.Items {
				for _, r := range it.Refs {
					paths = append(paths, r.File)
				}
			}
		}
	}
	switch {
	case page.kind == kindOverview && rev.OverviewOf(page.key) != nil:
		walk(rev.OverviewOf(page.key).Walk)
	case page.kind == kindOverview && rev.Overview != nil:
		walk(rev.Overview.Walk)
	case page.kind == kindWalk:
		if deeperWalk := rev.Walk(page.key); deeperWalk != nil {
			walk(deeperWalk.Content)
		}
	case page.kind == kindFile:
		paths = append(paths, page.key)
	case page.kind == kindGroup && !fresh:
		paths = append(paths, app.groupFiles(page.key)...)
	}
	slices.Sort(paths)
	return slices.Compact(paths)
}

// settle applies a decision on the review of the scope. It runs while
// a.rev is still the review the decision started from. A failure goes to
// the notice, which stays, because a load runs it each time.
func (app *app) settle(out continuity.Outcome) {
	for _, r := range out.Dropped {
		app.release(r)
	}
	if old := out.Archived; old != nil {
		carried := app.nav.Get().carried()
		if app.leaveReview() {
			app.saved(app.store.SaveReview(old))
		}
		app.replacePlace(carried)
	}
	app.rev.Set(out.Rev)
	app.reviews.Notify()
	if out.Err != nil {
		app.saveErr.Set(out.Err.Error())
	}
}

// restoreArchived brings an archived review back to the uncommitted
// scope, which keeps it from then on.
func (app *app) restoreArchived(earlier *continuity.Earlier) {
	app.showNext(app.reviews.Get().Restore(earlier, app.rev.Get(), app.runner.reviewBusy), "Could not restore the review")
}

// moveArchived moves an archived review to the commit that probably
// holds its changes, when that commit has no review of its own, and
// opens the commit.
func (app *app) moveArchived(earlier *continuity.Earlier) {
	to := gitx.Scope{Kind: gitx.ScopeCommit, Commit: earlier.Probably}
	app.showNext(app.reviews.Get().MoveTo(app.repo.Get().Root, earlier, to, app.runner.reviewBusy), "Could not move the review")
}

func (app *app) deleteArchived(earlier *continuity.Earlier) {
	app.showNext(app.reviews.Get().Delete(app.repo.Get().Root, earlier), "Could not delete the review")
}

// showNext shows what an action on an archived review did. When the
// action replaced the review of the scope, its error goes to the notice
// with the other save errors. Any other error goes to a dialog that says
// failed.
func (app *app) showNext(next continuity.Next, failed string) {
	if next.Rev != nil {
		app.settle(next.Outcome)
	} else if next.Err != nil {
		app.showError(failed, next.Err)
	}
	app.reviews.Notify()
	if next.Left {
		app.leaveGone()
	}
	if next.Open == nil {
		return
	}
	if *next.Open == app.scope.Get() {
		app.openPage(overview)
	} else {
		app.setScope(*next.Open)
	}
}

func (app *app) setContents(change gitx.FileChange, oldText, newText string, err error) {
	diff := app.loaded.Get().diffs[change.Path]
	if diff == nil {
		return
	}
	switch {
	case errors.Is(err, gitx.ErrBinary):
		diff.body.Set(fileBody{err: "Binary file"})
		return
	case errors.Is(err, gitx.ErrTooLarge):
		diff.body.Set(fileBody{err: "File too large to show"})
		return
	case err != nil:
		diff.body.Set(fileBody{err: err.Error()})
		return
	}
	lang := languageFor(change.Path)
	before, after := editor.NewBuffer(oldText), editor.NewBuffer(newText)
	before.SetLanguage(lang)
	after.SetLanguage(lang)
	diff.oldCode, diff.newCode = highlighterOf(before), highlighterOf(after)
	diff.body.Set(fileBody{state: &editor.DiffState{Old: before, New: after, LineHeight: diffLineHeight, LineSelection: true, Wrap: false, IgnoreWhitespace: app.cfg.Peek().IgnoreWhitespace}})
	if app.keepSnippets() {
		app.saveReview()
	}
}

// keepSnippets saves the code of the snippets of the review into it,
// while the changes are the ones the review was written for. An archived
// review shows this code after the changes are gone. It reports whether
// it saved any.
func (app *app) keepSnippets() bool {
	if app.freshness() != overviewFresh {
		return false
	}
	kept := false
	app.rev.Get().EachRef(func(r *review.Ref) {
		if len(r.Code) > 0 {
			return
		}
		loaded, ok := app.loadedSnippet(*r)
		if !ok || loaded.loading || loaded.missing != "" || len(loaded.lines) == 0 {
			return
		}
		for i, line := range loaded.lines {
			r.Code = append(r.Code, review.CodeLine{Text: line, Changed: loaded.changed[i]})
		}
		kept = true
	})
	return kept
}

func (app *app) fileNames() []string {
	out := make([]string, len(app.loaded.Get().files))
	for i, f := range app.loaded.Get().files {
		out[i] = f.Path
	}
	return out
}

// fileOrder is the order the sidebar lists the files in.
func (app *app) fileOrder() []string {
	if app.cfg.Get().FlatFiles {
		return app.fileNames()
	}
	var files []string
	for _, g := range app.groups() {
		files = append(files, g.Files...)
	}
	return files
}

// listed tells whether the sidebar lists the file.
func (app *app) listed(file string) bool {
	return !app.cfg.Get().HideViewed || !app.rev.Get().Viewed[file]
}

// setViewed marks the files viewed and folds them, or marks them not
// viewed and unfolds them, except big files, which stay folded.
func (app *app) setViewed(files []string, viewed bool) {
	app.folded.Update(func(folded *map[string]bool) {
		for _, f := range files {
			delete(*folded, f)
		}
	})
	for _, f := range files {
		app.rev.Get().Viewed[f] = viewed
	}
	app.saveReview()
}

// isFolded reports whether the card of the file shows only its header.
func (app *app) isFolded(file string) bool {
	if folded, ok := app.folded.Get()[file]; ok {
		return folded
	}
	if diff := app.loaded.Get().diffs[file]; diff != nil && diff.change.Additions+diff.change.Deletions > bigFileLines {
		return true
	}
	return app.rev.Get().Viewed[file]
}

func (app *app) setFolded(file string, folded bool) {
	app.folded.Update(func(files *map[string]bool) { (*files)[file] = folded })
}

// groups are the groups the sidebar lists the files in. Callers must
// not change the slice they get.
func (app *app) groups() []review.Group {
	var from []review.Group
	if app.rev.Get().Overview != nil {
		from = app.rev.Get().Overview.Groups
	}
	if cache := &app.grouped; sameSlice(cache.from, from) && sameSlice(cache.files, app.loaded.Get().files) {
		return cache.groups
	}
	var groups []review.Group
	if len(from) > 0 {
		groups = review.NormalizeGroups(from, app.fileNames())
	} else {
		groups = review.DirectoryGroups(app.fileNames())
	}
	app.grouped = groupsCache{groups: groups, ids: groupIDs(groups), from: from, files: app.loaded.Get().files}
	return groups
}

// groupIDs are the ids of a group page, its sidebar item and its open
// state, in the order of groups. The id is the title, so that a page
// keeps its group when the groups change. A title that an earlier group
// has already taken gets a number, such as "Tests #2".
func groupIDs(groups []review.Group) []string {
	ids := make([]string, len(groups))
	taken := map[string]bool{}
	for i, g := range groups {
		id := g.Title
		for n := 2; taken[id]; n++ {
			id = fmt.Sprintf("%s #%d", g.Title, n)
		}
		taken[id] = true
		ids[i] = id
	}
	return ids
}

// groupID is the id of the group at index i of groups().
func (app *app) groupID(index int) string {
	app.groups()
	return app.grouped.ids[index]
}

// groupsCache holds the groups made from the groups of an overview and
// the changed files. Every change of the files or the overview groups
// puts a new slice in place, so the same slices give the same groups.
// The cache keeps the slices it was made from, so a new slice cannot
// get the address of an old one. The zero cache holds the groups of no
// files: none.
type groupsCache struct {
	groups []review.Group
	ids    []string
	from   []review.Group
	files  []gitx.FileChange
}

// sameSlice reports whether x and y are the same elements of the same
// array.
func sameSlice[Element any](first, second []Element) bool {
	return len(first) == len(second) && (len(first) == 0 || &first[0] == &second[0])
}

// startOver forgets the review of the current scope: its overview,
// threads and viewed files.
func (app *app) startOver() {
	rev, err := app.reviews.Get().StartOver(app.repo.Get().Root, app.scope.Get())
	if err != nil {
		app.showError("Could not start the review over", err)
		return
	}
	app.release(app.rev.Get())
	app.leaveReview()
	app.rev.Set(rev)
	app.reviews.Notify()
	app.drafts = map[string]*ui.Signal[string]{}
}

func (app *app) confirmStartOver() {
	app.confirm("Start this review over?", "Every version of the overview, the deeper walkthroughs, all comments and threads, and the viewed marks of this scope are deleted.", "Start Over", app.startOver)
}

// confirm runs fn after the user agrees in a warning dialog. A test can
// set askConfirm in place of the dialog. Without both, fn runs at once.
func (app *app) confirm(message, detail, button string, fn func()) {
	if app.askConfirm != nil {
		app.askConfirm(message, detail, button, fn)
		return
	}
	if app.win == nil {
		fn()
		return
	}
	parent := app.frontWindow()
	go func() {
		res, err := mygo.Dialog.Message(mygo.MessageOptions{
			Parent: parent, Type: mygo.MessageWarning,
			Message: message, Detail: detail,
			Buttons: []string{button, "Cancel"}, DestructiveButtons: []int{0},
		})
		if err == nil && res.Button == 0 {
			app.update(fn)
		}
	}()
}

// showError tells the user that an action failed, in an error dialog.
// Without a window, in tests, it logs the error.
func (app *app) showError(message string, err error) {
	if app.win == nil {
		log.Printf("%s: %v", message, err)
		return
	}
	parent := app.frontWindow()
	go func() {
		_, _ = mygo.Dialog.Message(mygo.MessageOptions{
			Parent: parent, Type: mygo.MessageError,
			Message: message, Detail: err.Error(),
		})
	}()
}

// saveReview shows and saves a change of the review on screen.
func (app *app) saveReview() {
	if rev := app.rev.Get(); rev != nil {
		app.saveReviewOf(rev)
	}
}

// reviewChanged shows a change of rev, which its views do not see by
// themselves: rev is the same pointer before and after it.
func (app *app) reviewChanged(rev *review.Review) {
	app.reviews.Notify()
	if rev == app.rev.Get() {
		app.rev.Notify()
	}
}

// saveReviewOf shows a change of rev, and saves rev while it is the review
// of its scope. A review that was started over or replaced is obsolete,
// and a late agent answer must not write it back.
func (app *app) saveReviewOf(rev *review.Review) {
	app.reviewChanged(rev)
	if app.reviews.Get().Obsolete(rev) {
		return
	}
	if rev == app.rev.Get() {
		app.keepSnippets()
	}
	app.saved(app.store.SaveReview(rev))
}

// editConfig changes the settings with fn and saves them.
func (app *app) editConfig(fn func(cfg *store.Config)) {
	app.cfg.Update(fn)
	app.saved(app.store.SaveConfig(app.cfg.Peek()))
}

// saved keeps the error of a write for the notice, or clears the notice
// when the write worked.
func (app *app) saved(err error) {
	app.saveErr.Set(errText(err))
}

func (app *app) scopeLabel() string {
	if app.scope.Get().Kind == gitx.ScopeCommit {
		for _, c := range app.commits.Get().rows {
			if c.SHA == app.scope.Get().Commit {
				return fmt.Sprintf("%s %s", c.Short, c.Subject)
			}
		}
	}
	return app.scope.Get().Label()
}

func (app *app) openThread(id string) {
	app.closeEmptyThread(id)
	app.openPanel(panelThread(id))
}

// openPanel shows a side panel, whose text box takes the keyboard focus.
func (app *app) openPanel(panel sidePanel) {
	app.replyFocus = true
	app.panel.Set(panel)
}

// closeEmptyThread drops a thread the user opened and left without
// writing anything, unless it is the one being opened. It reports whether
// it dropped one.
func (app *app) closeEmptyThread(keep string) bool {
	id := app.threadID()
	if id == "" || id == keep || app.rev.Get() == nil {
		return false
	}
	thread := app.rev.Get().Thread(id)
	if thread == nil || len(thread.Messages) > 0 {
		return false
	}
	app.rev.Get().DeleteThread(thread.ID)
	app.reviewChanged(app.rev.Get())
	delete(app.drafts, thread.ID)
	return true
}

// leaveReview resets perReview before another review takes the place of
// the one the window shows. It reports whether it dropped an empty thread.
// Then the caller saves the review.
func (app *app) leaveReview() bool {
	dropped := app.closeEmptyThread("")
	app.reset()
	return dropped
}

func (app *app) newThread(anchor review.Anchor) {
	thread := app.rev.Get().AddThread(anchor)
	app.reviewChanged(app.rev.Get())
	app.openThread(thread.ID)
}

// quoteLines returns lines start..end (1-based) of a side of a file.
func (app *app) quoteLines(path string, side review.Side, start, end int) string {
	diff := app.loaded.Get().diffs[path]
	if diff == nil || diff.state() == nil {
		return ""
	}
	buf := diff.state().New
	if side == review.SideOld {
		buf = diff.state().Old
	}
	var lines []string
	for i := start - 1; i < end && i < buf.LineCount(); i++ {
		if i >= 0 {
			lines = append(lines, buf.Line(i))
		}
	}
	return strings.Join(lines, "\n")
}

func sideOf(side editor.DiffSide) review.Side {
	if side == editor.DiffOld {
		return review.SideOld
	}
	return review.SideNew
}

func diffSide(side review.Side) editor.DiffSide {
	if side == review.SideOld {
		return editor.DiffOld
	}
	return editor.DiffNew
}
