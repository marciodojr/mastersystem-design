// Package smsengine routes bundled commands to the desktop and CLI handlers.
package smsengine

import (
	"fmt"
	"io"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/cli"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui"
)

const usage = `Usage: smsengine <command> [options]

Commands:
  open <folder>                   Open or create a project in the workspace
  play <rom-file>                 Play a cartridge
  build [-o output.sms] <project> Build a Go ROM project
  asset-declarations <project>    Write Go asset declarations
  assets generate [options]       Generate an asset batch
  assets tileset [options]        Preview, import or place a Tile Set
  assets install-library <dir>    Install the curated library`

// Run dispatches one command and returns its process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) > 0 {
		switch args[0] {
		case "open":
			return gui.Open(args[1:], stdout, stderr)
		case "play":
			return gui.Play(args[1:], stdout, stderr)
		case "build", "asset-declarations", "assets":
			return cli.Run("smsengine", args, stdout, stderr)
		}
	}
	fmt.Fprintln(stderr, usage)
	return 2
}
