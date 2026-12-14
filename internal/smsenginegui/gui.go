// Package smsenginegui implements the project workspace and playback.
package smsenginegui

import (
	"flag"
	"fmt"
	"io"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
	"github.com/marciodojr/mastersystem-design/internal/smsengine"
)

// Run handles the desktop commands routed by smsengine.
func Run(args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 {
		switch args[0] {
		case "open", "workspace":
			return runWorkspace(args[0], args[1:], stdout, stderr)
		case "play":
			return runPlay(args[1:], stdout, stderr, frontend.Run)
		}
	}
	fmt.Fprintln(stderr, "smsengine: expected open or play")
	return 2
}

func runPlay(args []string, stdout, stderr io.Writer, start func(*emulator.Machine, string) error) int {
	const playUsage = "Usage: smsengine play <rom-file>"
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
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
	if err := start(machine, "SMS Engine — Play"); err != nil {
		fmt.Fprintf(stderr, "smsengine: start playback: %v\n", err)
		return 1
	}
	return 0
}

func runWorkspace(command string, args []string, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet(command, flag.ContinueOnError)
	libraryDir := flags.String("library-dir", "", "shared asset library directory")
	flags.SetOutput(stderr)
	flags.Usage = func() {}
	printUsage := func(output io.Writer) {
		fmt.Fprintf(output, "Usage: smsengine %s [options] <folder>\n", command)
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
	if err := smsengine.Run(flags.Arg(0), *libraryDir); err != nil {
		fmt.Fprintf(stderr, "smsengine %s: %v\n", flags.Name(), err)
		return 1
	}
	return 0
}
