package tilemap

import (
	"image"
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
