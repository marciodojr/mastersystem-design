// Package smsengine combines the shared CLI with the desktop commands.
package smsengine

import (
	"io"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/cli"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui"
)

// Run dispatches one command and returns its process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return cli.Run("smsengine", args, stdout, stderr, cli.Desktop{Open: gui.OpenCommand(), Play: gui.PlayCommand()})
}
