// Package cli builds the command tree and handles terminal input and output.
package cli

import (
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
	var language string

	if path, err := config.Path(); err == nil {
		if settings, err := config.Read(path); err == nil {
			language = settings.Language
		}
	}

	messages, err := i18n.Current(language)

	if err != nil {
		return err
	}

	cobra.MousetrapHelpText = messages.OpenInTerminal + "\n"

	return newRootCommand(messages).Execute()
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
				return nil
			}

			return writeStructured(
				cmd.OutOrStdout(),
				prepared.format,
				map[string]string{"banner": logo},
				prepared.messages,
			)
		},
	}
	root.PersistentFlags().String("return", "", messages.ReturnOption)
	root.AddCommand(newMeCommand(messages), newConfigCommand(messages), newUpdateCommand(messages))
	addAPICommands(root, messages)
	localizeCobra(root, messages)

	return root
}
