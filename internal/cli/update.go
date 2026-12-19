package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"sync"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
	"github.com/jeskesolutions/hypehost-cli/internal/update"
)

func newUpdateCommand(messages i18n.Messages) *cobra.Command {
	return &cobra.Command{
		Use:   "update",
		Short: messages.UpdateHelp,
		Args:  noArgs(messages),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return runUpdate(cmd, messages)
		},
	}
}

func runUpdate(cmd *cobra.Command, messages i18n.Messages) error {
	settings, err := readUserConfig(messages)

	if err != nil {
		return err
	}

	format, err := returnFormat(cmd, settings.ReturnType, messages)

	if err != nil {
		return err
	}

	if err := showCommandBanner(cmd, messages, format != ""); err != nil {
		return err
	}

	verify := os.Getenv("HYPEHOST_VERIFY_PROVENANCE")

	if verify != "" && verify != "0" && verify != "1" {
		return hypeerrors.New(hypeerrors.ErrInvalidInput, messages.UpdateVerifyOption)
	}

	ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt)
	defer cancel()

	apply := sync.OnceValues(func() (update.Result, error) {
		result, err := update.Apply(ctx, api.Version(), api.UserAgent(), verify == "1")

		return result, updateError(messages, err)
	})

	if format != "" {
		result, err := apply()

		if err != nil {
			return err
		}

		return writeStructured(cmd.OutOrStdout(), format, result, messages)
	}

	err = showTerminal(ctx, cmd.OutOrStdout(), messages, messages.UpdateLoading, func(_ context.Context, styled bool) (string, error) {
		result, err := apply()

		if err != nil {
			return "", err
		}

		message := messages.UpdateCurrent

		if result.Updated {
			message = messages.UpdateApplied
		}

		text := fmt.Sprintf(message, result.Version)

		if styled {
			text = success + text + reset
		}

		return text, nil
	})

	// An interrupted renderer can exit before its update command finishes.
	// Cancel network work and wait for any executable swap before exiting.
	cancel()
	_, _ = apply()

	return err
}

func updateError(messages i18n.Messages, err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, context.Canceled):
		return hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, messages.Interrupted)
	case errors.Is(err, hypeerrors.ErrUpdateNoRelease):
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateNoRelease, messages.UpdateNoRelease)
	case errors.Is(err, hypeerrors.ErrUpdateCheck):
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateCheck, messages.UpdateCheckFailed)
	case errors.Is(err, hypeerrors.ErrUpdateAsset):
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateAsset, messages.UpdateAssetMissing)
	case errors.Is(err, hypeerrors.ErrUpdateDownload):
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateDownload, messages.UpdateDownloadFailed)
	case errors.Is(err, hypeerrors.ErrUpdateChecksum):
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateChecksum, messages.UpdateChecksumFailed)
	case errors.Is(err, hypeerrors.ErrUpdateProvenance):
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateProvenance, messages.UpdateProvenanceFailed)
	case errors.Is(err, hypeerrors.ErrUpdateBusy):
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateBusy, messages.UpdateBusy)
	default:
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, messages.UpdateInstallFailed)
	}
}
