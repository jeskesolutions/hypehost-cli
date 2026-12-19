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
	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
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
	t.Setenv("HYPEHOST_API_TOKEN", token)

	if _, err := executeAPICommand(t, messages, "config set --token --return json", ""); err != nil {
		t.Fatal(err)
	}

	t.Setenv("HYPEHOST_API_TOKEN", "")

	cases := []struct {
		name      string
		status    int
		challenge bool
		wantKind  hypeerrors.Kind
		want      string
	}{
		{"cloudflare", http.StatusForbidden, true, hypeerrors.ErrAPIChallenge, fmt.Sprintf(messages.APIChallenge, http.StatusForbidden)},
		{"permissions", http.StatusForbidden, false, hypeerrors.ErrRequestFailed, messages.APIForbidden},
		{"credentials", http.StatusUnauthorized, false, hypeerrors.ErrRequestFailed, messages.APIUnauthorized},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			logPath := filepath.Join(t.TempDir(), "http.log")
			t.Setenv("HYPEHOST_DEBUG_LOG", logPath)
			requests := 0
			http.DefaultTransport = apiTestTransport(func(req *http.Request) (*http.Response, error) {
				requests++

				if req.Header.Get("Authorization") != "Bearer "+token {
					t.Fatal("the request used a different credential from the saved token")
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

			for _, args := range []string{"me", "cloud list"} {
				out, err := executeAPICommand(t, messages, args+" --return json", "")

				if !errors.Is(err, test.wantKind) || !errors.Is(err, hypeerrors.HTTPError(test.status)) || err.Error() != test.want || out != "" {
					t.Errorf("unexpected result for %q: stdout = %q, error = %v", args, out, err)
				}
			}

			if requests != 2 {
				t.Errorf("expected one request per command, got %d", requests)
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
