package maps

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestInspectPin(t *testing.T) {
	r := Room{Tool: PaintSolid, Viewport: Viewport{Zoom: 1, Panel: ui.CanvasPanel{Viewport: image.Rect(0, 0, 256, 192)}}}
	r.toggleMode(InspectCells)
	a, b := image.Pt(1, 2), image.Pt(5, 4)
	cursor := b.Mul(r.CellSize())
	check := func(want image.Point) {
		t.Helper()
		if p, ok := r.inspectionCell(cursor); !ok || p != want {
			t.Fatalf("inspect got %v %t, want %v", p, ok, want)
		}
	}
	check(b)
	r.pinInspection(a)
	check(a)
	if !r.hasInspected || r.inspected != a {
		t.Fatal("did not transfer pinned cell to Environment inspector")
	}
	r.pinInspection(a)
	check(b)
	r.pinInspection(a)
	r.toggleMode(InspectCells)
	if r.Tool != PaintSolid || r.pin != nil {
		t.Fatal("pin survived exit")
	}
}
