// Package config manages the CLI's per-user settings and token storage.
package config

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/gofrs/flock"
	"github.com/pelletier/go-toml/v2"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

// DefaultReturnType selects human-readable terminal output.
const DefaultReturnType = "text"

// Settings is the on-disk TOML configuration. EncryptedToken takes precedence
// when both token fields contain a value.
type Settings struct {
	URL            string `toml:"url"`
	ReturnType     string `toml:"return_type"`
	Language       string `toml:"language,omitempty"`
	LogToFile      bool   `toml:"log_to_file,omitempty"`
	Token          string `toml:"token,omitempty"`
	EncryptedToken string `toml:"token_encrypted,omitempty"`
}

// HasToken reports whether the file contains either form of the API token.
func (s Settings) HasToken() bool {
	return s.Token != "" || s.EncryptedToken != ""
}

// Path locates config.toml in the platform's per-user configuration directory.
func Path() (string, error) {
	dir, err := os.UserConfigDir()

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrConfigPath, "")
	}

	return filepath.Join(dir, "hypehost-cli", "config.toml"), nil
}

// Read loads the configuration over the defaults. An empty path or missing
// file returns the defaults. Unknown TOML fields cause a read error.
func Read(path string) (Settings, error) {
	settings := Settings{URL: DefaultAPIURL, ReturnType: DefaultReturnType}

	if path == "" {
		return settings, nil
	}

	data, err := os.ReadFile(path)

	if errors.Is(err, os.ErrNotExist) {
		return settings, nil
	}

	if err != nil {
		return Settings{}, hypeerrors.Wrap(err, hypeerrors.ErrReadConfig, "")
	}

	if err := toml.NewDecoder(bytes.NewReader(data)).DisallowUnknownFields().Decode(&settings); err != nil {
		return Settings{}, hypeerrors.Wrap(err, hypeerrors.ErrReadConfig, "")
	}

	return settings, nil
}

// ValidReturnType reports whether value names a supported output format.
func ValidReturnType(value string) bool {
	switch value {
	case DefaultReturnType, "json", "yaml", "toml":
		return true
	default:
		return false
	}
}

// Update reads, modifies, and saves the config under a file lock. The change
// callback receives the latest settings and can abort the write with an error.
func Update(ctx context.Context, path string, change func(*Settings) error) (Settings, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return Settings{}, hypeerrors.Wrap(err, hypeerrors.ErrWriteConfig, "could not create config directory")
	}

	lock := flock.New(path+".lock", flock.SetPermissions(0o600))
	locked, err := lock.TryLockContext(ctx, 50*time.Millisecond)

	if err != nil {
		return Settings{}, hypeerrors.Wrap(err, hypeerrors.ErrWriteConfig, "could not lock config")
	}

	if !locked {
		return Settings{}, hypeerrors.New(hypeerrors.ErrWriteConfig, "could not lock config")
	}

	defer func() { _ = lock.Close() }()

	settings, err := Read(path)

	if err != nil {
		return Settings{}, err
	}

	if err := change(&settings); err != nil {
		return Settings{}, err
	}

	if err := replaceFile(path, settings); err != nil {
		return Settings{}, hypeerrors.Wrap(err, hypeerrors.ErrWriteConfig, "")
	}

	return settings, nil
}

// RemoveToken clears the credential only if the saved token and API URL
// still match the settings read for the rejected request.
func RemoveToken(ctx context.Context, path string, previous Settings) error {
	_, err := Update(ctx, path, func(settings *Settings) error {
		if settings.Token != previous.Token || settings.EncryptedToken != previous.EncryptedToken || settings.URL != previous.URL {
			return hypeerrors.ErrTokenChanged
		}

		settings.Token = ""
		settings.EncryptedToken = ""

		return nil
	})

	return err
}

// replaceFile stages the new config beside the destination. The temporary file
// uses owner-only permissions on Unix and is synced before it replaces the old file.
func replaceFile(path string, settings Settings) error {
	data, err := toml.Marshal(settings)

	if err != nil {
		return err
	}

	file, err := os.CreateTemp(filepath.Dir(path), ".config-*")

	if err != nil {
		return err
	}

	defer func() {
		_ = file.Close()
		_ = os.Remove(file.Name())
	}()

	if _, err := file.Write(data); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	if err := file.Close(); err != nil {
		return err
	}

	return os.Rename(file.Name(), path)
}
