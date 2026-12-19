package config

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestConfigStoresEncryptedToken(t *testing.T) {
	const token = "example-test-token"
	const passphrase = "example-test-passphrase"

	path := filepath.Join(t.TempDir(), "hypehost-cli", "config.toml")
	encrypted, err := EncryptToken(token, passphrase)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := Update(t.Context(), path, func(settings *Settings) error {
		settings.EncryptedToken = encrypted

		return nil
	}); err != nil {
		t.Fatal(err)
	}

	data, err := os.ReadFile(path)

	if err != nil {
		t.Fatal(err)
	}

	if bytes.Contains(data, []byte(token)) || bytes.Contains(data, []byte(passphrase)) {
		t.Fatal("the config contains a plaintext credential")
	}

	if runtime.GOOS != "windows" {
		info, err := os.Stat(path)

		if err != nil {
			t.Fatal(err)
		}

		if info.Mode().Perm()&0o077 != 0 {
			t.Errorf("the config has permissions %o", info.Mode().Perm())
		}
	}

	settings, err := Read(path)

	if err != nil {
		t.Fatal(err)
	}

	got, err := DecryptToken(settings.EncryptedToken, passphrase)

	if err != nil || got != token {
		t.Fatal("the saved token could not be restored")
	}

	if _, err := DecryptToken(settings.EncryptedToken, "incorrect"); err == nil {
		t.Error("the saved token decrypted with the wrong passphrase")
	}
}

func TestConcurrentConfigUpdatesKeepBothChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.toml")
	changes := []func(*Settings) error{
		func(settings *Settings) error {
			settings.URL = "https://api.example.test/client"

			return nil
		},
		func(settings *Settings) error {
			settings.ReturnType = "yaml"

			return nil
		},
	}
	errs := make(chan error, len(changes))

	for _, change := range changes {
		go func() {
			_, err := Update(t.Context(), path, change)
			errs <- err
		}()
	}

	for range changes {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}

	settings, err := Read(path)

	if err != nil {
		t.Fatal(err)
	}

	if settings.URL != "https://api.example.test/client" || settings.ReturnType != "yaml" {
		t.Error("a concurrent configuration update was lost")
	}
}
