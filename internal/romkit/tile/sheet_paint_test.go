package tile

import (
	"image"
	"reflect"
	"testing"
)

func TestPaintSheetGrowth(t *testing.T) {
	p := NewProject()
	id, err := p.SizeSheet(0, "Sketch", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p.Catalog.Sheets[0].Groups = []SheetGroup{{ID: 1, Name: "Pair", Width: 2, Height: 1}}
	old := p.Clone()
	pixels, _ := p.SheetPixels(id)
	pixels[0][0] = 3
	next, err := p.PaintSheet(id, pixels, map[image.Point]byte{{-1, -1}: 2, {16, 0}: 0}, 1, MaxTiles)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := next.SheetFor(id)
	got, _ := next.SheetPixels(id)
	if s.Columns != 3 || s.Rows != 2 || s.Padding != 0 || s.Groups[0].X != 1 || s.Groups[0].Y != 1 || got[0][63] != 2 || got[4][0] != 3 || got[5] != (Tile{}) || s.Cells[0].Palette != 1 || s.Cells[4] != old.Catalog.Sheets[0].Cells[0] {
		t.Fatal("growth changed cell links, orientation or group position", s)
	}
	if !reflect.DeepEqual(p, old) {
		t.Fatal("paint mutated source")
	}
	if _, err := p.PaintSheet(id, pixels, map[image.Point]byte{{65536 * 8, 0}: 2}, 0, MaxTiles); err == nil {
		t.Fatal("oversize sheet")
	}
}
