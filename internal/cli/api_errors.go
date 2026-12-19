package cli

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
	"github.com/jeskesolutions/hypehost-cli/internal/i18n"
)

// apiRequestError renders request failures while preserving the original cause.
// Credential rejection is handled before this function is called.
func apiRequestError(messages i18n.Messages, err error, profile bool) error {
	statusMessage, invalidResponse, requestFailed := messages.APIHTTPStatus, messages.APIInvalidResponse, messages.APIRequestFailed

	if profile {
		statusMessage, invalidResponse, requestFailed = messages.HTTPStatus, messages.InvalidResponse, messages.RequestFailed
	}

	var status hypeerrors.HTTPError

	switch {
	case errors.As(err, &status):
		message := apiHTTPMessage(messages, err, status.StatusCode(), statusMessage)

		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, message)
	case errors.Is(err, context.Canceled):
		return hypeerrors.Wrap(err, hypeerrors.ErrInterrupted, messages.Interrupted)
	case errors.Is(err, context.DeadlineExceeded):
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, messages.APITimeout)
	case errors.Is(err, hypeerrors.ErrInvalidResponse):
		return hypeerrors.Wrap(err, hypeerrors.ErrInvalidResponse, invalidResponse)
	default:
		return hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, requestFailed)
	}
}

func apiHTTPMessage(messages i18n.Messages, err error, status int, fallback string) string {
	message := messages.APIStatusMessages[strconv.Itoa(status)]

	if message == "" {
		if status >= http.StatusInternalServerError && status < 600 {
			fallback = messages.APIServerError
		}

		return fmt.Sprintf(fallback, status)
	}

	if status != http.StatusTooManyRequests && status != http.StatusServiceUnavailable {
		return message
	}

	var retry hypeerrors.RetryAfterError

	if errors.As(err, &retry) && retry.Delay > 0 {
		seconds := (retry.Delay-1)/time.Second + 1

		return message + " " + fmt.Sprintf(messages.APIRetryAfter, seconds)
	}

	return message + " " + messages.APIRetryLater
}
