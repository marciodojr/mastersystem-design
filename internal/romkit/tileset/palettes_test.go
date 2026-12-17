package tileset_test

import (
	"encoding/json"
	"image/color"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
)

func TestMixedPaletteSheet(t *testing.T) {
	src := tile.NewProject()
	src.EnsureCatalog()
	id := src.Catalog.Slots[0].ID
	src.Catalog.Sheets = []tile.Sheet{{Set: src.SetForSlot(0).ID, Columns: 2, Rows: 1, Cells: []tile.SheetCell{{TileID: id, Palette: 1}, {TileID: id}}}}
	pair := tile.PalettePair{{3}, {48}}
	lib := assetlibrary.Library{Dir: t.TempDir()}
	if err := lib.PublishTileSet("Pair", src); err == nil {
		t.Fatal("published without slot 1 colors")
	}
	if err := lib.PublishTileSetWithPalettes("Pair", src, pair); err != nil {
		t.Fatal(err)
	}
	entries, err := lib.TileSets()
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	published, err := lib.LoadTileSet(entries[0])
	if err != nil {
		t.Fatal(err)
	}
	s, err := tileset.LibrarySheet(lib, entries[0], published)
	if err != nil || s == nil {
		t.Fatal("missing sheet", err)
	}
	preview, err := s.Preview()
	if err != nil {
		t.Fatal(err)
	}
	if preview.RGBAAt(0, 0) != (color.RGBA{B: 255, A: 255}) || preview.RGBAAt(8, 0) != (color.RGBA{R: 255, A: 255}) {
		t.Fatal("preview ignored cell palette slots")
	}
	dst := tile.NewProject()
	dst.EnsureCatalog()
	m := rombuild.Manifest{Version: rombuild.ProjectVersion, Name: "Target", Tiles: &tile.Patterns{Tiles: dst.Tiles, Catalog: dst.Catalog}, Palettes: projectassets.NewPalettes(pair[1])}
	plan, err := tileset.PlanImport(m, *s, nil)
	if err != nil || len(plan.Manifest.Palettes.Assets) != 2 || len(m.Palettes.Assets) != 1 {
		t.Fatal("library import must preserve both pairs", err)
	}
	if _, err := tileset.PlanImport(m, *s, &tileset.Placement{}); err == nil || !strings.Contains(err.Error(), "conflict in slot 0") {
		t.Fatalf("expected conflict in second cell, got %v", err)
	}
	s.OtherPalette = nil
	if _, err := s.Preview(); err == nil {
		t.Fatal("accepted two slots with one palette")
	}
	s.Cells = s.Cells[:1]
	s.Columns = 1
	if _, err := s.Preview(); err != nil {
		t.Fatalf("slot 1 alone: %v", err)
	}
}

func TestLayoutPaletteLength(t *testing.T) {
	for _, input := range []string{`{"palette":[3]}`, `{"otherPalette":[3]}`, `{"otherPalette":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,null]}`} {
		var layout artwork.Layout
		if err := json.Unmarshal([]byte(input), &layout); err == nil {
			t.Fatalf("accepted %s", input)
		}
	}
}
