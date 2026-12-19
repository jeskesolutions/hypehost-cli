package cli

import (
	"context"
	"io"

	"github.com/spf13/cobra"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

// showCommandBanner displays the logo for human-readable command output.
func showCommandBanner(cmd *cobra.Command, messages i18n.Messages, structured bool) error {
	if structured {
		return nil
	}

	return showBanner(cmd.Context(), cmd.OutOrStdout(), messages)
}

func showBanner(ctx context.Context, out io.Writer, messages i18n.Messages) error {
	if run, ok := out.(*menuRun); ok {
		return hypeerrors.Wrap(run.send(menuBanner{}), hypeerrors.ErrInterrupted, messages.Interrupted)
	}

	if ctx == nil {
		ctx = context.Background()
	}

	return showTerminal(ctx, out, messages, "", func(_ context.Context, styled bool) (string, error) {
		banner := logo

		if styled {
			banner = accent + banner + reset
		}

		return banner + "\n", nil
	})
}
