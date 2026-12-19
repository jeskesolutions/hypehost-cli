package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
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

			client, closeLog, err := newAPIClient(cmd.Context(), prepared.settings.APIURL(), token.value, messages)

			if err != nil {
				return err
			}

			defer closeLog()

			if prepared.format != "" {
				profile, err := fetchProfile(cmd.Context(), client, prepared, token)

				if err != nil {
					return err
				}

				if out := cmd.ErrOrStderr(); isTerminalDisplay(out) {
					greeting := profileGreeting(profile, messages, messages.Profile, false)

					if err := showNotice(cmd.Context(), out, messages, accent, greeting); err != nil {
						return err
					}
				}

				return writeStructured(cmd.OutOrStdout(), prepared.format, profile, messages)
			}

			return showTerminal(cmd.Context(), cmd.OutOrStdout(), messages, messages.ProfileLoading, func(ctx context.Context, styled bool) (string, error) {
				profile, err := fetchProfile(ctx, client, prepared, token)

				if err != nil {
					return "", err
				}

				greeting := profileGreeting(profile, messages, messages.Profile, styled)

				return greeting + "\n\n" + profileText(profile, messages, styled), nil
			})
		},
	}
}

func fetchProfile(ctx context.Context, client *api.Client, prepared preparedCommand, token commandToken) (api.Profile, error) {
	profile, err := client.GetProfile(ctx)

	if err != nil {
		if accessErr := prepared.apiAccessError(ctx, token, err); accessErr != nil {
			return nil, accessErr
		}

		return nil, profileError(prepared.messages, err)
	}

	return profile, nil
}

func profileError(messages i18n.Messages, err error) error {
	var status hypeerrors.HTTPError

	switch {
	case errors.As(err, &status):
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, fmt.Sprintf(messages.HTTPStatus, status.StatusCode()))
	case errors.Is(err, hypeerrors.ErrInvalidResponse):
		return hypeerrors.Wrap(err, hypeerrors.ErrInvalidResponse, messages.InvalidResponse)
	case errors.Is(err, context.Canceled):
		return hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, messages.Interrupted)
	default:
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, messages.RequestFailed)
	}
}
