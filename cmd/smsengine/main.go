// Command smsengine hosts the integrated Master System ROM development tools.
package main

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
)

const usage = "Usage: smsengine play <rom-file>"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr, func(machine *emulator.Machine) error {
		return frontend.Run(machine, "SMS Engine — Play")
	}))
}

func run(args []string, stdout, stderr io.Writer, start func(*emulator.Machine) error) int {
	if (len(args) == 1 && isHelp(args[0])) || (len(args) == 2 && args[0] == "play" && isHelp(args[1])) {
		fmt.Fprintln(stdout, usage)
		return 0
	}
	if len(args) != 2 || args[0] != "play" || strings.HasPrefix(args[1], "-") {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	machine, err := frontend.OpenROM(args[1])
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
