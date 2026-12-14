// Package emulator presents the project's live machine in the editor.
package emulator

import (
	"image"

	desktop "github.com/marciodojr/mastersystem-design/internal/frontend/ebiten"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

type Editor struct {
	Player     *desktop.Playback
	Bounds     image.Rectangle
	Empty      func(view.Frame)
	PauseError func(error)
}

func (e Editor) Activate() {}
func (e Editor) Deactivate() {
	if e.Player != nil {
		if err := e.Player.Update(false); err != nil {
			e.PauseError(err)
		}
	}
}
func (e Editor) Update(view.Input) error {
	if e.Player == nil {
		return nil
	}
	return e.Player.Update(true)
}
func (e Editor) Draw(f view.Frame) {
	if e.Player == nil || e.Bounds.Empty() {
		e.Empty(f)
		return
	}
	f.DrawSurface(f.Screen, ui.Surface{Origin: e.Bounds.Min, Size: e.Bounds.Size(), Scale: 1}, e.Player.Draw)
}
