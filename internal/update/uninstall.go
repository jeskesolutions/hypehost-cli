package update

import (
	"context"
	"os"
	"path/filepath"
	"runtime"

	hypeerrors "github.com/jeskesolutions/hypehost-cli/pkg/errors"
)

// Uninstall removes the running CLI executable and returns its original path.
func Uninstall(ctx context.Context) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}

	target, err := executablePath()

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUninstall, "")
	}

	root, err := os.OpenRoot(filepath.Dir(target))

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUninstall, "")
	}

	defer func() { _ = root.Close() }()
	name := filepath.Base(target)
	original, err := root.Lstat(name)

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUninstall, "")
	}

	if !original.Mode().IsRegular() {
		return "", hypeerrors.New(hypeerrors.ErrUninstall, "uninstall target must be a regular file")
	}

	// Linux can report the old path for a running executable that was replaced.
	// Compare against the image itself before doing anything to that path.
	if runtime.GOOS == "linux" {
		running, err := os.Stat("/proc/self/exe")

		if err != nil {
			return "", hypeerrors.Wrap(err, hypeerrors.ErrUninstall, "")
		}

		if !os.SameFile(original, running) {
			return "", hypeerrors.ErrUninstallBusy
		}
	}

	lock := executableLock(target)
	locked, err := lock.TryLock()

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUninstall, "")
	}

	if !locked {
		return "", hypeerrors.ErrUninstallBusy
	}

	defer func() { _ = lock.Close() }()
	current, err := root.Lstat(name)

	if err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUninstall, "")
	}

	if !os.SameFile(original, current) {
		return "", hypeerrors.ErrUninstallBusy
	}

	if err := ctx.Err(); err != nil {
		return "", err
	}

	// On Windows, Root.Remove uses POSIX deletion when supported by the file
	// system, so the directory entry can go away while the CLI is running.
	if err := root.Remove(name); err != nil {
		return "", hypeerrors.Wrap(err, hypeerrors.ErrUninstall, "")
	}

	return target, nil
}
