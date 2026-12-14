// Package ebiten connects playback sessions to Ebitengine windows and devices.
package ebiten

import (
	"os"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/playback"
)

// Playback presents a session either in its own window or in the editor.
type Playback struct {
	*playback.Session
	host *host
}

func (*host) IsFocused() bool { return ebiten.IsFocused() }

// NewPlayback prepares a session without opening a window or audio device.
func NewPlayback(machine *emulator.Machine) *Playback {
	h := &host{}
	session := playback.NewSession(machine, h, os.Getenv("MASTERSYSTEM_DIAGNOSTICS"), os.Stderr)
	return &Playback{Session: session, host: h}
}
