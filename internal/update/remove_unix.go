//go:build !windows

package update

import (
	"os"
	"path/filepath"
)

func removeExecutable(root *os.Root, target string) error {
	return root.Remove(filepath.Base(target))
}
