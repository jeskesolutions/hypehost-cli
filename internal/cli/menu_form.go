package cli

import (
	"fmt"
	"slices"
	"strings"
	"unicode"

	tea "charm.land/bubbletea/v2"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"

	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

type commandField struct {
	label    string
	flag     *pflag.Flag
	value    []rune
	required bool
}

func (f commandField) boolean() bool {
	return f.flag != nil && f.flag.Value.Type() == "bool"
}

type commandForm struct {
	command  *cobra.Command
	fields   []commandField
	selected int
	cursor   int
	missing  string
}

func newCommandForm(command *cobra.Command) *commandForm {
	form := &commandForm{command: command}

	// Endpoint commands declare their positional parameters in Cobra's Use line.
	for _, part := range strings.Fields(command.Use)[1:] {
		if strings.HasPrefix(part, "<") && strings.HasSuffix(part, ">") {
			form.fields = append(form.fields, commandField{label: part, required: true})
		}
	}

	hasRequiredArgs := len(form.fields) > 0

	if command.Name() == "help" {
		_, label, _ := strings.Cut(command.Use, " ")
		form.fields = append(form.fields, commandField{label: label})
	}

	// InheritedFlags merges persistent flags before we enumerate the full set.
	command.InheritedFlags()
	command.Flags().VisitAll(func(flag *pflag.Flag) {
		if !flag.Hidden && flag.Deprecated == "" && flag.Name != "help" {
			form.fields = append(form.fields, commandField{label: "--" + flag.Name, flag: flag})
		}
	})

	if !hasRequiredArgs {
		form.focus(len(form.fields))
	}

	return form
}

func (f *commandForm) focus(index int) {
	f.selected = index
	f.cursor = 0
	f.missing = ""

	if index < len(f.fields) {
		f.cursor = len(f.fields[index].value)
	}
}

// serviceList finds the collection command for an empty service parameter.
// Other path parameters stay editable as ordinary ID fields.
func (f *commandForm) serviceList() *endpoint {
	if f.selected >= len(f.fields) {
		return nil
	}

	field := &f.fields[f.selected]

	if field.label != "<service>" || strings.TrimSpace(string(field.value)) != "" {
		return nil
	}

	path := strings.Fields(f.command.CommandPath())

	if len(path) < 2 {
		return nil
	}

	collection := path[1] + " list"
	index := slices.IndexFunc(endpoints, func(operation endpoint) bool { return operation.command == collection })

	if index < 0 {
		return nil
	}

	return &endpoints[index]
}

func (f *commandForm) handleKey(key tea.KeyPressMsg) []string {
	count := len(f.fields) + 1

	switch key.String() {
	case "up", "shift+tab":
		f.focus((f.selected + count - 1) % count)
	case "down", "tab":
		f.focus((f.selected + 1) % count)
	case "enter":
		if f.selected == len(f.fields) {
			return f.arguments()
		}

		f.focus(f.selected + 1)
	default:
		f.edit(key)
	}

	return nil
}

func (f *commandForm) edit(key tea.KeyPressMsg) {
	if f.selected == len(f.fields) {
		return
	}

	field := &f.fields[f.selected]

	if field.boolean() && key.Key().Code == tea.KeySpace {
		switch string(field.value) {
		case "true":
			field.value = []rune("false")
		case "false":
			field.value = nil
		default:
			field.value = []rune("true")
		}

		f.cursor = len(field.value)

		return
	}

	switch key.String() {
	case "left":
		f.cursor = max(0, f.cursor-1)
	case "right":
		f.cursor = min(len(field.value), f.cursor+1)
	case "home":
		f.cursor = 0
	case "end":
		f.cursor = len(field.value)
	case "backspace":
		if f.cursor > 0 {
			field.value = slices.Delete(field.value, f.cursor-1, f.cursor)
			f.cursor--
		}
	case "delete":
		if f.cursor < len(field.value) {
			field.value = slices.Delete(field.value, f.cursor, f.cursor+1)
		}
	case "ctrl+u":
		field.value = nil
		f.cursor = 0
	default:
		f.insert(key.Key().Text)
	}
}

func (f *commandForm) insert(text string) {
	if f.selected == len(f.fields) {
		return
	}

	var input []rune

	for _, r := range text {
		if !unicode.IsControl(r) {
			input = append(input, r)
		}
	}

	field := &f.fields[f.selected]
	field.value = slices.Insert(field.value, f.cursor, input...)
	f.cursor += len(input)
	f.missing = ""
}

// arguments passes values to Cobra as individual arguments, without shell parsing.
func (f *commandForm) arguments() []string {
	args := strings.Fields(f.command.CommandPath())[1:]
	var positionals []string

	for index, field := range f.fields {
		value := string(field.value)

		if field.required && strings.TrimSpace(value) == "" {
			f.focus(index)
			f.missing = field.label

			return nil
		}

		if value == "" {
			continue
		}

		switch {
		case field.flag != nil:
			args = append(args, field.label+"="+value)
		case f.command.Name() == "help":
			positionals = append(positionals, strings.Fields(value)...)
		default:
			positionals = append(positionals, value)
		}
	}

	if len(positionals) > 0 {
		args = append(append(args, "--"), positionals...)
	}

	return args
}

func (f *commandForm) view(messages i18n.Messages) (rows, details []string) {
	details = append(details, dim+f.command.Short+reset)

	if _, info, ok := strings.Cut(f.command.Long, "\n\n"); ok {
		line, _, _ := strings.Cut(info, "\n")
		details = append(details, dim+line+reset)
	}

	for index, field := range f.fields {
		text := displayString(string(field.value))

		if index == f.selected {
			text = displayString(string(field.value[:f.cursor])) + "▏" + displayString(string(field.value[f.cursor:]))

			if field.flag != nil {
				details = append(details, field.flag.Usage)
			}

			if field.boolean() {
				details = append(details, dim+messages.MenuToggle+reset)
			}
		}

		rows = append(rows, field.label+"  "+text)
	}

	if f.missing != "" {
		details = append(details, failure+fmt.Sprintf(messages.MenuMissingArgument, f.missing)+reset)
	}

	if f.serviceList() != nil {
		details = append(details, dim+messages.ServiceSelectField+reset)
	}

	return append(rows, messages.MenuRun), details
}
