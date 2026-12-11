// Command smsengine hosts the integrated Master System ROM development tools.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
	"github.com/marciodojr/mastersystem-design/internal/frontend/gallery"
	"github.com/marciodojr/mastersystem-design/internal/smsengine"
)

const usage = `Usage: smsengine <command> [options]

Commands:
  workspace <folder>              Open or create a ROM development workspace
  gallery                        Open the Component Gallery
  play <rom-file>                 Play a cartridge
  build [-o output.sms] <project> Build a Go ROM project
  asset-declarations <project>    Write Go asset declarations
  tiles [options]                 Open the tile editor
  sound [options]                 Open the sound editor
  assets generate [options]       Generate an asset batch
  assets install-library <dir>    Install the curated library`

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, func(machine *emulator.Machine) error {
		return frontend.Run(machine, "SMS Engine — Play")
	}))
}

func run(args []string, stdout, stderr io.Writer, start func(*emulator.Machine) error) int {
	if len(args) == 1 && isHelp(args[0]) {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) > 0 {
		switch args[0] {
		case "workspace":
			flags := flag.NewFlagSet("workspace", flag.ContinueOnError)
			libraryDir := flags.String("library-dir", "", "shared asset library directory")
			return runCommand(flags, args[1:], "<folder>", 1, 1, stdout, stderr, func() error {
				return smsengine.Run(flags.Arg(0), *libraryDir)
			})
		case "gallery":
			flags := flag.NewFlagSet("gallery", flag.ContinueOnError)
			return runCommand(flags, args[1:], "", 0, 0, stdout, stderr, gallery.Run)
		case "play":
			return runPlay(args[1:], stdout, stderr, start)
		case "build", "asset-declarations", "tiles", "sound", "assets":
			return runAuthoring(args, stdout, stderr)
		}
	}
	fmt.Fprintln(stderr, usage)
	return 2
}

func runPlay(args []string, stdout, stderr io.Writer, start func(*emulator.Machine) error) int {
	const playUsage = "Usage: smsengine play <rom-file>"
	if len(args) == 1 && isHelp(args[0]) {
		fmt.Fprintln(stdout, playUsage)
		return 0
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(stderr, playUsage)
		return 2
	}
	machine, err := frontend.OpenROM(args[0])
	if err != nil {
		fmt.Fprintf(stderr, "smsengine: %v\n", err)
		return 1
	}
	if err := start(machine); err != nil {
		fmt.Fprintf(stderr, "smsengine: start playback: %v\n", err)
		return 1
	}
	return 0
}

func isHelp(option string) bool {
	return option == "-h" || option == "--help"
}
