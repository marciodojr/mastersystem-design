package tile

import (
	"reflect"
	"slices"
	"testing"
)

func TestSheetEditOrientations(t *testing.T) {
	p := NewProject()
	p.EnsureCatalog()
	p.Tiles[0] = Tile{1, 2, 3, 4}
	s := Sheet{Set: 1, Optimize: true, Columns: 4, Rows: 2}
	for i, tr := range Orientations() {
		s.Cells = append(s.Cells, SheetCell{1, tr, byte(i % 2)})
	}
	p.Catalog.Sheets = []Sheet{s}
	before := p.Clone()
	for i, tr := range Orientations() {
		pixels, err := p.SheetPixels(1)
		if err != nil || pixels[i] != tr.Apply(p.Tiles[0]) {
			t.Fatal(tr, err)
		}
		pixels[i][10] = 13
		local, err := p.EditSheet(1, pixels, false)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := local.SheetPixels(1)
		if !slices.Equal(got, pixels) || len(local.Tiles) != 2 || local.Catalog.Sheets[0].Cells[i].Palette != byte(i%2) {
			t.Fatal("split", tr)
		}
		local.SwapTiles(0, 1)
		got, _ = local.SheetPixels(1)
		if !slices.Equal(got, pixels) {
			t.Fatal("reorder", tr)
		}
		shared, err := p.EditSheet(1, pixels, true)
		if err != nil || len(shared.Tiles) != 1 || tr.Apply(shared.Tiles[0]) != pixels[i] {
			t.Fatal("shared", tr, err)
		}
	}
	pixels, _ := p.SheetPixels(1)
	pixels[0][9] = 7
	pixels[1] = Rotate90.Apply(pixels[0])
	local, err := p.EditSheet(1, pixels, false)
	if err != nil || len(local.Tiles) != 2 {
		t.Fatal("rotated reuse", err)
	}
	pixels[0][9] = 6
	if _, err := p.EditSheet(1, pixels, true); err == nil {
		t.Fatal("shared conflict accepted")
	}
	if !reflect.DeepEqual(p, before) {
		t.Fatal("source mutated")
	}
}

func TestSheetPadding(t *testing.T) {
	p := NewProject()
	p.EnsureCatalog()
	s := Sheet{Set: 1, Columns: 2, Rows: 2, Padding: 1, Cells: []SheetCell{{TileID: 1}, {TileID: 1}, {TileID: 1}}}
	p.Catalog.Sheets = []Sheet{s}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, padding := range []int{-1, 0, 2} {
		p.Catalog.Sheets[0].Padding = padding
		if err := p.Validate(); err == nil {
			t.Fatalf("accepted padding %d", padding)
		}
	}
}
