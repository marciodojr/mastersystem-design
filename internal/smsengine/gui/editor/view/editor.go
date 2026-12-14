// Package view defines the lifecycle of a project editor inside the desktop window.
package view

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// Editor receives input only while selected. Deactivate releases temporary
// gestures and previews. The host retains project data and undo history.
type Editor interface {
	Activate()
	Deactivate()
	Update(Input) error
	Draw(Frame)
}

// Input uses window coordinates. Each view owns the transform to its canvas.
type Input struct {
	Events  interaction.Input
	Claimed bool
	Content image.Rectangle
	Toolbar ui.EditorToolbar
}

type Frame struct {
	Screen      *ebiten.Image
	Cursor      image.Point
	Content     image.Rectangle
	Toolbar     ui.EditorToolbar
	DrawSurface func(*ebiten.Image, ui.Surface, func(*ebiten.Image))
}

// Canvas paints in unscaled editor-local coordinates.
func (f Frame) Canvas(draw func(*ebiten.Image)) {
	f.DrawSurface(f.Screen, ui.Surface{Origin: f.Content.Min, Size: f.Content.Size(), Scale: 1}, draw)
}
