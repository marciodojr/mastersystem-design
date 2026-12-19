package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// Ebitengine draws one frame at a time. Controls offer their visible bounds in
// paint order, so an overlapping menu or dialog wins over the surface below.
type cursorFrame struct {
	point     image.Point
	shape     ebiten.CursorShapeType
	captured  bool
	hint      string
	hintAbove int
	disabled  bool
}

var cursor *cursorFrame

// ResetModalCursor clears hover feedback from the surface beneath a modal
// before its own controls register their pointers and hints.
func ResetModalCursor(screen *ebiten.Image) {
	if cursor != nil && cursor.point.In(screen.Bounds()) {
		cursor.captured = false
		cursor.hint, cursor.disabled = "", false
		cursor.hintAbove = 0
		cursor.shape = ebiten.CursorShapeDefault
	}
}

// TrackCursor scopes cursor feedback to one workspace Draw call.
func TrackCursor(point image.Point) func() {
	cursor = &cursorFrame{point: point}
	return func() {
		shape := cursor.shape
		cursor = nil
		if ebiten.CursorShape() != shape {
			ebiten.SetCursorShape(shape)
		}
	}
}

// CursorSurface switches hit testing to the coordinates of an embedded view.
func CursorSurface(surface Surface) func() {
	if cursor == nil {
		return func() {}
	}
	window := cursor.point
	cursor.point = surface.Local(window)
	return func() { cursor.point = window }
}

// CursorTarget uses the same clip rectangle as the corresponding draw call.
func CursorTarget(screen *ebiten.Image, bounds image.Rectangle, shape ebiten.CursorShapeType) {
	if Hovered(screen, bounds) {
		cursor.shape = shape
		cursor.disabled = false
		cursor.hint = ""
		cursor.hintAbove = 0
		switch shape {
		case ebiten.CursorShapeEWResize, ebiten.CursorShapeNSResize:
			cursor.hint = "Drag to resize"
		case ebiten.CursorShapeText:
			cursor.hint = "Edit text"
		}
	}
}

// Pointer marks a clickable region such as a thumbnail or swatch.
func Pointer(screen *ebiten.Image, bounds image.Rectangle) {
	CursorTarget(screen, bounds, ebiten.CursorShapePointer)
}

// CaptureCursor keeps the active gesture's cursor when it crosses another control.
func CaptureCursor(shape ebiten.CursorShapeType) {
	if cursor != nil {
		cursor.shape = shape
		cursor.captured = true
	}
}
