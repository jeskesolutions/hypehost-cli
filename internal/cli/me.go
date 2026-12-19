package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

func newMeCommand(messages i18n.Messages) *cobra.Command {
	return &cobra.Command{
		Use:   "me",
		Short: messages.Profile,
		Long:  messages.ProfileHelp + "\n\n" + messages.DebugLogHelp,
		Args:  noArgs(messages),
		RunE: func(cmd *cobra.Command, _ []string) error {
			prepared, err := prepareCommand(cmd, messages)

			if err != nil {
				return err
			}

			messages := prepared.messages
			token, err := prepared.tokenForCommand(cmd)

			if err != nil {
				return err
			}

			if prepared.format != "" {
				profile, err := fetchProfile(cmd.Context(), prepared.settings, token, messages)

				if err != nil {
					return err
				}

				return writeStructured(cmd.OutOrStdout(), prepared.format, profile, messages)
			}

			return showTerminal(cmd.Context(), cmd.OutOrStdout(), messages, messages.ProfileLoading, func(ctx context.Context, styled bool) (string, error) {
				profile, err := fetchProfile(ctx, prepared.settings, token, messages)

				if err != nil {
					return "", err
				}

				return profileText(profile, messages, styled), nil
			})
		},
	}
}

func fetchProfile(ctx context.Context, settings config.Settings, token string, messages i18n.Messages) (api.Profile, error) {
	client, closeLog, err := newAPIClient(ctx, settings.APIURL(), token, messages)

	if err != nil {
		return nil, err
	}

	defer closeLog()

	profile, err := client.GetProfile(ctx)

	if err != nil {
		return nil, profileError(messages, err)
	}

	return profile, nil
}

func profileError(messages i18n.Messages, err error) error {
	if accessErr := apiAccessError(messages, err); accessErr != nil {
		return accessErr
	}

	var status hypeerrors.HTTPError

	switch {
	case errors.As(err, &status):
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, fmt.Sprintf(messages.HTTPStatus, status.StatusCode()))
	case errors.Is(err, hypeerrors.ErrInvalidResponse):
		return hypeerrors.Wrap(err, hypeerrors.ErrInvalidResponse, messages.InvalidResponse)
	default:
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, messages.RequestFailed)
	}
}
