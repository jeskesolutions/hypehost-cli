package cli

import (
	"errors"
	"io"
	"log"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

const passphraseEnv = "HYPEHOST_CONFIG_PASSPHRASE"

func envAPIToken() string {
	return strings.TrimSpace(os.Getenv("HYPEHOST_API_TOKEN"))
}

func (p preparedCommand) tokenForCommand(cmd *cobra.Command) (string, error) {
	if p.token != "" {
		return p.token, nil
	}
	return apiToken(cmd, p.settings, p.messages)
}

func apiToken(cmd *cobra.Command, settings config.Settings, messages i18n.Messages) (string, error) {
	token := envAPIToken()
	if token != "" {
		return token, nil
	}
	if settings.EncryptedToken == "" {
		return "", errors.New(messages.MissingToken)
	}
	passphrase := os.Getenv(passphraseEnv)
	if passphrase == "" {
		values, err := promptSecrets(cmd, messages, messages.PassphraseRequired, messages.PassphrasePrompt)
		if err != nil {
			return "", err
		}
		passphrase = values[0]
	}
	token, err := config.DecryptToken(settings.EncryptedToken, passphrase)
	if err != nil {
		return "", errors.New(messages.UnlockFailed)
	}
	return token, nil
}

func newAPIClient(baseURL, token string, messages i18n.Messages) (*api.Client, func(), error) {
	logger := log.New(io.Discard, "", log.LstdFlags|log.Lmicroseconds)
	client, err := api.NewClient(baseURL, token, logger)
	if err != nil {
		return nil, nil, errors.New(messages.InvalidURL)
	}

	path := os.Getenv("HYPEHOST_DEBUG_LOG")
	if path == "" {
		return client, func() {}, nil
	}
	file, err := tea.LogToFileWith(path, "HTTP", logger)
	if err != nil {
		return nil, nil, errors.New(messages.DebugLogFailed)
	}
	return client, func() { _ = file.Close() }, nil
}
