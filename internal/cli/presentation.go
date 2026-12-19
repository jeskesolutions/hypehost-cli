package cli

import (
	"errors"
	"fmt"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

const usageTemplate = `%s:{{if .Runnable}}
  {{.UseLine}}{{if .HasAvailableFlags}} [%s]{{end}}{{end}}{{if .HasAvailableSubCommands}}
  {{.CommandPath}} [%s]

%s:{{range .Commands}}{{if or .IsAvailableCommand (eq .Name "help")}}
  {{rpad .Name .NamePadding}} {{.Short}}{{end}}{{end}}{{end}}{{if .HasAvailableFlags}}

%s:
{{.Flags.FlagUsages | trimTrailingWhitespaces}}{{end}}{{if .HasAvailableSubCommands}}

%s{{end}}
`

func localizeCobra(root *cobra.Command, messages i18n.Messages) {
	commandHelp := fmt.Sprintf(messages.UseHelp, "{{.CommandPath}} ["+messages.Command+"] --help")
	root.SetUsageTemplate(fmt.Sprintf(usageTemplate,
		messages.Usage, messages.Options, messages.Command, messages.Commands, messages.Options, commandHelp,
	))
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return optionError(messages, err)
	})
	defaultHelp := root.HelpFunc()
	root.SetHelpFunc(func(cmd *cobra.Command, args []string) {
		format, _ := returnFormat(cmd, config.DefaultReturnType, messages)

		if err := showCommandBanner(cmd, messages, format != ""); err != nil {
			cmd.PrintErrln(err)

			return
		}

		defaultHelp(cmd, args)
	})

	root.InitDefaultHelpCmd()
	help, _, _ := root.Find([]string{"help"})
	help.Use = "help [" + messages.Command + "]"
	help.Short = messages.Help
	help.Long = ""
	help.Run = nil
	help.RunE = func(cmd *cobra.Command, args []string) error {
		target, remaining, err := root.Find(args)

		if err != nil {
			return err
		}

		if err := noArgs(messages)(target, remaining); err != nil {
			return err
		}

		target.SetContext(cmd.Context())

		return target.Help()
	}

	root.InitDefaultCompletionCmd()
	completion, _, _ := root.Find([]string{"completion"})
	completion.Short = messages.Completion
	completion.Long = ""
	completion.Args = noArgs(messages)
	sessionCommands := map[string]string{
		"bash":       "source <(%s completion bash)",
		"zsh":        "source <(%s completion zsh)",
		"fish":       "%s completion fish | source",
		"powershell": "%s completion powershell | Out-String | Invoke-Expression",
	}

	for _, shell := range completion.Commands() {
		shell.Short = fmt.Sprintf(messages.ShellCompletion, shell.Name())
		sessionCommand := fmt.Sprintf(sessionCommands[shell.Name()], root.Name())
		shell.Long = shell.Short + "\n\n" + fmt.Sprintf(messages.ShellLoad, sessionCommand)
		shell.Args = noArgs(messages)

		if flag := shell.Flags().Lookup("no-descriptions"); flag != nil {
			flag.Usage = messages.NoDescriptions
		}

		generate := shell.RunE
		shell.RunE = func(cmd *cobra.Command, args []string) error {
			format, _ := returnFormat(cmd, config.DefaultReturnType, messages)

			if format == "" && isTerminalDisplay(cmd.OutOrStdout()) && isTerminalDisplay(cmd.ErrOrStderr()) {
				if err := showBanner(cmd.Context(), cmd.ErrOrStderr(), messages); err != nil {
					return err
				}
			}

			if err := generate(cmd, args); err != nil {
				return hypeerrors.Wrap(err, hypeerrors.ErrOutput, messages.WriteFailed)
			}

			return nil
		}
	}

	localizeHelpFlags(root, messages)
}

func localizeHelpFlags(cmd *cobra.Command, messages i18n.Messages) {
	cmd.DisableFlagsInUseLine = true
	cmd.InitDefaultHelpFlag()
	cmd.Flags().Lookup("help").Usage = messages.HelpFlag

	for _, child := range cmd.Commands() {
		localizeHelpFlags(child, messages)
	}
}

func noArgs(messages i18n.Messages) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if len(args) != 0 {
			return hypeerrors.New(hypeerrors.ErrInvalidInput, fmt.Sprintf(messages.UnknownCommand, args[0], cmd.CommandPath()))
		}

		return nil
	}
}

func optionError(messages i18n.Messages, err error) error {
	var unknown *pflag.NotExistError
	var missing *pflag.ValueRequiredError
	var invalid *pflag.InvalidValueError
	message := messages.InvalidOption

	switch {
	case errors.As(err, &unknown):
		message = fmt.Sprintf(messages.UnknownOption, optionName(unknown.GetSpecifiedName(), unknown.GetSpecifiedShortnames()))
	case errors.As(err, &missing):
		message = fmt.Sprintf(messages.OptionNeedsValue, optionName(missing.GetSpecifiedName(), missing.GetSpecifiedShortnames()))
	case errors.As(err, &invalid):
		message = fmt.Sprintf(messages.InvalidOptionValue, invalid.GetValue(), "--"+invalid.GetFlag().Name)
	}

	return hypeerrors.Wrap(err, hypeerrors.ErrInvalidInput, message)
}

func optionName(name, shorthands string) string {
	if shorthands != "" {
		return "-" + name
	}

	return "--" + name
}
