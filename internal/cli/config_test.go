package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

func TestTokenStorageModes(t *testing.T) {
	const token = "test-token"
	const passphrase = "example-test-passphrase"
	messages := testAPIEnvironment(t)
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	t.Setenv(passphraseEnv, passphrase)

	run := func(args string) string {
		t.Helper()
		output, err := executeAPICommand(t, messages, args+" --return json", "")

		if err != nil {
			t.Fatal(err)
		}

		return output
	}
	checkStorage := func(output string, protected bool) {
		t.Helper()
		var summary configSummary

		if err := json.Unmarshal([]byte(output), &summary); err != nil {
			t.Fatal(err)
		}

		if !summary.TokenSaved || summary.TokenProtected != protected ||
			strings.Contains(output, token) || strings.Contains(output, passphrase) {
			t.Fatal("unexpected token status or credential in config output")
		}

		settings, err := config.Read(path)

		if err != nil {
			t.Fatal(err)
		}

		if protected {
			if settings.Token != "" || settings.EncryptedToken == "" {
				t.Fatal("the protected config must contain only the encrypted token")
			}
		} else if settings.Token != token || settings.EncryptedToken != "" {
			t.Fatal("the plaintext config must contain only the plaintext token")
		}
	}

	checkStorage(run("config set --token"), false)
	requests := 0
	expectedAuthorization := "Bearer " + token
	http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
		requests++

		if req.Header.Get("Authorization") != expectedAuthorization {
			t.Error("the API request used the wrong token")
		}

		return &http.Response{
			StatusCode: http.StatusOK,
			Body:       io.NopCloser(strings.NewReader(`{"name":"test account"}`)),
		}, nil
	})
	t.Setenv("HYPEHOST_API_TOKEN", "")
	t.Setenv(passphraseEnv, "")
	run("me")

	t.Setenv("HYPEHOST_API_TOKEN", "override-token")
	t.Setenv(passphraseEnv, passphrase)
	checkStorage(run("config set --protect-token"), true)
	t.Setenv(passphraseEnv, "incorrect")
	expectedAuthorization = "Bearer override-token"
	run("me")

	t.Setenv("HYPEHOST_API_TOKEN", "")
	expectedAuthorization = "Bearer " + token

	for _, args := range []string{"me", "config set --protect-token=false"} {
		_, err := executeAPICommand(t, messages, args+" --return json", "")

		if !errors.Is(err, hypeerrors.ErrUnlockToken) || err.Error() != messages.UnlockFailed {
			t.Fatalf("expected an unlock error for %q, got %v", args, err)
		}
	}

	if requests != 2 {
		t.Fatalf("unexpected API request after a failed unlock")
	}

	checkStorage(run("config"), true)

	t.Setenv(passphraseEnv, passphrase)
	run("me")
	checkStorage(run("config set --protect-token=false"), false)
	t.Setenv(passphraseEnv, "")
	run("me")

	if requests != 4 {
		t.Fatalf("expected four authenticated API requests, got %d", requests)
	}
}

func TestSavedTokenAccessErrors(t *testing.T) {
	messages := testAPIEnvironment(t)
	const token = "fixture-id|fixture-token"
	path, err := config.Path()

	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		name      string
		status    int
		challenge bool
		protected bool
		remove    bool
		wantKind  hypeerrors.Kind
		want      string
	}{
		{name: "cloudflare", status: http.StatusForbidden, challenge: true, wantKind: hypeerrors.ErrAPIChallenge, want: fmt.Sprintf(messages.APIChallenge, http.StatusForbidden)},
		{name: "permissions", status: http.StatusForbidden, remove: true, wantKind: hypeerrors.ErrTokenRemoved, want: fmt.Sprintf(messages.APIForbiddenRemoved, "hypehost-cli config set --token")},
		{name: "protected", status: http.StatusForbidden, protected: true, remove: true, wantKind: hypeerrors.ErrTokenRemoved, want: fmt.Sprintf(messages.APIForbiddenRemoved, "hypehost-cli config set --token --protect-token")},
		{name: "credentials", status: http.StatusUnauthorized, wantKind: hypeerrors.ErrRequestFailed, want: fmt.Sprintf(messages.APIUnauthorized, "hypehost-cli config set --token")},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			logPath := filepath.Join(t.TempDir(), "http.log")
			t.Setenv("HYPEHOST_DEBUG_LOG", logPath)
			t.Setenv(passphraseEnv, "fixture-passphrase")
			requests := 0
			profileOK := false
			http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
				requests++

				if req.Header.Get("Authorization") != "Bearer "+token {
					t.Fatal("the request used a different credential from the saved token")
				}

				if profileOK && req.URL.Path == testProfilePath {
					return testProfileResponse(), nil
				}

				if !profileOK && req.URL.Path != testProfilePath {
					t.Fatalf("an action was attempted without a validated profile: %s", req.URL.Path)
				}

				headers := make(http.Header)
				headers.Set("Content-Type", "application/json")
				body := `{"message":"access denied"}`

				if test.challenge {
					headers.Set("CF-Mitigated", "challenge")
					headers.Set("Content-Type", "text/html")
					body = "<html>browser challenge</html>"
				}

				return &http.Response{
					StatusCode: test.status,
					Header:     headers,
					Body:       io.NopCloser(strings.NewReader(body)),
				}, nil
			})

			for _, command := range []struct {
				args      string
				profileOK bool
			}{
				{args: "me"},
				{args: "cloud power a1b2c3d4 --action restart"},
				{args: "cloud power a1b2c3d4 --action restart", profileOK: true},
			} {
				profileOK = command.profileOK
				t.Setenv("HYPEHOST_API_TOKEN", token)
				save := "config set --token --language en --return-type yaml --return json"

				if test.protected {
					save += " --protect-token"
				}

				if _, err := executeAPICommand(t, messages, save, ""); err != nil {
					t.Fatal(err)
				}

				t.Setenv("HYPEHOST_API_TOKEN", "")
				out, err := executeAPICommand(t, messages, command.args+" --return json", "")

				if !errors.Is(err, test.wantKind) || !errors.Is(err, hypeerrors.HTTPError(test.status)) || err.Error() != test.want || out != "" {
					t.Errorf("unexpected result for %q: stdout = %q, error = %v", command.args, out, err)
				}

				settings, err := config.Read(path)

				if err != nil {
					t.Fatal(err)
				}

				if settings.HasToken() == test.remove || settings.Language != "en" || settings.ReturnType != "yaml" {
					t.Fatalf("unexpected configuration after %q: token present = %t, language = %q, return type = %q", command.args, settings.HasToken(), settings.Language, settings.ReturnType)
				}
			}

			if requests != 4 {
				t.Errorf("expected three profile requests and one action, got %d requests", requests)
			}

			data, err := os.ReadFile(logPath)

			if err != nil {
				t.Fatal(err)
			}

			if strings.Contains(string(data), token) || strings.Contains(string(data), "browser challenge") {
				t.Fatal("debug output contained a credential or response body")
			}

			if test.challenge && !strings.Contains(string(data), `"result":"cloudflare_challenge"`) {
				t.Fatal("debug output did not identify the cloudflare challenge")
			}
		})
	}
}

func TestAccessErrorsPreserveOtherToken(t *testing.T) {
	const originalToken = "fixture-original-token"

	for _, test := range []struct {
		name        string
		status      int
		environment string
		replacement string
	}{
		{name: "environment forbidden", status: http.StatusForbidden, environment: "fixture-environment-token"},
		{name: "environment unauthorized", status: http.StatusUnauthorized, environment: "fixture-environment-token"},
		{name: "concurrent replacement", status: http.StatusForbidden, replacement: "fixture-new-token"},
	} {
		t.Run(test.name, func(t *testing.T) {
			messages := testAPIEnvironment(t)
			path, err := config.Path()

			if err != nil {
				t.Fatal(err)
			}

			t.Setenv("HYPEHOST_API_TOKEN", originalToken)

			if _, err := executeAPICommand(t, messages, "config set --token --return json", ""); err != nil {
				t.Fatal(err)
			}

			t.Setenv("HYPEHOST_API_TOKEN", test.environment)
			http.DefaultTransport = apiTestTransport(func(_ *http.Request) (*http.Response, error) {
				if test.replacement != "" {
					if _, err := config.Update(t.Context(), path, func(settings *config.Settings) error {
						settings.Token = test.replacement

						return nil
					}); err != nil {
						t.Fatal(err)
					}
				}

				return &http.Response{StatusCode: test.status, Body: http.NoBody}, nil
			})

			_, err = executeAPICommand(t, messages, "me --return json", "")
			wantToken := originalToken
			wantMessage := messages.APIForbiddenEnv

			if test.status == http.StatusUnauthorized {
				wantMessage = messages.APIUnauthorizedEnv
			}

			if test.replacement != "" {
				wantToken = test.replacement
				wantMessage = messages.APIForbiddenTokenChanged
			}

			if !errors.Is(err, hypeerrors.HTTPError(test.status)) || err.Error() != wantMessage {
				t.Fatalf("unexpected HTTP error: %v", err)
			}

			settings, err := config.Read(path)

			if err != nil {
				t.Fatal(err)
			}

			if settings.Token != wantToken {
				t.Fatal("the token not used by the rejected request was changed")
			}
		})
	}
}
