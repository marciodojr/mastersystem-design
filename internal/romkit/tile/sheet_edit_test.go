package tile

import (
	"path/filepath"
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

func TestSheetCellRoundTrip(t *testing.T) {
	p := NewProject()
	p.EnsureCatalog()
	if err := p.AddTiles(1, []Tile{{1, 2, 3}}); err != nil {
		t.Fatal(err)
	}
	s := Sheet{Set: 1, Columns: 3, Rows: 2, Cells: []SheetCell{
		{2, Identity, 0}, {1, Identity, 0}, {2, FlipHorizontal, 1},
		{2, Rotate90, 0}, {1, Identity, 0}, {2, Identity, 0},
	}}
	p.Catalog.Sheets = []Sheet{s}
	before, err := p.SheetPixels(s.Set)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "sheet.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if sheet, ok := got.SheetFor(s.Set); !ok || !reflect.DeepEqual(sheet, s) {
		t.Fatalf("sheet changed on reload: %+v", sheet)
	}
	after, err := got.SheetPixels(s.Set)
	if err != nil || !slices.Equal(before, after) {
		t.Fatalf("rendered sheet changed on reload: %v", err)
	}
}

func TestSheetPaletteOnlyChangesSelectedOccurrences(t *testing.T) {
	p := NewProject()
	p.EnsureCatalog()
	p.Catalog.Sheets = []Sheet{{Set: 1, Columns: 3, Rows: 1, Optimize: true, Cells: []SheetCell{{TileID: 1}, {TileID: 1, Transform: FlipHorizontal}, {TileID: 1, Palette: 1}}}}
	before := p.Clone()
	want := p.Clone()
	want.Catalog.Sheets[0].Cells[1].Palette = 1
	next, err := p.WithSheetPalette(1, []int{1}, 1)
	if err != nil || !reflect.DeepEqual(next, want) {
		t.Fatal("slot change must preserve shared patterns and transforms", err)
	}
	for _, tc := range []struct {
		set   SetID
		cells []int
		slot  byte
	}{{1, nil, 1}, {2, []int{0}, 1}, {1, []int{1, -1}, 1}, {1, []int{1, 3}, 1}, {1, []int{0}, 2}} {
		if _, err := p.WithSheetPalette(tc.set, tc.cells, tc.slot); err == nil {
			t.Errorf("accepted %+v", tc)
		}
	}
	if !reflect.DeepEqual(before, p) {
		t.Fatal("input was modified")
	}
}
