// Command smsengine combines the CLI and GUI command surfaces in one app.
package main

import (
	"os"

	"github.com/marciodojr/mastersystem-design/internal/smsengine"
)

func main() {
	os.Exit(smsengine.Run(os.Args[1:], os.Stdout, os.Stderr))
}
