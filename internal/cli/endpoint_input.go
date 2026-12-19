package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/spf13/cobra"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

func (operation endpoint) addFlags(cmd *cobra.Command, messages i18n.Messages) {
	flags := cmd.Flags()

	switch operation.query {
	case pagination:
		flags.Int("page", 1, messages.APIPage)
		flags.Int("per-page", 15, messages.APIPerPage)
	case metricsPeriod:
		flags.String("timeframe", "hour", messages.APITimeframe)
	}

	if operation.confirm {
		flags.Bool("confirm", false, messages.APIConfirm)
	}

	parameters := operation.body

	if !parameters.acceptsBody() {
		return
	}

	flags.String("body-file", "", messages.APIBodyFile)

	for _, name := range parameters.text {
		help := fmt.Sprintf(messages.APIField, name)

		if operation.command == "cloud power" && name == "action" {
			help = messages.APIPowerAction
		}

		flags.String(fieldFlag(name), "", help)
	}

	for _, name := range parameters.boolean {
		flags.Bool(fieldFlag(name), false, fmt.Sprintf(messages.APIField, name))
	}

	for _, name := range parameters.list {
		help := fmt.Sprintf(messages.APIField, name)

		if name == "rules" {
			help += ". " + messages.APIIDFormat
		}

		flags.StringSlice(fieldFlag(name), []string{}, help)
	}
}

// readQuery sends only explicitly set flags so omitted parameters use API defaults.
func (operation endpoint) readQuery(cmd *cobra.Command, messages i18n.Messages) (url.Values, error) {
	flags := cmd.Flags()
	query := make(url.Values)

	switch operation.query {
	case pagination:
		for _, param := range []struct {
			flag string
			name string
			max  int
		}{
			{flag: "page", name: "page"},
			{flag: "per-page", name: "per_page", max: 100},
		} {
			if !flags.Changed(param.flag) {
				continue
			}

			value, err := flags.GetInt(param.flag)

			if err != nil || value < 1 || (param.max != 0 && value > param.max) {
				return nil, invalidParameter(messages, param.flag, err)
			}

			query.Set(param.name, strconv.Itoa(value))
		}
	case metricsPeriod:
		if flags.Changed("timeframe") {
			value, err := flags.GetString("timeframe")

			if err != nil {
				return nil, invalidParameter(messages, "timeframe", err)
			}

			switch value {
			case "hour", "day", "week", "month":
				query.Set("timeframe", value)
			default:
				return nil, invalidParameter(messages, "timeframe", nil)
			}
		}
	}

	return query, nil
}

// readBody reads the JSON body file, overlays explicit flags, and validates the
// resulting request. Restore operations build their body from --confirm.
func (operation endpoint) readBody(cmd *cobra.Command, messages i18n.Messages) (map[string]json.RawMessage, error) {
	flags := cmd.Flags()

	if operation.confirm {
		confirmed, err := flags.GetBool("confirm")

		if err != nil || !confirmed {
			return nil, &hypeerrors.Error{Kind: hypeerrors.ErrInvalidInput, Message: messages.APIConfirmRequired, Cause: err}
		}

		return map[string]json.RawMessage{"confirmed": json.RawMessage("true")}, nil
	}

	parameters := operation.body

	if !parameters.acceptsBody() {
		return nil, nil
	}

	body, err := readJSONBody(cmd, messages)

	if err != nil {
		return nil, err
	}

	if err := addBodyValues(cmd, body, parameters.text, flags.GetString, messages); err != nil {
		return nil, err
	}

	if err := addBodyValues(cmd, body, parameters.boolean, flags.GetBool, messages); err != nil {
		return nil, err
	}

	if err := addBodyValues(cmd, body, parameters.list, flags.GetStringSlice, messages); err != nil {
		return nil, err
	}

	if err := operation.validateBody(body, messages); err != nil {
		return nil, err
	}

	if len(body) == 0 {
		return nil, nil
	}

	return body, nil
}

func (parameters bodyParameters) acceptsBody() bool {
	return len(parameters.text)+len(parameters.boolean)+len(parameters.list)+len(parameters.required) > 0
}

func fieldFlag(name string) string {
	return strings.ReplaceAll(name, "_", "-")
}

func readJSONBody(cmd *cobra.Command, messages i18n.Messages) (map[string]json.RawMessage, error) {
	body := make(map[string]json.RawMessage)

	if !cmd.Flags().Changed("body-file") {
		return body, nil
	}

	path, err := cmd.Flags().GetString("body-file")

	if err != nil {
		return nil, hypeerrors.Wrap(err, hypeerrors.ErrReadInput, messages.APIBodyReadFailed)
	}

	var data []byte

	switch {
	case path != "-":
		data, err = os.ReadFile(path)
	case menuRunFor(cmd) != nil:
		model := &secretPrompt{labels: []string{messages.MenuBodyInput}, rawPaste: true}
		values, promptErr := collectSecrets(cmd, messages, messages.APIBodyReadFailed, model)

		if promptErr != nil {
			return nil, promptErr
		}

		data = []byte(values[0])
	default:
		data, err = io.ReadAll(cmd.InOrStdin())
	}

	if err != nil {
		return nil, hypeerrors.Wrap(err, hypeerrors.ErrReadInput, messages.APIBodyReadFailed)
	}

	if err := json.Unmarshal(data, &body); err != nil || body == nil {
		return nil, &hypeerrors.Error{Kind: hypeerrors.ErrInvalidInput, Message: messages.APIInvalidBody, Cause: err}
	}

	return body, nil
}

func addBodyValues[T any](
	cmd *cobra.Command,
	body map[string]json.RawMessage,
	names []string,
	get func(string) (T, error),
	messages i18n.Messages,
) error {
	for _, name := range names {
		flag := fieldFlag(name)

		if !cmd.Flags().Changed(flag) {
			continue
		}

		value, err := get(flag)

		if err != nil {
			return invalidParameter(messages, flag, err)
		}

		encoded, err := json.Marshal(value)

		if err != nil {
			return invalidParameter(messages, flag, err)
		}

		body[name] = encoded
	}

	return nil
}

func (operation endpoint) validateBody(body map[string]json.RawMessage, messages i18n.Messages) error {
	for _, name := range operation.body.required {
		if missingBodyField(body[name]) {
			return hypeerrors.New(hypeerrors.ErrInvalidInput, fmt.Sprintf(messages.APIMissingParameter, name))
		}
	}

	if value, ok := body["ip"]; ok {
		var rawIP string

		if err := json.Unmarshal(value, &rawIP); err != nil {
			return invalidParameter(messages, "ip", err)
		}

		ip, err := netip.ParseAddr(rawIP)

		if err != nil || !ip.Is4() {
			return invalidParameter(messages, "ip", err)
		}
	}

	switch operation.command {
	case "cloud power":
		var action string

		if err := json.Unmarshal(body["action"], &action); err != nil {
			return hypeerrors.Wrap(err, hypeerrors.ErrInvalidInput, messages.APIPowerAction)
		}

		switch action {
		case "start", "shutdown", "restart", "stop":
		default:
			return hypeerrors.New(hypeerrors.ErrInvalidInput, messages.APIPowerAction)
		}
	case "cloud firewall batch", "cloud firewall reorder":
		if !validRules(operation.command, body["rules"]) {
			return invalidParameter(messages, "rules", nil)
		}
	case "cloud access password", "cloud reinstall run":
		if !validPasswordFields(body) {
			return hypeerrors.New(hypeerrors.ErrInvalidInput, messages.APIPasswordMismatch)
		}
	}

	return nil
}

func invalidParameter(messages i18n.Messages, name string, cause error) error {
	return &hypeerrors.Error{Kind: hypeerrors.ErrInvalidInput, Message: fmt.Sprintf(messages.APIInvalidParameter, name), Cause: cause}
}

func missingBodyField(raw json.RawMessage) bool {
	raw = bytes.TrimSpace(raw)

	return len(raw) == 0 || bytes.Equal(raw, []byte("null")) || bytes.Equal(raw, []byte(`""`))
}

func validRules(command string, raw json.RawMessage) bool {
	if command == "cloud firewall batch" {
		var rules []map[string]json.RawMessage

		if err := json.Unmarshal(raw, &rules); err != nil || len(rules) < 1 || len(rules) > 35 {
			return false
		}

		for _, rule := range rules {
			if missingBodyField(rule["type"]) || missingBodyField(rule["action"]) {
				return false
			}
		}

		return true
	}

	var rules []string

	if err := json.Unmarshal(raw, &rules); err != nil || len(rules) < 1 || len(rules) > 35 {
		return false
	}

	seen := make(map[string]bool, len(rules))

	for _, rule := range rules {
		id := strings.ToLower(rule)

		if !identifierPattern.MatchString(rule) || seen[id] {
			return false
		}

		seen[id] = true
	}

	return true
}

func validPasswordFields(body map[string]json.RawMessage) bool {
	var password, confirmation string

	if err := json.Unmarshal(body["password"], &password); err != nil {
		return false
	}

	if err := json.Unmarshal(body["password_confirmation"], &confirmation); err != nil {
		return false
	}

	return password != "" && password == confirmation
}
