package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/goccy/go-yaml"
	"github.com/pelletier/go-toml/v2"
	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/config"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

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

func writeStructured(out io.Writer, format string, value any, messages i18n.Messages) error {
	data, err := encodeStructured(format, value)

	if err != nil {
		return hypeerrors.Wrap(err, hypeerrors.ErrOutput, fmt.Sprintf(messages.EncodeFailed, strings.ToUpper(format)))
	}

	if len(data) > 0 && data[len(data)-1] != '\n' {
		data = append(data, '\n')
	}

	if _, err := out.Write(data); err != nil {
		return hypeerrors.Wrap(err, hypeerrors.ErrOutput, messages.WriteFailed)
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
		return data, nil
	case "yaml":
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

		return output.Bytes(), nil
	default:
		return nil, hypeerrors.New(hypeerrors.ErrInvalidInput, "invalid output format")
	}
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
