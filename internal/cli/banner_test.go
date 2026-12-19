package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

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

		output = run(t, []string{"--return", "json"})
		var result map[string]string

		if err := json.Unmarshal([]byte(output), &result); err != nil || len(result) != 1 || result["banner"] != logo {
			t.Errorf("expected the root banner as JSON, got %q (%v)", output, err)
		}
	})
}
