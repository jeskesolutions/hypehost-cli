// Package errors defines the failure categories shared by HypeHost CLI packages.
package errors

import (
	"fmt"
	"time"
)

// Kind classifies a failure independently of its message. Use an Err constant
// as the target of errors.Is.
type Kind string

// These categories serve as errors.Is targets across the CLI.
const (
	ErrInvalidInput    Kind = "invalid input"
	ErrInputRequired   Kind = "input required"
	ErrReadInput       Kind = "could not read input"
	ErrInvalidURL      Kind = "invalid API URL"
	ErrInvalidResponse Kind = "invalid API response"
	ErrRequestFailed   Kind = "API request failed"
	ErrAPIChallenge    Kind = "API request challenged by cloudflare"
	ErrConfigPath      Kind = "could not locate config"
	ErrReadConfig      Kind = "could not read config"
	ErrWriteConfig     Kind = "could not save config"
	ErrMissingToken    Kind = "missing API token"
	ErrTokenRemoved    Kind = "rejected API token removed"
	ErrTokenChanged    Kind = "saved token changed before update"
	ErrEncryptToken    Kind = "could not encrypt the token"
	ErrUnlockToken     Kind = "could not unlock the token"
	ErrInterrupted     Kind = "operation interrupted"
	ErrOutput          Kind = "could not produce output"
	ErrDebugLog        Kind = "could not open debug log"
	ErrTranslation     Kind = "could not load translations"

	ErrUpdateNoRelease  Kind = "no stable release is available"
	ErrUpdateCheck      Kind = "could not check for updates"
	ErrUpdateAsset      Kind = "no update binary for this platform"
	ErrUpdateDownload   Kind = "could not download the update"
	ErrUpdateChecksum   Kind = "could not verify the update checksum"
	ErrUpdateProvenance Kind = "could not verify update provenance"
	ErrUpdateBusy       Kind = "another update is in progress"
	ErrUpdateInstall    Kind = "could not replace the executable"

	ErrUninstall     Kind = "could not remove the executable"
	ErrUninstallBusy Kind = "the executable changed or is in use by another operation"
)

// Error returns the category's default display text.
func (k Kind) Error() string { return string(k) }

// Error keeps the display message and the original cause available separately.
type Error struct {
	Kind    Kind
	Message string
	Cause   error
}

// New constructs a classified error. An empty message uses the kind's text.
func New(kind Kind, message string) *Error {
	return &Error{Kind: kind, Message: message}
}

// Wrap classifies a cause and optionally supplies a display message. A nil
// cause returns nil.
func Wrap(cause error, kind Kind, message string) error {
	if cause == nil {
		return nil
	}

	return &Error{Kind: kind, Message: message, Cause: cause}
}

// Error returns the display message or falls back to the category's default text.
func (e *Error) Error() string {
	if e.Message != "" {
		return e.Message
	}

	return e.Kind.Error()
}

// Unwrap exposes the cause to errors.Is and errors.As.
func (e *Error) Unwrap() error { return e.Cause }

// Is matches a Kind target against the error's category.
func (e *Error) Is(target error) bool {
	kind, ok := target.(Kind)

	return ok && kind == e.Kind
}

// HTTPError is the status of a failed HTTP response.
type HTTPError int

// Error formats the HTTP status for display.
func (e HTTPError) Error() string { return fmt.Sprintf("HTTP %d", e) }

// StatusCode returns the server's HTTP status code.
func (e HTTPError) StatusCode() int { return int(e) }

// Is classifies HTTP failures as ErrRequestFailed.
func (e HTTPError) Is(target error) bool { return target == ErrRequestFailed }

// RetryAfterError carries the wait time supplied with a failed HTTP response.
type RetryAfterError struct {
	HTTPError
	Delay time.Duration
}

// Unwrap preserves matching and inspection of the original HTTP status.
func (e RetryAfterError) Unwrap() error { return e.HTTPError }
