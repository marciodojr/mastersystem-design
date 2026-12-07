package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, frontend.Run))
}

func run(args []string, stdout, stderr io.Writer, start func(*emulator.Machine) error) int {
	flags := flag.NewFlagSet("mastersystem", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {
		fmt.Fprintln(stdout, "Usage: mastersystem <rom-file>")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.Usage()
			return 0
		}
		fmt.Fprintf(stderr, "mastersystem: parse arguments: %v\n", err)
		return 2
	}
	if flags.NArg() != 1 {
		fmt.Fprintf(stderr, "mastersystem: expected exactly one ROM path, got %d\n", flags.NArg())
		fmt.Fprintln(stderr, "Usage: mastersystem <rom-file>")
		return 2
	}
	romPath := flags.Arg(0)
	if strings.HasPrefix(romPath, "-") {
		fmt.Fprintf(stderr, "mastersystem: unexpected option %q\n", romPath)
		fmt.Fprintln(stderr, "Usage: mastersystem <rom-file>")
		return 2
	}
	rom, err := os.ReadFile(romPath)
	if err != nil {
		fmt.Fprintf(stderr, "mastersystem: read ROM %q: %v\n", romPath, err)
		return 1
	}
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		fmt.Fprintf(stderr, "mastersystem: construct machine from ROM %q: %v\n", romPath, err)
		return 1
	}
	if err := start(machine); err != nil {
		fmt.Fprintf(stderr, "mastersystem: start frontend: %v\n", err)
		return 1
	}
	return 0
}
