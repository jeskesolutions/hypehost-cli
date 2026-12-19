package cli

import (
	"context"
	"errors"
	"fmt"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
	"github.com/jeskesolutions/hypehost-cli/internal/update"
)

func newUninstallCommand(messages i18n.Messages) *cobra.Command {
	return &cobra.Command{
		Use:   "uninstall",
		Short: messages.UninstallHelp,
		Args:  noArgs(messages),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runUninstall(cmd, messages)
		},
	}
}

func runUninstall(cmd *cobra.Command, messages i18n.Messages) error {
	// The executable can be removed even if the saved config cannot be read.
	settings, err := readUserConfig(messages)
	defaultFormat := settings.ReturnType

	if err != nil || !config.ValidReturnType(defaultFormat) {
		defaultFormat = config.DefaultReturnType
	}

	format, err := returnFormat(cmd, defaultFormat, messages)

	if err != nil {
		return err
	}

	if err := showCommandBanner(cmd, messages, format != ""); err != nil {
		return err
	}

	path, err := update.Uninstall(cmd.Context())

	if err != nil {
		switch {
		case errors.Is(err, context.Canceled):
			return hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, messages.Interrupted)
		case errors.Is(err, hypeerrors.ErrUninstallBusy):
			return hypeerrors.Wrap(err, hypeerrors.ErrUninstallBusy, messages.UninstallBusy)
		default:
			return hypeerrors.Wrap(err, hypeerrors.ErrUninstall, messages.UninstallFailed)
		}
	}

	if format != "" {
		result := map[string]any{"removed": true, "path": path}

		return writeStructured(cmd.OutOrStdout(), format, result, messages)
	}

	text := fmt.Sprintf(messages.UninstallRemoved, displayString(path))

	return showNotice(cmd.Context(), cmd.OutOrStdout(), messages, success, text)
}
