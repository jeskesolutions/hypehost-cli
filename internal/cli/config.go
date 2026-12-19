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
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

func readUserConfig(messages i18n.Messages) (config.Settings, error) {
	// The configuration is optional for commands that can run from defaults
	// and environment variables, even when there is no user config directory.
	path, _ := config.Path()
	settings, err := config.Read(path)
	if err != nil {
		return config.Settings{}, fmt.Errorf(messages.ConfigReadFailed, path)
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
				return errors.New(messages.ConfigPathFailed)
			}
			settings, err := config.Read(path)
			if err != nil {
				return fmt.Errorf(messages.ConfigReadFailed, path)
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
	var saveToken bool
	cmd := &cobra.Command{
		Use:   "set",
		Short: messages.ConfigSetHelp,
		Args:  noArgs(messages),
		RunE: func(cmd *cobra.Command, _ []string) error {
			path, err := config.Path()
			if err != nil {
				return errors.New(messages.ConfigPathFailed)
			}
			setURL := cmd.Flags().Changed("url")
			if setURL {
				url = strings.TrimSpace(url)
				endpoint, err := api.ParseBaseURL(url)
				if err != nil || endpoint.User != nil {
					return errors.New(messages.InvalidURL)
				}
			}
			setReturnType := cmd.Flags().Changed("return-type")
			if setReturnType && !config.ValidReturnType(returnType) {
				return fmt.Errorf(messages.InvalidReturnType, returnType)
			}
			setLanguage := cmd.Flags().Changed("language")
			locale := i18n.NormalizeLocale(language)
			if setLanguage && locale == "" {
				return fmt.Errorf(messages.InvalidLanguage, language)
			}
			settings, err := config.Read(path)
			if err != nil {
				return fmt.Errorf(messages.ConfigReadFailed, path)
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
			var encrypted string
			if saveToken {
				_, encrypted, err = tokenForConfig(cmd, messages)
				if err != nil {
					return err
				}
			}

			settings, err = config.Update(cmd.Context(), path, func(settings *config.Settings) {
				if setURL {
					settings.URL = url
				}
				if setReturnType {
					settings.ReturnType = returnType
				}
				if setLanguage {
					settings.Language = locale
				}
				if saveToken {
					settings.EncryptedToken = encrypted
				}
			})
			if errors.Is(err, config.ErrReadConfig) {
				return fmt.Errorf(messages.ConfigReadFailed, path)
			}
			if err != nil {
				return fmt.Errorf(messages.ConfigSaveFailed, path)
			}
			return showConfig(cmd, messages, path, settings, messages.ConfigSaved, format)
		},
	}
	cmd.Flags().StringVar(&url, "url", "", messages.ConfigURLFlag)
	cmd.Flags().StringVar(&returnType, "return-type", "", messages.ConfigReturnFlag)
	cmd.Flags().StringVar(&language, "language", "", messages.ConfigLanguageFlag)
	cmd.Flags().BoolVar(&saveToken, "token", false, messages.ConfigTokenFlag)
	return cmd
}

func tokenForConfig(cmd *cobra.Command, messages i18n.Messages) (token, encrypted string, err error) {
	token = envAPIToken()
	if token == "" {
		values, err := promptSecrets(cmd, messages, messages.TokenRequired, messages.TokenPrompt)
		if err != nil {
			return "", "", err
		}
		token = strings.TrimSpace(values[0])
		if token == "" {
			return "", "", errors.New(messages.TokenRequired)
		}
	}
	passphrase := os.Getenv(passphraseEnv)
	if passphrase == "" {
		values, err := promptSecrets(cmd, messages, messages.PassphraseRequired, messages.PassphrasePrompt, messages.PassphraseConfirm)
		if err != nil {
			return "", "", err
		}
		if values[0] != values[1] {
			return "", "", errors.New(messages.PassphraseMismatch)
		}
		passphrase = values[0]
	}
	encrypted, err = config.EncryptToken(token, passphrase)
	if err != nil {
		return "", "", errors.New(messages.EncryptFailed)
	}
	return token, encrypted, nil
}

type configSummary struct {
	Path       string `json:"path"`
	URL        string `json:"url"`
	ReturnType string `json:"return_type"`
	Language   string `json:"language,omitempty"`
	TokenSaved bool   `json:"token_saved"`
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
		Path:       path,
		URL:        settings.URL,
		ReturnType: settings.ReturnType,
		Language:   settings.Language,
		TokenSaved: settings.EncryptedToken != "",
	}
	if format != "" {
		return writeStructured(cmd.OutOrStdout(), format, summary, messages)
	}

	return showTerminal(cmd.Context(), cmd.OutOrStdout(), messages, "", func(_ context.Context, styled bool) (string, error) {
		header := title
		if styled {
			header = accent + header + reset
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
		if summary.TokenSaved {
			lines = append(lines, "  "+messages.ConfigTokenSaved)
		} else {
			lines = append(lines, "  "+messages.ConfigTokenAbsent)
		}
		return strings.Join(lines, "\n"), nil
	})
}
