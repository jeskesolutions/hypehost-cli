package cli

import (
	"bytes"
	"encoding/json"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/goccy/go-yaml"
	"github.com/pelletier/go-toml/v2"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

func TestCommandBanner(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("HOME", dir)
	t.Setenv("XDG_CONFIG_HOME", dir)
	t.Setenv("APPDATA", dir)
	t.Setenv("HYPEHOST_LANG", "en")
	t.Setenv("HYPEHOST_API_TOKEN", "")
	messages, err := i18n.Current("")

	if err != nil {
		t.Fatal(err)
	}

	run := func(t *testing.T, args []string) string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		cmd := newRootCommand(messages)
		cmd.SetArgs(args)
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)

		if err := cmd.ExecuteContext(t.Context()); err != nil {
			t.Fatal(err)
		}

		if stderr.Len() != 0 {
			t.Fatalf("unexpected stderr: %q", stderr.String())
		}

		return stdout.String()
	}

	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "root", args: []string{}, want: messages.Commands},
		{name: "config", args: []string{"config"}, want: messages.ConfigTitle},
		{name: "config set", args: []string{"config", "set"}, want: messages.ConfigSaved},
		{name: "help flag", args: []string{"me", "--help"}, want: messages.ProfileHelp},
		{name: "update help", args: []string{"update", "--help"}, want: messages.UpdateHelp},
		{name: "help command", args: []string{"help", "me"}, want: messages.ProfileHelp},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			output := run(t, test.args)

			if !strings.HasPrefix(output, logo+"\n") || strings.Count(output, logo) != 1 {
				t.Errorf("expected one banner at the start, got %q", output)
			}

			if !strings.Contains(output, test.want) {
				t.Errorf("expected %q in output, got %q", test.want, output)
			}
		})
	}

	t.Run("saved structured format", func(t *testing.T) {
		output := run(t, []string{"config", "set", "--return-type", "json"})
		var summary configSummary

		if err := json.Unmarshal([]byte(output), &summary); err != nil {
			t.Fatalf("expected only JSON on stdout: %v", err)
		}

		if summary.ReturnType != "json" {
			t.Errorf("unexpected output: %q", output)
		}

		if output := run(t, []string{}); output != run(t, []string{"--help"}) {
			t.Errorf("expected the root to show the same output as --help, got %q", output)
		}
	})

	for _, test := range []struct {
		format string
		decode func([]byte, any) error
	}{
		{format: "json", decode: json.Unmarshal},
		{format: "yaml", decode: yaml.Unmarshal},
		{format: "toml", decode: toml.Unmarshal},
	} {
		t.Run(test.format, func(t *testing.T) {
			banner, _, _ := strings.Cut(logo, "\n")
			output := run(t, []string{"--return", test.format})
			var root struct {
				Commands []string `json:"commands" yaml:"commands" toml:"commands"`
			}

			if err := test.decode([]byte(output), &root); err != nil || !slices.Contains(root.Commands, "me") || strings.Contains(output, banner) {
				t.Fatalf("expected a %s command list without the banner, got %q (%v)", test.format, output, err)
			}

			output = run(t, []string{"config", "--return", test.format})
			var summary configSummary

			if err := test.decode([]byte(output), &summary); err != nil || summary.Path == "" || strings.Contains(output, banner) {
				t.Fatalf("expected a %s config document without the banner, got %q (%v)", test.format, output, err)
			}

			for _, args := range [][]string{{"me", "--help"}, {"help", "me"}} {
				output := run(t, append(args, "--return", test.format))

				if strings.Contains(output, banner) || !strings.Contains(output, messages.ProfileHelp) {
					t.Errorf("expected help without the banner for %q, got %q", args, output)
				}
			}
		})
	}
}

func TestMenuBannerUsesCommandFormat(t *testing.T) {
	messages := testAPIEnvironment(t)
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	banner, _, _ := strings.Cut(logo, "\n")

	for _, test := range []struct {
		name       string
		saved      string
		flag       string
		value      string
		command    []string
		showBanner bool
	}{
		{name: "explicit json", saved: "text", flag: "--return", value: "json", command: []string{"config"}},
		{name: "saved yaml", saved: "yaml", command: []string{"config"}},
		{name: "new toml preference", saved: "text", flag: "--return-type", value: "toml", command: []string{"config", "set"}},
		{name: "text override", saved: "json", flag: "--return", value: "text", command: []string{"config"}, showBanner: true},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := config.Update(t.Context(), path, func(settings *config.Settings) error {
				settings.ReturnType = test.saved

				return nil
			}); err != nil {
				t.Fatal(err)
			}

			root := newRootCommand(messages)
			root.SetContext(t.Context())
			menu := newCommandMenu(root, messages, path)
			t.Cleanup(menu.stop)
			cmd, _, err := root.Find(test.command)

			if err != nil {
				t.Fatal(err)
			}

			menu.form = newCommandForm(cmd)

			for i, field := range menu.form.fields {
				if field.label == test.flag {
					menu.form.focus(i)
					menu.form.insert(test.value)
				}
			}

			menu.form.focus(len(menu.form.fields))
			menu.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

			if !test.showBanner && strings.Contains(menu.View().Content, banner) {
				t.Fatal("the structured command showed a banner while starting")
			}

			finishMenuRun(t, menu)
			view := menu.View().Content

			if menu.result.err != nil || strings.Contains(view, banner) != test.showBanner {
				t.Fatalf("banner should be visible = %v, got %q (%v)", test.showBanner, view, menu.result.err)
			}
		})
	}
}
