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
	pixels, _ := draft.SheetPixels(1)
	pixels[1][9] = 3
	next, err := draft.EditSheet(1, pixels)
	if err != nil {
		t.Fatal(err)
	}
	for i, c := range []Cell{stamp.Cells[0].Cell, again.Cells[0].Cell} {
		want := pixels[1]
		if i == 0 {
			want = tile.Rotate90.Apply(want)
		}
		if c.Palette != 1 || c.Transform.Apply(next.Tiles[c.Tile]) != want {
			t.Fatal("placement lost source", c)
		}
	}
	if next.Tiles[0] != old.Tiles[0] {
		t.Fatal("legacy references changed")
	}
	got, _ := next.SheetPixels(1)
	if !reflect.DeepEqual(got, pixels) {
		t.Fatal("leaked into neighbor")
	}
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
