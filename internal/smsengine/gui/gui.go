// Package gui handles desktop commands for the bundled application.
package gui

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/playback"
)

// Play launches standalone cartridge playback.
func Play(args []string, stdout, stderr io.Writer) int {
	const playUsage = "Usage: smsengine play <rom-file>"
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(stdout, playUsage)
		return 0
	}
	if len(args) != 1 || strings.HasPrefix(args[0], "-") {
		fmt.Fprintln(stderr, playUsage)
		return 2
	}
	if err := playback.Run(args[0]); err != nil {
		fmt.Fprintf(stderr, "smsengine: %v\n", err)
		return 1
	}
	return 0
}

// Open parses project options and starts the integrated editor.
func Open(args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("open", flag.ContinueOnError)
	libraryDir := flags.String("library-dir", "", "shared asset library directory")
	flags.SetOutput(stderr)
	flags.Usage = func() {}
	printUsage := func(output io.Writer) {
		fmt.Fprintln(output, "Usage: smsengine open [options] <folder>")
		flags.SetOutput(output)
		flags.PrintDefaults()
	}
	if err := flags.Parse(args); err != nil {
		if err == flag.ErrHelp {
			printUsage(stdout)
			return 0
		}
		printUsage(stderr)
		return 2
	}
	if flags.NArg() != 1 {
		printUsage(stderr)
		return 2
	}
	if err := editor.Run(flags.Arg(0), *libraryDir); err != nil {
		fmt.Fprintf(stderr, "smsengine %s: %v\n", flags.Name(), err)
		return 1
	}
	return 0
}
