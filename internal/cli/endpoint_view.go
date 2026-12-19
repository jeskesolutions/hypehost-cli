package cli

import (
	"encoding/json"
	"maps"
	"slices"
	"strings"
)

func endpointText(title string, response json.RawMessage, styled bool) string {
	var text strings.Builder
	writeTitle(&text, title, styled)
	writeEndpointValue(&text, "  ", "", response, styled)
	return text.String()
}

func writeEndpointValue(text *strings.Builder, indent, label string, value json.RawMessage, styled bool) {
	if label != "" {
		text.WriteString("\n" + indent)
		if styled {
			label = accent + label + reset
		}
		text.WriteString(label)
		indent += "  "
	}
	if len(value) > 0 && value[0] == '{' {
		var fields map[string]json.RawMessage
		if json.Unmarshal(value, &fields) == nil && len(fields) > 0 {
			for _, key := range slices.Sorted(maps.Keys(fields)) {
				writeEndpointValue(text, indent, endpointFieldLabel(key), fields[key], styled)
			}
			return
		}
	}
	if len(value) > 0 && value[0] == '[' {
		var items []json.RawMessage
		if json.Unmarshal(value, &items) == nil && len(items) > 0 {
			for _, item := range items {
				writeEndpointValue(text, indent, "-", item, styled)
			}
			return
		}
	}
	if label == "" {
		text.WriteString("\n" + indent)
	} else {
		text.WriteString("  ")
	}
	text.WriteString(displayValue(value))
}

func endpointFieldLabel(key string) string {
	words := strings.Split(key, "_")
	for i, word := range words {
		switch word {
		case "bgp", "cpu", "dns", "id", "ip", "mb", "gb", "os", "ram", "rdp", "ssh", "tcp", "udp", "vnc":
			words[i] = strings.ToUpper(word)
		case "vcpu":
			words[i] = "vCPU"
		}
	}
	return displayString(strings.Join(words, " "))
}
