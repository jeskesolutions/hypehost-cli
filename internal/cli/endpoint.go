package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"github.com/spf13/cobra"

	"github.com/jeskesolutions/hypehost-cli/internal/api"
	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

// Resource identifiers use the first group of a UUIDv4.
var identifierPattern = regexp.MustCompile(`^[0-9a-fA-F]{8}$`)

type endpointRequest struct {
	method  string
	route   string
	pattern string
	query   url.Values
	body    map[string]json.RawMessage
}

func newEndpointCommand(operation endpoint, name string, messages i18n.Messages) *cobra.Command {
	params := pathParameters(operation.route)
	use := name

	for _, param := range params {
		use += " <" + param + ">"
	}

	description := messages.APICommands[operation.command]
	help := description

	if len(operation.body.required) > 0 {
		help += "\n\n" + fmt.Sprintf(messages.APIRequiredFields, strings.Join(operation.body.required, ", "))
	}

	if len(params) > 0 {
		help += "\n\n" + messages.APIIDFormat
	}

	cmd := &cobra.Command{
		Use:   use,
		Short: description,
		Long:  help,
		Args: func(_ *cobra.Command, args []string) error {
			if len(args) != len(params) {
				return hypeerrors.New(hypeerrors.ErrInvalidInput, fmt.Sprintf(messages.APIArgumentCount, len(params), len(args)))
			}

			for i, param := range params {
				if !identifierPattern.MatchString(args[i]) {
					message := fmt.Sprintf(messages.APIPathParameter, param, args[i]) + ". " + messages.APIIDFormat

					return hypeerrors.New(hypeerrors.ErrInvalidInput, message)
				}
			}

			return nil
		},
		RunE: func(cmd *cobra.Command, args []string) error {
			query, err := operation.readQuery(cmd, messages)

			if err != nil {
				return err
			}

			body, err := operation.readBody(cmd, messages)

			if err != nil {
				return err
			}

			route := operation.route

			for i, param := range params {
				route = strings.Replace(route, "{"+param+"}", url.PathEscape(args[i]), 1)
			}

			request := endpointRequest{method: operation.method, route: route, pattern: operation.route, query: query, body: body}

			return runEndpoint(cmd, operation.command, messages, request)
		},
	}
	operation.addFlags(cmd, messages)

	return cmd
}

func pathParameters(route string) []string {
	params := []string{}

	for _, segment := range strings.Split(route, "/") {
		if name, ok := strings.CutPrefix(segment, "{"); ok {
			params = append(params, strings.TrimSuffix(name, "}"))
		}
	}

	return params
}

func runEndpoint(cmd *cobra.Command, command string, messages i18n.Messages, request endpointRequest) error {
	prepared, err := prepareCommand(cmd, messages)

	if err != nil {
		return err
	}

	token, err := prepared.tokenForCommand(cmd)

	if err != nil {
		return err
	}

	messages = prepared.messages
	client, closeLog, err := newAPIClient(cmd.Context(), prepared.settings.APIURL(), token.value, messages)

	if err != nil {
		return err
	}

	defer closeLog()

	description := messages.APICommands[command]

	if err := checkEndpointProfile(cmd, client, prepared, token, description); err != nil {
		return err
	}

	if prepared.format != "" {
		response, err := fetchEndpoint(cmd.Context(), client, prepared, token, request)

		if err != nil {
			return err
		}

		return writeStructured(cmd.OutOrStdout(), prepared.format, response, messages)
	}

	return showTerminal(
		cmd.Context(),
		cmd.OutOrStdout(),
		messages,
		messages.APILoading,
		func(ctx context.Context, styled bool) (string, error) {
			response, err := fetchEndpoint(ctx, client, prepared, token, request)

			if err != nil {
				return "", err
			}

			return endpointText(description, response, styled), nil
		},
	)
}

// checkEndpointProfile verifies the token and renders the greeting before the action starts.
func checkEndpointProfile(cmd *cobra.Command, client *api.Client, prepared preparedCommand, token commandToken, action string) error {
	out := cmd.OutOrStdout()

	if prepared.format != "" {
		out = cmd.ErrOrStderr()

		if !isTerminalDisplay(out) {
			_, err := fetchProfile(cmd.Context(), client, prepared, token)

			return err
		}
	}

	messages := prepared.messages

	return showTerminal(cmd.Context(), out, messages, messages.ProfileLoading, func(ctx context.Context, styled bool) (string, error) {
		profile, err := fetchProfile(ctx, client, prepared, token)

		if err != nil {
			return "", err
		}

		return profileGreeting(profile, messages, action, styled), nil
	})
}

func fetchEndpoint(
	ctx context.Context,
	client *api.Client,
	prepared preparedCommand,
	token commandToken,
	request endpointRequest,
) (json.RawMessage, error) {
	messages := prepared.messages
	var response json.RawMessage
	var body any

	if request.body != nil {
		body = request.body
	}

	status, err := client.DoJSON(ctx, request.method, request.route, request.pattern, request.query, body, &response)

	if err != nil {
		if accessErr := prepared.apiAccessError(ctx, token, err); accessErr != nil {
			return nil, accessErr
		}

		return nil, endpointError(messages, err)
	}

	// Give renderers a status document for successful responses with an empty body.
	if len(response) == 0 {
		return json.Marshal(map[string]int{"status": status})
	}

	return response, nil
}

func endpointError(messages i18n.Messages, err error) error {
	var status hypeerrors.HTTPError

	switch {
	case errors.As(err, &status):
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, fmt.Sprintf(messages.APIHTTPStatus, status.StatusCode()))
	case errors.Is(err, hypeerrors.ErrInvalidResponse):
		return hypeerrors.Wrap(err, hypeerrors.ErrInvalidResponse, messages.APIInvalidResponse)
	case errors.Is(err, context.Canceled):
		return hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, messages.Interrupted)
	default:
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, messages.APIRequestFailed)
	}
}
