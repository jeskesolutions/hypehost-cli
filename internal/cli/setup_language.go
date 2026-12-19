package cli

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

var setupLanguages = [...]struct {
	code string
	name string
}{
	{code: "pt-BR", name: "português brasileiro"},
	{code: "es", name: "español"},
	{code: "en", name: "english"},
}

type languagePrompt struct {
	messages i18n.Messages
	index    int
	selected string
	done     bool
}

func (m *languagePrompt) Init() tea.Cmd { return nil }

func (m *languagePrompt) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	key, ok := msg.(tea.KeyPressMsg)

	if !ok {
		return m, nil
	}

	switch key.String() {
	case "up":
		m.index = max(0, m.index-1)
	case "down":
		m.index = min(len(setupLanguages)-1, m.index+1)
	case "enter":
		m.selected = setupLanguages[m.index].code
		m.done = true

		return m, tea.Quit
	case "esc", "ctrl+c", "ctrl+d":
		m.done = true

		return m, tea.Quit
	}

	return m, nil
}

func (m *languagePrompt) View() tea.View {
	if m.done {
		return tea.NewView("")
	}

	lines := []string{accent + m.messages.SetupLanguage + reset, ""}

	for index, language := range setupLanguages {
		if index == m.index {
			lines = append(lines, accent+"› "+language.name+reset)
			continue
		}

		lines = append(lines, "  "+language.name)
	}

	lines = append(lines, "", dim+m.messages.SetupLanguageHint+reset)

	return tea.NewView(strings.Join(lines, "\n"))
}

func chooseLanguage(cmd *cobra.Command, messages i18n.Messages) (string, error) {
	prompt := &languagePrompt{messages: messages}
	preferred := i18n.Locale("")

	for index, language := range setupLanguages {
		if language.code == preferred {
			prompt.index = index
			break
		}
	}

	program := tea.NewProgram(
		prompt,
		tea.WithContext(cmd.Context()),
		tea.WithInput(cmd.InOrStdin()),
		tea.WithOutput(cmd.ErrOrStderr()),
	)
	_, err := program.Run()

	if errors.Is(err, tea.ErrInterrupted) || errors.Is(err, context.Canceled) {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, messages.Interrupted)
	}

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrOutput, messages.WriteFailed)
	}

	if prompt.selected == "" {
		return "", hypeerrors.New(hypeerrors.ErrInterrupted, messages.Interrupted)
	}

	return prompt.selected, nil
}
