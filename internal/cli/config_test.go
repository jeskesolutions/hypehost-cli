package cli

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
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
