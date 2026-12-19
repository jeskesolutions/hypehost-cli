package cli

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/goccy/go-yaml"
	"github.com/pelletier/go-toml/v2"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

type decodedCommandError struct {
	Error struct {
		Message    string `json:"message" yaml:"message" toml:"message"`
		HTTPStatus int    `json:"http_status" yaml:"http_status" toml:"http_status"`
	} `json:"error" yaml:"error" toml:"error"`
}

func TestStructuredAPIError(t *testing.T) {
	messages := testAPIEnvironment(t)
	for _, test := range []struct {
		format string
		decode func([]byte, any) error
	}{
		{format: "json", decode: json.Unmarshal},
		{format: "yaml", decode: yaml.Unmarshal},
		{format: "toml", decode: toml.Unmarshal},
	} {
		t.Run(test.format, func(t *testing.T) {
			var requests []string
			http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
				requests = append(requests, req.URL.Path)

				if req.URL.Path == testProfilePath {
					return testProfileResponse(), nil
				}

				return &http.Response{
					StatusCode: http.StatusNotFound,
					Body:       io.NopCloser(strings.NewReader(`{"message":"private API error detail"}`)),
				}, nil
			})
			stdout, stderr, err := executeLoggedCommand(t, messages, "cloud access show a1b2c3d4 --return "+test.format)

			if !isReportedError(err) || !errors.Is(err, hypeerrors.HTTPError(http.StatusNotFound)) || stderr != "" {
				t.Fatalf("expected a reported HTTP 404 and empty stderr, got %v and %q", err, stderr)
			}

			var document decodedCommandError

			if decodeErr := test.decode([]byte(stdout), &document); decodeErr != nil ||
				document.Error.HTTPStatus != http.StatusNotFound || document.Error.Message != messages.APIStatusMessages["404"] {
				t.Fatalf("expected only the localized HTTP error in %s, got %q (%v)", test.format, stdout, decodeErr)
			}

			if len(requests) != 2 || requests[0] != testProfilePath || requests[1] != "/api/client/v1/services/cloud/a1b2c3d4/access" {
				t.Fatalf("expected credential verification before the access request, got %q", requests)
			}
		})
	}
}

func TestStructuredErrorsUseSavedFormatBeforeValidation(t *testing.T) {
	messages := testAPIEnvironment(t)
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	if _, err := config.Update(t.Context(), path, func(settings *config.Settings) error {
		settings.ReturnType = "toml"

		return nil
	}); err != nil {
		t.Fatal(err)
	}

	stdout, stderr, err := executeLoggedCommand(t, messages, "cloud access show invalid-id")
	var document decodedCommandError

	if !isReportedError(err) || !errors.Is(err, hypeerrors.ErrInvalidInput) || stderr != "" ||
		toml.Unmarshal([]byte(stdout), &document) != nil || document.Error.Message != err.Error() || document.Error.HTTPStatus != 0 {
		t.Fatalf("expected a validation error in TOML, got %q on stdout, %q on stderr and %v", stdout, stderr, err)
	}

	stdout, stderr, err = executeLoggedCommand(t, messages, "cloud access show invalid-id --return text")

	if isReportedError(err) || !errors.Is(err, hypeerrors.ErrInvalidInput) || stdout != "" || stderr != "" {
		t.Fatalf("expected the text override to leave the error for the terminal renderer, got %q, %q and %v", stdout, stderr, err)
	}
}

func TestMenuShowsStructuredErrorOnce(t *testing.T) {
	messages := testAPIEnvironment(t)
	menu := serviceTestMenu(t, messages, []string{"cloud", "access", "show"})
	http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
		if req.URL.Path == testProfilePath {
			return testProfileResponse(), nil
		}

		return &http.Response{StatusCode: http.StatusNotFound, Body: http.NoBody}, nil
	})
	menu.form.insert("a1b2c3d4")

	for index, field := range menu.form.fields {
		if field.label == "--return" {
			menu.form.focus(index)
			menu.form.insert("yaml")
		}
	}

	menu.form.focus(len(menu.form.fields))
	menu.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	finishMenuRun(t, menu)
	output := menu.output.String()
	var document decodedCommandError

	if !isReportedError(menu.result.err) || yaml.Unmarshal([]byte(output), &document) != nil ||
		document.Error.HTTPStatus != http.StatusNotFound || strings.Count(output, "HTTP 404") != 1 {
		t.Fatalf("expected one structured error inside the menu, got %q (%v)", output, menu.result.err)
	}
}
