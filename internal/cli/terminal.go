package cli

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"
	"github.com/spf13/cobra"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

const (
	accent     = "\x1b[1;36m"
	success    = "\x1b[1;32m"
	failure    = "\x1b[1;31m"
	warning    = "\x1b[1;33m"
	debugColor = "\x1b[1;35m"
	dim        = "\x1b[2m"
	reset      = "\x1b[0m"

	spinnerInterval = 90 * time.Millisecond
)

var spinnerFrames = [...]string{"◐", "◓", "◑", "◒"}

type terminalTick struct{}

type terminalResult struct {
	text string
	err  error
}

type terminalModel struct {
	load    tea.Cmd
	loading string
	frame   int
	result  terminalResult
}

func (m terminalModel) Init() tea.Cmd {
	if m.load == nil {
		return tea.Sequence(tea.Println(m.result.text), tea.Quit)
	}

	return tea.Batch(m.load, spin())
}

func (m terminalModel) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case terminalTick:
		if m.load != nil {
			m.frame = (m.frame + 1) % len(spinnerFrames)

			return m, spin()
		}
	case terminalResult:
		m.load = nil
		m.result = msg

		if msg.err != nil {
			return m, tea.Quit
		}

		return m, tea.Sequence(tea.Println(msg.text), tea.Quit)
	}

	return m, nil
}

func (m terminalModel) View() tea.View {
	if m.load == nil {
		return tea.NewView("")
	}

	return tea.NewView(accent + spinnerFrames[m.frame] + reset + " " + m.loading)
}

func spin() tea.Cmd {
	return tea.Tick(spinnerInterval, func(time.Time) tea.Msg { return terminalTick{} })
}

// showTerminal renders plain text for redirected output and styled content for
// an active menu. Direct terminal commands use their own Bubble Tea renderer.
func showTerminal(
	ctx context.Context,
	out io.Writer,
	messages i18n.Messages,
	loading string,
	render func(context.Context, bool) (string, error),
) error {
	_, inMenu := out.(*menuRun)

	if inMenu || !isTerminal(out) {
		text, err := render(ctx, inMenu)

		if err != nil {
			return err
		}

		if _, err := fmt.Fprintln(out, tea.NewView(text).Content); err != nil {
			return hypeerrors.Wrap(err, hypeerrors.ErrOutput, messages.WriteFailed)
		}

		return nil
	}

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	model := terminalModel{loading: loading}

	if loading == "" {
		text, err := render(ctx, true)

		if err != nil {
			return err
		}

		model.result.text = text
	} else {
		model.load = func() tea.Msg {
			text, err := render(ctx, true)

			return terminalResult{text: text, err: err}
		}
	}

	result, err := tea.NewProgram(model, tea.WithContext(ctx), tea.WithOutput(out), tea.WithInput(nil)).Run()

	if errors.Is(err, tea.ErrInterrupted) || errors.Is(err, context.Canceled) {
		return hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, messages.Interrupted)
	}

	if err != nil {
		return hypeerrors.Wrap(err, hypeerrors.ErrOutput, messages.WriteFailed)
	}

	return result.(terminalModel).result.err
}

func runPrompt(cmd *cobra.Command, model tea.Model) error {
	if run := menuRunFor(cmd); run != nil {
		return run.prompt(model)
	}

	_, err := tea.NewProgram(model,
		tea.WithContext(cmd.Context()),
		tea.WithInput(cmd.InOrStdin()),
		tea.WithOutput(cmd.ErrOrStderr()),
	).Run()

	return err
}

func isTerminal(stream any) bool {
	terminal, ok := stream.(interface{ Fd() uintptr })

	return ok && term.IsTerminal(terminal.Fd())
}

func showNotice(ctx context.Context, out io.Writer, messages i18n.Messages, color, text string) error {
	return showTerminal(ctx, out, messages, "", func(_ context.Context, styled bool) (string, error) {
		if styled {
			text = color + text + reset
		}

		return text, nil
	})
}

// PrintError renders unreported command failures on stderr.
func PrintError(err error) {
	if isReportedError(err) {
		return
	}

	text := displayString(err.Error())

	if err := showNotice(context.Background(), os.Stderr, i18n.Messages{}, failure, text); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, tea.NewView(text).Content)
	}
}
