package actorview

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// Search belongs to the view, not the project or the selected asset.
type Search struct {
	Field interaction.TextInput
	Query string
}

func (s *Search) Update(face *text.GoTextFaceSource, in interaction.Input, cursor image.Point, bounds image.Rectangle) bool {
	if in.Left.Clicked && !cursor.In(bounds) {
		s.Field.Blur()
		return false
	}
	if !s.Field.Focused() && !in.Left.Clicked {
		return false
	}
	if in.Pressed("cancel") || in.Pressed("confirm") {
		if in.Pressed("cancel") {
			s.Query = ""
		}
		s.Field.Blur()
		return true
	}
	s.Query, _ = ui.EditTextInput(face, &s.Field, in, bounds, cursor, in.Left.Clicked, s.Query, 96, nil)
	return in.WheelY == 0 && in.WheelX == 0
}

type Browser struct {
	Search
	Height, First    int
	Reveal, Resizing bool
	Grab             int
	Wheel            float64
	LastSize         image.Point
	Scroll           ui.CanvasScroll
}

// The two animation tabs share the panel height but keep separate searches and scroll positions.
func (e *State) Browser(kind Kind) *Browser {
	if kind == Animation && e.PickingFrame {
		return &e.FrameBrowser
	}
	return &e.Browsers[kind]
}
