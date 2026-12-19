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
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

const passphraseEnv = "HYPEHOST_CONFIG_PASSPHRASE"

type commandToken struct {
	value string
	saved bool
}

type unlockedTokenKey struct{}

type unlockedToken struct {
	value     string
	encrypted string
	apiURL    string
}

func envAPIToken() string {
	return strings.TrimSpace(os.Getenv("HYPEHOST_API_TOKEN"))
}

func (p preparedCommand) tokenForCommand(cmd *cobra.Command) (commandToken, error) {
	if token := envAPIToken(); token != "" {
		return commandToken{value: token}, nil
	}

	token, err := savedAPIToken(cmd, p.settings, p.messages)

	return commandToken{value: token, saved: true}, err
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

	// The menu can unlock the token once for its selected command. A changed
	// token or API URL requires reading the current credential again.
	if unlocked, ok := cmd.Context().Value(unlockedTokenKey{}).(unlockedToken); ok &&
		unlocked.encrypted == settings.EncryptedToken && unlocked.apiURL == settings.APIURL() {
		return unlocked.value, nil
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
// direct HTTP diagnostics to a separate file for the command.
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

func (p preparedCommand) apiAccessError(ctx context.Context, token commandToken, err error) error {
	var response hypeerrors.HTTPError

	if !errors.As(err, &response) {
		return nil
	}

	status := response.StatusCode()

	switch {
	case errors.Is(err, hypeerrors.ErrAPIChallenge):
		return hypeerrors.Wrap(err, hypeerrors.ErrAPIChallenge, fmt.Sprintf(p.messages.APIChallenge, status))
	case status == http.StatusUnauthorized:
		if !token.saved {
			return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, p.messages.APIUnauthorizedEnv)
		}

		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, fmt.Sprintf(p.messages.APIUnauthorized, p.tokenSetupCommand()))
	case status == http.StatusForbidden:
		return p.rejectToken(ctx, token, err)
	default:
		return nil
	}
}

func (p preparedCommand) rejectToken(ctx context.Context, token commandToken, requestErr error) error {
	if !token.saved {
		return hypeerrors.Wrap(requestErr, hypeerrors.ErrRequestFailed, p.messages.APIForbiddenEnv)
	}

	reactivate := p.tokenSetupCommand()
	path, err := config.Path()

	if err == nil {
		err = config.RemoveToken(ctx, path, p.settings)
	}

	switch {
	case errors.Is(err, hypeerrors.ErrTokenChanged):
		return hypeerrors.Wrap(errors.Join(requestErr, err), hypeerrors.ErrTokenChanged, p.messages.APIForbiddenTokenChanged)
	case err != nil:
		return hypeerrors.Wrap(errors.Join(requestErr, err), hypeerrors.ErrRequestFailed, fmt.Sprintf(p.messages.APIForbiddenRemovalFailed, reactivate))
	default:
		return hypeerrors.Wrap(requestErr, hypeerrors.ErrTokenRemoved, fmt.Sprintf(p.messages.APIForbiddenRemoved, reactivate))
	}
}

func (p preparedCommand) tokenSetupCommand() string {
	cmd := "hypehost-cli config set --token"

	if p.settings.EncryptedToken != "" {
		cmd += " --protect-token"
	}

	return cmd
}
