// Command smsengine-cli provides the headless ROM build and asset tools.
package main

import (
	"os"

	"github.com/marciodojr/mastersystem-design/internal/smsenginecli"
)

func main() {
	os.Exit(smsenginecli.Run("smsengine-cli", os.Args[1:], os.Stdout, os.Stderr))
}
