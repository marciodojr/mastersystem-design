package gui

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	desktop "github.com/marciodojr/mastersystem-design/internal/frontend/ebiten"
)

// PlayCommand launches standalone cartridge playback.
func PlayCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "play <rom-file>",
		Short: "Play a cartridge",
		Args:  cobra.ExactArgs(1),
		RunE:  func(cmd *cobra.Command, args []string) error { return runPlayer(args[0], desktop.Run) },
	}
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
