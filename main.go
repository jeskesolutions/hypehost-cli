// Command hypehost-cli manages HypeHost resources from the terminal.
package main

import (
	"fmt"
	"os"

	"github.com/jeskesolutions/hypehost-cli/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		_, _ = fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
