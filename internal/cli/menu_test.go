package cli

import (
	"bytes"
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

func TestCommandMenuNavigation(t *testing.T) {
	testAPIEnvironment(t)
	messages, err := i18n.Load("pt-BR")

	if err != nil {
		t.Fatal(err)
	}

	root := newRootCommand(messages)
	menu := newCommandMenu(root, messages)
	press := func(code rune) { menu.Update(tea.KeyPressMsg{Code: code}) }
	choose := func(name string) {
		t.Helper()
		level := &menu.levels[len(menu.levels)-1]

		for range level.choices {
			if level.choices[level.selected].command.Name() == name {
				press(tea.KeyEnter)

				return
			}

			press(tea.KeyDown)
		}

		t.Fatalf("no %q choice under %q", name, level.command.CommandPath())
	}

	choose("config")
	view := menu.View()

	if !strings.Contains(view.Content, "executar config") || !strings.Contains(view.Content, "set") {
		t.Fatalf("config must offer its own action and its subcommand, got %q", view.Content)
	}

	press(tea.KeyEsc)

	if level := menu.levels[0]; len(menu.levels) != 1 || level.choices[level.selected].command.Name() != "config" {
		t.Fatalf("escape did not return to the previously selected group")
	}

	choose("cloud")
	choose("backups")
	choose("restore")

	if menu.form == nil || len(menu.args) != 0 {
		t.Fatal("selecting a leaf must open its form without executing")
	}

	menu.Update(tea.PasteMsg{Content: "a1b2c3d4"})
	press(tea.KeyEnter)
	menu.Update(tea.PasteMsg{Content: "a8cc40c7-95c9-4a48-a644-2417be79ceee"})
	press(tea.KeyEnter)
	press(tea.KeySpace)
	press(tea.KeyUp)
	press(tea.KeyDown)

	for range menu.form.fields[menu.form.selected:] {
		press(tea.KeyEnter)
	}

	press(tea.KeyEnter)
	want := []string{"cloud", "backups", "restore", "--confirm=true", "--", "a1b2c3d4", "a8cc40c7-95c9-4a48-a644-2417be79ceee"}

	if !menu.done || !slices.Equal(menu.args, want) {
		t.Fatalf("selected arguments = %q, want %q", menu.args, want)
	}

	var requests []string
	http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
		requests = append(requests, req.Method+" "+req.URL.Path)

		if req.URL.Path == testProfilePath {
			return testProfileResponse(), nil
		}

		if req.Body == nil {
			t.Fatal("expected a confirmation body")
		}

		defer func() { _ = req.Body.Close() }()
		body, err := io.ReadAll(req.Body)

		if err != nil || !sameJSON(string(body), `{"confirmed":true}`) {
			t.Fatalf("expected the selected confirmation in the request, got %q (%v)", body, err)
		}

		return &http.Response{StatusCode: http.StatusAccepted, Body: io.NopCloser(strings.NewReader(`{"status":"queued"}`))}, nil
	})
	var stdout bytes.Buffer
	root.SetOut(&stdout)
	root.SetArgs(menu.args)

	if err := root.ExecuteContext(t.Context()); err != nil {
		t.Fatal(err)
	}

	wantRequests := []string{
		"GET " + testProfilePath,
		"POST /api/client/v1/services/cloud/a1b2c3d4/backups/a8cc40c7-95c9-4a48-a644-2417be79ceee/restore",
	}

	if !slices.Equal(requests, wantRequests) {
		t.Errorf("selected command made requests %q, want %q", requests, wantRequests)
	}
}

func TestCommandFormArguments(t *testing.T) {
	messages, err := i18n.Load("en")

	if err != nil {
		t.Fatal(err)
	}

	root := newRootCommand(messages)
	command, _, err := root.Find([]string{"cloud", "firewall", "create"})

	if err != nil {
		t.Fatal(err)
	}

	form := newCommandForm(command)

	if args := form.arguments(); args != nil || form.missing != "<service>" {
		t.Fatalf("expected the form to wait for the service ID, got %q", args)
	}

	for index, field := range form.fields {
		form.focus(index)

		switch field.label {
		case "<service>":
			form.insert("-a1b2c3d")
		case "--body-file":
			form.insert(`C:\custom rules\rules.json`)
		case "--return":
			form.insert("json")
		}
	}

	want := []string{"cloud", "firewall", "create", `--body-file=C:\custom rules\rules.json`, "--return=json", "--", "-a1b2c3d"}

	if args := form.arguments(); !slices.Equal(args, want) {
		t.Errorf("selected arguments = %q, want %q", args, want)
	}
}

func TestMenuUnlockMatchesCurrentSettings(t *testing.T) {
	messages := testAPIEnvironment(t)
	t.Setenv("HYPEHOST_API_URL", "")
	t.Setenv(passphraseEnv, "")
	const apiURL = "https://example.invalid/api/client"
	const encrypted = "fixture-encrypted-token"
	const token = "fixture-unlocked-token"

	cmd := newRootCommand(messages)
	cmd.SetIn(strings.NewReader(""))
	cmd.SetContext(context.WithValue(t.Context(), unlockedTokenKey{}, unlockedToken{value: token, encrypted: encrypted, apiURL: apiURL}))
	settings := config.Settings{URL: apiURL, EncryptedToken: encrypted}

	if value, err := savedAPIToken(cmd, settings, messages); err != nil || value != token {
		t.Fatalf("expected the saved token to stay unlocked for the selected action, got %v", err)
	}

	for _, updated := range []config.Settings{
		{URL: "https://other.example.invalid/api/client", EncryptedToken: encrypted},
		{URL: apiURL, EncryptedToken: "fixture-replacement"},
	} {
		if _, err := savedAPIToken(cmd, updated, messages); !errors.Is(err, hypeerrors.ErrInputRequired) {
			t.Errorf("expected a fresh unlock after the settings changed, got %v", err)
		}
	}
}
