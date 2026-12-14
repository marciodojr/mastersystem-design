package gui

import (
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	desktop "github.com/marciodojr/mastersystem-design/internal/frontend/ebiten"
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
	if err := runPlayer(args[0], desktop.Run); err != nil {
		fmt.Fprintf(stderr, "smsengine: %v\n", err)
		return 1
	}
	return 0
}

func runPlayer(path string, start func(*emulator.Machine, string) error) error {
	machine, err := openROM(path)
	if err != nil {
		return err
	}
	if err := start(machine, "SMS Engine — Play"); err != nil {
		return fmt.Errorf("start playback: %w", err)
	}
	return nil
}

// openROM loads a cartridge and constructs a fresh machine at reset.
func openROM(path string) (*emulator.Machine, error) {
	rom, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read ROM %q: %w", path, err)
	}
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		return nil, fmt.Errorf("construct machine from ROM %q: %w", path, err)
	}
	return machine, nil
}
