//go:build !windows

package update

import "os"

func replaceExecutable(stage, target string) error {
	return os.Rename(stage, target)
}
