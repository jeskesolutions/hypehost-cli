package cli

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

// runCommandMenu resolves first-run setup before building the localized menu.
// The selected command runs after Bubble Tea has restored the terminal.
func runCommandMenu(root *cobra.Command, configPath string, messages i18n.Messages) error {
	settings, err := readUserConfig(messages)

	if err != nil {
		return err
	}

	root.SetContext(context.Background())
	prepared := preparedCommand{settings: settings, messages: messages}
	language, token := prepared.setupRequirements()
	startup := language || token

	if startup || prepared.needsTokenUnlock() {
		if err := showCommandBanner(root, messages, true); err != nil {
			return err
		}
	}

	if startup {
		if err := prepared.setup(root, language, token); err != nil {
			return err
		}

		localized := newRootCommand(prepared.messages)
		localized.SetContext(root.Context())
		localized.SetIn(root.InOrStdin())
		localized.SetOut(root.OutOrStdout())
		localized.SetErr(root.ErrOrStderr())
		root = localized
	}

	if prepared.needsTokenUnlock() {
		value, err := savedAPIToken(root, prepared.settings, prepared.messages)

		if err != nil {
			return err
		}

		unlocked := unlockedToken{value: value, encrypted: prepared.settings.EncryptedToken, apiURL: prepared.settings.APIURL()}
		root.SetContext(context.WithValue(root.Context(), unlockedTokenKey{}, unlocked))
	}

	menu := newCommandMenu(root, prepared.messages)
	program := tea.NewProgram(menu,
		tea.WithContext(root.Context()),
		tea.WithInput(root.InOrStdin()),
		tea.WithOutput(root.ErrOrStderr()),
	)
	_, err = program.Run()

	if errors.Is(err, tea.ErrInterrupted) || errors.Is(err, context.Canceled) {
		return hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, prepared.messages.Interrupted)
	}

	if err != nil {
		return hypeerrors.Wrap(err, hypeerrors.ErrReadInput, prepared.messages.MenuFailed)
	}

	if len(menu.args) == 0 {
		return nil
	}

	root.SetArgs(menu.args)

	return executeWithLogs(root, configPath, prepared.settings.LogToFile, prepared.messages)
}

type menuChoice struct {
	command *cobra.Command
	run     bool
}

type menuLevel struct {
	command  *cobra.Command
	choices  []menuChoice
	selected int
}

func commandMenuLevel(command *cobra.Command) menuLevel {
	level := menuLevel{command: command}

	if command.HasParent() && command.Runnable() {
		level.choices = append(level.choices, menuChoice{command: command, run: true})
	}

	for _, child := range command.Commands() {
		if child.IsAvailableCommand() || (child.Name() == "help" && !child.Hidden) {
			level.choices = append(level.choices, menuChoice{command: child})
		}
	}

	return level
}

type commandMenu struct {
	messages i18n.Messages
	levels   []menuLevel
	form     *commandForm
	args     []string
	width    int
	height   int
	done     bool
}

func newCommandMenu(root *cobra.Command, messages i18n.Messages) *commandMenu {
	return &commandMenu{messages: messages, levels: []menuLevel{commandMenuLevel(root)}, width: 80, height: 24}
}

func (m *commandMenu) Init() tea.Cmd { return nil }

func (m *commandMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 && msg.Height > 0 {
			m.width, m.height = msg.Width, msg.Height
		}
	case tea.KeyPressMsg:
		return m, m.handleKey(msg)
	case tea.PasteMsg:
		if m.form != nil {
			m.form.insert(msg.Content)
		}
	}

	return m, nil
}

func (m *commandMenu) handleKey(key tea.KeyPressMsg) tea.Cmd {
	switch key.String() {
	case "ctrl+c", "ctrl+d":
		m.done = true

		return tea.Quit
	case "esc":
		switch {
		case m.form != nil:
			m.form = nil
		case len(m.levels) > 1:
			m.levels = m.levels[:len(m.levels)-1]
		default:
			m.done = true

			return tea.Quit
		}

		return nil
	}

	if m.form == nil {
		m.navigate(key.String())

		return nil
	}

	if args := m.form.handleKey(key); args != nil {
		m.args = args
		m.done = true

		return tea.Quit
	}

	return nil
}

func (m *commandMenu) navigate(key string) {
	level := &m.levels[len(m.levels)-1]
	count := len(level.choices)

	switch key {
	case "up", "shift+tab":
		level.selected = (level.selected + count - 1) % count
	case "down", "tab":
		level.selected = (level.selected + 1) % count
	case "enter":
		choice := level.choices[level.selected]

		if !choice.run && choice.command.HasAvailableSubCommands() {
			m.levels = append(m.levels, commandMenuLevel(choice.command))

			return
		}

		m.form = newCommandForm(choice.command)
	}
}

func (m *commandMenu) View() tea.View {
	view := tea.NewView("")
	view.AltScreen = true

	if m.done {
		return view
	}

	level := m.levels[len(m.levels)-1]
	command := level.command
	selected := level.selected
	hint := m.messages.MenuNavigation
	var rows []string
	var details []string

	if m.form == nil {
		for _, choice := range level.choices {
			label := choice.command.Name()

			if choice.run {
				label = m.messages.MenuRun + " " + label
			}

			rows = append(rows, label+"  "+dim+choice.command.Short+reset)
		}
	} else {
		command = m.form.command
		selected = m.form.selected
		rows, details = m.form.view(m.messages)
		hint = m.messages.MenuFormNavigation
	}

	lines := []string{accent + command.CommandPath() + reset, ""}

	if m.width >= 68 && m.height >= 21 {
		banner := strings.Split(logo+"\n", "\n")

		for index, line := range banner {
			banner[index] = accent + line + reset
		}

		lines = append(banner, lines...)
	}

	// Keep the selected item visible when the terminal is smaller than the menu.
	visible := max(1, m.height-len(lines)-len(details)-2)
	start := max(0, min(selected-visible/2, len(rows)-visible))

	for index := start; index < min(len(rows), start+visible); index++ {
		if index == selected {
			lines = append(lines, accent+"› "+rows[index]+reset)
		} else {
			lines = append(lines, "  "+rows[index])
		}
	}

	lines = append(lines, "")
	lines = append(lines, details...)
	lines = append(lines, dim+hint+reset)

	for index, line := range lines {
		lines[index] = ansi.Truncate(line, m.width, "…")
	}

	view.SetContent(strings.Join(lines, "\n"))

	return view
}
