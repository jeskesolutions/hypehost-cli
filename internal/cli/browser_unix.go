//go:build !windows

package cli

import (
	"os"
	"os/exec"
	"runtime"
	"strings"
)

func openBrowser(link string) error {
	launcher := "xdg-open"

	if runtime.GOOS == "darwin" {
		launcher = "open"
	}

	cmd := exec.Command(launcher, link)
	environ := os.Environ()
	cmd.Env = make([]string, 0, len(environ))

	// Keep the CLI credentials out of the browser launcher's environment.
	for _, entry := range environ {
		name, _, _ := strings.Cut(entry, "=")

		if name != "HYPEHOST_API_TOKEN" && name != passphraseEnv {
			cmd.Env = append(cmd.Env, entry)
		}
	}

	if err := cmd.Start(); err != nil {
		return err
	}

	go func() { _ = cmd.Wait() }()

	return nil
}
