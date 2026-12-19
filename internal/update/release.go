package update

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"math"
	"net/http"
	"regexp"
	"strings"
	"time"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

const (
	repository       = "jeskesolutions/hypehost-cli"
	latestReleaseURL = "https://api.github.com/repos/" + repository + "/releases/latest"
	releaseBaseURL   = "https://github.com/" + repository + "/releases/download/"
	maxReleaseJSON   = 1 << 20
)

var stableTag = regexp.MustCompile(`^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

type release struct {
	Tag        string  `json:"tag_name"`
	Draft      bool    `json:"draft"`
	Prerelease bool    `json:"prerelease"`
	Assets     []asset `json:"assets"`
}

type asset struct {
	Name   string `json:"name"`
	Size   int64  `json:"size"`
	Digest string `json:"digest"`
}

type releaseClient struct {
	http      *http.Client
	userAgent string
}

func newReleaseClient(userAgent string) releaseClient {
	return releaseClient{
		http: &http.Client{
			Timeout:       2 * time.Minute,
			CheckRedirect: releaseRedirect,
		},
		userAgent: userAgent,
	}
}

// GitHub redirects asset downloads to its HTTPS release storage.
func releaseRedirect(request *http.Request, via []*http.Request) error {
	if len(via) >= 10 || request.URL.Scheme != "https" || request.URL.User != nil {
		return http.ErrUseLastResponse
	}

	switch request.URL.Host {
	case "api.github.com", "github.com", "release-assets.githubusercontent.com", "objects.githubusercontent.com", "github-releases.githubusercontent.com":
		return nil
	default:
		return http.ErrUseLastResponse
	}
}

func (c releaseClient) get(ctx context.Context, url, accept string) (io.ReadCloser, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)

	if err != nil {
		return nil, err
	}

	request.Header.Set("Accept", accept)
	request.Header.Set("User-Agent", c.userAgent)
	request.Header.Set("Cache-Control", "no-cache, no-store, max-age=0")
	request.Header.Set("Pragma", "no-cache")

	if accept == "application/vnd.github+json" {
		request.Header.Set("X-GitHub-Api-Version", "2026-03-10")
	}

	response, err := c.http.Do(request)

	if err != nil {
		return nil, err
	}

	if response.StatusCode != http.StatusOK {
		_ = response.Body.Close()

		return nil, hypeerrors.HTTPError(response.StatusCode)
	}

	return response.Body, nil
}

func (c releaseClient) latest(ctx context.Context) (release, error) {
	body, err := c.get(ctx, latestReleaseURL, "application/vnd.github+json")

	if errors.Is(err, hypeerrors.HTTPError(http.StatusNotFound)) {
		return release{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateNoRelease, "")
	}

	if err != nil {
		return release{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateCheck, "")
	}

	defer func() { _ = body.Close() }()

	var latest release

	if err := json.NewDecoder(io.LimitReader(body, maxReleaseJSON)).Decode(&latest); err != nil {
		return release{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateCheck, "")
	}

	if latest.Draft || latest.Prerelease || !stableTag.MatchString(latest.Tag) {
		return release{}, hypeerrors.Wrap(hypeerrors.ErrInvalidResponse, hypeerrors.ErrUpdateCheck, "invalid stable release")
	}

	return latest, nil
}

func (r release) binary(name string) (asset, error) {
	for _, candidate := range r.Assets {
		if candidate.Name == name {
			return candidate, nil
		}
	}

	return asset{}, hypeerrors.ErrUpdateAsset
}

func (c releaseClient) download(ctx context.Context, tag string, binary asset, dest io.Writer) error {
	digest, hasPrefix := strings.CutPrefix(binary.Digest, "sha256:")
	expected, err := hex.DecodeString(digest)

	if !hasPrefix || err != nil || len(expected) != sha256.Size || binary.Size <= 0 || binary.Size == math.MaxInt64 {
		return &hypeerrors.Error{Kind: hypeerrors.ErrUpdateChecksum, Message: "invalid release asset digest or size", Cause: err}
	}

	// Construct the download URL from the validated tag and known asset name.
	body, err := c.get(ctx, releaseBaseURL+tag+"/"+binary.Name, "application/octet-stream")

	if err != nil {
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateDownload, "")
	}

	defer func() { _ = body.Close() }()
	hash := sha256.New()
	written, err := io.Copy(io.MultiWriter(dest, hash), io.LimitReader(body, binary.Size+1))

	if err != nil {
		return hypeerrors.Wrap(err, hypeerrors.ErrUpdateDownload, "")
	}

	if written != binary.Size || !bytes.Equal(hash.Sum(nil), expected) {
		return hypeerrors.ErrUpdateChecksum
	}

	return nil
}
