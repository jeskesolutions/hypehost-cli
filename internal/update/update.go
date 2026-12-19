// Package update installs verified stable releases and removes the installed CLI.
package update

import (
	"context"
	"go/version"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/gofrs/flock"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/internal/errors"
)

// Result describes the installed version after checking the latest stable release.
type Result struct {
	Version       string `json:"version"`
	LatestVersion string `json:"latest_version"`
	Updated       bool   `json:"updated"`
}

// Apply checks the official release and replaces the running executable when
// the stable version is newer. Set verifyProvenance to require its CI attestation.
func Apply(ctx context.Context, current, userAgent string, verifyProvenance bool) (Result, error) {
	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	target, err := executablePath()

	if err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	return newReleaseClient(userAgent).apply(ctx, target, current, verifyProvenance)
}

func (c releaseClient) apply(ctx context.Context, target, current string, verifyProvenance bool) (Result, error) {
	info, err := os.Stat(target)

	if err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	if !info.Mode().IsRegular() {
		return Result{}, hypeerrors.New(hypeerrors.ErrUpdateInstall, "update target must be a regular file")
	}

	latest, err := c.latest(ctx)

	if err != nil {
		return Result{}, err
	}

	result := Result{Version: current, LatestVersion: latest.Tag}

	if !available(current, latest.Tag) {
		return result, nil
	}

	binary, err := latest.binary(binaryName())

	if err != nil {
		return Result{}, err
	}

	lock := executableLock(target)
	locked, err := lock.TryLock()

	if err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	if !locked {
		return Result{}, hypeerrors.ErrUpdateBusy
	}

	defer func() { _ = lock.Close() }()

	stage, err := os.CreateTemp(filepath.Dir(target), ".hypehost-cli-update-*")

	if err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	defer func() {
		_ = stage.Close()
		_ = os.Remove(stage.Name())
	}()

	if err := c.download(ctx, latest.Tag, binary, stage); err != nil {
		return Result{}, err
	}

	if err := stage.Chmod(info.Mode().Perm() &^ 0o022); err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	if err := stage.Sync(); err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	if err := stage.Close(); err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	if verifyProvenance {
		if err := verifyAttestation(ctx, stage.Name(), latest.Tag); err != nil {
			return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateProvenance, "")
		}
	}

	// A concurrent installation may have replaced the target during the download.
	currentInfo, err := os.Stat(target)

	if err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	if !os.SameFile(info, currentInfo) {
		return Result{}, hypeerrors.ErrUpdateBusy
	}

	if err := ctx.Err(); err != nil {
		return Result{}, err
	}

	if err := replaceExecutable(stage.Name(), target); err != nil {
		return Result{}, hypeerrors.Wrap(err, hypeerrors.ErrUpdateInstall, "")
	}

	result.Version = latest.Tag
	result.Updated = true

	return result, nil
}

func executablePath() (string, error) {
	executable, err := os.Executable()

	if err != nil {
		return "", err
	}

	return filepath.EvalSymlinks(executable)
}

// Both operations lock a separate file so replacing the executable cannot
// change the identity of the lock.
func executableLock(target string) *flock.Flock {
	return flock.New(target+".update.lock", flock.SetPermissions(0o600))
}

func binaryName() string {
	name := "hypehost-cli_" + runtime.GOOS + "_" + runtime.GOARCH

	if runtime.GOOS == "windows" {
		name += ".exe"
	}

	return name
}

// The release workflow uses three numeric components for stable tags.
func available(current, latest string) bool {
	current, _, _ = strings.Cut(current, "+")
	core, _, prerelease := strings.Cut(current, "-")
	comparison := version.Compare("go"+strings.TrimPrefix(core, "v"), "go"+strings.TrimPrefix(latest, "v"))

	return comparison < 0 || comparison == 0 && prerelease
}
