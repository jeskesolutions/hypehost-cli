package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

func readUserConfig(messages i18n.Messages) (config.Settings, error) {
	// The configuration is optional for commands that can run from defaults
	// and environment variables, even when there is no user config directory.
	path, _ := config.Path()
	settings, err := config.Read(path)

	if err != nil {
		return config.Settings{}, configError(messages, path, err)
	}

	return settings, nil
}

func newConfigCommand(messages i18n.Messages) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: messages.ConfigHelp,
		Args:  noArgs(messages),
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.Path()

			if err != nil {
				return configError(messages, path, err)
			}

			settings, err := config.Read(path)

			if err != nil {
				return configError(messages, path, err)
			}

			format, err := configReturnFormat(cmd, settings.ReturnType, messages)

			if err != nil {
				return err
			}

			if err := showCommandBanner(cmd, messages, format != ""); err != nil {
				return err
			}

			return showConfig(cmd, messages, path, settings, messages.ConfigTitle, format)
		},
	}
	cmd.AddCommand(newConfigSetCommand(messages))

	return cmd
}

func newConfigSetCommand(messages i18n.Messages) *cobra.Command {
	var url, returnType, language string
	var saveToken, protectToken, logToFile bool
	cmd := &cobra.Command{
		Use:   "set",
		Short: messages.ConfigSetHelp,
		Args:  noArgs(messages),
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.Path()

			if err != nil {
				return configError(messages, path, err)
			}

			setURL := cmd.Flags().Changed("url")

			if setURL {
				url = strings.TrimSpace(url)
				endpoint, err := api.ParseBaseURL(url)

				if err != nil || endpoint.User != nil {
					return &hypeerrors.Error{Kind: hypeerrors.ErrInvalidURL, Message: messages.InvalidURL, Cause: err}
				}
			}

			setReturnType := cmd.Flags().Changed("return-type")

			if setReturnType && !config.ValidReturnType(returnType) {
				return hypeerrors.New(hypeerrors.ErrInvalidInput, fmt.Sprintf(messages.InvalidReturnType, returnType))
			}

			setLanguage := cmd.Flags().Changed("language")
			locale := i18n.NormalizeLocale(language)

			if setLanguage && locale == "" {
				return hypeerrors.New(hypeerrors.ErrInvalidInput, fmt.Sprintf(messages.InvalidLanguage, language))
			}

			settings, err := config.Read(path)

			if err != nil {
				return configError(messages, path, err)
			}

			savedFormat := settings.ReturnType

			if setReturnType {
				savedFormat = returnType
			}

			// Use one format for the banner and result, even if another process
			// updates the config while the command is prompting for a token.
			format, err := configReturnFormat(cmd, savedFormat, messages)

			if err != nil {
				return err
			}

			if err := showCommandBanner(cmd, messages, format != ""); err != nil {
				return err
			}

			protected := settings.EncryptedToken != ""
			protect := protected

			if cmd.Flags().Changed("protect-token") {
				protect = protectToken
			}

			updateToken := saveToken || protect != protected
			var token, encrypted string

			// Collect secrets before taking the config lock so other commands can
			// update settings while the user answers the prompts.
			if updateToken {
				token, encrypted, err = tokenForStorage(cmd, messages, settings, saveToken, protect)

				if err != nil {
					return err
				}
			}

			previous := settings
			settings, err = config.Update(cmd.Context(), path, func(settings *config.Settings) error {
				if updateToken {
					// Reject a credential update based on a stale token snapshot.
					if settings.Token != previous.Token || settings.EncryptedToken != previous.EncryptedToken {
						return hypeerrors.ErrTokenChanged
					}

					settings.Token = token
					settings.EncryptedToken = encrypted
				}

				if setURL {
					settings.URL = url
				}

				if setReturnType {
					settings.ReturnType = returnType
				}

				if setLanguage {
					settings.Language = locale
				}

				if cmd.Flags().Changed("log-to-file") {
					settings.LogToFile = logToFile
				}

				return nil
			})

			if err != nil {
				return configError(messages, path, err)
			}

			return showConfig(cmd, messages, path, settings, messages.ConfigSaved, format)
		},
	}
	cmd.Flags().StringVar(&url, "url", "", messages.ConfigURLFlag)
	cmd.Flags().StringVar(&returnType, "return-type", "", messages.ConfigReturnFlag)
	cmd.Flags().StringVar(&language, "language", "", messages.ConfigLanguageFlag)
	cmd.Flags().BoolVar(&saveToken, "token", false, messages.ConfigTokenFlag)
	cmd.Flags().BoolVar(&protectToken, "protect-token", false, messages.ConfigProtectTokenFlag)
	cmd.Flags().BoolVar(&logToFile, "log-to-file", false, messages.ConfigLogFileFlag)

	return cmd
}

func configError(messages i18n.Messages, path string, err error) error {
	switch {
	case errors.Is(err, hypeerrors.ErrConfigPath):
		return hypeerrors.Wrap(err, hypeerrors.ErrConfigPath, messages.ConfigPathFailed)
	case errors.Is(err, hypeerrors.ErrReadConfig):
		return hypeerrors.Wrap(err, hypeerrors.ErrReadConfig, fmt.Sprintf(messages.ConfigReadFailed, path))
	case errors.Is(err, hypeerrors.ErrTokenChanged):
		return hypeerrors.Wrap(err, hypeerrors.ErrTokenChanged, messages.ConfigTokenChanged)
	default:
		return hypeerrors.Wrap(err, hypeerrors.ErrWriteConfig, fmt.Sprintf(messages.ConfigSaveFailed, path))
	}
}

func readTokenForConfig(cmd *cobra.Command, messages i18n.Messages) (string, error) {
	if token := envAPIToken(); token != "" {
		return token, nil
	}

	values, err := promptSecrets(cmd, messages, messages.TokenRequired, messages.TokenPrompt)

	if err != nil {
		return "", err
	}

	token := strings.TrimSpace(values[0])

	if token == "" {
		return "", hypeerrors.New(hypeerrors.ErrInputRequired, messages.TokenRequired)
	}

	return token, nil
}

func tokenForStorage(
	cmd *cobra.Command,
	messages i18n.Messages,
	settings config.Settings,
	replaceToken, protect bool,
) (plain, encrypted string, err error) {
	var token string

	if replaceToken || !settings.HasToken() {
		token, err = readTokenForConfig(cmd, messages)
	} else {
		token, err = savedAPIToken(cmd, settings, messages)
	}

	if err != nil {
		return "", "", err
	}

	if !protect {
		return token, "", nil
	}

	passphrase := os.Getenv(passphraseEnv)

	if passphrase == "" {
		values, err := promptSecrets(cmd, messages, messages.PassphraseRequired, messages.PassphrasePrompt, messages.PassphraseConfirm)

		if err != nil {
			return "", "", err
		}

		if values[0] != values[1] {
			return "", "", hypeerrors.New(hypeerrors.ErrInvalidInput, messages.PassphraseMismatch)
		}

		passphrase = values[0]
	}

	encrypted, err = config.EncryptToken(token, passphrase)

	if err != nil {
		return "", "", hypeerrors.Wrap(err, hypeerrors.ErrEncryptToken, messages.EncryptFailed)
	}

	return "", encrypted, nil
}

type configSummary struct {
	Path           string `json:"path"`
	URL            string `json:"url"`
	ReturnType     string `json:"return_type"`
	Language       string `json:"language,omitempty"`
	LogToFile      bool   `json:"log_to_file"`
	TokenSaved     bool   `json:"token_saved"`
	TokenProtected bool   `json:"token_protected"`
}

func configReturnFormat(cmd *cobra.Command, savedFormat string, messages i18n.Messages) (string, error) {
	if !config.ValidReturnType(savedFormat) {
		savedFormat = config.DefaultReturnType
	}

	return returnFormat(cmd, savedFormat, messages)
}

func showConfig(
	cmd *cobra.Command,
	messages i18n.Messages,
	path string,
	settings config.Settings,
	title string,
	format string,
) error {
	summary := configSummary{
		Path:           path,
		URL:            settings.URL,
		ReturnType:     settings.ReturnType,
		Language:       settings.Language,
		LogToFile:      settings.LogToFile,
		TokenSaved:     settings.HasToken(),
		TokenProtected: settings.EncryptedToken != "",
	}

	if format != "" {
		return writeStructured(cmd.OutOrStdout(), format, summary, messages)
	}

	return showTerminal(cmd.Context(), cmd.OutOrStdout(), messages, "", func(_ context.Context, styled bool) (string, error) {
		header := title

		if styled {
			color := accent

			if title == messages.ConfigSaved {
				color = success
			}

			header = color + header + reset
		}

		lines := []string{
			header,
			"  " + messages.ConfigFile + "  " + displayString(summary.Path),
			"  URL  " + displayString(summary.URL),
			"  " + messages.ConfigFormat + "  " + displayString(summary.ReturnType),
		}

		if summary.Language != "" {
			lines = append(lines, "  "+messages.ConfigLanguage+"  "+displayString(summary.Language))
		}

		if summary.LogToFile {
			lines = append(lines, "  "+messages.ConfigLogFileEnabled)
		} else {
			lines = append(lines, "  "+messages.ConfigLogFileDisabled)
		}

		switch {
		case summary.TokenProtected:
			lines = append(lines, "  "+messages.ConfigTokenProtected)
		case summary.TokenSaved:
			lines = append(lines, "  "+messages.ConfigTokenSaved)
		default:
			lines = append(lines, "  "+messages.ConfigTokenAbsent)
		}

		return strings.Join(lines, "\n"), nil
	})
}
