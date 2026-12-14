package maps

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestRoomWheelZoomAnchorsCursorAndClamps(t *testing.T) {
	view := Viewport{Zoom: Workspace.DefaultZoom, Panel: ui.CanvasPanel{Viewport: image.Rect(64, 48, 464, 448)}}
	view.SetOffset(image.Pt(100, 96))
	cursor := image.Pt(164, 176)
	cell, _ := view.CellAt(cursor)

	view.ZoomByWheel(cursor, 1)
	if at, ok := view.CellAt(cursor); view.Zoom != 5 || !ok || at != cell {
		t.Fatalf("zoom in moved cursor from %v to %v at %d×", cell, at, view.Zoom)
	}
	view.ZoomByWheel(cursor, -1)
	if at, ok := view.CellAt(cursor); view.Zoom != 4 || !ok || at != cell {
		t.Fatalf("zoom out moved cursor from %v to %v at %d×", cell, at, view.Zoom)
	}
	view.ZoomByWheel(view.Panel.Viewport.Max, 1)
	if view.Zoom != 4 {
		t.Fatal("a wheel event outside the canvas changed the zoom")
	}
	for range 10 {
		view.ZoomByWheel(cursor, 1)
	}
	if view.Zoom != maxRoomZoom {
		t.Fatalf("maximum zoom = %d×", view.Zoom)
	}
	for range 10 {
		view.ZoomByWheel(cursor, -1)
	}
	if view.Zoom != 1 || view.Offset != (image.Point{}) {
		t.Fatalf("minimum zoom = %d× with offset %v", view.Zoom, view.Offset)
	}
}
