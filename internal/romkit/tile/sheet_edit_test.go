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

func TestStoredPatterns(t *testing.T) {
	p := NewProject()
	id, err := p.SizeSheet(0, "Blank", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	pixels, _ := p.SheetPixels(id)
	pixels[0][0] = 3
	next, err := p.EditSheet(id, pixels, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = next.DuplicateSet(id, "Copy"); err != nil {
		t.Fatal(err)
	}
	if err = next.RemoveStoredSet(id); err != nil {
		t.Fatal(err)
	}
	if err = next.Validate(); err != nil {
		t.Fatal(err)
	}
	copy := next.Catalog.Sheets[0]
	if copy.Set == id || copy.Cells[0].TileID == copy.Cells[1].TileID || len(copy.Stored) != 2 || len(next.Tiles) != 1 {
		t.Fatal(copy)
	}
	invalid := next.Clone()
	invalid.Catalog.Sheets[0].Stored[0].ID = next.Catalog.Slots[0].ID
	if invalid.Validate() == nil || next.Validate() != nil {
		t.Fatal("alias or duplicate ID")
	}
	if _, err = next.SizeSheet(copy.Set, "", 1, 1, 0); err != nil {
		t.Fatal(err)
	}
	if len(next.Catalog.Sheets[0].Stored) != 1 {
		t.Fatal("unused stored pattern retained")
	}
}
