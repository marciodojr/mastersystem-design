// Package playback runs the standalone cartridge player.
package playback

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/frontend"
)

// Run opens a ROM and starts the player window.
func Run(path string) error {
	return run(path, frontend.Run)
}

func run(path string, start func(*emulator.Machine, string) error) error {
	machine, err := frontend.OpenROM(path)
	if err != nil {
		return err
	}
	if err := start(machine, "SMS Engine — Play"); err != nil {
		return fmt.Errorf("start playback: %w", err)
	}
	return nil
}
