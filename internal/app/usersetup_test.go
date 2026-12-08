package app

import (
	"slices"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"

	"github.com/psd-coder/agentdiff/internal/agent"
	"github.com/psd-coder/agentdiff/internal/store"
)

func TestUserSetupCheckbox(t *testing.T) {
	app := newTestApp(t)
	app.openSettings()
	app.settings.tab.Set(agentTab)
	tt := ui.NewTester(app.settingsView, settingsWidth, settingsMaxHeight)
	if app.cfg.Get().Agent().UserSetup {
		t.Fatal("a new config loads the user's own setup")
	}
	if !tt.HasText("Claude Code runs in safe mode: without your CLAUDE.md files, skills, plugins, hooks and MCP servers. The Prompts tab holds the instructions it gets.") {
		t.Errorf("the tab does not say what Claude runs leave out: %q", tt.Texts())
	}

	if err := tt.Click("Codex"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	snapshot(t, tt, "settings-user-setup")
	if !tt.HasText("Codex runs without your config.toml, hooks, plugins, apps and the AGENTS.md files of the repository, so a model set in config.toml does not apply. Codex still reads ~/.codex/AGENTS.md and your skills, because the CLI has no option to leave them out. The Prompts tab holds the instructions it gets.") {
		t.Errorf("the tab does not say what Codex runs leave out: %q", tt.Texts())
	}

	if err := tt.Click("Load my own instructions, skills, hooks and MCP servers"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	if !app.store.LoadConfig().Agent().UserSetup {
		t.Error("the check box was not saved")
	}
	if !tt.HasText("The agent gets your own setup, as in a run you start yourself. Your hooks run outside the read-only rules of the app.") {
		t.Errorf("the tab does not warn about the user's hooks: %q", tt.Texts())
	}
}

func TestModelFieldShowsHowOpenCodeNamesModels(t *testing.T) {
	app := newTestApp(t)
	app.openSettings()
	app.settings.tab.Set(agentTab)
	tt := ui.NewTester(app.settingsView, settingsWidth, settingsMaxHeight)
	const help = "OpenCode takes the provider and the model."
	if tt.HasText(help) {
		t.Errorf("Claude Code shows the model format of OpenCode: %q", tt.Texts())
	}

	if err := tt.Click("OpenCode"); err != nil {
		t.Fatal(err)
	}
	tt.Frame()
	snapshot(t, tt, "settings-opencode")
	if !tt.HasText(help) {
		t.Errorf("OpenCode does not show its model format: %q", tt.Texts())
	}
}

func TestEachAgentKeepsItsModel(t *testing.T) {
	app := newTestApp(t)
	app.openSettings()
	app.settings.tab.Set(agentTab)
	tt := ui.NewTester(app.settingsView, settingsWidth, settingsMaxHeight)
	typeModel := func(model string) {
		t.Helper()
		if err := tt.Click("Model"); err != nil {
			t.Fatal(err)
		}
		tt.Type(model)
		tt.Frame()
	}
	choose := func(name string) {
		t.Helper()
		if err := tt.Click(name); err != nil {
			t.Fatal(err)
		}
		tt.Frame()
		tt.Frame()
	}
	typeModel("opus")
	choose("OpenCode")
	if got := fieldValue(tt, "Model"); got != "" {
		t.Errorf("OpenCode shows the model %q", got)
	}
	typeModel("opencode/glm")
	choose("Claude Code")
	if got := fieldValue(tt, "Model"); got != "opus" {
		t.Errorf("Claude Code shows the model %q, want opus", got)
	}

	got := app.store.LoadConfig()
	if got.Provider != agent.Claude || got.Agent().Model != "opus" || got.AgentOf(agent.OpenCode).Model != "opencode/glm" {
		t.Errorf("saved %+v", got)
	}
}

func TestAgentLabelOpensAgentSettings(t *testing.T) {
	app := newTestApp(t)
	app.cfg.Update(func(cfg *store.Config) { cfg.SetAgent(agent.Config{Provider: agent.OpenCode, Model: "opencode/glm"}) })
	tt := ui.NewTester(app.view, 1300, 800)
	if err := tt.Click("OpenCode · opencode/glm | default"); err != nil {
		t.Fatalf("%v: %q", err, tt.Texts())
	}
	tt.Frame()
	if app.settings == nil || app.settings.tab.Peek() != agentTab {
		t.Errorf("settings = %+v, want the Agent tab", app.settings)
	}
}

func TestAgentLabel(t *testing.T) {
	cases := []struct {
		name  string
		cfg   agent.Config
		label string
		tip   string
	}{
		{
			"nothing set", agent.Config{Provider: agent.Claude},
			"Claude Code · default | default", "Agent settings",
		},
		{
			"automatic runs differ", agent.Config{Provider: agent.OpenCode, Model: "opencode/glm", Effort: "high", AutoEffort: "low"},
			"OpenCode · opencode/glm | high", "Automatic runs use model: opencode/glm, effort: low\nAgent settings",
		},
		{
			"automatic model only", agent.Config{Provider: agent.Codex, AutoModel: "gpt-5-mini"},
			"Codex · default | default", "Automatic runs use model: gpt-5-mini, effort: default\nAgent settings",
		},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if label, tip := agentLabel(c.cfg); label != c.label || tip != c.tip {
				t.Errorf("agentLabel = %q, %q, want %q, %q", label, tip, c.label, c.tip)
			}
		})
	}
}

func TestCommandHelpWarnsWhenTheSandboxDoesNotReach(t *testing.T) {
	const (
		container = "The macOS sandbox does not reach into the container"
		noSandbox = "OpenCode runs without a sandbox on this system"
	)
	tests := []struct {
		name     string
		goos     string
		provider agent.Provider
		command  []string
		want     string
	}{
		{"OpenCode on a Mac", "darwin", agent.OpenCode, []string{"/opt/bin/opencode"}, ""},
		{"OpenCode in a container on a Mac", "darwin", agent.OpenCode, []string{"dev", "opencode"}, container},
		{"Claude Code in a container on a Mac", "darwin", agent.Claude, []string{"dev", "claude"}, ""},
		{"OpenCode on Linux", "linux", agent.OpenCode, nil, noSandbox},
		{"OpenCode in a container on Windows", "windows", agent.OpenCode, []string{"dev", "opencode"}, noSandbox},
		{"Codex on Windows", "windows", agent.Codex, nil, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			help := commandHelp(platformOf(tt.goos), tt.provider, tt.command)
			for _, warning := range []string{container, noSandbox} {
				if got, want := strings.Contains(help, warning), warning == tt.want; got != want {
					t.Errorf("help contains %q = %v, want %v", warning, got, want)
				}
			}
		})
	}
}

func TestCommandFieldKeepsQuotedWords(t *testing.T) {
	app := newTestApp(t)
	app.openSettings()
	app.settings.tab.Set(agentTab)
	tt := ui.NewTester(app.settingsView, settingsWidth, settingsMaxHeight)
	if err := tt.Click("Command"); err != nil {
		t.Fatal(err)
	}
	tt.Type(`docker exec -i "my box" claude`)
	tt.Frame()
	want := []string{"docker", "exec", "-i", "my box", "claude"}
	if got := app.store.LoadConfig().Agent().Command; !slices.Equal(got, want) {
		t.Errorf("command = %q, want %q", got, want)
	}
	app.closeSettings()
	app.openSettings()
	app.settings.tab.Set(agentTab)
	tt = ui.NewTester(app.settingsView, settingsWidth, settingsMaxHeight)
	if got := fieldValue(tt, "Command"); got != `docker exec -i 'my box' claude` {
		t.Errorf("settings opened again with %q", got)
	}
}
