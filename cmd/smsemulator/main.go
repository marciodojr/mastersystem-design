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
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, func(machine *emulator.Machine) error {
		return frontend.Run(machine, "Master System Emulator")
	}))
}

func run(args []string, stdout, stderr io.Writer, start func(*emulator.Machine) error) int {
	flags := flag.NewFlagSet("smsemulator", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	flags.Usage = func() {
		fmt.Fprintln(stdout, "Usage: smsemulator <rom-file>")
	}
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			flags.Usage()
			return 0
		}
		fmt.Fprintf(stderr, "smsemulator: parse arguments: %v\n", err)
		return 2
	}
	if flags.NArg() != 1 {
		fmt.Fprintf(stderr, "smsemulator: expected exactly one ROM path, got %d\n", flags.NArg())
		fmt.Fprintln(stderr, "Usage: smsemulator <rom-file>")
		return 2
	}
	romPath := flags.Arg(0)
	if strings.HasPrefix(romPath, "-") {
		fmt.Fprintf(stderr, "smsemulator: unexpected option %q\n", romPath)
		fmt.Fprintln(stderr, "Usage: smsemulator <rom-file>")
		return 2
	}
	machine, err := frontend.OpenROM(romPath)
	if err != nil {
		fmt.Fprintf(stderr, "smsemulator: %v\n", err)
		return 1
	}
	if err := start(machine); err != nil {
		fmt.Fprintf(stderr, "smsemulator: start frontend: %v\n", err)
		return 1
	}
	return 0
}
