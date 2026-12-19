package cli

import (
	"errors"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

func (m *commandMenu) stop() {
	if m.run != nil {
		m.run.cancel()
		m.endPrompt(true)
		<-m.run.done
	}
}

func (m *commandMenu) endPrompt(canceled bool) {
	prompt := m.prompt

	if prompt == nil {
		return
	}

	if canceled {
		prompt.model.Update(tea.KeyPressMsg{Code: tea.KeyEsc})
	}

	m.prompt = nil
	close(prompt.done)
}

func (m *commandMenu) finish(result menuResult) {
	m.run.cancel()
	m.endPrompt(true)
	m.run = nil

	if m.selectingService && (result.err == nil || errors.Is(result.err, hypeerrors.ErrInterrupted)) {
		if result.service != "" {
			m.form.fields[m.form.selected].value = []rune(result.service)
			m.form.focus(m.form.selected + 1)
		}

		m.clearResult()

		return
	}

	m.result = &result

	if result.err != nil && !isReportedError(result.err) {
		m.output.WriteString(failure + displayString(result.err.Error()) + reset + "\n")
	}

	m.wrapOutput()

	if result.err != nil {
		m.scroll = len(m.outputLines)
	}
}

func (m *commandMenu) wrapOutput() {
	text := strings.TrimRight(m.output.String(), "\n")
	m.outputLines = strings.Split(ansi.Hardwrap(text, m.width, true), "\n")
}

func (m *commandMenu) handleResultKey(key string) tea.Cmd {
	if key == "ctrl+c" || key == "ctrl+d" {
		m.done = true

		return tea.Quit
	}

	if m.run != nil {
		if key == "esc" {
			m.run.cancel()
		}

		return nil
	}

	if key == "esc" || key == "enter" {
		if m.uninstalled() {
			m.done = true

			return tea.Quit
		}

		if messages := m.result.messages; messages != nil {
			m.messages = *messages
			m.levels = []menuLevel{commandMenuLevel(newRootCommand(m.messages))}
		}

		if !m.selectingService {
			m.form = nil
		}

		m.clearResult()

		return nil
	}

	page := max(1, m.height-len(m.resultHeader())-2)
	last := max(0, len(m.outputLines)-page)
	scroll := min(m.scroll, last)

	switch key {
	case "up":
		scroll--
	case "down":
		scroll++
	case "pgup":
		scroll -= page
	case "pgdown":
		scroll += page
	case "home":
		scroll = 0
	case "end":
		scroll = last
	}

	m.scroll = max(0, min(scroll, last))

	return nil
}

func (m *commandMenu) clearResult() {
	m.result = nil
	m.output.Reset()
	m.outputLines = nil
	m.scroll = 0
	m.selectingService = false
}

func (m *commandMenu) uninstalled() bool {
	return m.result.err == nil && m.form.command.Name() == "uninstall"
}

func (m *commandMenu) resultHeader() []string {
	return m.header(m.form.command.CommandPath(), m.resultBanner)
}

func (m *commandMenu) resultView() []string {
	lines := m.resultHeader()
	footer := []string{reset}

	switch {
	case m.prompt != nil:
		view := ansi.Hardwrap(m.prompt.model.View().Content, m.width, true)
		footer = append(footer, strings.Split(view, "\n")...)
	case m.run != nil:
		label := m.messages.MenuRunning

		if m.selectingService {
			label = m.messages.ServiceSelectLoading
		}

		footer = append(footer, accent+spinnerFrames[m.frame]+reset+" "+label, dim+m.messages.MenuCancel+reset)
	default:
		hint := m.messages.MenuResultNavigation

		if m.uninstalled() {
			hint = m.messages.MenuExit
		}

		footer = append(footer, dim+hint+reset)
	}

	visible := max(1, m.height-len(lines)-len(footer))
	last := max(0, len(m.outputLines)-visible)
	start := last

	if m.result != nil {
		start = min(m.scroll, last)
	}

	lines = append(lines, m.outputLines[start:min(start+visible, len(m.outputLines))]...)

	return append(lines, footer...)
}
