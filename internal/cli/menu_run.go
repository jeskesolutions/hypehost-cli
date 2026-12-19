package cli

import (
	"context"
	"io"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

type menuText string
type menuBanner struct{}

type menuTick struct{ run *menuRun }

type menuResult struct {
	err      error
	messages *i18n.Messages
	service  string
}

// menuRun keeps command I/O off the terminal while the menu owns the screen.
// A single worker owns the Cobra tree and closes events after storing its result.
type menuRun struct {
	ctx    context.Context
	cancel context.CancelFunc
	events chan tea.Msg
	done   chan struct{}
	result menuResult
}

func startMenuRun(parent context.Context, work func(*menuRun) menuResult) *menuRun {
	ctx, cancel := context.WithCancel(parent)
	run := &menuRun{ctx: ctx, cancel: cancel, events: make(chan tea.Msg), done: make(chan struct{})}

	go func() {
		defer close(run.events)
		defer close(run.done)
		run.result = work(run)
	}()

	return run
}

func (run *menuRun) execute(path string, args []string, messages i18n.Messages) menuResult {
	settings, _ := config.Read(path)
	// Each run starts with fresh flags and command callbacks.
	root := run.commandRoot(messages)
	root.SetArgs(args)
	result := menuResult{err: executeWithLogs(root, path, settings.LogToFile, messages)}
	updated, err := config.Read(path)

	if err == nil && i18n.Locale(updated.Language) != i18n.Locale(settings.Language) {
		if localized, err := i18n.Current(updated.Language); err == nil {
			result.messages = &localized
		}
	}

	return result
}

func (run *menuRun) commandRoot(messages i18n.Messages) *cobra.Command {
	root := newRootCommand(messages)
	root.SetContext(run.ctx)
	root.SetIn(strings.NewReader(""))
	root.SetOut(run)
	root.SetErr(run)

	return root
}

func (run *menuRun) send(event tea.Msg) error {
	select {
	case run.events <- event:
		return nil
	case <-run.ctx.Done():
		return run.ctx.Err()
	}
}

func (run *menuRun) next() tea.Msg {
	if event, ok := <-run.events; ok {
		return event
	}

	return run.result
}

func (run *menuRun) tick() tea.Cmd {
	return tea.Tick(spinnerInterval, func(time.Time) tea.Msg { return menuTick{run} })
}

func (run *menuRun) Write(data []byte) (int, error) {
	if err := run.send(menuText(data)); err != nil {
		return 0, err
	}

	return len(data), nil
}

func menuRunFor(cmd *cobra.Command) *menuRun {
	run, _ := cmd.ErrOrStderr().(*menuRun)

	return run
}

func isTerminalDisplay(out io.Writer) bool {
	_, inMenu := out.(*menuRun)

	return inMenu || isTerminal(out)
}

type menuPrompt struct {
	model tea.Model
	done  chan struct{}
}

type menuPromptMsg struct {
	prompt *menuPrompt
	msg    tea.Msg
}

// Wrap prompt commands so a prompt's QuitMsg completes just that prompt.
func (prompt *menuPrompt) wrap(run tea.Cmd) tea.Cmd {
	if run == nil {
		return nil
	}

	return func() tea.Msg { return menuPromptMsg{prompt: prompt, msg: run()} }
}

func (prompt *menuPrompt) update(msg tea.Msg) tea.Cmd {
	model, cmd := prompt.model.Update(msg)
	prompt.model = model

	return prompt.wrap(cmd)
}

func (run *menuRun) prompt(model tea.Model) error {
	prompt := &menuPrompt{model: model, done: make(chan struct{})}

	if err := run.send(prompt); err != nil {
		return err
	}

	select {
	case <-prompt.done:
	case <-run.ctx.Done():
	}

	return run.ctx.Err()
}
