// Command smsengine-cli provides the headless ROM build and asset tools.
package main

import (
	"os"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/cli"
)

func main() {
	os.Exit(cli.Run("smsengine-cli", os.Args[1:], os.Stdout, os.Stderr))
}
