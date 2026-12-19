package update

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

type releaseTestTransport func(*http.Request) (*http.Response, error)

func (send releaseTestTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return send(request)
}

func TestApplyRelease(t *testing.T) {
	installed := []byte("installed executable")
	download := []byte("verified executable")
	checksum := fmt.Sprintf("sha256:%x", sha256.Sum256(download))
	const tag = "v0.2.0"

	cases := []struct {
		name           string
		current        string
		digest         string
		payload        []byte
		metadataStatus int
		assetName      string
		redirect       string
		verify         bool
		want           error
		wantUpdate     bool
		wantDownload   bool
	}{
		{
			name:         "updates to the stable release",
			current:      "v0.1.0",
			wantUpdate:   true,
			wantDownload: true,
		},
		{
			name:         "promotes a prerelease",
			current:      "v0.2.0-rc.1",
			wantUpdate:   true,
			wantDownload: true,
		},
		{name: "already up to date", current: tag},
		{name: "version with build metadata", current: tag + "+local-build"},
		{name: "avoids downgrades", current: "v0.10.0"},
		{
			name:           "no stable release",
			current:        "dev",
			metadataStatus: http.StatusNotFound,
			want:           hypeerrors.ErrUpdateNoRelease,
		},
		{
			name:      "no asset for the platform",
			current:   "dev",
			assetName: "another-platform",
			want:      hypeerrors.ErrUpdateAsset,
		},
		{
			name:         "wrong checksum keeps the old binary",
			current:      "dev",
			digest:       fmt.Sprintf("sha256:%x", sha256.Sum256([]byte("different contents"))),
			want:         hypeerrors.ErrUpdateChecksum,
			wantDownload: true,
		},
		{
			name:         "truncated download keeps the old binary",
			current:      "dev",
			payload:      download[:len(download)-1],
			want:         hypeerrors.ErrUpdateChecksum,
			wantDownload: true,
		},
		{
			name:         "redirect to another provider is rejected",
			current:      "dev",
			redirect:     "https://example.test/binary",
			want:         hypeerrors.ErrUpdateDownload,
			wantDownload: true,
		},
		{
			name:         "required provenance cannot be skipped",
			current:      "dev",
			verify:       true,
			want:         hypeerrors.ErrUpdateProvenance,
			wantDownload: true,
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			t.Setenv("HYPEHOST_API_TOKEN", "fixture-api-token")
			t.Setenv("GH_TOKEN", "fixture-github-token")
			t.Setenv("GITHUB_TOKEN", "fixture-publish-token")

			if test.verify {
				t.Setenv("PATH", t.TempDir())
			}

			name := test.assetName

			if name == "" {
				name = binaryName()
			}

			digest := test.digest

			if digest == "" {
				digest = checksum
			}

			metadata, err := json.Marshal(release{
				Tag:    tag,
				Assets: []asset{{Name: name, Size: int64(len(download)), Digest: digest}},
			})

			if err != nil {
				t.Fatal(err)
			}

			metadataStatus := test.metadataStatus

			if metadataStatus == 0 {
				metadataStatus = http.StatusOK
			}

			payload := test.payload

			if payload == nil {
				payload = download
			}

			target := filepath.Join(t.TempDir(), "hypehost-cli")

			if err := os.WriteFile(target, installed, 0o755); err != nil {
				t.Fatal(err)
			}

			client := newReleaseClient("HypeHost-CLI/test")
			var requestedBinary bool
			client.http.Transport = releaseTestTransport(func(request *http.Request) (*http.Response, error) {
				if request.Header.Get("Authorization") != "" || request.Header.Get("User-Agent") != "HypeHost-CLI/test" {
					t.Fatal("unexpected release request headers")
				}

				response := &http.Response{Header: make(http.Header)}

				switch request.URL.String() {
				case latestReleaseURL:
					response.StatusCode = metadataStatus
					response.Body = io.NopCloser(bytes.NewReader(metadata))
				case releaseBaseURL + tag + "/" + binaryName():
					requestedBinary = true
					response.StatusCode = http.StatusOK
					response.Body = io.NopCloser(bytes.NewReader(payload))

					if test.redirect != "" {
						response.StatusCode = http.StatusFound
						response.Header.Set("Location", test.redirect)
					}
				default:
					t.Fatalf("unexpected request URL: %s", request.URL)
				}

				return response, nil
			})
			result, err := client.apply(t.Context(), target, test.current, test.verify)

			if !errors.Is(err, test.want) {
				t.Fatalf("update error = %v, want %v", err, test.want)
			}

			if result.Updated != test.wantUpdate || requestedBinary != test.wantDownload {
				t.Fatalf("updated = %t, downloaded = %t", result.Updated, requestedBinary)
			}

			want := installed

			if test.wantUpdate {
				want = download

				if result.Version != tag || result.LatestVersion != tag {
					t.Errorf("unexpected update result: %+v", result)
				}
			}

			got, err := os.ReadFile(target)

			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("installed file = %q, err = %v, want %q", got, err, want)
			}
		})
	}
}

func TestFailedReplacementKeepsExecutable(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "hypehost-cli")
	installed := []byte("installed executable")

	if err := os.WriteFile(target, installed, 0o755); err != nil {
		t.Fatal(err)
	}

	if err := replaceExecutable(filepath.Join(dir, "missing-stage"), target); err == nil {
		t.Fatal("expected replacement to fail with a missing staged file")
	}

	got, err := os.ReadFile(target)

	if err != nil || !bytes.Equal(got, installed) {
		t.Fatalf("installed file = %q, err = %v, want %q", got, err, installed)
	}
}
