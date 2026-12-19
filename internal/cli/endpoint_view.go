package cli

import (
	"encoding/json"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/dustin/go-humanize"
)

func endpointText(title string, response json.RawMessage, styled bool) string {
	var text strings.Builder
	writeTitle(&text, title, styled)
	writeEndpointValue(&text, "  ", "", response, styled)

	return text.String()
}

func writeEndpointValue(text *strings.Builder, indent, field string, value json.RawMessage, styled bool) {
	name, quantity := endpointQuantity(field, value)
	label := endpointFieldLabel(name)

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
				writeEndpointValue(text, indent, key, fields[key], styled)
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

	if quantity == "" {
		quantity = displayValue(value)
	}

	text.WriteString(quantity)
}

// endpointQuantity formats byte counts in binary units and network throughput
// in bits per second. It supplies a display label and value for text output.
func endpointQuantity(field string, value json.RawMessage) (string, string) {
	if name, ok := strings.CutSuffix(field, "_bytes"); ok {
		if size, err := strconv.ParseUint(string(value), 10, 64); err == nil {
			return name, humanize.IBytes(size)
		}

		return field, ""
	}

	var suffix, unit string
	multiplier := 1.0

	switch {
	case strings.HasSuffix(field, "_bytes_per_second"):
		suffix, unit = "_bytes_per_second", "B/s"

		if strings.HasPrefix(field, "network_") {
			const bitsPerByte = 8
			unit, multiplier = "bit/s", bitsPerByte
		}
	case strings.HasSuffix(field, "_bits_per_second"):
		suffix, unit = "_bits_per_second", "bit/s"
	case strings.HasSuffix(field, "_bits"):
		suffix, unit = "_bits", "bit"
	default:
		return field, ""
	}

	amount, err := strconv.ParseFloat(string(value), 64)
	amount *= multiplier

	if err != nil || amount < 0 || math.IsInf(amount, 0) || math.IsNaN(amount) {
		return field, ""
	}

	return strings.TrimSuffix(field, suffix), humanize.SIWithDigits(amount, 2, unit)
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
