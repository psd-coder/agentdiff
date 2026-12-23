# agentdiff

A native desktop app for macOS, Windows and Linux, for reviewing the code your coding agent wrote. You read a short walkthrough of the changes first and go deeper wherever you need to. Then you read the diff grouped by intent and hand a feedback file back to the agent.

![AgentDiff shows a walkthrough of a branch: the steps of the change with code snippets, and the changed files in the sidebar](docs/screenshot.png)

## Install

You need git and at least one of the agent CLIs, installed and signed in:

- [Claude Code](https://docs.claude.com/en/docs/claude-code) (`claude`), tested with 2.1.310
- [Codex](https://github.com/openai/codex) (`codex`), tested with 0.162.1
- [OpenCode](https://opencode.ai) (`opencode`), tested with 1.18.25. It accepts the keys of Anthropic, OpenAI, OpenRouter and many other providers, see [Use an API key](#use-an-api-key)

Settings shows the version of each CLI the app found, or why it found none.

### macOS

You need macOS 13 or later, on Apple silicon or Intel.

1. Download `AgentDiff.dmg` from the [latest release](https://github.com/psd-coder/agentdiff/releases/latest).
2. Open the disk image and drag AgentDiff to Applications.
3. Open AgentDiff. The app is not notarized by Apple yet, so the first time macOS says that it cannot check the app. Close the message.
4. Open System Settings, go to Privacy & Security, and click Open Anyway next to AgentDiff. macOS remembers the choice, so later starts open the app at once.

To update, download the new release and replace the app in Applications. macOS asks again for each new version, so repeat steps 3 and 4.

If you prefer a terminal, this command installs or updates the app without the macOS warning, because `curl` does not mark the file as downloaded from the internet:

```bash
curl -fL -o /tmp/AgentDiff.dmg https://github.com/psd-coder/agentdiff/releases/latest/download/AgentDiff.dmg \
  && hdiutil attach -nobrowse -quiet -mountpoint /tmp/AgentDiff /tmp/AgentDiff.dmg \
  && rm -rf /Applications/AgentDiff.app \
  && cp -R /tmp/AgentDiff/AgentDiff.app /Applications/
hdiutil detach -quiet /tmp/AgentDiff
```

The app reads the `PATH` of your login shell (`$SHELL -l -i`), so it finds the CLIs when you start it from the Dock too. Open a repository from the app with Cmd+O or File > Open Recent. The Dock menu also lists the recent repositories, and you can drop a folder on the Dock icon. To start the app on the repository you are in, run this from a terminal:

```bash
open -n /Applications/AgentDiff.app --args "$PWD"
```

### Windows

You need Windows 10 or 11 on x64.

1. Download `AgentDiff-Setup-amd64.exe` from the [latest release](https://github.com/psd-coder/agentdiff/releases/latest).
2. Run it. The installer is not signed yet, so SmartScreen says that it protected your PC. Click More info, then Run anyway.
3. The installer puts the app in `%LOCALAPPDATA%\Programs\AgentDiff` and adds it to the Start menu. It needs no administrator rights. Settings > Apps uninstalls it.

To update, run the installer of the new release. The app finds the CLIs on the `PATH` of Windows and in `%USERPROFILE%\.local\bin`, where the installer of Claude Code puts `claude.exe`. It only runs `.exe` files, so it does not find a CLI that npm installed as a `.cmd` file, as `codex.cmd`. Download `codex.exe` from the [Codex releases](https://github.com/openai/codex/releases) instead, and set Command in Settings > Agent to its full path. Install OpenCode with `scoop install opencode` or `choco install opencode`, which put an `opencode.exe` on the `PATH`. To start the app on the repository you are in, run this from PowerShell:

```powershell
& "$env:LOCALAPPDATA\Programs\AgentDiff\AgentDiff.exe" $PWD
```

### Linux

The app runs on x64 and ARM64 distributions with glibc and GTK 4.14 or later, as Debian 13, Ubuntu 24.04, Fedora, Arch and openSUSE Tumbleweed. Debian 12 and Ubuntu 22.04 have an older GTK. It does not run on distributions with musl, as Alpine. On NixOS it needs `nix-ld`.

On Debian and Ubuntu, download `agentdiff_amd64.deb` (`agentdiff_arm64.deb` on ARM64) from the [latest release](https://github.com/psd-coder/agentdiff/releases/latest) and install it:

```bash
sudo apt install ./agentdiff_amd64.deb
```

On other distributions, download `agentdiff-linux-amd64.tar.gz` (`agentdiff-linux-arm64.tar.gz` on ARM64) and `install.sh` into one folder, and run the script there. It needs no root. It installs the app in `~/.local/agentdiff.app`, adds it to the applications menu and links the `agentdiff` command in `~/.local/bin`. `sh install.sh --uninstall` removes the app and keeps your reviews.

```bash
sh install.sh agentdiff-linux-amd64.tar.gz
```

To update, install the new release in the same way. The app reads the `PATH` of your login shell, as on macOS. To start the app on the repository you are in, run `agentdiff "$PWD"`.

## Use an API key

Instead of a subscription, the agent can use your API key, and the provider charges you for the tokens of each run. The agent log shows the tokens of each run, and OpenCode also reports their price.

OpenCode is the simplest way, because one CLI takes the keys of many providers:

1. Install OpenCode with `brew install opencode` or `npm install -g opencode-ai`. On Windows, use `scoop install opencode` or `choco install opencode`, because the app does not run the `opencode.cmd` that npm installs.
2. Give OpenCode your key. Run `opencode auth login` and pick the provider, or export the key in your shell profile, such as `~/.zshrc`: `ANTHROPIC_API_KEY`, `OPENAI_API_KEY` or `OPENROUTER_API_KEY`. AgentDiff reads the variables of your login shell, so the key reaches OpenCode when you start the app from the Dock too.
3. In Settings > Agent, pick OpenCode and set Model to `provider/model`, for example `anthropic/claude-sonnet-5-5`, `openai/gpt-5.5` or a model of `openrouter`. A model name without its provider fails with "Model not found". `opencode models` lists the models of every provider that has a key. To try OpenCode without a key, use one of its free models, such as `opencode/glm-5.3-flash-free`.

Effort is passed to OpenCode as `--variant`. The variants differ from model to model, and OpenCode ignores a variant that the model does not have.

Claude Code and Codex take a key too. Claude Code uses `ANTHROPIC_API_KEY` when your shell exports it. For Codex, run `printenv OPENAI_API_KEY | codex login --with-api-key`.

## Run the agent in a container

When the agent CLI lives in a dev container, set Command in Settings > Agent to the command that runs it there, for example `dev claude`, `devcontainer exec --workspace-folder . claude` or `docker exec -i -w /workspaces/app box opencode`. The last word is the CLI, and the words before it are the launcher. Put a word with spaces in quotes.

- The CLI must start in the folder of the repository inside the container. The app starts the launcher in the folder of the repository on your computer. `devcontainer exec --workspace-folder .` finds the matching folder in the container itself. `docker exec` starts in the working directory of the image, so give it the folder of the repository in the container with `-w`.
- The launcher must pass the arguments on as a list and keep stdin open, as `docker exec -i` does. `ssh` joins the arguments into one line for the remote shell, so it does not work.
- A launcher may not pass the app's environment variables on. So the app gives OpenCode its config through `env`, which the image must have. Alpine and other usual images have it.
- On macOS, the sandbox of OpenCode does not reach into the container. There, only OpenCode's permission rules keep it read-only, and a shell redirect at the end of a pipeline gets past them.
- Settings > Agent checks the command with `--version`, through the launcher, a moment after you stop typing.

## Features

- **Walkthrough by your own agent**: Claude Code, Codex or OpenCode reads the changes through its CLI, on your subscription or your API key. It writes a summary and 3 to 7 steps, each with up to two snippets cut from the real diff. A click on a snippet opens the file's diff at those lines.
- **Go deeper into any step**: Go deeper opens a new walkthrough of the step, one level closer to the code. Each level forks the agent session of the level above, so the agent keeps what it learned on the way down. When the overview is done, the app writes the deeper walkthrough of every step, 3 at a time, so Go deeper usually opens at once. Your questions and a click on Go deeper start at once and do not wait for these walkthroughs. Settings can turn this off.
- **Overview versions**: Regenerate on the overview writes a new version and keeps the earlier one, with its deeper walkthroughs and the questions about it. Once there is more than one version, a switcher on the right of the Overview title opens any of them. Each entry shows the time, the prompt and the agent that wrote the version, as "22:48 Nov 3 · repo prompt by Claude", and the latest version is marked. Go deeper and questions on an earlier version go on from the agent session of that version. The app goes on writing the deeper walkthroughs of an earlier version ahead. A box on the Overview page names each earlier version that still has them, and Stop there ends them and deletes the ones without an answer. Delete Overview Version in the ⋯ menu of an earlier version deletes it with its walkthroughs and questions. Comments stay. Show Log in the same menu shows the runs that wrote the version on screen. The log of the latest version also shows the runs that failed or were stopped after it.
- **Questions in the side panel**: a question about a step or a page opens a conversation next to the walkthrough, so you keep your place. The answers are short walkthroughs with snippets, follow-up questions go on in the same agent session, and every conversation stays listed under its step and in the Comments tab.
- **Checklist**: by default the overview also answers a checklist in a sentence or two per question: data changes, UI changes, API changes, and the changes that are not beautiful and why.
- **Your own prompts**: rewrite any prompt the app sends, in Settings or in `.agentdiff/prompts/` of a repository. Ask for your own sections, as a list of risks, next to the steps. The app still reads the answer, so snippets, Go deeper and threads keep working.
- **Files grouped by intent**: the agent puts every changed file into a group, in the order you should read them. Without an explanation, files are grouped by directory.
- **Any scope**: uncommitted changes (untracked files included), any branch against any base without a checkout, a single commit of that branch, or a custom `from..to` range. The branch picker also opens other worktrees of the repository.
- **Re-indented code**: the ¶ button next to Split and Unified ignores whitespace in every diff. When a change wraps a block of code and moves it to the right, the diff then marks the lines whose code changed and shows the re-indented ones as unchanged. The line counts still come from `git diff`, so they include the re-indented lines.
- **Links to the code**: code in an answer that names a changed file, as `cache.go:6`, is a link. It opens the diff of the file with those lines selected.
- **Comments anywhere**: click `+` in the gutter, select line numbers, comment on a whole file or on one part of the explanation.
- **Separate discussion threads**: the first question of a thread forks the agent session that wrote the explanation, so it starts with that context. Later questions go on in the thread's own session, and threads never mix.
- **Feedback for the agent**: one Markdown document with a `path:line (+)` heading per comment, the quoted code, and the agent's answers if you want them. Copy it, or save it and copy a prompt that points to the file.
- **Agent log**: every run of an agent CLI is logged, with the command line, the prompt, each tool call and its output, and how the run ended. Each run shows its context size, the tokens in its last request, as Claude Code does. Codex does not report the context size, so a Codex run shows the tokens it processed. Every request reads the whole conversation again, so this number is much larger. The run details list the processed tokens (input, cache read, cache write, output) and the cost at API prices that Claude reports. The panel shows the context its runs built up. A run that resumes or forks an earlier session, as a deeper walkthrough or a follow-up question does, starts with that session's context, so it counts only the context it added. When no run reports a context size, the panel shows the processed total. The log panel opens on the right, for all runs of the review, or for the overview, one walkthrough or one thread.
- **Read-only agents**: Codex runs in its `read-only` sandbox. Claude runs in `dontAsk` mode with an allow list of read commands (`git diff`, `git show`, `grep`, `cat` and a few more), so any other Bash call is refused. OpenCode gets the same allow list, and it refuses a command with a `>` redirect or `--output`. On macOS, OpenCode also runs in a sandbox that refuses every write in the repository. Windows and Linux have no such sandbox, so there only the permission rules keep OpenCode read-only, and a shell redirect at the end of a pipeline gets past them. By default a run also leaves out your own agent setup, so your hooks do not run during a review.
- **Settings**: agent, model, effort, a model and effort for automatic runs, the command that runs the CLI, also in a container, extra CLI arguments, prompts.
- **Your own shortcuts**: any command can get a shortcut in Settings, also the ones outside the menu bar, as Mark File as Viewed.
- **Native UI**: built with [MyGo](https://mygo.egoist.dev) in Go, drawn with Metal on macOS, Direct3D 11 on Windows and Vulkan on Linux, no webview. A Linux machine without a GPU draws it on the CPU. The macOS app bundle for Apple silicon is 19.5 MB.

## Building from source

You need Go 1.27.5 or later and git, and the requirements from [Install](#install). The first build downloads MyGo through the `tool` line in `go.mod`.

```bash
go tool mygo build
```

It worked when `build/darwin-<arch>/` holds `AgentDiff.app` and a `.dmg`, with `arm64` or `amd64` for `<arch>`. Start the app on the repository you are in:

```bash
open -n build/darwin-arm64/AgentDiff.app --args "$PWD"
```

On a Mac, this script builds the app and puts it into Applications in place of the installed one. macOS opens it without the Privacy & Security step, because an app built on your Mac is not marked as downloaded from the internet. Your settings and reviews stay. If AgentDiff is running, quit it and open it again to use the new build. To install into another folder, add its path to the command.

```bash
scripts/install-macos.sh
```

Any Mac, Windows or Linux machine builds the apps of the other systems. A Windows installer needs [NSIS](https://nsis.sourceforge.io) (`brew install makensis` on macOS). Without NSIS, the build only writes `AgentDiff.exe`. A macOS disk image can only be built on a Mac.

```bash
go tool mygo build -platform windows/amd64,linux/amd64,linux/arm64
```

To release a version, add a section for it to `CHANGELOG.md`, set `version` in `mygo.json`, commit, and push a tag with the same version, as `v0.4.0`. The Release workflow fails when the tag and `version` differ, or when `CHANGELOG.md` has no section for the version. Otherwise it creates a draft GitHub release with the changelog section as its notes. A macOS runner builds one app for Apple silicon and Intel. Ubuntu runners build the Windows app for x64 and the Linux app for x64 and ARM64. Each build uploads its files to the draft: `AgentDiff.dmg`, `AgentDiff-Setup-amd64.exe`, `agentdiff-linux-amd64.tar.gz`, `agentdiff-linux-arm64.tar.gz`, `agentdiff_amd64.deb`, `agentdiff_arm64.deb` and `install.sh`. When all builds are done, the workflow publishes the release.

During development, `go run . /path/to/repo` starts the app on a repository. Without an argument the app opens the current directory when that is a git repository, and shows a welcome window otherwise. The welcome window lists the recent projects, which you open with Up, Down and Return, as in the project list. The main window opens with the project, and closing the welcome window quits the app.

## Core concepts

An agent changes 40 files in ten minutes. A pull request lists them in path order, which scatters related changes across the list. You lose track of why each one exists. `agentdiff` asks the agent for a walkthrough first: the idea of the change in a few steps, each with the lines that show it. You go deeper only into the steps you doubt, and every level down is closer to the code. Then you read the files group by group and leave comments where you disagree.

The default overview prompt also asks for a checklist section with these questions:

1. What data changes: schemas, storage, formats?
2. What UI changes, and how do I see them?
3. What architecture and API changes?
4. Which changes are not beautiful?
5. Which assumptions and rules force the non-beautiful changes?

A question about a step or about the whole walkthrough opens a conversation in the side panel, and each answer is a short walkthrough. A note for the coding agent is a thread, anchored to a line range, a file or a step. A thread's comments go into the feedback. With Ask agent, the review agent also answers in the thread. Every walkthrough and every thread is a conversation of its own, so three independent questions do not end up in one long chat.

It fits when you:

- let an agent work on its own and review the result afterwards
- review commits one by one after the agent made a series of them
- want to send the agent one list of fixes instead of a dozen chat messages

## Reviewing a change

1. Pick a project and a branch in the toolbar. The project picker lists the repositories you opened before and adds a new one. Remove from List in the context menu of a project removes it from the list after you confirm (its saved reviews stay). The branch picker lists the local and remote branches, and opens the worktree of a branch that is checked out in another worktree. The button next to it opens Compare, which picks another base for the branch or a custom range. Then pick a scope in the top part of the sidebar: Uncommitted changes (only for the checked-out branch), All changes of the branch since its base, or one of its commits. The list has every commit of the branch or range. It reads them 50 at a time, and reads the next ones when you scroll near the end of the list. The count next to All changes is the number of all commits. Under the list, a line shows how many files the scope changes, and a click on it opens All files diff. The tabs below it choose what the sidebar lists: Walkthrough, Code or Comments. The tab stays when you open another scope. In the Code tab, the file or group page stays open too when the new scope has that file or group, and becomes All files diff when it does not. A project opens on its uncommitted changes. When there are none, it opens All changes, or the newest commit when the branch has no base, as main itself. Picking the checked-out branch does the same. A branch review belongs to the branch: it stays the same after a checkout, and it opens too when you pick the branch while another one is checked out. The app reads the checked-out branch again when its window gets focus and on Refresh. Uncommitted changes have one review per repository, because they stay in the working tree when you check out another branch.
2. On the Overview page of a commit, the commit message comes first: its subject, its body, the short hash, the author and the date. Click Explain changes with Claude Code (or Codex, or OpenCode). The walkthrough appears when the agent is done. The Walkthrough tab then lists its steps and sections, and the Code tab regroups the files. The Flat and Grouped switch above the files lists them by path instead, with each file's folder in small text under its name. Hide viewed files leaves the files you marked viewed out of the list, in both flat and grouped mode. A group leaves the list when all its files are viewed. The open file leaves the list too. Next and previous file follow the order the sidebar shows, so with viewed files hidden they only step through the files left to review. You can open another scope while the agent writes. The row of the scope in the sidebar shows a spinner while the overview runs. When the overview ends while another scope is open, the row shows a blue dot, or a red dot when the run failed, until you open that scope again. When a run you started ends while another app is in front, AgentDiff shows a notification, and a click on it opens the result. The Dock icon shows the number of results you have not seen yet. Stop cancels the run, and the overview you had before stays under a "Stopped" note. When the CLI is missing or fails, the overview shows its error output.
3. Read the steps. A click on a step or a section item in the Walkthrough tab scrolls the overview to it. The one you choose also lists its code and its deeper walkthroughs. The code opens in the diff and the list stays beside it. Down goes to the next row, so you can read a step, then its code, then the next step. On the page, click a snippet's `path:line` to see it in the diff. Go deeper on a step opens a deeper walkthrough on its own page. Ask about this step opens a conversation in the side panel, with the questions asked about that step before. Open as page shows a conversation full width. The breadcrumbs and the sidebar lead back up. After a click on a snippet or a link, Back in the toolbar (Cmd+[) returns to where you were, at the same scroll place, and Forward (Cmd+]) goes on again.
4. Open a group with Review group, or with its name in the Code tab, to read all its files one after the other, or open one file. The chevron next to a group's name shows and hides its files, as do Right and Left. Mark a file Viewed when you are done with it. Mark all as viewed on the group page marks every file of the group. All files diff, the first row of the Code tab, shows the diffs of every file of the scope on one page, in the order the sidebar lists them, with the group titles between them. On these pages, the chevron before a file's name folds its diff. A file folds when you mark it Viewed, and it unfolds when you take the mark off.
5. Comment: `+` in the gutter for one line, or click a line number and Shift+click another to select a range, then use `+` on a selected line or Comment on lines. Comment on file comments on the whole file. The thread opens on the right. Comment saves your note. Ask agent (Cmd+Enter) also sends it to the review agent. While the agent answers, Comment still works, and Ask agent is off until the answer ends or you press Stop.
6. Open the Comments tab, or Feedback in the toolbar. The tab lists the open comments, the questions and the resolved comments, and a click on a comment opens its code and its thread. The Feedback page shows the text for the agent. Copy feedback copies the Markdown. Save to file... saves it, by default into the repository's git directory, and copies a prompt such as `Read the code review feedback in /repo/.git/agentdiff-feedback.md and address each item.` Paste either one into your coding agent.

Feedback for two comments:

````markdown
# Code review feedback

Scope: the uncommitted changes in the working tree: ...

Lines are 1-based. (+) marks lines of the new version, (-) lines of the old version. Address each item, or explain why not.

## cache/cache.go:6 (+)
```
	return strings.ToLower(key)
```
Keep keys case-sensitive, callers rely on it.

## api/handler.go (file-level)
Return a typed error here.
````

To see what an agent did, click Agent log in the toolbar, Show Log in the ⋯ menu next to the title of the Overview page or of a deeper walkthrough, or Log in a thread. The ⋯ menu also has Regenerate, and Start over on the Overview page, Delete Overview Version on an earlier version of the overview, or Delete on a deeper walkthrough. Regenerate on a deeper walkthrough deletes the walkthroughs into its steps, after you confirm, because the new walkthrough has new steps. Stop shows next to it while the agent writes. Discuss on a step or a section, or in its context menu, starts a thread about it. Runs and their steps are collapsed until you click them. Each run lists its steps in order: Command (a shell command you can paste into a terminal), Prompt, Session started (model and permission mode), Tool call and Tool result, Assistant, Result with turns, time and tokens, and the exit status. Copy puts the readable log on the clipboard. Show file opens the raw log in Finder, File Explorer or the file manager.

Right-click a file, a group, a walkthrough, a commit, a thread or a recent project for its context menu. It shows the commands that apply to that item, as Mark File as Viewed, Show in Finder (Show in File Explorer on Windows), Copy Commit Hash or Delete Walkthrough.

Uncheck In feedback in a thread to leave it out, or mark it Resolved. The feedback page has the checkboxes Include agent replies and Include resolved threads.

## Keyboard

This section names the keys of macOS. On Windows and Linux, Ctrl replaces Cmd, Alt replaces Option, and Enter replaces Return. The menus and tooltips there show the keys as Ctrl+Shift+P.

| Keys | What it does |
| --- | --- |
| Cmd+[ and Cmd+], or the mouse's back and forward buttons | Back and forward through the pages you opened |
| Escape | Closes the side panel on top: a thread or question, then the agent log. With no panel open, it goes back a page. In a text field on the page, the first press only leaves the field |
| Cmd+1, Cmd+2, Cmd+3 | The Walkthrough, Code and Comments tabs of the sidebar |
| Option+Cmd+Down, Option+Cmd+Up | Next and previous file, in review order |
| Cmd+Shift+C, Cmd+Shift+F | Move the keyboard focus to the list of changes or to the list of files. In the list of files it stays on the open file or group, or opens the first file |
| Cmd+0 | Moves the keyboard focus to the page: the arrows then scroll it, or move in the diff of a file |
| Cmd+L | Agent log |
| Cmd+R | Read the changes again |
| Cmd+Shift+P | Command palette: type part of a command's name and press Return to run it |
| Cmd+P | Opens the project list |
| Cmd+B | Opens the branch list |
| Cmd+Shift+B | Compare |
| Cmd+, | Settings |
| Cmd+Enter | Sends the question or comment you are typing |
| Down, Enter or Space on the project or branch button | Opens its list |
| Up, Down, Page Up, Page Down in a list | Move the highlight. Typing in the branch list filters it |
| Enter in a list | Opens the highlighted project or branch |
| Cmd+Enter in the branch list | Opens the worktree of the highlighted branch, when another worktree has it checked out |
| Cmd+Backspace or Delete in the project list | Removes the highlighted project from the list, after you confirm |

These are the default shortcuts. The menu bar lists them under AgentDiff, File, View and Go. On Windows and Linux, Settings is in the File menu. On Linux, Alt or F10 shows the menu bar. A button, switch or sidebar item that runs a command with a shortcut shows the shortcut in its tooltip, and the context menus show it next to the command. Help > Keyboard Shortcuts (Cmd+/) shows them all in a dialog, with the shortcuts you gave commands outside the menu bar.

The command palette lists the commands that apply where you are: the menu bar's commands, and the actions of the open page and side panel, as Mark File as Viewed on a file page or Resolve Thread while a thread is open. While the field is empty, the 5 commands you ran last from it come first. The buttons of the window, the menu bar and the palette run the same commands.

## Configuration

Settings opens in its own window, from AgentDiff > Settings or with Cmd+Comma. It has four tabs: Appearance, Agent, Prompts and Shortcuts. Every change is saved as you make it. Cmd+W closes the window.

Shortcuts lists every command with its shortcut. Click a shortcut and press the new keys, which must include Command or Control (Ctrl on Windows and Linux). Escape cancels. When another command has those keys, they move to the command you record, and the tab says which command lost them. The standard shortcuts of the system, as Copy and Quit, and Cmd+Return and Cmd+Backspace stay as they are. A command outside the menu bar runs by its shortcut where it applies, also while you type in a field. A field keeps the keys it edits with: Command with A, C, X, V, Z or Y, with or without Shift, and Control with the letters that move the caret, as A, E and K. Reset gives one command its default back, and Reset all shortcuts gives all of them theirs. `config.json` keeps only the shortcuts you changed, so new defaults still reach you.

| Field | Default | Purpose |
| --- | --- | --- |
| Agent | Claude Code | Which CLI writes the explanation and answers threads |
| Model | CLI default | Passed as `--model` (Claude) or `-m` (Codex, OpenCode). OpenCode takes `provider/model` |
| Effort | CLI default | Passed as `--effort` (Claude), `-c model_reasoning_effort=` (Codex) or `--variant` (OpenCode) |
| Model for automatic runs | same as Model | Used by the overview and the deeper walkthroughs written ahead |
| Effort for automatic runs | `low` | Used by the overview and the deeper walkthroughs written ahead |
| Command | the CLI found on the login shell's `PATH` | The name or full path of the CLI, `~/` allowed, or a launcher command that ends with it, as `dev claude` |
| Extra arguments | none | Added to the CLI call, split at spaces |
| Load my own instructions, skills, hooks and MCP servers | off | Lets the CLI load your own setup, as in a run you start yourself |

Each agent keeps its own values of every field below Agent except Write ahead, so a switch to another agent and back keeps the model and options of each one.

Automatic runs are the runs the app starts by itself: the overview and the deeper walkthroughs it writes ahead. Your questions, follow-ups, threads and a click on Go deeper use Model and Effort. Each run in the agent log shows the effort it ran at.

While Load my own instructions, skills, hooks and MCP servers is off, a run gets only the prompts of the app. Claude Code runs with `--safe-mode`, so it leaves out your `CLAUDE.md` files, skills, plugins, hooks and MCP servers, and keeps your login and permission rules. Your Claude Code version must have this option. Codex runs with `--ignore-user-config`, with its hooks, plugins and apps features turned off, and with `project_doc_max_bytes=0`. So it leaves out your `config.toml`, hooks, plugins, apps and the `AGENTS.md` files of the repository. A model that only `config.toml` sets does not apply, so set it in Model. Codex has no option to leave out `~/.codex/AGENTS.md` or your skills, so those still reach a Codex run. OpenCode gets an empty directory as its global config, and the config of the repository is turned off. A run then has none of your `opencode.json` files, plugins, MCP servers, skills and `AGENTS.md` files, and none of the Claude Code files and skills of other agents that OpenCode reads otherwise. A provider that only your `opencode.json` sets up is missing then. A key from `opencode auth login` or from an environment variable still works. With the setting on, your hooks run on each run of the agent, outside the read-only rules of the app.

Overviews written before the walkthrough still show as they were. Regenerate turns one into a walkthrough. The overview, each walkthrough and each thread keep one session for each agent. After you switch agents, the next question goes on in the earlier session of the new agent. That session does not hold what the other agent answered in between. When the new agent has no session yet, the question starts a new one, with the thread's anchor and its earlier messages. Regenerate on a deeper walkthrough drops its sessions of every agent, because they hold the conversation about the old walkthrough.

Appearance sets the theme: System follows the light or dark appearance of the system, and Light or Dark keeps the app in one of them.

Code theme colors code in diffs and in answers. You can choose GitHub, the default, or a popular VS Code theme: VS Code, One, Catppuccin, Solarized, Gruvbox, Rosé Pine, Night Owl, Ayu, Vitesse, Dracula, Monokai, Nord or Tokyo Night. A theme with light and dark colors follows the theme of the app and changes only the colors of the code. Dracula, Monokai, Nord and Tokyo Night have only dark colors, so they also paint the background of the code in their own color. The colors come from the VS Code themes, and the app has fewer kinds of tokens than VS Code, so the code can look a little different from VS Code.

The app saves everything under `~/Library/Application Support/AgentDiff/` on macOS, `%APPDATA%\AgentDiff\` on Windows and `~/.config/AgentDiff/` on Linux (`$XDG_CONFIG_HOME`).

| File | Holds |
| --- | --- |
| `config.json` | global settings, the prompts you changed, recent repositories, split or unified diff, the width of the left side of a split diff, ignored whitespace, flat or grouped file list, hidden viewed files, the commands you ran last from the command palette, the shortcuts you changed, the theme and the code theme |
| `reviews/<repo hash>/<scope>.json` | explanation, groups, threads, and viewed files of one scope. The hash is of the repository path, so a moved repository starts with empty reviews |
| `reviews/<repo hash>/<scope>.runs/<run>.jsonl` | the raw log of one agent run: the run's details on the first line, then one line per command, prompt, output line, stderr line and exit. `<run>.usage.json` next to it holds the tokens the run spent. Each review keeps its last 50 runs. The logs hold the file contents the agent read |

An overview remembers which changes it was written for, as a `git patch-id` of the diff. Line numbers and whitespace do not count in it, so the same changes have the same ID as uncommitted changes, as a commit, after an amend or after a rebase. When a scope opens without a review, it takes over a saved review written for the same changes. A review of uncommitted changes moves, so after you commit them the review is on the commit. A review of a commit or a branch is copied. A file is viewed in the review it takes over when you marked it viewed in either review. While an agent writes into the review of the scope or into the saved review, the scope keeps its review, and the next load after the run takes it over. An overview also keeps an ID for the changes of each file. When the changes of a scope differ from the ones its overview was written for, the overview and the deeper walkthroughs show a warning, because their code snippets can show the wrong lines. The warning counts the files that changed since, the ones that are no longer in the changes and the new ones. An overview written before file IDs compares the changed files with its groups instead. When none of the files of the uncommitted changes' overview is changed any more, as after a commit, a stash or a switch to other work, the review goes to an archive and the scope starts empty. The overview of the uncommitted changes lists the archived reviews under Earlier reviews, also while the current changes have a review of their own. A click opens an earlier review on its own page, read-only: its walkthroughs with the deeper ones and the answers to questions, their sections, its groups and its comments. The page has Delete, Restore while the current changes have no review (a restored review stays, also after a relaunch, even when none of its files is changed), and Open commit when a commit now holds the changes of the review. While an agent still writes into the earlier review, Restore says so and changes nothing. When a commit holds them together with other changes, the patch IDs differ, so the page names a recent commit that changes all the files of the review and offers to move the review there, while that commit has no review of its own. An archived review comes back by itself when the same changes return to the working tree, as after `git stash pop`. The archive keeps the 20 latest reviews of a repository. While a review is written for the current changes, the app saves the lines of each code snippet into it, so the page of an archived review shows the code as it was. A review saved by an earlier version of the app shows only the file and the line numbers of its snippets. Start over deletes the review of the current scope and its run logs, after you confirm. Until you quit the app, that scope takes no saved review over.

### Prompts

The Prompts tab holds the five prompts that the app sends to the agent:

| Prompt | File | Sent | Required blocks | Optional blocks |
| --- | --- | --- | --- | --- |
| System | `system.md` | as the system prompt of every run | none | none |
| Overview | `overview.md` | for the overview | `{{format}}`, `{{files}}` | `{{scope}}`, `{{diffstat}}` |
| Deeper walkthrough | `deeper.md` | for Go deeper, and for a question about a step or a page | `{{format}}`, `{{step}}` | `{{question}}`, `{{context}}` |
| Follow-up question | `followup.md` | for a follow-up question in the conversation of a question | `{{format}}`, `{{question}}` | `{{context}}` |
| Thread | `thread.md` | for the first message of a thread in a new or forked agent session | `{{question}}` | `{{anchor}}`, `{{history}}`, `{{context}}` |

A block is a part of a prompt that the app writes. `{{format}}` asks the agent for one JSON block with a summary, the steps with their code references, and the sections. In the overview it also asks for the file groups. The app reads this JSON, so a prompt cannot leave `{{format}}` out. `{{context}}` gives the changes and the earlier walkthroughs or messages to an agent session that starts without them. It is empty when the session already knows them. `{{step}}` is empty for a question about a page as a whole. In the tab, each block can show the exact text that the app puts in its place, with the values of the review on screen.

A section is a part of the answer next to the steps, as the checklist of the default overview prompt. To get a section, ask for it by name. This overview prompt asks for a list of risks in place of the checklist:

```
Review {{scope}}.

Write 3 to 5 steps in reading order. Then add a section "Risks" with one item for each change that can break existing users, with one reference each.

Group the changed files by layer: storage, then API, then UI, then tests.

{{format}}

The changed files are:
{{files}}
```

The app shows the sections after the steps, and each item has a Discuss button. Go deeper only works on steps.

The tab saves a prompt while it has every required block and only the blocks of its table row. Otherwise the tab shows the problem and keeps the last saved text. An empty prompt sends the default one, and Reset puts the default text back. Copy default copies the default text, as a start for a prompt file of a repository.

A repository can give its own prompts in `.agentdiff/prompts/`, with the file names from the table. The app reads them from the working tree at the start of each run, so an edit counts from the next run. Commit the prompt files, because an uncommitted file is one of the changes in the review of uncommitted changes. For each prompt, the app takes the file of the repository, then the text in Settings, then the default. It skips a file that is missing or empty. It also skips a file with a problem, and the overview page names the file and the problem. The overview page also names the prompt files of the repository that the runs use, and it reads them again when a file in `.agentdiff/prompts/` changes. Under the overview, the line with the agent and the time says which prompt the overview was written with: the file of the repository, the prompt from the settings or the default prompt. To compare prompts, regenerate the overview with the file, then delete the file and regenerate again. The second version uses the prompt from the settings, or the default prompt when the settings have none. The version switcher shows both versions. A prompt does not change what the agent may do: the CLI flags under Read-only agents keep it read-only.

## Commands

| Command | What it does |
| --- | --- |
| `go tool mygo dev` | Builds a development app and restarts it on every change. It opens the `agentdiff` repository itself |
| `go tool mygo build` | Builds `AgentDiff.app` and a `.dmg` into `build/darwin-arm64/` |
| `scripts/install-macos.sh` | Builds the app from this checkout and installs it into `/Applications` |
| `go tool mygo build -platform windows/amd64,linux/amd64,linux/arm64` | Builds the Windows app and installer into `build/windows-amd64/`, and the Linux app, archive, `install.sh` and `.deb` into `build/linux-amd64/` and `build/linux-arm64/` |
| `go build -tags e2e -o /tmp/agentdiff .`, then `MYGO_AUTOMATION=/tmp/agentdiff.sock /tmp/agentdiff` | Starts an app that `go tool mygo-automation` can click, type in and take screenshots of. `go tool mygo-automation skills` prints its guide |
| `go test ./...` | Runs all tests, with no network and no agent calls |
| `AGENTDIFF_SNAPSHOTS=/tmp/snaps go test ./internal/app` | Also writes PNG screenshots of the main screens, rendered without a window, into an existing directory |
| `AGENTDIFF_E2E=claude go test -run TestEndToEnd -v ./internal/app` | Asks a real agent (`claude`, `codex` or `opencode`) to explain this repository's last commit, then asks a question in a forked session. It uses your subscription or API key. `AGENTDIFF_E2E_MODEL` sets the model |

## Project layout

```
main.go                   picks the repository to open and starts the app
internal/app              window, app state, agent runs and streaming
internal/app/view*.go     one file per screen: overview, files, thread panel, feedback, settings
internal/gitx             git CLI wrapper: scopes, changed files, file contents, commits
internal/agent            claude, codex and opencode CLI runner: arguments, stream parsing, login-shell PATH
internal/proc             child processes: stops them with their children, and hides their console windows on Windows
internal/review           review model, prompt templates and parsing, feedback export
internal/store            JSON files for settings and reviews
```

Only the packages under `internal/` talk to git and the CLIs. Views never block: git and agent work runs on goroutines and reaches the view through `Window.Update`.

## FAQ

**Why a native app and not a page in the browser?**
MyGo's native UI ships a diff viewer with gutter buttons and room for comments under lines. Its Markdown view is built for streamed replies. The app starts at once and does not need a server.

**Why does the agent explain the changes instead of the app reading the diff itself?**
The agent can read the files around the change, the commit messages and the tests. It also sees the reasons behind a change that a diff does not show, which is what the questions about non-pretty changes ask for.

**Can the review agent change my code?**
Codex cannot: it runs in its `read-only` sandbox. Claude refuses every Bash call that matches neither the app's allow list nor an allow rule in your own Claude settings. So Claude can only write when your settings allow a write command. OpenCode refuses every tool except reading files and the allowed read commands, and on macOS its sandbox stops any change to the files of the repository. Windows and Linux have no such sandbox, and on macOS the sandbox does not reach into a container (see [Run the agent in a container](#run-the-agent-in-a-container)). There, a shell redirect at the end of a pipeline gets past the rules of OpenCode. Your coding agent applies the feedback, in its own session.

**When should I not use it?**
For a two-line change: `git diff` is faster. `agentdiff` does not post to GitHub either. Review pull requests of other people in GitHub.

**What does it not do yet?**
Comments stay on the line numbers they were written on, so after the agent edits a file they can point at other code. The quoted code in the feedback shows what was meant. The app watches the working tree and the git directory, so it shows the changes of the agent by itself. Refresh (Cmd+R) in the menu bar and the command palette reads the changes again. The app is not single-instance: each `open -n` starts another copy with its own window.

## License

MIT
