package ui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// CanvasWheel separates zoom from scrolling. Control (or Command) zooms,
// Shift redirects vertical scrolling horizontally, and an ordinary wheel pans.
func CanvasWheel() (scrollX, scrollY, zoom float64) {
	x, y := ebiten.Wheel()
	switch {
	case ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta):
		return 0, 0, y
	case ebiten.IsKeyPressed(ebiten.KeyShift):
		return x + y, 0, 0
	default:
		return x, y, 0
	}
}

// CanvasScroll stores scrollbar drag state for a clipped canvas.
type CanvasScroll struct {
	axis, grab int
}

func CanvasBars(view image.Rectangle, limit, offset image.Point) [2]Scrollbar {
	return [2]Scrollbar{
		LayoutScrollbar(image.Rect(view.Min.X, view.Max.Y-8, view.Max.X-8, view.Max.Y), false, view.Dx(), limit.X, offset.X),
		LayoutScrollbar(image.Rect(view.Max.X-8, view.Min.Y, view.Max.X, view.Max.Y-8), true, view.Dy(), limit.Y, offset.Y),
	}
}

// Update handles a scrollbar press or drag before content receives the pointer.
func (scroll *CanvasScroll) Update(bars [2]Scrollbar, offset *image.Point, cursor image.Point, clicked, pressed bool) bool {
	if !pressed || clicked {
		scroll.axis = 0
	}
	if clicked {
		for i, bar := range bars {
			if !bar.Thumb.Empty() && cursor.In(bar.Track) {
				scroll.axis, scroll.grab = i+1, bar.Grab(cursor)
				break
			}
		}
	}
	switch scroll.axis {
	case 1:
		offset.X = bars[0].OffsetAt(cursor, scroll.grab)
	case 2:
		offset.Y = bars[1].OffsetAt(cursor, scroll.grab)
	default:
		return false
	}
	return true
}

// ScrollCanvas moves an offset in logical pixels and clamps it to the canvas.
func ScrollCanvas(offset, limit image.Point, wheelX, wheelY float64) image.Point {
	offset.X -= int(math.Round(wheelX * 24))
	offset.Y -= int(math.Round(wheelY * 24))
	return image.Pt(min(max(0, offset.X), max(0, limit.X)), min(max(0, offset.Y), max(0, limit.Y)))
}
