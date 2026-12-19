package cli

import (
	"context"
	"io"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

// showCommandBanner uses stdout for text commands and an interactive stderr
// for structured commands so stdout contains the requested document.
func showCommandBanner(cmd *cobra.Command, messages i18n.Messages, machineOutput bool) error {
	out := cmd.OutOrStdout()

	if machineOutput {
		out = cmd.ErrOrStderr()

		if !isTerminal(out) {
			return nil
		}
	}

	return showBanner(cmd, out, messages, true)
}

func showBanner(cmd *cobra.Command, out io.Writer, messages i18n.Messages, gap bool) error {
	ctx := cmd.Context()

	if ctx == nil {
		ctx = context.Background()
	}

	return showTerminal(ctx, out, messages, "", func(_ context.Context, styled bool) (string, error) {
		banner := logo

		if styled {
			banner = accent + banner + reset
		}

		if gap {
			banner += "\n"
		}

		return banner, nil
	})
}
