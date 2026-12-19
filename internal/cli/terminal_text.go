package cli

import (
	"bytes"
	"fmt"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"
)

// terminalControl covers terminal controls, invisible Unicode formatting
// (including bidirectional controls), and Unicode line separators.
func terminalControl(r rune) bool {
	return unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp)
}

// displayString escapes data before it is combined with trusted text and ANSI styles.
func displayString(text string) string {
	var display strings.Builder
	display.Grow(len(text))

	for _, r := range text {
		if terminalControl(r) {
			escaped := strconv.QuoteRune(r)
			display.WriteString(escaped[1 : len(escaped)-1])
		} else {
			display.WriteRune(r)
		}
	}

	return display.String()
}

func documentControl(r rune) bool {
	return r != '\n' && terminalControl(r)
}

// escapeDocumentControls works on encoded JSON and double-quoted YAML or TOML
// strings. Their encoders place raw controls only inside strings, apart from
// LF used to lay out the document. JSON uses UTF-16 pairs for non-BMP escapes.
func escapeDocumentControls(data []byte, jsonEscapes bool) []byte {
	if utf8.Valid(data) && bytes.IndexFunc(data, documentControl) < 0 {
		return data
	}

	escaped := make([]byte, 0, len(data))

	for _, r := range string(data) {
		switch {
		case !documentControl(r):
			escaped = utf8.AppendRune(escaped, r)
		case r <= '\uffff':
			escaped = fmt.Appendf(escaped, `\u%04x`, r)
		case jsonEscapes:
			high, low := utf16.EncodeRune(r)
			escaped = fmt.Appendf(escaped, `\u%04x\u%04x`, high, low)
		default:
			escaped = fmt.Appendf(escaped, `\U%08x`, r)
		}
	}

	return escaped
}
