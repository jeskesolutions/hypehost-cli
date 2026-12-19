package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

const servicesPerPage = 15

type serviceOption struct {
	ID        string `json:"id"`
	Hostname  string `json:"hostname"`
	IP        string `json:"ip"`
	PrimaryIP string `json:"primary_ip"`
}

func (option serviceOption) label() string {
	ip := option.IP

	if ip == "" {
		ip = option.PrimaryIP
	}

	details := strings.TrimSpace(displayString(option.Hostname) + "  " + displayString(ip))

	return strings.TrimRight(option.ID+"  "+details, " ")
}

type servicePage struct {
	Data []serviceOption `json:"data"`
	Meta struct {
		PerPage int `json:"per_page"`
		Total   int `json:"total"`
	} `json:"meta"`
}

func (page servicePage) hasNext(number int) bool {
	if page.Meta.PerPage > 0 {
		return page.Meta.Total > 0 && number <= (page.Meta.Total-1)/page.Meta.PerPage
	}

	return len(page.Data) >= servicesPerPage
}

func (page servicePage) choices() []serviceOption {
	choices := make([]serviceOption, 0, len(page.Data))

	for _, service := range page.Data {
		if identifierPattern.MatchString(service.ID) {
			choices = append(choices, service)
		}
	}

	return choices
}

// selectService fetches each page in the menu's command worker. The prompt
// only handles input and hands back a service ID or a page change.
func (run *menuRun) selectService(operation endpoint, messages i18n.Messages) (string, error) {
	root := run.commandRoot(messages)
	cmd, _, err := root.Find(strings.Fields(operation.command))

	if err != nil {
		return "", err
	}

	cmd.SetContext(run.ctx)
	prepared, err := prepareCommand(cmd, messages)

	if err != nil {
		return "", err
	}

	token, err := prepared.tokenForCommand(cmd)

	if err != nil {
		return "", err
	}

	messages = prepared.messages
	client, closeLog, err := newAPIClient(run.ctx, prepared.settings.APIURL(), token.value, messages)

	if err != nil {
		return "", err
	}

	defer closeLog()

	if err := checkEndpointProfile(cmd, client, prepared, token, messages.APICommands[operation.command]); err != nil {
		return "", err
	}

	for number := 1; ; {
		query := url.Values{"page": {strconv.Itoa(number)}, "per_page": {strconv.Itoa(servicesPerPage)}}
		var page servicePage
		status, err := client.DoJSON(run.ctx, operation.method, operation.route, operation.route, query, nil, &page)

		if err != nil {
			return "", serviceListError(run.ctx, client, prepared, token, status, err)
		}

		prompt := &servicePrompt{messages: messages, options: page.choices(), page: number, more: page.hasNext(number)}

		if err := run.prompt(prompt); err != nil {
			return "", hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, messages.Interrupted)
		}

		if prompt.direction == 0 {
			return prompt.id, nil
		}

		number += prompt.direction
	}
}

func serviceListError(ctx context.Context, client *api.Client, prepared preparedCommand, token commandToken, status int, err error) error {
	if status == http.StatusForbidden && !errors.Is(err, hypeerrors.ErrAPIChallenge) {
		// Listing requires its own permission. Use the profile to distinguish
		// a rejected credential from a token that can still run other commands.
		if _, profileErr := fetchProfile(ctx, client, prepared, token); profileErr != nil {
			return profileErr
		}

		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, prepared.messages.ServiceSelectForbidden)
	}

	if accessErr := prepared.apiAccessError(ctx, token, err); accessErr != nil {
		return accessErr
	}

	return apiRequestError(prepared.messages, err, false)
}

type servicePrompt struct {
	messages  i18n.Messages
	options   []serviceOption
	page      int
	more      bool
	width     int
	height    int
	selected  int
	direction int
	id        string
	done      bool
}

func (prompt *servicePrompt) Init() tea.Cmd { return nil }

func (prompt *servicePrompt) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	if prompt.done {
		return prompt, nil
	}

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		prompt.width, prompt.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		switch msg.String() {
		case "up":
			prompt.selected = max(0, prompt.selected-1)
		case "down":
			prompt.selected = min(prompt.selected+1, max(0, len(prompt.options)-1))
		case "left", "pgup":
			if prompt.page > 1 {
				prompt.direction = -1
				prompt.done = true
			}
		case "right", "pgdown":
			if prompt.more {
				prompt.direction = 1
				prompt.done = true
			}
		case "enter":
			if len(prompt.options) > 0 {
				prompt.id = prompt.options[prompt.selected].ID
				prompt.done = true
			}
		case "esc", "ctrl+c", "ctrl+d":
			prompt.done = true
		}
	}

	if prompt.done {
		return prompt, tea.Quit
	}

	return prompt, nil
}

func (prompt *servicePrompt) View() tea.View {
	if prompt.done {
		return tea.NewView("")
	}

	lines := []string{accent + prompt.messages.ServiceSelectTitle + reset}
	hints := []string{dim + prompt.messages.ServiceSelectNavigation + reset}

	if prompt.page > 1 || prompt.more {
		hints = append(hints, dim+fmt.Sprintf(prompt.messages.ServiceSelectPage, prompt.page)+reset)
	}

	if len(prompt.options) == 0 {
		lines = append(lines, prompt.messages.ServiceSelectEmpty)
	}

	visible := max(1, prompt.height-len(lines)-len(hints))
	start := max(0, min(prompt.selected-visible/2, len(prompt.options)-visible))

	for index := start; index < min(start+visible, len(prompt.options)); index++ {
		label := prompt.options[index].label()

		if index == prompt.selected {
			lines = append(lines, accent+"› "+label+reset)
		} else {
			lines = append(lines, "  "+label)
		}
	}

	lines = append(lines, hints...)

	for index := range lines {
		lines[index] = ansi.Truncate(lines[index], prompt.width, "…")
	}

	return tea.NewView(strings.Join(lines, "\n"))
}
