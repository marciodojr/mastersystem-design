// Package smsengine combines the shared CLI with the desktop commands.
package smsengine

import (
	"fmt"
	"io"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/cli"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor"
)

// Run dispatches one command and returns its process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		if err := editor.Run("", ""); err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return 0
	}
	return cli.Run("smsengine", args, stdout, stderr, cli.Desktop{Open: gui.OpenCommand(), Play: gui.PlayCommand()})
}
