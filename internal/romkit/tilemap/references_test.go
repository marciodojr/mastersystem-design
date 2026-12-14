package tilemap

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestSavedTileIDsResolveAfterReorderingPatterns(t *testing.T) {
	project := tile.NewProject()
	project.Tiles = append(project.Tiles, tile.Tile{1}, tile.Tile{2})
	project.EnsureCatalog()
	layers := NewLayers()
	base := Cell{Tile: 1, Palette: 1, Transform: FlipHorizontal}
	scenery := Cell{Tile: 2, Priority: true}
	layers.Visual[0][0], layers.Scenery[0][0] = base, &scenery

	saved, err := layers.WithTileIDs(project)
	if err != nil {
		t.Fatal(err)
	}
	if layers.Visual[0][0] != base || layers.Scenery[0][0].Tile != 2 {
		t.Fatal("saving changed live artwork references")
	}
	if saved.Visual[0][0].TileID != 2 || saved.Scenery[0][0].TileID != 3 {
		t.Fatal("save did not capture both artwork identities")
	}

	project.SwapTiles(1, 2)
	if err := saved.ResolveTileIDs(project); err != nil {
		t.Fatal(err)
	}
	base.Tile, scenery.Tile = 2, 1
	if saved.Visual[0][0] != base || *saved.Scenery[0][0] != scenery {
		t.Fatal("resolving did not preserve artwork or cell attributes")
	}
}

func TestCellJSONRequiresStableIDs(t *testing.T) {
	for _, input := range []string{`{"tileId":1}`, `{"tileId":2,"palette":1}`} {
		var cell Cell
		if err := json.Unmarshal([]byte(input), &cell); err != nil {
			t.Fatal(err)
		}
		encoded, err := json.Marshal(cell)
		if err != nil || string(encoded) != input {
			t.Fatalf("round trip for %s returned %s, %v", input, encoded, err)
		}
	}
	for _, input := range []string{`0`, `{"tile":0,"priority":true}`, `{"tileId":1,"solid":true}`, `{"tileId":1,"object":"spawn"}`, `{"tileId":1,"pickupFront":true}`, `{"tileId":0}`, `{"tile":0,"tileId":2}`, `{"priority":true}`} {
		var cell Cell
		if err := json.Unmarshal([]byte(input), &cell); err == nil {
			t.Fatalf("accepted invalid reference %s", input)
		}
	}
}

func TestResolveRejectsIDsOutsideBackgroundSlots(t *testing.T) {
	project := tile.Project{Tiles: make([]tile.Tile, PatternLimit+1)}
	project.EnsureCatalog()
	layers := NewLayers()
	layers.Visual[0][0].TileID = 1
	layers.Scenery[0][0] = &Cell{TileID: project.Catalog.Slots[PatternLimit].ID}
	if err := layers.ResolveTileIDs(project); err == nil || !strings.Contains(err.Error(), "scenery cell (0, 0)") {
		t.Fatalf("expected a scenery error for a sprite-only slot, got %v", err)
	}
}
