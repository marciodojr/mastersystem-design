package artwork

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestAdaptSheetKeepsOriginalAndSeparatesSharedPatterns(t *testing.T) {
	p := tile.NewProject()
	p.Tiles[0][0] = 3
	p.EnsureCatalog()
	id := p.Catalog.Slots[0].ID
	set := p.Catalog.Sets[0]
	p.Catalog.Sheets = []tile.Sheet{{Set: set.ID, Columns: 2, Rows: 1, Cells: []tile.SheetCell{{TileID: id}, {TileID: id, Palette: 1, Transform: tile.FlipHorizontal}}, Groups: []tile.SheetGroup{{ID: 1, Name: "Both", Width: 2, Height: 1}}}}
	before := p.Clone()
	from := tile.PalettePair{{3: 3}, {3: 48}}
	game := tile.PalettePair{{7: 3}, {9: 48}}
	next, copyID, n, err := AdaptSheet(p, set, from, game, [2]tile.PaletteID{4, 5})
	if err != nil || n != 0 || !reflect.DeepEqual(before, p) || !reflect.DeepEqual(p.Tiles, next.Tiles) {
		t.Fatal("modified original", n, err)
	}
	pixels, err := next.SheetPixels(copyID)
	if err != nil || pixels[0][0] != 7 || pixels[1][7] != 9 {
		t.Fatal("copy lost colors or transform", pixels, err)
	}
	s, _ := next.SheetFor(copyID)
	if !reflect.DeepEqual(s.Groups, p.Catalog.Sheets[0].Groups) || s.Cells[1].Palette != 1 || next.Catalog.Sets[1].PaletteIDs != [2]tile.PaletteID{4, 5} {
		t.Fatal("lost assignments")
	}
	game[1][9] = 32
	if _, _, n, err := AdaptSheet(p, set, from, game, [2]tile.PaletteID{4, 5}); err != nil || n != 1 {
		t.Fatal("expected one approximate pixel", n, err)
	}
}
