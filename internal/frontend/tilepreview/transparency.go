package tilepreview

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// CheckerColor is shared by the cached import overlay and live sheet previews.
func CheckerColor(x, y, step int) color.RGBA {
	if (x/step+y/step)%2 == 0 {
		return color.RGBA{189, 201, 214, 255}
	}
	return color.RGBA{122, 136, 153, 255}
}

// Checkerboard clips the work to the viewport and keeps the pattern anchored
// to the artwork as the sheet scrolls.
func Checkerboard(s *ebiten.Image, bounds image.Rectangle, step int) {
	visible := bounds.Intersect(s.Bounds()).Sub(bounds.Min)
	if visible.Empty() {
		return
	}
	for y := visible.Min.Y / step * step; y < visible.Max.Y; y += step {
		for x := visible.Min.X / step * step; x < visible.Max.X; x += step {
			cell := image.Rect(x, y, x+step, y+step).Intersect(visible).Add(bounds.Min)
			ui.FillRect(s, cell, CheckerColor(x, y, step))
		}
	}
}

func DrawInk(s *ebiten.Image, bounds image.Rectangle, value byte, transparent bool) {
	if transparent {
		Checkerboard(s, bounds, 6)
		return
	}
	ui.FillRect(s, bounds, Color(value))
}
