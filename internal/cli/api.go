package cli

import (
	"io"
	"log"
	"os"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

const passphraseEnv = "HYPEHOST_CONFIG_PASSPHRASE"

func envAPIToken() string {
	return strings.TrimSpace(os.Getenv("HYPEHOST_API_TOKEN"))
}

func (p preparedCommand) tokenForCommand(cmd *cobra.Command) (string, error) {
	if token := envAPIToken(); token != "" {
		return token, nil
	}

	return savedAPIToken(cmd, p.settings, p.messages)
}

// savedAPIToken reads the stored credential. Configuration changes use it to
// change the storage mode of the saved token even when an environment override is set.
func savedAPIToken(cmd *cobra.Command, settings config.Settings, messages i18n.Messages) (string, error) {
	if settings.EncryptedToken == "" {
		if settings.Token == "" {
			return "", hypeerrors.New(hypeerrors.ErrMissingToken, messages.MissingToken)
		}

		return settings.Token, nil
	}

	passphrase := os.Getenv(passphraseEnv)

	if passphrase == "" {
		values, err := promptSecrets(cmd, messages, messages.PassphraseRequired, messages.UnlockPrompt)

		if err != nil {
			return "", err
		}

		passphrase = values[0]
	}

	token, err := config.DecryptToken(settings.EncryptedToken, passphrase)

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUnlockToken, messages.UnlockFailed)
	}

	return token, nil
}

// newAPIClient enables diagnostics when HYPEHOST_DEBUG_LOG is set. Call the
// returned cleanup function after the request to close the log file.
func newAPIClient(baseURL, token string, messages i18n.Messages) (*api.Client, func(), error) {
	logger := log.New(io.Discard, "", log.LstdFlags|log.Lmicroseconds)
	client, err := api.NewClient(baseURL, token, logger)

	if err != nil {
		return nil, nil, hypeerrors.Wrap(err, hypeerrors.ErrInvalidURL, messages.InvalidURL)
	}

	path := os.Getenv("HYPEHOST_DEBUG_LOG")

	if path == "" {
		return client, func() {}, nil
	}

	file, err := tea.LogToFileWith(path, "HTTP", logger)

	if err != nil {
		return nil, nil, hypeerrors.Wrap(err, hypeerrors.ErrDebugLog, messages.DebugLogFailed)
	}

	return client, func() { _ = file.Close() }, nil
}
