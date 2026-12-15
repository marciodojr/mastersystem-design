package tile

import "testing"

func TestSheetReferences(t *testing.T) {
	p := NewProject()
	p.EnsureCatalog()
	if err := p.AddTiles(1, []Tile{{1}}); err != nil {
		t.Fatal(err)
	}
	p.Catalog.Sheets = []Sheet{{Set: 1, Columns: 2, Rows: 1, Cells: []SheetCell{{1, Identity, 0}, {2, Rotate90, 1}}}}
	p.SwapTiles(0, 1)
	if err := p.DuplicateSet(1, "Copy"); err != nil {
		t.Fatal(err)
	}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	copy := p.Catalog.Sheets[1]
	if copy.Set != 2 || copy.Cells[0].TileID != 4 || copy.Cells[1] != (SheetCell{3, Rotate90, 1}) {
		t.Fatal(copy)
	}
	if _, _, err := p.WithoutSlots([]int{0}); err == nil {
		t.Fatal("removed a referenced tile")
	}
	q, _, err := p.WithoutSlots([]int{0, 1})
	if err != nil || len(q.Catalog.Sheets) != 1 || q.Catalog.Sheets[0].Set != 2 {
		t.Fatal(err)
	}
	if s := p.CopySet(1); s.Catalog != nil && len(s.Catalog.Sheets) > 0 {
		t.Fatal("sheet leaked into library")
	}
	for _, bad := range []SheetCell{{4, Identity, 0}, {1, "unknown", 0}, {1, Identity, 2}} {
		clone := p.Clone()
		clone.Catalog.Sheets[0].Cells[0] = bad
		if clone.Validate() == nil || p.Validate() != nil {
			t.Fatal("invalid sheet or shared state")
		}
	}
}
