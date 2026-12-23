# AGENTS.md

AgentDiff is a native desktop app in Go for macOS, Windows and Linux, built on [MyGo](https://mygo.egoist.dev) (`github.com/egoist/mygo`, pinned in `go.mod`, drawn with Metal, Direct3D 11 or Vulkan, no webview). It runs the `claude`, `codex` or `opencode` CLI read-only to write a walkthrough of a git diff, then collects review comments into a Markdown feedback file. `README.md` is the user-facing spec: features, storage layout, keyboard shortcuts. `CONTEXT.md` defines the domain terms.

## Commands

- `go run . /path/to/repo`: start the app on a repository.
- `go tool mygo dev`: development build that restarts on every change, opened on this repository.
- `go tool mygo build`: `AgentDiff.app` and a `.dmg` in `build/darwin-<arch>/`. `-platform windows/amd64,linux/amd64,linux/arm64` cross-builds the Windows and Linux apps. The Windows installer needs NSIS (`makensis`).
- `scripts/install-macos.sh [folder]`: builds the app and replaces the one in `/Applications`, or in the folder. It changes the user's own installed app, so run it without a folder only when the user asks.
- `GOOS=windows go vet ./...`: checks that the Windows build compiles. CI runs it.
- `go build -tags e2e -o <binary> .`, then `HOME=<temp dir> MYGO_AUTOMATION=<socket> <binary> <repo>`: the real app, for `go tool mygo-automation` to click, type in and take screenshots of (`go tool mygo-automation skills` prints the guide). The temporary `HOME` keeps the user's own settings and reviews out of it. It shows what headless tests cannot: the 2x scale of a Retina screen, window sizes and focus.
- `CGO_ENABLED=0 go test ./...`: all tests, with no network and no agent calls. One test: `go test -run TestName ./internal/app`.
- `go tool mygo vet ./internal/app`: go vet plus checks for UI elements kept past their build pass and goroutine captures.
- `golangci-lint run ./...`: the linters and gofmt, configured in `.golangci.yml`.
- `AGENTDIFF_SNAPSHOTS=<existing dir> go test ./internal/app`: also writes headless PNG screenshots of the main screens.
- `AGENTDIFF_E2E=claude|codex|opencode go test -run TestEndToEnd -v ./internal/app`: real agent run on the user's subscription or API key. Run it only when the user asks.

Release: add a `## <version> - <date>` section to `CHANGELOG.md`, set `version` in `mygo.json`, commit, push tag `v<version>`. `.github/workflows/release.yml` fails when tag and version differ or the section is missing, and uses the section as the release notes.

## Validate

The `validate` skill (`.agents/skills/validate/validate.sh`) runs golangci-lint with its fixes, `mygo vet`, `go mod tidy -diff`, deadcode and the tests:

- While iterating on code changes, run it with `--quick`. It skips the tests, so it takes seconds.
- Before you say a task is done, run it with no flags.
- Before a commit, pass `--pre-commit`. It only reports and never rewrites staged files.

## Architecture

- `main.go` picks the repository and calls `app.Run`.
- `internal/app` holds the UI and app state in one `app` struct (`app.go`). `view*.go` has one file per screen. The state is in signals, see MyGo rules. `codelink.go` links code in an agent's text to the diff of the file it names. `run.go` starts the agent runs: overview, deeper walkthroughs, questions, threads. `runner.go` holds the `runner` type: every run, keyed by its review and its target, the queue of the deeper walkthroughs the app writes ahead, and the one path through which a run ends. The app gives it `a.stream`, which runs the agent and writes the run log, and `a.saveReviewOf`. Its tests use a fake stream and need no git repository. The run logs in memory are the `logs` field of `app`. `target.go` gives the target state that views and commands show: the run in the runner or the outcome the review saved, and whether the target is unseen. `scopeload.go` holds the `scopeLoader` type: it starts a load of a scope, reads the changes on a goroutine with `readScope`, runs the phases of the continuity load, and drops the results of older loads. It hands the changes, the commit that holds them and each file read to the app through the `loadSink` interface, which `app` implements. Its tests use a recording sink and the fixture repository. `scopeload.go` also gives the freshness of the overview. `platform.go` holds the `platform` type, the field `app.platform`: the conventions of the system the app runs on. It decides how shortcut labels look (⇧⌘P or Ctrl+Shift+P), which modifier `CmdOrCtrl` means, where the menu bar puts Settings, whether the views draw the title bar (only on macOS), and the name of the file manager. Views read these from `app.platform` and never from `runtime.GOOS`. Tests set `app.platform = platformOf("windows")` to check the other systems on a Mac. `navigation.go` holds the `navigation` type: the page and the tab of the sidebar on screen, the places Back and Forward go to, and the last place of each tab. Its tests need no window. `outline.go` lists the rows of the Walkthrough tab. `command.go` and `keys.go` hold the commands that the menu bar, the shortcuts and the command palette share. `keymap.go` holds the `keymap` type: the shortcut of each command, which moves a shortcut from another command and refuses the reserved keys. The app copies its overrides into the config before it saves. Its tests need no window. `comparison.go` holds the `comparison` type: the checked-out branch, the branch picked to compare with its base, or a custom range, and the scopes they give. It runs no git commands: the app reads the branches and acts on the scopes it returns. Its tests need no window. `watch.go` follows the repository's files and git directory.
- `internal/agent` builds the CLI arguments for each provider, parses the JSONL stream into `Event`s, writes run logs, and reads `PATH` from the login shell. `provider.go` holds what the app knows about each provider's CLI: its name, effort levels, arguments, input, output parser and log. A new provider is one more entry there. OpenCode gets its read-only rules and system prompt through `OPENCODE_CONFIG_CONTENT`, and on macOS runs under `sandbox-exec`, which refuses writes in the repository (`sandbox_darwin.go`). Other systems have no sandbox (`sandbox_other.go`), and Settings warns about it. A command with a launcher in front of the CLI, as `dev claude`, gets the provider's variables as `env` arguments after the launcher, because a container may not pass the app's variables on. `outcome.go` reads from a run's log items how the run ended, what it spent and its own cost. `ResumedSession` reads the resumed session back from a logged command. `testdata/` holds recorded CLI output that the parse tests replay.
- `internal/proc` starts child processes so that a cancel kills their children too (a process group on Unix, `taskkill /T` on Windows), and so that they open no console window on Windows. Every `exec.Cmd` of `agent` and `gitx` goes through it. Code for one system lives in `_unix.go` files with `//go:build !windows` and in `_windows.go` files, also in `internal/agent` (`env_unix.go` reads the login shell, `env_windows.go` uses the app's own environment and only runs `.exe` files).
- `internal/gitx` wraps the git CLI. `Scope` is uncommitted changes, a branch against a base, one commit, or a range. A load reads its changes, diffstat, fingerprint and file contents from one `Snapshot`, which resolves the scope to fixed commits once. `patchid.go` gives the `git patch-id` fingerprints that let a review follow its changes across commit, amend, rebase and stash.
- `internal/review` holds the review model (`Review`, `Walk`, `Thread`, `Anchor`), builds the prompts, parses the agent's answer into steps, sections and file groups, and exports the feedback. `template.go` holds the prompt templates: the blocks of each prompt, the check that a template keeps its required blocks, and the default texts. `Prompts` are the templates the user rewrote, and a missing or broken one sends the default. The app reads the prompt files of a repository in `internal/app/prompts.go` at the start of each run.
- `internal/continuity` lets a review follow its changes: `Earlier` is an archived review with the commit that now holds its changes, and `Reviews` keeps the open review of each scope, the earlier reviews and the restored ones. Each load of a scope gets a `Load` from `Reviews.Begin` and calls its phases in order: `Begin` and `Decide` on the UI thread, `Read` and `Locate` on the load goroutine. `Read` reads the store. `Decide` takes over a saved review written for the same changes, or it archives the review of the uncommitted changes. `Locate` looks for the commits that now hold the changes of the earlier reviews, and the function it returns puts them into the list on the UI thread. `Of` and `Rescope` give a review another scope that names the same changes. `Obsolete` tells a late run result that its review was replaced.
- `internal/store` keeps JSON in MyGo's `PathUserData` (`~/Library/Application Support/AgentDiff/`, `%APPDATA%\AgentDiff\`, `~/.config/AgentDiff/`): config, one review per repo and scope, run logs, the archive of earlier reviews.

Threading: the views never block. Git and agent work runs on goroutines and returns through `a.update(fn)`, which calls `Window.Update` in the app and sends to `a.queue` in tests. Every run belongs to the `*review.Review` it started for, so a run keeps going when the user switches scope. Results check the generation counters (of the scope loader in `scopeload.go` and of the commit list in `commitlist.go`) and drop stale data.

Tests in `internal/app` drive a window-less app: `newTestApp` creates a fixture repo and a temp store, and `ui.NewTester` renders the views headless. Every agent run starts through `app.startAgent`, which is `agent.Run` in the app. Tests replace it with `newFakeAgent` (`fakeagent_test.go`). The fake answers in process and records the requests. It can hold a run until the test releases it or the run is cancelled. `TestAgentLog` runs a real process.

## UI components

Before you build UI, read `components.go` and look at the component gallery. After you change or add a component in `components.go` or a token in `tokens.go`, render the gallery again and check the result in both images. `AGENTDIFF_SNAPSHOTS=<existing dir> go test -run TestComponentGallery ./internal/app` writes `gallery-light.png` and `gallery-dark.png`. Build each part from an existing component, and chain Element methods on it for what differs from its defaults. When a second view needs the same part, move it into `components.go` and add it to `gallery` in `components_test.go`.

Spacing takes `space(n)`, n steps of 4 DIPs. It comes from `tokens.go`, as do the radii, the font sizes, the tints and the code font. `TestStylesTakeTokens` goes red on a number or a font name in a style method such as `Padding` or `FontSize`.

## MyGo rules

Before a UI change, a crash fix or a MyGo upgrade, invoke the `mygo-maintenance` skill.

A view runs once. The state it shows is in the signals, stores and sets of `app`, so a change of one updates the places that read it:

- A new field that a view shows is a signal, a store or a set. A view gives a property a function that reads it, and changes its structure with `ui.Show`, `ui.For` or `ui.DynamicOn`. `TestViewsFollowTheirSignals` goes red on a signal that a view reads once. Add each new page or dialog to that test.
- A review is the exception: `rev` and `reviews` are signals of pointers, and the code edits the review behind them in place. Call `app.saveReview` or `app.saveReviewOf` after each edit. They save it and wake its views. `app.reviewChanged` only wakes them. A test that edits a review after it made its tester calls `app.saveReview` too.
- Run logs are also edited in place, inside `app.editLogs`.
- `bound(read)` in `components.go` is the signal of a control that shows a value of the state.
- Elements made by `ui.DynamicOn` lose focus and typed text when its key changes, so an input stays outside of it.

The import of `style` keeps its full name, because `tools/namelen` refuses the alias `s` of the MyGo docs.

The lists in popovers need `EstimatedRowHeight`: a popover keeps the height its list had before it measured its rows.
