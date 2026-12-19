package cli

import (
	"bytes"
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

func profileText(profile api.Profile, messages i18n.Messages, styled bool) string {
	var text strings.Builder
	title := messages.ProfileTitle
	rule := strings.Repeat("─", len([]rune(title)))
	if styled {
		title = accent + title + reset
		rule = dim + rule + reset
	}
	text.WriteString(title + "\n" + rule)

	keys := []string{"name", "email"}
	extra := make([]string, 0, len(profile))
	for key := range profile {
		if key != "name" && key != "email" {
			extra = append(extra, key)
		}
	}
	slices.Sort(extra)
	keys = append(keys, extra...)
	for _, key := range keys {
		value, ok := profile[key]
		if !ok {
			continue
		}
		label := displayString(strings.ReplaceAll(key, "_", " "))
		switch key {
		case "name":
			label = messages.ProfileName
		case "email":
			label = messages.ProfileEmail
		}
		if styled {
			label = accent + label + reset
		}
		text.WriteString("\n  " + label + "  " + displayValue(value))
	}
	return text.String()
}

func displayValue(value json.RawMessage) string {
	if len(value) > 0 && value[0] == '"' {
		var text string
		if err := json.Unmarshal(value, &text); err == nil {
			return displayString(text)
		}
	}
	var indented bytes.Buffer
	if err := json.Indent(&indented, value, "    ", "  "); err == nil && bytes.ContainsRune(indented.Bytes(), '\n') {
		return "\n    " + strings.Map(func(r rune) rune {
			if r != '\n' && unicode.IsControl(r) {
				return '�'
			}
			return r
		}, indented.String())
	}
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return '�'
		}
		return r
	}, string(value))
}

func displayString(text string) string {
	var display strings.Builder
	for _, r := range text {
		if unicode.IsControl(r) {
			escaped := strconv.QuoteRune(r)
			display.WriteString(escaped[1 : len(escaped)-1])
		} else {
			display.WriteRune(r)
		}
	}
	return display.String()
}
