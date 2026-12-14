package ui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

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

type CanvasPan struct{ interaction.CanvasPan }

// Cursor marks a pannable viewport and keeps the hand during a captured drag.
func (pan CanvasPan) Cursor(screen *ebiten.Image, viewport image.Rectangle) {
	Pointer(screen, viewport)
	if pan.Active() {
		CaptureCursor(ebiten.CursorShapePointer)
	}
}
