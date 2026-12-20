package tilemap

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSheetStampRotationAndAtomicBounds(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Door", 2, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := p.SheetFor(id)
	s.Cells[1].Palette = 1
	s.Cells[1].Transform = tile.FlipHorizontal
	region := image.Rect(0, 0, 2, 1)
	stamp, draft, err := SheetStamp(p, id, region, tile.Rotate90, nil, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if stamp.Size != image.Pt(1, 2) || len(stamp.Cells) != 2 {
		t.Fatal(stamp)
	}
	l := NewLayers()
	changes := 0
	mark := func() { changes++ }
	if stamp.Paint(l, image.Pt(Columns-1, Rows-1), true, mark) || changes != 0 || l.Scenery[Rows-1][Columns-1] != nil {
		t.Fatal("clipped stamp")
	}
	at := image.Pt(Columns-1, Rows-2)
	if !stamp.Paint(l, at, false, mark) || stamp.Paint(l, at, false, mark) || changes != 1 {
		t.Fatal("history on repeat", changes)
	}
	a, b := l.Visual[at.Y][at.X], l.Visual[at.Y+1][at.X]
	if !a.Priority || !b.Priority || a.Palette != 0 || b.Palette != 1 || a.Transform != tile.Rotate90 || b.Transform != tile.FlipHorizontal.Then(tile.Rotate90) {
		t.Fatal(a, b)
	}
	base, _, err := SheetStamp(draft, id, region, tile.Identity, nil, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if tr, over, ok := base.Match(l, at, 0); !ok || over || tr != tile.Rotate90 {
		t.Fatal(tr, over, ok)
	}
	l.Visual[at.Y+1][at.X].Tile++
	if _, _, ok := base.Match(l, at, 0); ok {
		t.Fatal("picked a partial group")
	}
}

func TestGroupPlacementsFollowPosition(t *testing.T) {
	p := tile.NewProject()
	p.EnsureCatalog()
	p.Tiles[0][0] = 4
	p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{{TileID: 1}, {TileID: 1, Transform: tile.FlipHorizontal, Palette: 1}, {TileID: 1}}}}
	old := p.Clone()
	region := image.Rect(1, 0, 2, 1)
	stamp, draft, err := SheetStamp(p, 1, region, tile.Rotate90, nil, true, false)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(p, old) {
		t.Fatal("preview changed source")
	}
	again, draft2, err := SheetStamp(draft, 1, region, tile.Identity, nil, false, false)
	if err != nil || !reflect.DeepEqual(draft, draft2) {
		t.Fatal("repeat allocated", err)
	}
	// Re-place one of two visually identical old cells. Only the new
	// placement should follow the middle occurrence from now on.
	layers := NewLayers()
	row := layers.Visual[0]
	legacy := Cell{Tile: 0, Transform: tile.FlipHorizontal, Palette: 1}
	row[0], row[1] = legacy, legacy
	if !again.Paint(layers, image.Pt(1, 0), false, func() {}) ||
		!stamp.Paint(layers, image.Pt(2, 0), false, func() {}) {
		t.Fatal("expected both placements to change their references")
	}
	sourceID := draft.Catalog.Sheets[0].Cells[1].TileID
	if sourceID == 1 || row[1].Tile != row[2].Tile || draft.Catalog.Slots[row[1].Tile].ID != sourceID {
		t.Fatal("both placements must reference the isolated middle occurrence")
	}

	baseline := draft.Clone()
	pixels, err := draft.SheetPixels(1)
	if err != nil {
		t.Fatal(err)
	}
	check := func(project tile.Project, unique int) {
		t.Helper()
		usage, err := project.SheetUsage(1)
		if err != nil || usage.Unique != unique {
			t.Fatalf("expected %d unique patterns, got %+v, err %v", unique, usage, err)
		}
		if !reflect.DeepEqual(project.Catalog, baseline.Catalog) {
			t.Fatal("editing changed sheet references or placement IDs")
		}
		got, err := project.SheetPixels(1)
		if err != nil || !reflect.DeepEqual(got, pixels) {
			t.Fatal("unexpected sheet pixels", err)
		}
		if row[0] != legacy || project.Tiles[legacy.Tile] != old.Tiles[0] {
			t.Fatal("legacy reference changed")
		}
		for i, want := range []tile.Tile{pixels[1], tile.Rotate90.Apply(pixels[1])} {
			c := row[i+1]
			if c.Palette != 1 || c.Transform.Apply(project.Tiles[c.Tile]) != want {
				t.Fatal("placement lost source", c)
			}
		}
	}
	check(draft, 1)
	originalInk := pixels[1][9]
	pixels[1][9] = 3
	next, err := draft.EditSheet(1, pixels)
	if err != nil {
		t.Fatal(err)
	}
	check(next, 2)
	pixels[1][9] = originalInk
	restored, err := next.EditSheet(1, pixels)
	if err != nil {
		t.Fatal(err)
	}
	check(restored, 1)
}

func TestPlacementPalettesAfterSheetReassignment(t *testing.T) {
	for _, target := range []byte{0, 1} {
		other := 1 - target
		p := tile.NewProject()
		p.EnsureCatalog()
		p.Tiles[0][0] = 2
		p.Catalog.Sheets = []tile.Sheet{{Set: 1, Columns: 3, Rows: 1, Cells: []tile.SheetCell{
			{TileID: 1, Palette: target},
			{TileID: 1, Palette: other, Transform: tile.FlipHorizontal},
			{TileID: 1, Palette: other},
		}}}
		layers := NewLayers()
		place := func(project tile.Project, y int, override *byte) tile.Project {
			t.Helper()
			stamp, next, err := SheetStamp(project, 1, image.Rect(0, 0, 3, 1), tile.Identity, override, true, false)
			if err != nil {
				t.Fatal(err)
			}
			for _, scenery := range []bool{false, true} {
				if !stamp.Paint(layers, image.Pt(0, y), scenery, func() {}) {
					t.Fatalf("no placement on row %d, scenery=%t", y, scenery)
				}
			}
			return next
		}
		p = place(p, 0, nil)
		before := append([]Cell(nil), layers.Visual[0][:3]...)
		next, err := p.WithSheetPalette(1, []int{0, 1}, target)
		if err != nil {
			t.Fatal(err)
		}
		next = place(next, 1, nil)
		next = place(next, 2, &other)
		place(next, 3, nil)
		for y, slots := range [][3]byte{
			{target, other, other},  // Existing placement.
			{target, target, other}, // Reassigned sheet.
			{other, other, other},   // Brush override.
			{target, target, other}, // Use tile colors again.
		} {
			for x, slot := range slots {
				want := before[x]
				want.Palette = slot
				base, scenery := layers.Visual[y][x], layers.Scenery[y][x]
				if base != want || scenery == nil || *scenery != want {
					t.Fatalf("target %d at (%d,%d): want %+v on both layers, got base %+v and scenery %+v", target, x, y, want, base, scenery)
				}
			}
		}
	}
}

func TestMatchFromAnyPaintedCell(t *testing.T) {
	l := NewLayers()
	s := Stamp{Size: image.Pt(3, 1), Cells: []StampCell{
		{Offset: image.Pt(0, 0), Cell: Cell{Tile: 7, Priority: true}},
		{Offset: image.Pt(2, 0), Cell: Cell{Tile: 8, Palette: 1, Priority: true}},
	}}
	x := Columns - 1
	l.Visual[0][x] = Cell{Tile: 7, Transform: tile.Rotate90, Priority: true}
	l.Visual[2][x] = Cell{Tile: 8, Transform: tile.Rotate90, Priority: true}
	at := image.Pt(x, 2)
	if tr, over, ok := s.Match(l, at, 0); !ok || tr != tile.Rotate90 || !over {
		t.Fatal("missed rotated stamp with uniform override", tr, over, ok)
	}
	if _, _, ok := s.Match(l, image.Pt(x, 1), 0); ok {
		t.Fatal("picked through a skipped cell")
	}
	l.Visual[0][x].Priority = false
	if _, _, ok := s.Match(l, at, 0); ok {
		t.Fatal("picked a partial priority match")
	}
}
