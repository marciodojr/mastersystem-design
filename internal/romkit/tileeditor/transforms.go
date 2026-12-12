package tileeditor

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type tileTransformPanel struct {
	Visible  bool
	Label    string
	Controls []tileTransformControl
}

type tileTransformControl struct {
	Transform tilemap.Transform
	Label     string
}

var tileTransforms = map[string]tilemap.Transform{
	"flip_horizontal": tilemap.FlipHorizontal,
	"flip_vertical":   tilemap.FlipVertical,
	"rotate_left":     tilemap.Rotate270,
	"rotate_right":    tilemap.Rotate90,
}

func (e *editor) drawTransformButton(s *ebiten.Image, r image.Rectangle, transform tilemap.Transform) {
	e.button(s, r, "", false)
	center := r.Min.Add(r.Size().Div(2))
	tilepreview.DrawTransformIcon(s, float32(center.X), float32(center.Y), transform, theme.Text)
}
