// Package api provides the shared HTTP transport for the HypeHost client API.
package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"net/url"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

// releaseVersion contains the Git tag set by the release build.
var releaseVersion string

// Client sends authenticated requests to one HypeHost API base URL.
type Client struct {
	baseURL   *url.URL
	token     string
	userAgent string
	http      *http.Client
	logger    *zap.Logger
}

// NewClient creates a client with a 15-second request timeout. A nil logger
// disables HTTP diagnostics.
func NewClient(baseURL, token string, logger *zap.Logger) (*Client, error) {
	endpoint, err := ParseBaseURL(baseURL)

	if err != nil {
		return nil, err
	}

	return &Client{
		baseURL:   endpoint,
		token:     token,
		userAgent: UserAgent(),
		http: &http.Client{
			Timeout: 15 * time.Second,
			// Keep credentials scoped to the configured URL. DoJSON
			// classifies the redirect response.
			CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		logger: logger,
	}, nil
}

// Version returns the release tag, module version, or dev for a local build.
func Version() string {
	version := releaseVersion

	if version == "" {
		if info, ok := debug.ReadBuildInfo(); ok {
			version = info.Main.Version
		}
	}

	if version == "" || version == "(devel)" {
		version = "dev"
	}

	return version
}

// UserAgent identifies the CLI and its version in HTTP requests.
func UserAgent() string {
	return "HypeHost-CLI/" + strings.TrimPrefix(Version(), "v")
}

// ParseBaseURL parses an absolute base URL with an HTTP or HTTPS scheme.
func ParseBaseURL(baseURL string) (*url.URL, error) {
	endpoint, err := url.Parse(baseURL)

	if err != nil {
		return nil, hypeerrors.Wrap(err, hypeerrors.ErrInvalidURL, "")
	}

	if endpoint.Host == "" || (endpoint.Scheme != "https" && endpoint.Scheme != "http") {
		return nil, hypeerrors.ErrInvalidURL
	}

	return endpoint, nil
}

// DoJSON sends a request to a path relative to the API base URL. A nil input
// omits the request body. A nil output or HTTP 204 skips JSON decoding.
// A response outside the 2xx range returns a typed HTTP error. The status is
// zero if the request fails before receiving a response.
// Diagnostics log the route pattern so path parameters stay out of the log.
func (c *Client) DoJSON(ctx context.Context, method, route, pattern string, query url.Values, input, output any) (status int, err error) {
	if c.logger != nil {
		started := time.Now()
		defer func() {
			c.logger.Debug("HTTP",
				zap.String("method", method),
				zap.String("route", pattern),
				zap.Int("status", status),
				zap.Duration("duration", time.Since(started).Round(time.Microsecond)),
				zap.String("result", requestResult(status, err)),
			)
		}()
	}

	endpoint := c.baseURL.JoinPath(route)

	if len(query) > 0 {
		values := endpoint.Query()

		for name, entries := range query {
			values[name] = entries
		}

		endpoint.RawQuery = values.Encode()
	}

	var body io.Reader

	if input != nil {
		data, err := json.Marshal(input)

		if err != nil {
			return 0, hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, "could not encode request body")
		}

		body = bytes.NewReader(data)
	}

	req, err := http.NewRequestWithContext(ctx, method, endpoint.String(), body)

	if err != nil {
		return 0, hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, "could not create request")
	}

	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Set("Cache-Control", "no-cache, no-store, max-age=0")
	req.Header.Set("Pragma", "no-cache")

	if input != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.http.Do(req)

	if err != nil {
		return 0, hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, "")
	}

	defer func() { _ = resp.Body.Close() }()

	status = resp.StatusCode

	// A Cloudflare Challenge Page is an edge response, even when its HTTP
	// status also matches an ordinary API authorization error.
	if strings.EqualFold(resp.Header.Get("CF-Mitigated"), "challenge") {
		return status, hypeerrors.Wrap(hypeerrors.HTTPError(status), hypeerrors.ErrAPIChallenge, "")
	}

	if status < http.StatusOK || status >= http.StatusMultipleChoices {
		return status, responseError(status, resp.Header.Get("Retry-After"))
	}

	if output == nil || status == http.StatusNoContent {
		_, err := io.Copy(io.Discard, resp.Body)

		return status, hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, "could not read response body")
	}

	if err := json.NewDecoder(resp.Body).Decode(output); err != nil {
		return status, hypeerrors.Wrap(err, hypeerrors.ErrInvalidResponse, "")
	}

	// Drain the remaining body so the transport can reuse the connection.
	_, err = io.Copy(io.Discard, resp.Body)

	return status, hypeerrors.Wrap(err, hypeerrors.ErrRequestFailed, "could not read response body")
}

func responseError(status int, header string) error {
	failure := hypeerrors.HTTPError(status)

	if status == http.StatusTooManyRequests || status == http.StatusServiceUnavailable {
		if delay := retryAfter(header, time.Now()); delay > 0 {
			return hypeerrors.RetryAfterError{HTTPError: failure, Delay: delay}
		}
	}

	return failure
}

func retryAfter(header string, now time.Time) time.Duration {
	header = strings.TrimSpace(header)
	const maxSeconds = math.MaxInt64 / int64(time.Second)

	if seconds, err := strconv.ParseUint(header, 10, 64); err == nil && seconds <= uint64(maxSeconds) {
		return time.Duration(seconds) * time.Second
	}

	if until, err := http.ParseTime(header); err == nil {
		return max(0, until.Sub(now))
	}

	return 0
}

func requestResult(status int, err error) string {
	switch {
	case err == nil:
		return "ok"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, hypeerrors.ErrAPIChallenge):
		return "cloudflare_challenge"
	case status >= http.StatusMultipleChoices:
		return "http_error"
	case errors.Is(err, hypeerrors.ErrInvalidResponse):
		return "invalid_json"
	default:
		return "request_failed"
	}
}
