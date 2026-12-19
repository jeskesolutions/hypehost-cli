// Package cli builds the command tree and handles terminal input and output.
package cli

import (
	"os"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

// The symbol is adapted from https://hypehost.com.br/images/logo.png.
// The lettering uses FIGlet's Big font.
const logo = `    ##                 _    _                  _    _           _
  ######    ###       | |  | |                | |  | |         | |
####    ##   ####     | |__| |_   _ _ __   ___| |__| | ___  ___| |_
 #       ##    ###    |  __  | | | | '_ \ / _ \  __  |/ _ \/ __| __|
    ###    ##         | |  | | |_| | |_) |  __/ |  | | (_) \__ \ |_
  ####    #####       |_|  |_|\__, | .__/ \___|_|  |_|\___/|___/\__|
 ###    ##   ###               __/ | |
       #       ##             |___/|_|`

// Execute loads the active language and runs the command selected by the arguments.
func Execute() error {
	path, _ := config.Path()
	settings, _ := config.Read(path)
	messages, err := i18n.Current(settings.Language)

	if err != nil {
		return err
	}

	cobra.MousetrapHelpText = messages.OpenInTerminal + "\n"
	root := newRootCommand(messages)

	if len(os.Args) == 1 && interactiveTerminal(root) {
		return runCommandMenu(root, path, messages)
	}

	return executeWithLogs(root, path, settings.LogToFile, messages)
}

func newRootCommand(messages i18n.Messages) *cobra.Command {
	root := &cobra.Command{
		Use:           "hypehost-cli",
		Short:         messages.Root,
		Args:          noArgs(messages),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			prepared, err := prepareCommand(cmd, messages)

			if err != nil {
				return err
			}

			if prepared.format == "" {
				// Setup may change the language. prepareCommand already printed the banner.
				help := newRootCommand(prepared.messages)
				help.SetHelpFunc(nil)
				help.SetOut(cmd.OutOrStdout())
				help.SetErr(cmd.ErrOrStderr())

				return help.Help()
			}

			choices := commandMenuLevel(cmd).choices
			commands := make([]string, 0, len(choices))

			for _, choice := range choices {
				commands = append(commands, choice.command.Name())
			}

			return writeStructured(cmd.OutOrStdout(), prepared.format, map[string][]string{"commands": commands}, prepared.messages)
		},
	}
	root.PersistentFlags().String("return", "", messages.ReturnOption)
	root.PersistentFlags().Bool("debug", false, messages.DebugFlag)
	root.AddCommand(newMeCommand(messages), newConfigCommand(messages), newUpdateCommand(messages), newUninstallCommand(messages))
	addAPICommands(root, messages)
	localizeCobra(root, messages)

	return root
}
