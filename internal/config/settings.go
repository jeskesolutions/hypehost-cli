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

	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

const DefaultReturnType = "text"

type Settings struct {
	URL            string `toml:"url"`
	ReturnType     string `toml:"return_type"`
	Language       string `toml:"language,omitempty"`
	Token          string `toml:"token,omitempty"`
	EncryptedToken string `toml:"token_encrypted,omitempty"`
}

func (s Settings) HasToken() bool {
	return s.Token != "" || s.EncryptedToken != ""
}

func Path() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrConfigPath, "")
	}
	return filepath.Join(dir, "hypehost-cli", "config.toml"), nil
}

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

func ValidReturnType(value string) bool {
	switch value {
	case DefaultReturnType, "json", "yaml", "toml":
		return true
	default:
		return false
	}
}

// Update serializes read-modify-write operations so concurrent updates can
// change different fields without overwriting each other's changes.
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
