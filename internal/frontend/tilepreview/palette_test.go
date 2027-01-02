package tilepreview

import (
	"image"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func TestPaletteGridOrder(t *testing.T) {
	for _, width := range []int{848, 967, 1000, 1160, 1500} {
		inspector := ui.InspectorWidth(width)
		area := image.Rect(17, 23, 17+inspector-8, 200)
		b := PaletteBounds(area, 23, inspector)
		wide := PaletteBounds(image.Rect(0, 0, 560, 300), 72, inspector)
		for i := range 16 {
			cell := PaletteCell(b, i)
			want := ui.PanelButtonBounds(area, (i/8)*36, i%8, 8, 30)
			if cell != want || !cell.In(b) || PaletteCell(wide, i).Sub(wide.Min) != cell.Sub(b.Min) {
				t.Fatalf("ink %X at width %d: got %v, want Import bounds %v", i, width, cell, want)
			}
		}
		if PaletteCell(b, 0).Min != b.Min || PaletteCell(b, 15).Max != b.Max {
			t.Fatalf("grid does not span %v", b)
		}
	}
}
