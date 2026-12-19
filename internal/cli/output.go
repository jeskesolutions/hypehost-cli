package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/goccy/go-yaml"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

// The TOML encoder receives JSON values and emits only single-line strings.
var tomlQuotedString = regexp.MustCompile(`'[^'\n]*'|"(?:[^"\\\n]|\\.)*"`)

type outputFormatKey struct{}

// reportedError retains the command failure after its document has been written.
type reportedError struct{ error }

func (err reportedError) Unwrap() error { return err.error }

func isReportedError(err error) bool {
	var reported reportedError

	return errors.As(err, &reported)
}

// documentWriteError marks a write that may have produced a partial document.
type documentWriteError struct{ error }

func (err documentWriteError) Unwrap() error { return err.error }

// returnFormat prefers --return to the saved output preference. An empty
// result selects text rendering.
func returnFormat(cmd *cobra.Command, saved string, messages i18n.Messages) (string, error) {
	format := saved

	if cmd.Flags().Changed("return") {
		var err error
		format, err = cmd.Flags().GetString("return")

		if err != nil {
			return "", hypeerrors.Wrap(err, hypeerrors.ErrInvalidInput, messages.ReturnOption)
		}

		if !config.ValidReturnType(format) {
			return "", hypeerrors.New(hypeerrors.ErrInvalidInput, fmt.Sprintf(messages.InvalidReturn, format))
		}
	}

	if !config.ValidReturnType(format) {
		return "", hypeerrors.New(hypeerrors.ErrInvalidInput, fmt.Sprintf(messages.InvalidReturnType, format))
	}

	if format == config.DefaultReturnType {
		return "", nil
	}

	return format, nil
}

func beginCommandOutput(cmd *cobra.Command, messages i18n.Messages, format string) error {
	// Keep the selected format with this invocation, including config set
	// commands that choose their output before updating the saved preference.
	ctx := cmd.Context()

	if ctx == nil {
		ctx = context.Background()
	}

	cmd.SetContext(context.WithValue(ctx, outputFormatKey{}, format))

	return showCommandBanner(cmd, messages, format != "")
}

func reportCommandError(cmd *cobra.Command, configPath string, messages i18n.Messages, err error) error {
	var writeFailure documentWriteError

	if err == nil || errors.As(err, &writeFailure) {
		return err
	}

	format := commandErrorFormat(cmd, configPath, messages)

	if format == "" {
		return err
	}

	detail := struct {
		Message    string `json:"message"`
		HTTPStatus int    `json:"http_status,omitempty"`
	}{Message: err.Error()}
	var status hypeerrors.HTTPError

	if errors.As(err, &status) {
		detail.HTTPStatus = status.StatusCode()
	}

	if writeErr := writeStructured(cmd.OutOrStdout(), format, map[string]any{"error": detail}, messages); writeErr != nil {
		return errors.Join(err, writeErr)
	}

	return reportedError{err}
}

func commandErrorFormat(cmd *cobra.Command, configPath string, messages i18n.Messages) string {
	if ctx := cmd.Context(); ctx != nil {
		if format, ok := ctx.Value(outputFormatKey{}).(string); ok {
			return format
		}
	}

	// Cobra can fail during validation before the command selects its output.
	saved := config.DefaultReturnType

	if cmd.HasParent() && cmd.Name() != "help" && cmd.Parent().Name() != "completion" {
		settings, err := config.Read(configPath)

		if err == nil && config.ValidReturnType(settings.ReturnType) {
			saved = settings.ReturnType
		}
	}

	format, _ := returnFormat(cmd, saved, messages)

	return format
}

func writeStructured(out io.Writer, format string, value any, messages i18n.Messages) error {
	data, err := encodeStructured(format, value)

	if err != nil {
		return hypeerrors.Wrap(err, hypeerrors.ErrOutput, fmt.Sprintf(messages.EncodeFailed, strings.ToUpper(format)))
	}

	// Check the final document before sending bytes to the terminal or a pipe.
	if !utf8.Valid(data) || bytes.IndexFunc(data, documentControl) >= 0 {
		return hypeerrors.New(hypeerrors.ErrOutput, fmt.Sprintf(messages.EncodeFailed, strings.ToUpper(format)))
	}

	if len(data) > 0 && data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}

	if _, err := out.Write(data); err != nil {
		return documentWriteError{hypeerrors.Wrap(err, hypeerrors.ErrOutput, messages.WriteFailed)}
	}

	return nil
}

func encodeStructured(format string, value any) ([]byte, error) {
	data, err := json.MarshalIndent(value, "", "  ")

	if err != nil {
		return nil, err
	}

	switch format {
	case "json":
		return escapeDocumentControls(data, true), nil
	case "yaml":
		if !utf8.Valid(data) || hasJSONTextControls(data) {
			// Use a YAML flow document with quoted strings when the block
			// encoder could put controls or line breaks into plain scalars.
			return escapeDocumentControls(data, false), nil
		}

		return yaml.JSONToYAML(data)
	case "toml":
		decoder := json.NewDecoder(bytes.NewReader(data))
		// Keep integers exact through conversion and enforce TOML's int64 range.
		decoder.UseNumber()
		var document any

		if err := decoder.Decode(&document); err != nil {
			return nil, err
		}

		if err := checkTOMLIntegers(document); err != nil {
			return nil, err
		}

		// TOML requires a root table. Store any other top-level value under data.
		if _, isTable := document.(map[string]any); !isTable {
			document = map[string]any{"data": document}
		}

		var output bytes.Buffer

		if err := toml.NewEncoder(&output).SetMarshalJSONNumbers(true).Encode(document); err != nil {
			return nil, err
		}

		return escapeTOMLControls(output.Bytes()), nil
	default:
		return nil, hypeerrors.New(hypeerrors.ErrInvalidInput, "invalid output format")
	}
}

func hasJSONTextControls(data []byte) bool {
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.UseNumber()

	for {
		token, err := decoder.Token()

		if err != nil {
			return false
		}

		if text, ok := token.(string); ok && strings.IndexFunc(text, terminalControl) >= 0 {
			return true
		}
	}
}

func escapeTOMLControls(data []byte) []byte {
	if bytes.IndexFunc(data, documentControl) < 0 {
		return data
	}

	return tomlQuotedString.ReplaceAllFunc(data, func(quoted []byte) []byte {
		if quoted[0] == '"' {
			return escapeDocumentControls(quoted, false)
		}

		if bytes.IndexFunc(quoted, terminalControl) < 0 {
			return quoted
		}

		// Convert literal strings to basic strings to enable escapes. The
		// encoder already excludes ASCII controls from literal strings.
		return strconv.AppendQuote(nil, string(quoted[1:len(quoted)-1]))
	})
}

func checkTOMLIntegers(value any) error {
	switch v := value.(type) {
	case json.Number:
		if !strings.ContainsAny(v.String(), ".eE") {
			_, err := v.Int64()

			return err
		}
	case map[string]any:
		for _, field := range v {
			if err := checkTOMLIntegers(field); err != nil {
				return err
			}
		}
	case []any:
		for _, item := range v {
			if err := checkTOMLIntegers(item); err != nil {
				return err
			}
		}
	}

	return nil
}
