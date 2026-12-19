// Command hypehost-cli manages HypeHost resources from the terminal.
package main

import (
	"os"

	"github.com/jeskesolutions/hypehost-cli/internal/cli"
)

func main() {
	if err := cli.Execute(); err != nil {
		cli.PrintError(err)
		os.Exit(1)
	}
}
