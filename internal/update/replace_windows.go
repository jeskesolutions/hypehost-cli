package update

import (
	"errors"
	"os"
)

func replaceExecutable(stage, target string) error {
	backup := target + ".update-backup"
	info, err := os.Lstat(backup)

	if err == nil {
		if !info.Mode().IsRegular() {
			return &os.PathError{Op: "remove update backup", Path: backup, Err: os.ErrInvalid}
		}

		if err := os.Remove(backup); err != nil {
			return err
		}
	} else if !errors.Is(err, os.ErrNotExist) {
		return err
	}

	// Windows can rename a running executable to a backup. Its file may
	// remain in use until the process exits, so the next update can remove it.
	if err := os.Rename(target, backup); err != nil {
		return err
	}

	if err := os.Rename(stage, target); err != nil {
		return errors.Join(err, os.Rename(backup, target))
	}

	_ = os.Remove(backup)

	return nil
}
