// Package maps coordinates the active room's canvas and editing gestures.
package maps

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/view"
)

type Editor struct {
	Viewport     *Viewport
	RevealPicker *bool
	CancelTools  func()
	Handle       func(image.Point, bool, bool)
	Render       func(*ebiten.Image)
}

func (e Editor) Activate() { *e.RevealPicker = true }
func (e Editor) Deactivate() {
	e.Viewport.Scroll = ui.CanvasScroll{}
	e.Viewport.Pan = ui.CanvasPan{}
	e.CancelTools()
}

func (e Editor) Update(in view.Input) error {
	e.Handle(in.Cursor.Sub(in.Content.Min), in.Clicked, in.Pressed)
	return nil
}

func (e Editor) Draw(f view.Frame) { f.Canvas(e.Render) }
