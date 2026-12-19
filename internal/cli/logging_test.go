package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

type testLogEntry struct {
	Level   string `json:"level"`
	Command string `json:"command"`
	Kind    string `json:"kind"`
	Route   string `json:"route"`
	Status  int    `json:"status"`
}

func executeLoggedCommand(t *testing.T, messages i18n.Messages, args string) (string, string, error) {
	t.Helper()
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	settings, err := config.Read(path)

	if err != nil {
		t.Fatal(err)
	}

	var stdout, stderr bytes.Buffer
	root := newRootCommand(messages)
	root.SetContext(t.Context())
	root.SetArgs(strings.Fields(args))
	root.SetIn(strings.NewReader(""))
	root.SetOut(&stdout)
	root.SetErr(&stderr)
	err = executeWithLogs(root, path, settings.LogToFile, messages)

	return stdout.String(), stderr.String(), err
}

func TestCommandLogs(t *testing.T) {
	messages := testAPIEnvironment(t)
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	logPath := filepath.Join(filepath.Dir(path), logFilename)
	const (
		service = "cafe4242"
		body    = `{"hostname":"private-response.example.test"}`
		command = "cloud show " + service + " --return json --debug"
	)
	status := http.StatusOK
	http.DefaultTransport = apiTestTransport(func(request *http.Request) (*http.Response, error) {
		if request.URL.Path == testProfilePath {
			return testProfileResponse(), nil
		}

		if !strings.HasSuffix(request.URL.Path, "/services/cloud/"+service) {
			t.Fatalf("unexpected HTTP request: %s", request.URL.Path)
		}

		return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body))}, nil
	})

	stdout, stderr, err := executeLoggedCommand(t, messages, command)

	if err != nil || !json.Valid([]byte(stdout)) || !strings.Contains(stderr, "debug") ||
		!strings.Contains(stderr, "v1/me") || !strings.Contains(stderr, "v1/services/cloud/{service}") || strings.Contains(stderr, service) ||
		strings.Contains(stderr, "private-response") || strings.Contains(stderr, "test-token") {
		t.Fatalf("terminal debug or structured output was incorrect: stdout = %q, stderr = %q, err = %v", stdout, stderr, err)
	}

	if _, err := os.Stat(logPath); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("terminal mode must leave the log absent: %v", err)
	}

	if _, _, err := executeLoggedCommand(t, messages, "config set --log-to-file --return json"); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, err = executeLoggedCommand(t, messages, command)

	if err != nil || !json.Valid([]byte(stdout)) || stderr != "" {
		t.Fatalf("file logging interfered with output: stdout = %q, stderr = %q, err = %v", stdout, stderr, err)
	}

	status = http.StatusUnauthorized
	_, _, err = executeLoggedCommand(t, messages, command)

	if !errors.Is(err, hypeerrors.HTTPError(status)) {
		t.Fatalf("expected the HTTP status error, got %v", err)
	}

	// The displayed parse error contains the value. The saved event keeps only
	// its category, even when a user pastes sensitive input into a flag.
	_, _, err = executeLoggedCommand(t, messages, "config set --token=private-argument --return json")

	if !errors.Is(err, hypeerrors.ErrInvalidInput) {
		t.Fatalf("expected a flag error, got %v", err)
	}

	contents, err := os.ReadFile(logPath)

	if err != nil {
		t.Fatal(err)
	}

	for _, secret := range []string{service, "Gabriel", "private-response", "test-token", "private-argument"} {
		if bytes.Contains(contents, []byte(secret)) {
			t.Errorf("log file contains a private fixture value")
		}
	}

	entries := bytes.Split(bytes.TrimSpace(contents), []byte("\n"))
	got := make([]testLogEntry, 0, len(entries))

	for _, line := range entries {
		var entry testLogEntry

		if err := json.Unmarshal(line, &entry); err != nil {
			t.Fatalf("invalid JSON log entry: %v", err)
		}

		got = append(got, entry)
	}

	if len(got) != 8 || got[0].Level != "info" || got[0].Command != "hypehost-cli config set" ||
		got[1].Level != "debug" || got[1].Route != "v1/me" || got[1].Status != http.StatusOK ||
		got[2].Level != "debug" || got[2].Route != "v1/services/cloud/{service}" || got[2].Status != http.StatusOK ||
		got[3].Level != "info" || got[4].Route != "v1/me" || got[4].Status != http.StatusOK ||
		got[5].Status != http.StatusUnauthorized || got[6].Level != "error" || got[7].Kind != string(hypeerrors.ErrInvalidInput) {
		t.Fatalf("unexpected logged events: %+v", got)
	}

	info, err := os.Stat(logPath)

	if err != nil {
		t.Fatal(err)
	}

	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		t.Errorf("log permissions = %o, want owner-only access", info.Mode().Perm())
	}

	if _, _, err := executeLoggedCommand(t, messages, "config set --log-to-file=false --return json"); err != nil {
		t.Fatal(err)
	}

	unchanged, err := os.ReadFile(logPath)

	if err != nil || !bytes.Equal(contents, unchanged) {
		t.Fatalf("disabling file logging changed the log: %v", err)
	}
}

func TestSeparateHTTPDebugLog(t *testing.T) {
	messages := testAPIEnvironment(t)
	path := filepath.Join(t.TempDir(), "http.jsonl")
	t.Setenv("HYPEHOST_DEBUG_LOG", path)
	http.DefaultTransport = apiTestTransport(func(*http.Request) (*http.Response, error) {
		return &http.Response{StatusCode: http.StatusOK, Body: io.NopCloser(strings.NewReader(`{"name":"fixture"}`))}, nil
	})

	_, stderr, err := executeLoggedCommand(t, messages, "me --return json")

	if err != nil || stderr != "" {
		t.Fatalf("separate log interfered with the command: stderr = %q, err = %v", stderr, err)
	}

	data, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	var entry testLogEntry

	if err := json.Unmarshal(data, &entry); err != nil || entry.Level != "debug" || entry.Route != "v1/me" {
		t.Fatalf("unexpected separate HTTP log entry: %+v, err = %v", entry, err)
	}
}
