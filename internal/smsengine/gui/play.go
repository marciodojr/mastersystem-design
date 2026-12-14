package gui

import (
	"fmt"
	"io"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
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
	if err := runPlayer(args[0], frontend.Run); err != nil {
		fmt.Fprintf(stderr, "smsengine: %v\n", err)
		return 1
	}
	return 0
}

func runPlayer(path string, start func(*emulator.Machine, string) error) error {
	machine, err := frontend.OpenROM(path)
	if err != nil {
		return err
	}
	if err := start(machine, "SMS Engine — Play"); err != nil {
		return fmt.Errorf("start playback: %w", err)
	}
	return nil
}
