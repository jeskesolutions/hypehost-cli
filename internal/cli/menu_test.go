package cli

import (
	"context"
	"errors"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

func TestCommandMenuNavigation(t *testing.T) {
	testAPIEnvironment(t)
	messages, err := i18n.Load("pt-BR")

	if err != nil {
		t.Fatal(err)
	}

	root := newRootCommand(messages)
	root.SetContext(t.Context())
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	menu := newCommandMenu(root, messages, path)
	t.Cleanup(menu.stop)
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

	if menu.form == nil || menu.run != nil {
		t.Fatal("selecting a leaf must open its form without executing")
	}

	menu.Update(tea.PasteMsg{Content: "a1b2c3d4"})
	press(tea.KeyEnter)
	const backup = "a8cc40c7"
	menu.Update(tea.PasteMsg{Content: backup})
	press(tea.KeyEnter)
	press(tea.KeySpace)
	press(tea.KeyUp)
	press(tea.KeyDown)

	for range menu.form.fields[menu.form.selected:] {
		press(tea.KeyEnter)
	}

	want := []string{"cloud", "backups", "restore", "--confirm=true", "--", "a1b2c3d4", backup}

	if args := menu.form.arguments(); !slices.Equal(args, want) {
		t.Fatalf("selected arguments = %q, want %q", args, want)
	}

	var requests []string
	http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
		requests = append(requests, req.Method+" "+req.URL.Path)

		if req.URL.Path == testProfilePath {
			return testProfileResponse(), nil
		}

		if req.Body == nil {
			return nil, errors.New("expected a confirmation body")
		}

		defer func() { _ = req.Body.Close() }()
		body, err := io.ReadAll(req.Body)

		if err != nil || !sameJSON(string(body), `{"confirmed":true}`) {
			t.Errorf("expected the selected confirmation in the request, got %q (%v)", body, err)
		}

		return &http.Response{StatusCode: http.StatusAccepted, Body: io.NopCloser(strings.NewReader(`{"status":"queued"}`))}, nil
	})
	press(tea.KeyEnter)
	finishMenuRun(t, menu)
	view = menu.View()

	if menu.done || !view.AltScreen || !strings.Contains(view.Content, "queued") {
		t.Fatalf("the restore result should remain in the menu, got %q", view.Content)
	}

	wantRequests := []string{
		"GET " + testProfilePath,
		"POST /api/client/v1/services/cloud/a1b2c3d4/backups/" + backup + "/restore",
	}

	if !slices.Equal(requests, wantRequests) {
		t.Errorf("selected command made requests %q, want %q", requests, wantRequests)
	}

	press(tea.KeyEsc)

	if menu.result != nil || menu.form != nil || !strings.Contains(menu.View().Content, "hypehost-cli cloud backups") {
		t.Fatalf("escape should return to the backups submenu, got %q", menu.View().Content)
	}

	press(tea.KeyEsc)
	press(tea.KeyEsc)
	choose("me")
	press(tea.KeyEnter)
	finishMenuRun(t, menu)

	if len(requests) != 3 || !strings.Contains(menu.View().Content, "Gabriel") {
		t.Fatalf("expected a second command inside the menu, got %q and requests %q", menu.View().Content, requests)
	}
}

func finishMenuRun(t *testing.T, menu *commandMenu) {
	t.Helper()

	if menu.run == nil {
		t.Fatal("expected the command to be running")
	}

	for menu.run != nil {
		menu.Update(menu.run.next())
	}
}

func TestCommandMenuPromptsForToken(t *testing.T) {
	messages := testAPIEnvironment(t)
	t.Setenv("HYPEHOST_API_TOKEN", "")
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	root := newRootCommand(messages)
	root.SetContext(t.Context())
	menu := newCommandMenu(root, messages, path)
	t.Cleanup(menu.stop)
	command, _, err := root.Find([]string{"config", "set"})

	if err != nil {
		t.Fatal(err)
	}

	menu.form = newCommandForm(command)

	for index, field := range menu.form.fields {
		if field.label == "--token" {
			menu.form.focus(index)
			menu.form.insert("true")
		}
	}

	menu.form.focus(len(menu.form.fields))
	menu.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	for menu.prompt == nil && menu.run != nil {
		menu.Update(menu.run.next())
	}

	if menu.prompt == nil {
		t.Fatal("expected the token prompt")
	}

	const token = "fixture-menu-token"
	menu.Update(tea.PasteMsg{Content: token})
	view := menu.View()

	if !view.AltScreen || !strings.Contains(view.Content, messages.TokenPrompt) || strings.Contains(view.Content, token) {
		t.Fatalf("expected a masked prompt in the menu, got %q", view.Content)
	}

	_, submit := menu.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	menu.Update(submit())
	finishMenuRun(t, menu)
	settings, err := config.Read(path)

	if err != nil || settings.Token != token || !strings.Contains(menu.View().Content, messages.ConfigSaved) {
		t.Fatalf("the token was not saved from the menu (%v), got %q", err, menu.View().Content)
	}
}

func TestCommandMenuCancelsInFlightRequest(t *testing.T) {
	messages := testAPIEnvironment(t)
	started := make(chan struct{})
	http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
		close(started)
		<-req.Context().Done()

		return nil, req.Context().Err()
	})
	root := newRootCommand(messages)
	root.SetContext(t.Context())
	menu := newCommandMenu(root, messages, "")
	t.Cleanup(menu.stop)
	command, _, err := root.Find([]string{"me"})

	if err != nil {
		t.Fatal(err)
	}

	menu.form = newCommandForm(command)
	menu.Update(tea.KeyPressMsg{Code: tea.KeyEnter})

	select {
	case event := <-menu.run.events:
		menu.Update(event)
	case <-time.After(2 * time.Second):
		t.Fatal("the text command did not request a banner")
	}

	select {
	case <-started:
	case <-time.After(2 * time.Second):
		t.Fatal("profile request did not start")
	}

	menu.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	finishMenuRun(t, menu)

	if menu.done || !strings.Contains(menu.View().Content, failure+messages.Interrupted) {
		t.Fatalf("expected an interruption result in the menu, got %q", menu.View().Content)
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
