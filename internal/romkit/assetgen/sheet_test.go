package assetgen

import (
	"image"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestPiecesSeparateSceneFromStamp(t *testing.T) {
	for _, category := range []string{"Terrain", "Prop", "Pickup", "Hazard"} {
		for _, name := range VisualTypes(category) {
			projects, _, err := VisualCandidates(category, name, "Grass", 42, 42, 8)
			if err != nil {
				t.Fatal(err)
			}
			other, _, err := VisualCandidates(category, name, "Stone", 42, 99, 8)
			if err != nil {
				t.Fatal(err)
			}
			for i, p := range projects {
				pieces := Pieces(p, category == "Terrain")
				if !reflect.DeepEqual(pieces, Pieces(other[i], category == "Terrain")) {
					t.Fatalf("%s %d inherited scene", name, i)
				}
				if category == "Terrain" {
					for j, index := range []int{0, 1, 3, 2, 4} {
						if pieces[j].Pixels != p.Tiles[index] {
							t.Fatalf("wrong %s piece %d", name, j)
						}
					}
					continue
				}
				if len(pieces) != 1 {
					t.Fatalf("%s includes sample terrain", name)
				}
				for j, ink := range p.Tiles[5] {
					got := pieces[0].Pixels[j]
					if (got == 0) != (ink == 2) || got != 0 && pieces[0].Palette[got] != p.Palette[ink] {
						t.Fatalf("lost %s pixel %d", name, j)
					}
				}
			}
		}
	}
}

func sheetFixture(t *testing.T) (tile.Project, *projectassets.Palettes) {
	t.Helper()
	p := tile.NewProject()
	if err := p.EnsureSheets(); err != nil {
		t.Fatal(err)
	}
	pals := projectassets.NewPalettes(p.Palette)
	pals.BindSets(&p)
	return p, pals
}

func coloredPiece(first, count int) Piece {
	var p Piece
	p.Palette[0] = Background
	for i := range count {
		p.Pixels[i] = byte(i + 1)
		p.Palette[i+1] = byte(first + i)
	}
	return p
}

func TestDraftCreatesExactIndependentCells(t *testing.T) {
	p, pals := sheetFixture(t)
	before := p.Clone()
	original := pals.Clone()
	a, b := coloredPiece(0, 15), coloredPiece(15, 15)
	d := Draft{{X: 7, Y: 3}: a, {X: 9, Y: 3}: b, {X: 7, Y: 4}: a}
	id, err := d.Create(&p, pals)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := p.SheetFor(id)
	pixels, err := p.SheetPixels(id)
	if err != nil {
		t.Fatal(err)
	}
	if s.Columns != 3 || s.Rows != 2 || s.Padding != 0 || len(pixels) != 6 || s.Cells[0].Palette == s.Cells[2].Palette || s.Cells[0].TileID == s.Cells[3].TileID {
		t.Fatalf("wrong sheet %+v", s)
	}
	pair, err := pals.ArtworkPair(p.Catalog.Sets[len(p.Catalog.Sets)-1])
	if err != nil {
		t.Fatal(err)
	}
	for i, cell := range s.Cells {
		want := d[image.Pt(7+i%3, 3+i/3)]
		for j, ink := range pixels[i] {
			w := want.Pixels[j]
			if (ink == 0) != (w == 0) || ink != 0 && pair[cell.Palette][ink] != want.Palette[w] || pair[cell.Palette][0] != Background {
				t.Fatalf("changed cell %d pixel %d including black or background", i, j)
			}
		}
	}
	if !reflect.DeepEqual(original.Slots, pals.Slots) || before.Palette != p.Palette || !reflect.DeepEqual(before.Tiles, p.Tiles) {
		t.Fatal("changed game colors or live patterns")
	}
	if _, err := d.Create(&before, &original); err != nil || !reflect.DeepEqual(before, p) || !reflect.DeepEqual(original, *pals) {
		t.Fatalf("creation not repeatable: %v", err)
	}
}

func TestDraftStorageAtBothSizeLimits(t *testing.T) {
	p, pals := sheetFixture(t)
	n := len(p.Tiles)
	d := make(Draft)
	for i := range 32 * 24 {
		d[image.Pt(i%32, i/32)] = coloredPiece(0, 2)
		if len(d) != 1 && len(d) != 768 {
			continue
		}
		id, err := d.Create(&p, pals)
		if err != nil {
			t.Fatal(err)
		}
		s, _ := p.SheetFor(id)
		if len(s.Cells) != len(d) || len(s.Stored) != len(d) || len(p.Tiles) != n {
			t.Fatalf("wrong storage for %d cells", len(d))
		}
	}
}

func TestDraftFailureIsAtomic(t *testing.T) {
	a := coloredPiece(0, 9)
	for name, d := range map[string]Draft{
		"empty":           {},
		"outside":         {{X: 32}: a},
		"bank conflict":   {{}: a, {X: 1}: coloredPiece(9, 9), {X: 2}: coloredPiece(18, 9)},
		"too many colors": {{}: coloredPiece(0, 15), {X: 1}: coloredPiece(15, 15), {X: 2}: coloredPiece(30, 1)},
		"exhausted IDs":   {{}: a},
	} {
		t.Run(name, func(t *testing.T) {
			p, pals := sheetFixture(t)
			if name == "exhausted IDs" {
				p.Catalog.NextID = ^tile.TileID(0)
			}
			before, original := p.Clone(), pals.Clone()
			_, err := d.Create(&p, pals)
			if err == nil || !reflect.DeepEqual(before, p) || !reflect.DeepEqual(original, *pals) {
				t.Fatalf("failed creation changed project: %v", err)
			}
			if (name == "bank conflict" || name == "too many colors") && !strings.Contains(err.Error(), "(2,0)") {
				t.Fatalf("missing conflict location: %v", err)
			}
		})
	}
}
