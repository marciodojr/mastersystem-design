package tilepreview

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// DrawTransformIcon centers a flip or quarter-turn icon at the given point.
func DrawTransformIcon(screen *ebiten.Image, cx, cy float32, transform tilemap.Transform, tint color.Color) {
	line := func(x1, y1, x2, y2 float32) {
		const scale = ui.ButtonIconSize / 24.0
		vector.StrokeLine(screen, cx+x1*scale, cy+y1*scale, cx+x2*scale, cy+y2*scale, ui.ButtonIconStroke, tint, true)
	}
	switch transform {
	case tilemap.FlipHorizontal, tilemap.FlipVertical:
		if transform == tilemap.FlipVertical {
			horizontal := line
			line = func(x1, y1, x2, y2 float32) { horizontal(y1, x1, y2, x2) }
		}
		for _, side := range []float32{-1, 1} {
			line(side*5, -11, side*12, -11)
			line(side*12, -11, side*12, 11)
			line(side*12, 11, side*5, 11)
		}
		for _, y := range []float32{-11, -3, 5} {
			line(0, y, 0, y+5)
		}
	case tilemap.Rotate270, tilemap.Rotate90:
		direction := float32(1)
		if transform == tilemap.Rotate270 {
			direction = -1
		}
		// The arrow turns a quarter circle around the corner of a tile.
		var path vector.Path
		path.MoveTo(cx-8*direction, cy+4)
		path.QuadTo(cx-8*direction, cy-6, cx+3*direction, cy-6)
		path.LineTo(cx+6*direction, cy-6)
		path.MoveTo(cx+2*direction, cy-10)
		path.LineTo(cx+6*direction, cy-6)
		path.LineTo(cx+2*direction, cy-2)
		var opts vector.DrawPathOptions
		opts.ColorScale.ScaleWithColor(tint)
		opts.AntiAlias = true
		vector.StrokePath(screen, &path, &vector.StrokeOptions{Width: ui.ButtonIconStroke}, &opts)
		vector.StrokeRect(screen, cx+4*direction-4, cy, 8, 8, ui.ButtonIconStroke, tint, true)
	}
}
