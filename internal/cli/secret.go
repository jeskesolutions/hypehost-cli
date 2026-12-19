package cli

import (
	"context"
	"errors"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

type secretPrompt struct {
	labels   []string
	values   []string
	input    []rune
	canceled bool
	rawPaste bool
}

func (m *secretPrompt) Init() tea.Cmd { return nil }

func (m *secretPrompt) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if m.canceled || len(m.values) == len(m.labels) {
		return m, nil
	}

	switch msg := msg.(type) {
	case tea.KeyPressMsg:
		switch msg.String() {
		case "esc", "ctrl+c", "ctrl+d":
			m.canceled = true
			clear(m.input)
			clear(m.values)

			return m, tea.Quit
		case "enter":
			if len(m.input) != 0 {
				m.values = append(m.values, string(m.input))
				clear(m.input)
				m.input = m.input[:0]

				if len(m.values) == len(m.labels) {
					return m, tea.Quit
				}
			}
		case "backspace":
			if n := len(m.input); n != 0 {
				m.input[n-1] = 0
				m.input = m.input[:n-1]
			}
		case "ctrl+u":
			clear(m.input)
			m.input = m.input[:0]
		default:
			m.appendText(msg.Key().Text)
		}
	case tea.PasteMsg:
		if m.rawPaste {
			m.input = append(m.input, []rune(msg.Content)...)
		} else {
			m.appendText(msg.Content)
		}
	}

	return m, nil
}

func (m *secretPrompt) appendText(text string) {
	for _, r := range text {
		if !unicode.IsControl(r) {
			m.input = append(m.input, r)
		}
	}
}

func (m *secretPrompt) View() tea.View {
	if m.canceled || len(m.values) == len(m.labels) {
		return tea.NewView("")
	}

	masked := strings.Repeat("•", min(len(m.input), 16))

	return tea.NewView(accent + m.labels[len(m.values)] + reset + "  " + masked)
}

// promptSecrets collects masked values in label order. Interactive prompts use
// stderr so they can run alongside structured output on stdout.
func promptSecrets(cmd *cobra.Command, messages i18n.Messages, unavailable string, labels ...string) ([]string, error) {
	return collectSecrets(cmd, messages, unavailable, &secretPrompt{labels: labels})
}

func collectSecrets(cmd *cobra.Command, messages i18n.Messages, unavailable string, model *secretPrompt) ([]string, error) {
	if menuRunFor(cmd) == nil {
		if !isTerminal(cmd.InOrStdin()) || !isTerminal(cmd.ErrOrStderr()) {
			return nil, hypeerrors.New(hypeerrors.ErrInputRequired, unavailable)
		}

		defer func() { clear(model.input) }()
	}

	err := runPrompt(cmd, model)

	// The menu owns the model until it completes. A canceled wait may return
	// before the menu has dismissed the prompt.
	if errors.Is(err, tea.ErrInterrupted) || errors.Is(err, context.Canceled) || (err == nil && model.canceled) {
		return nil, &hypeerrors.Error{Kind: hypeerrors.ErrInterrupted, Message: messages.Interrupted, Cause: err}
	}

	if err != nil {
		return nil, hypeerrors.Wrap(err, hypeerrors.ErrReadInput, unavailable)
	}

	return model.values, nil
}
