package actor

import (
	"image"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestGroupPartsResolveVisibleCells(t *testing.T) {
	p := tile.NewProject()
	p.Tiles = append(p.Tiles, tile.Tile{1}, tile.Tile{1}, tile.Tile{2})
	p.EnsureCatalog()
	id := p.Catalog.Slots[1].Set
	cell := func(index int) tile.SheetCell { return tile.SheetCell{TileID: p.Catalog.Slots[index].ID} }
	sheet := tile.Sheet{Set: id, Columns: 3, Rows: 2, Cells: []tile.SheetCell{cell(0), cell(2), cell(2), cell(0), cell(0), cell(3)}, Groups: []tile.SheetGroup{{ID: 5, Name: "Pose", Width: 3, Height: 2, PoseOnly: true}}}
	p.Catalog.Sheets = []tile.Sheet{sheet}
	before := p.Clone()
	parts, err := GroupParts(p, id, 5)
	want := []Part{{Tile: 2, X: 8, Y: -8}, {Tile: 2, X: 16, Y: -8}, {Tile: 3, X: 16}}
	if err != nil || !slices.Equal(parts, want) || PeakParts(parts) != 2 || !reflect.DeepEqual(p, before) {
		t.Fatal(parts, err)
	}
	if _, err = GroupParts(p, id, 99); err == nil {
		t.Fatal("accepted removed group")
	}
	sheet.Cells[1].Transform = tile.FlipHorizontal
	if _, err = GroupParts(p, id, 5); err == nil {
		t.Fatal("quietly lost transform")
	}
	p.Tiles[1] = tile.FlipHorizontal.Apply(p.Tiles[2])
	parts, err = GroupParts(p, id, 5)
	if err != nil || parts[0].Tile != 1 || parts[1].Tile != 2 {
		t.Fatal(parts, err)
	}
	for i := range sheet.Cells {
		sheet.Cells[i] = cell(0)
	}
	if _, err = GroupParts(p, id, 5); err == nil {
		t.Fatal("accepted blank group")
	}
}

func TestStoredGroupRequiresSpriteBankMatch(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Poses", 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(id, []tile.SheetGroup{{ID: 4, Name: "Head", Width: 1, Height: 1}})
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.EditSheet(id, []tile.Tile{{7}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err = GroupParts(p, id, 4); err == nil {
		t.Fatal("assigned a new slot")
	}
	p.Tiles[0] = tile.Tile{7}
	got, err := GroupParts(p, id, 4)
	if err != nil || !slices.Equal(got, []Part{{Tile: 0}}) {
		t.Fatal(got, err)
	}
}

func TestStampAtomicChecksAndCost(t *testing.T) {
	s := Sprite{OriginX: -1, Parts: []Part{{Tile: 1}}}
	parts := []Part{{Tile: 2, Y: -8}, {Tile: 3}}
	result, err := s.Stamp(parts, image.Pt(9, 4))
	if err != nil || len(result.Parts) != 3 || PeakParts(result.Parts) != 2 || result.Parts[1].Y != -4 {
		t.Fatal(result, err)
	}
	result.Parts[0].X = 21
	for _, at := range []image.Point{{0, 0}, {7, 7}, {8, 4}} {
		got, err := s.Stamp(parts, at)
		if err != nil || len(got.Parts) != 3 || got.Parts[0] != (Part{Tile: 1, X: 1}) {
			t.Fatal("partial overlap changed the original part", at, got, err)
		}
	}
	for _, at := range []image.Point{{127, 0}, {-129, 0}, {16, -121}} {
		if got, err := s.Stamp(parts, at); err == nil || !reflect.DeepEqual(got, s) {
			t.Fatal(at, got, err)
		}
	}
	if s.Parts[0].X != 0 || parts[0].X != 0 {
		t.Fatal("changed original")
	}
	s.Parts = make([]Part, 62)
	if got, err := s.Stamp(parts, image.Pt(9, 0)); err != nil || len(got.Parts) != 64 {
		t.Fatal(err)
	}
	s.Parts = append(s.Parts, Part{})
	if _, err = s.Stamp(parts, image.Pt(9, 0)); err == nil {
		t.Fatal("accepted 65th part")
	}
}

func TestFixedCanvasLegacyPose(t *testing.T) {
	lib := Defaults(4)
	s := Sprite{ID: lib.Sprites[0].ID, Name: "Legacy", OriginX: -7, OriginY: 8, Parts: []Part{{Tile: 1, X: 120, Y: 0}, {Tile: 2, X: -7, Y: 8}}}
	lib.Sprites[0] = s
	tiles := make([]tile.Tile, 4)
	before, err := lib.Encode(tiles)
	if err != nil {
		t.Fatal(err)
	}
	lib.Sprites[0] = s.Rebased()
	after, err := lib.Encode(tiles)
	if err != nil || !slices.Equal(before, after) || s.Bounds() != lib.Sprites[0].Bounds() {
		t.Fatal("rebase changed export or bounds", err)
	}
	for _, at := range []image.Point{{-128, -128}, {120, 120}, {121, 0}, {0, 121}, {-129, 0}, {0, -129}} {
		ok := at.In(image.Rect(-128, -128, 121, 121))
		next, err := s.AddPart(2, at)
		if (err == nil) != ok || ok && (next.OriginX != 0 || next.Parts[0].X != 127) {
			t.Fatal(at, next, err)
		}
		next, err = s.Move(1, at)
		if (err == nil) != ok || ok && next.Parts[0].X != 127 {
			t.Fatal(at, next, err)
		}
	}
	if got, err := s.Move(-1, image.Pt(-6, 0)); err == nil || !reflect.DeepEqual(got, s) {
		t.Fatal("partial move")
	}
	got, err := s.Move(-1, image.Pt(-7, 0))
	if err != nil || got.Parts[0].X != 120 || got.Parts[1].X != -7 || s.Parts[0].X != 120 || got.OriginX != 0 {
		t.Fatal(got, err)
	}
}

func TestMovePartsAtBothEndsOfMask(t *testing.T) {
	s := Sprite{OriginX: 5, Parts: make([]Part, 64)}
	s.Parts[63].X = 117
	mask := uint64(1)<<63 | 1
	if bad, err := s.MoveParts(mask, image.Pt(9, 0)); err == nil || !reflect.DeepEqual(bad, s) || s.Parts[0].X != 0 {
		t.Fatal("an overhanging last part should reject the entire move")
	}
	moved, err := s.MoveParts(mask, image.Pt(8, 0))
	if err != nil || moved.Parts[0].X != 3 || moved.Parts[63].X != 120 || moved.Parts[1].X != -5 || moved.OriginX != 0 {
		t.Fatal("incorrect relative move", err)
	}
}

func TestPaintOccupiedCells(t *testing.T) {
	pose := Sprite{OriginX: 4, Parts: []Part{
		{Tile: 1, X: 4}, {Tile: 2, X: 12}, {Tile: 3, X: 4}, {Tile: 4, X: 20},
	}}
	original := slices.Clone(pose.Parts)
	// The middle gap is intentional. The first position has two layers.
	group := []Part{{Tile: 5}, {Tile: 6, X: 16}, {Tile: 7, X: 24}}
	got, mask, err := pose.Place(group, image.Point{})
	want := []Part{{Tile: 1}, {Tile: 2, X: 8}, {Tile: 5}, {Tile: 6, X: 16}, {Tile: 7, X: 24}}
	if err != nil || mask != 0b11100 || !slices.Equal(got.Parts, want) || PeakParts(got.Parts) != 5 {
		t.Fatal("mixed placement", got, mask, err)
	}
	if !slices.Equal(pose.Parts, original) || group[2].X != 24 {
		t.Fatal("preview mutated the pose or source")
	}
	for _, x := range []int{-129, 121} {
		bad, mask, err := pose.Place([]Part{{Tile: 7}, {Tile: 8, X: x}}, image.Point{})
		if err == nil || mask != 0 || !reflect.DeepEqual(bad, pose) || !slices.Equal(pose.Parts, original) {
			t.Fatal("failed group partially committed", x, mask, err)
		}
	}
}

func TestPaintAtPartLimit(t *testing.T) {
	s := Sprite{Parts: make([]Part, 64)}
	got, mask, err := s.Place([]Part{{Tile: 9}}, image.Point{})
	if err != nil || mask != 1<<63 || len(got.Parts) != 64 || got.Parts[63].Tile != 9 || got.Parts[62].Tile != 0 {
		t.Fatal("replacement should fit", mask, err)
	}
	bad, mask, err := s.Place([]Part{{Tile: 9}, {X: 8, Tile: 2}}, image.Point{})
	if err == nil || mask != 0 || !reflect.DeepEqual(bad, s) || s.Parts[63].Tile != 0 {
		t.Fatal("65th part left a partial overwrite")
	}
}
