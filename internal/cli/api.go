package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	"github.com/spf13/cobra"
	"go.uber.org/zap"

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

// newAPIClient uses the command's debug logger. HYPEHOST_DEBUG_LOG can also
// direct HTTP diagnostics to a separate file for this request.
func newAPIClient(ctx context.Context, baseURL, token string, messages i18n.Messages) (*api.Client, func(), error) {
	logger, _ := ctx.Value(debugLoggerKey{}).(*zap.Logger)
	closeLog := func() {}

	if path := os.Getenv("HYPEHOST_DEBUG_LOG"); path != "" {
		var err error
		logger, closeLog, err = openLog(path)

		if err != nil {
			return nil, nil, hypeerrors.Wrap(err, hypeerrors.ErrDebugLog, messages.DebugLogFailed)
		}
	}

	client, err := api.NewClient(baseURL, token, logger)

	if err != nil {
		closeLog()

		return nil, nil, hypeerrors.Wrap(err, hypeerrors.ErrInvalidURL, messages.InvalidURL)
	}

	return client, closeLog, nil
}

func apiAccessError(messages i18n.Messages, err error) error {
	var response hypeerrors.HTTPError

	if !errors.As(err, &response) {
		return nil
	}

	status := response.StatusCode()

	switch {
	case errors.Is(err, hypeerrors.ErrAPIChallenge):
		return hypeerrors.Wrap(err, hypeerrors.ErrAPIChallenge, fmt.Sprintf(messages.APIChallenge, status))
	case status == http.StatusUnauthorized:
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, messages.APIUnauthorized)
	case status == http.StatusForbidden:
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, messages.APIForbidden)
	default:
		return nil
	}
}
