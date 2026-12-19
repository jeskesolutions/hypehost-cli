package cli

import (
	"context"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

type preparedCommand struct {
	settings config.Settings
	messages i18n.Messages
	format   string
}

// prepareCommand resolves configuration and output before a command runs.
// First-run setup requires all three streams to be terminals. An explicit
// structured --return flag bypasses setup.
func prepareCommand(cmd *cobra.Command, messages i18n.Messages) (preparedCommand, error) {
	settings, err := readUserConfig(messages)

	if err != nil {
		return preparedCommand{}, err
	}

	root := !cmd.HasParent()
	defaultFormat := settings.ReturnType

	if root {
		// The root displays help in text unless --return selects a format.
		defaultFormat = config.DefaultReturnType
	}

	format, err := returnFormat(cmd, defaultFormat, messages)

	if err != nil {
		return preparedCommand{}, err
	}

	prepared := preparedCommand{settings: settings, messages: messages, format: format}

	interactive := interactiveTerminal(cmd)
	machineRequested := format != "" && cmd.Flags().Changed("return")
	needsLanguage, needsToken := prepared.setupRequirements()
	setup := interactive && !machineRequested && (needsLanguage || needsToken)

	if err := showCommandBanner(cmd, messages, format != ""); err != nil {
		return preparedCommand{}, err
	}

	if setup {
		if err := prepared.setup(cmd, needsLanguage, needsToken); err != nil {
			return preparedCommand{}, err
		}
	}

	if root && interactive && !machineRequested && prepared.needsTokenUnlock() {
		if _, err := prepared.tokenForCommand(cmd); err != nil {
			return preparedCommand{}, err
		}
	}

	return prepared, nil
}

func interactiveTerminal(cmd *cobra.Command) bool {
	return menuRunFor(cmd) != nil ||
		isTerminal(cmd.InOrStdin()) && isTerminal(cmd.OutOrStdout()) && isTerminal(cmd.ErrOrStderr())
}

func (p preparedCommand) setupRequirements() (language, token bool) {
	return i18n.ConfiguredLocale(p.settings.Language) == "", envAPIToken() == "" && !p.settings.HasToken()
}

func (p preparedCommand) needsTokenUnlock() bool {
	return p.settings.EncryptedToken != "" && envAPIToken() == ""
}

func (p *preparedCommand) setup(cmd *cobra.Command, needsLanguage, needsToken bool) error {
	path, err := config.Path()

	if err != nil {
		return configError(p.messages, path, err)
	}

	intro := p.messages.SetupIntro

	switch {
	case !needsLanguage:
		intro = p.messages.SetupIntroToken
	case !needsToken:
		intro = p.messages.SetupIntroLanguage
	}

	if err := showSetupText(cmd, p.messages, p.messages.SetupTitle+"\n"+intro); err != nil {
		return err
	}

	var language, token string

	if needsLanguage {
		language, err = chooseLanguage(cmd, p.messages)

		if err != nil {
			return err
		}

		p.messages, err = i18n.Load(language)

		if err != nil {
			return err
		}
	}

	if needsToken {
		if err := guideTokenCreation(cmd, p.messages, p.settings.APIURL()); err != nil {
			return err
		}

		token, err = readTokenForConfig(cmd, p.messages)

		if err != nil {
			return err
		}
	}

	p.settings, err = config.Update(cmd.Context(), path, func(settings *config.Settings) error {
		if language != "" {
			settings.Language = language
		}

		if token != "" && !settings.HasToken() {
			settings.Token = token
		}

		return nil
	})

	if err != nil {
		return configError(p.messages, path, err)
	}

	return showNotice(cmd.Context(), cmd.ErrOrStderr(), p.messages, success, p.messages.SetupComplete)
}

func guideTokenCreation(cmd *cobra.Command, messages i18n.Messages, apiURL string) error {
	link, err := tokenPageURL(apiURL)

	if err != nil {
		return hypeerrors.Wrap(err, hypeerrors.ErrInvalidURL, messages.InvalidURL)
	}

	guide := strings.Join([]string{messages.SetupTokenTitle, link, "", messages.SetupTokenGuide}, "\n")

	if err := showSetupText(cmd, messages, guide); err != nil {
		return err
	}

	if err := openBrowser(link); err != nil {
		return showNotice(cmd.Context(), cmd.ErrOrStderr(), messages, warning, messages.SetupBrowserFailed)
	}

	return nil
}

// tokenPageURL maps the API base URL to the token settings page, retaining any
// deployment path prefix before /api/client.
func tokenPageURL(apiURL string) (string, error) {
	endpoint, err := api.ParseBaseURL(apiURL)

	if err != nil {
		return "", err
	}

	endpoint.Path = strings.TrimSuffix(strings.TrimRight(endpoint.Path, "/"), "/api/client")
	endpoint.RawPath = strings.TrimSuffix(strings.TrimRight(endpoint.RawPath, "/"), "/api/client")
	endpoint.User = nil
	endpoint.RawQuery = ""
	endpoint.ForceQuery = false
	endpoint.Fragment = ""
	endpoint.RawFragment = ""

	return endpoint.JoinPath("user", "api-tokens").String(), nil
}

func showSetupText(cmd *cobra.Command, messages i18n.Messages, text string) error {
	return showTerminal(cmd.Context(), cmd.ErrOrStderr(), messages, "", func(_ context.Context, styled bool) (string, error) {
		if styled {
			title, rest, _ := strings.Cut(text, "\n")

			if rest != "" {
				return accent + title + reset + "\n" + rest, nil
			}

			return accent + title + reset, nil
		}

		return text, nil
	})
}
