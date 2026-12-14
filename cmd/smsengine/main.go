// Command smsengine combines the CLI and GUI command surfaces in one app.
package main

import (
	"fmt"
	"io"
	"os"

	"github.com/marciodojr/mastersystem-design/internal/smsenginecli"
	"github.com/marciodojr/mastersystem-design/internal/smsenginecmd"
	"github.com/marciodojr/mastersystem-design/internal/smsenginegui"
)

const usage = `Usage: smsengine <command> [options]

Commands:
  open <folder>                   Open or create a project in the workspace
  workspace <folder>              Alias for open
  play <rom-file>                 Play a cartridge
  build [-o output.sms] <project> Build a Go ROM project
  asset-declarations <project>    Write Go asset declarations
  assets generate [options]       Generate an asset batch
  assets install-library <dir>    Install the curated library`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) == 0 {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	if smsenginecmd.IsGUICommand(args[0]) {
		return smsenginegui.Run(args, stdout, stderr)
	}
	if smsenginecmd.IsCLICommand(args[0]) {
		return smsenginecli.Run("smsengine", args, stdout, stderr)
	}
	fmt.Fprintln(stderr, usage)
	return 2
}
