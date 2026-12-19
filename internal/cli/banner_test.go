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

	cases := []struct {
		name string
		args []string
		want string
	}{
		{name: "root", args: []string{}},
		{name: "config", args: []string{"config"}, want: messages.ConfigTitle},
		{name: "config set", args: []string{"config", "set"}, want: messages.ConfigSaved},
		{name: "help flag", args: []string{"me", "--help"}, want: messages.ProfileHelp},
		{name: "update help", args: []string{"update", "--help"}, want: messages.UpdateHelp},
		{name: "help command", args: []string{"help", "me"}, want: messages.ProfileHelp},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			var stdout, stderr bytes.Buffer
			cmd := newRootCommand(messages)
			cmd.SetArgs(test.args)
			cmd.SetOut(&stdout)
			cmd.SetErr(&stderr)

			if err := cmd.ExecuteContext(t.Context()); err != nil {
				t.Fatal(err)
			}

			output := stdout.String()

			if !strings.HasPrefix(output, logo+"\n") || strings.Count(output, logo) != 1 {
				t.Errorf("expected one banner at the start, got %q", output)
			}

			if !strings.Contains(output, test.want) || stderr.Len() != 0 {
				t.Errorf("unexpected output: stdout = %q, stderr = %q", output, stderr.String())
			}
		})
	}

	t.Run("saved structured format", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		cmd := newRootCommand(messages)
		cmd.SetArgs([]string{"config", "set", "--return-type", "json"})
		cmd.SetOut(&stdout)
		cmd.SetErr(&stderr)

		if err := cmd.ExecuteContext(t.Context()); err != nil {
			t.Fatal(err)
		}

		var summary configSummary

		if err := json.Unmarshal(stdout.Bytes(), &summary); err != nil {
			t.Fatalf("expected only JSON on stdout: %v", err)
		}

		if summary.ReturnType != "json" || stderr.Len() != 0 {
			t.Errorf("unexpected output: stdout = %q, stderr = %q", stdout.String(), stderr.String())
		}
	})
}
