package cli

import (
	"context"
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/spf13/cobra"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

// runCommandMenu resolves first-run setup and keeps the menu open across commands.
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
		if err := showBanner(root.Context(), root.ErrOrStderr(), messages); err != nil {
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

	menu := newCommandMenu(root, prepared.messages, configPath)
	defer menu.stop()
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

	return nil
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
	ctx        context.Context
	configPath string
	messages   i18n.Messages
	levels     []menuLevel
	form       *commandForm
	width      int
	height     int
	done       bool

	run              *menuRun
	result           *menuResult
	prompt           *menuPrompt
	output           strings.Builder
	outputLines      []string
	resultBanner     bool
	scroll           int
	frame            int
	selectingService bool
}

func newCommandMenu(root *cobra.Command, messages i18n.Messages, configPath string) *commandMenu {
	ctx := root.Context()

	if ctx == nil {
		ctx = context.Background()
	}

	return &commandMenu{
		ctx: ctx, configPath: configPath, messages: messages,
		levels: []menuLevel{commandMenuLevel(root)}, width: 80, height: 24,
	}
}

func (m *commandMenu) Init() tea.Cmd { return nil }

func (m *commandMenu) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		if msg.Width > 0 && msg.Height > 0 {
			m.width, m.height = msg.Width, msg.Height
			m.wrapOutput()

			if m.prompt != nil {
				return m, m.resizePrompt()
			}
		}
	case tea.KeyPressMsg:
		if m.prompt != nil {
			return m, m.prompt.update(msg)
		}

		return m, m.handleKey(msg)
	case tea.PasteMsg:
		if m.prompt != nil {
			return m, m.prompt.update(msg)
		}

		if m.form != nil && m.run == nil && m.result == nil {
			m.form.insert(msg.Content)
		}
	case menuText:
		m.output.WriteString(string(msg))
		m.wrapOutput()

		return m, m.run.next
	case menuBanner:
		m.resultBanner = true

		return m, m.run.next
	case menuTick:
		if m.run == msg.run {
			m.frame = (m.frame + 1) % len(spinnerFrames)

			return m, m.run.tick()
		}
	case *menuPrompt:
		m.prompt = msg

		return m, tea.Batch(m.run.next, msg.wrap(msg.model.Init()), m.resizePrompt())
	case menuPromptMsg:
		if m.prompt == msg.prompt {
			if _, quit := msg.msg.(tea.QuitMsg); quit {
				m.endPrompt(false)
			} else {
				return m, m.prompt.update(msg.msg)
			}
		}
	case menuResult:
		m.finish(msg)
	}

	return m, nil
}

func (m *commandMenu) handleKey(key tea.KeyPressMsg) tea.Cmd {
	if m.run != nil || m.result != nil {
		return m.handleResultKey(key.String())
	}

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

	if key.String() == "enter" {
		if operation := m.form.serviceList(); operation != nil {
			messages := m.messages
			m.selectingService = true

			return m.startRun(func(run *menuRun) menuResult {
				service, err := run.selectService(*operation, messages)

				return menuResult{service: service, err: err}
			})
		}
	}

	if args := m.form.handleKey(key); args != nil {
		path, messages := m.configPath, m.messages

		return m.startRun(func(run *menuRun) menuResult { return run.execute(path, args, messages) })
	}

	return nil
}

func (m *commandMenu) startRun(work func(*menuRun) menuResult) tea.Cmd {
	m.run = startMenuRun(m.ctx, work)
	m.frame = 0
	m.resultBanner = false

	return tea.Batch(m.run.next, m.run.tick())
}

func (m *commandMenu) resizePrompt() tea.Cmd {
	height := m.height - len(m.resultHeader()) - 2

	return m.prompt.update(tea.WindowSizeMsg{Width: m.width, Height: max(1, height)})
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

	var lines []string

	if m.run != nil || m.result != nil {
		lines = m.resultView()
	} else {
		lines = m.menuView()
	}

	for index, line := range lines {
		lines[index] = ansi.Truncate(line, m.width, "…")
	}

	view.SetContent(strings.Join(lines, "\n"))

	return view
}

func (m *commandMenu) menuView() []string {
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

	lines := m.header(command.CommandPath(), true)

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

	return lines
}

func (m *commandMenu) header(path string, showLogo bool) []string {
	lines := []string{accent + path + reset, ""}

	if !showLogo || m.width < 68 || m.height < 21 {
		return lines
	}

	banner := strings.Split(logo+"\n", "\n")

	for index, line := range banner {
		banner[index] = accent + line + reset
	}

	return append(banner, lines...)
}
