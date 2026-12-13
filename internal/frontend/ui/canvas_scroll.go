package ui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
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

func (scroll CanvasScroll) Dragging() bool { return scroll.axis != 0 }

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

// CanvasPan keeps a drag captured until its initiating button is released,
// even if Space is released first or the pointer leaves the viewport.
type CanvasPan struct {
	active bool
	button ebiten.MouseButton
	last   image.Point
}

// Cursor marks a pannable viewport and keeps the hand during a captured drag.
func (pan CanvasPan) Cursor(screen *ebiten.Image, viewport image.Rectangle) {
	Pointer(screen, viewport)
	if pan.active {
		CaptureCursor(ebiten.CursorShapePointer)
	}
}

// Update returns the displacement of the artwork in logical pixels.
func (pan *CanvasPan) Update(viewport image.Rectangle, cursor image.Point) (image.Point, bool) {
	if pan.active {
		if !ebiten.IsMouseButtonPressed(pan.button) {
			pan.active = false
			return image.Point{}, true
		}
		delta := cursor.Sub(pan.last)
		pan.last = cursor
		return delta, true
	}
	if !cursor.In(viewport) {
		return image.Point{}, false
	}
	switch {
	case inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonMiddle):
		pan.button = ebiten.MouseButtonMiddle
	case ebiten.IsKeyPressed(ebiten.KeySpace) && inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft):
		pan.button = ebiten.MouseButtonLeft
	default:
		return image.Point{}, false
	}
	pan.active = true
	pan.last = cursor
	return image.Point{}, true
}
