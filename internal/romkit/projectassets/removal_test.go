package projectassets

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestRemovalChecksAllReferencesBeforeCommit(t *testing.T) {
	project := tile.NewProject()
	project.Tiles = []tile.Tile{{}, {1}, {2}, {3}, {4}}
	project.EnsureCatalog()
	project.SwapTiles(3, 4)
	preview := [][]int{{4, 0}}
	room := tilemap.NewLayers()
	room.Visual[0][0] = tilemap.Cell{Tile: 4, Palette: 1, Transform: tilemap.FlipHorizontal}
	room.Scenery[0][1] = &tilemap.Cell{Tile: 3, Priority: true}
	actors := actor.Library{Sprites: []actor.Sprite{{Name: "Coin", Parts: []actor.Part{{Tile: 3}, {Tile: 1}}}}}
	// Compare live slots directly, including intentionally invalid cells that
	// cannot be serialized as a saved map.
	snapshot := func() func() bool {
		t.Helper()
		original := project.Clone()
		saved, err := tilemap.LoadLayers(room.Visual, room.Scenery, room.Environment, room.Placements)
		if err != nil {
			t.Fatal(err)
		}
		beforePreview := slices.Clone(preview[0])
		parts := slices.Clone(actors.Sprites[0].Parts)
		return func() bool {
			return reflect.DeepEqual(original, project) && reflect.DeepEqual(saved, room) && slices.Equal(beforePreview, preview[0]) && slices.Equal(parts, actors.Sprites[0].Parts)
		}
	}
	unchanged := snapshot()
	if _, err := PlanRemoval(project, []int{4}, preview); err == nil {
		t.Fatal("removed preview tile")
	}
	plan, err := PlanRemoval(project, []int{1, 2}, preview)
	if err != nil {
		t.Fatal(err)
	}
	if !unchanged() {
		t.Fatal("plan changed input")
	}
	reject := func(want string) {
		t.Helper()
		unchanged := snapshot()
		changes, err := plan.ApplyReferences(room, actors)
		if err == nil || !strings.Contains(err.Error(), want) || changes != (Changes{}) || !unchanged() {
			t.Fatalf("expected unchanged assets and %q, got %+v, %v", want, changes, err)
		}
	}
	reject("Coin")
	actors.Sprites[0].Parts[1].Tile = 5
	reject("part 2")
	actors.Sprites[0].Parts[1].Tile = 4
	room.Scenery[0][1].Tile = 2
	reject("Map scenery")
	room.Scenery[0][1].Tile = 3
	room.Visual[1][1].Tile = -1
	reject("Map base")
	room.Visual[1][1] = tilemap.Cell{TileID: 999}
	reject("tile ID 999")
	room.Visual[1][1] = tilemap.Cell{}
	changes, err := plan.ApplyReferences(room, actors)
	if err != nil || !changes.Map || !changes.Sprites {
		t.Fatalf("apply: %+v, %v", changes, err)
	}
	if room.Visual[0][0] != (tilemap.Cell{Tile: 2, Palette: 1, Transform: tilemap.FlipHorizontal}) ||
		*room.Scenery[0][1] != (tilemap.Cell{Tile: 1, Priority: true}) ||
		actors.Sprites[0].Parts[0].Tile != 1 || actors.Sprites[0].Parts[1].Tile != 2 ||
		preview[0][0] != 4 || plan.Preview[0][0] != 2 ||
		plan.Project.Catalog.Slots[2] != project.Catalog.Slots[4] || plan.Project.Tiles[2] != project.Tiles[4] {
		t.Fatal("remap changed artwork, identity or metadata")
	}
}

func TestRemovalRejectsBrokenCatalog(t *testing.T) {
	for _, id := range []tile.TileID{0, 1} {
		p := tile.Project{Tiles: make([]tile.Tile, 3)}
		p.EnsureCatalog()
		p.Catalog.Slots[1].ID = id
		if _, err := PlanRemoval(p, []int{1}, nil); err == nil {
			t.Errorf("accepted invalid ID %d", id)
		}
	}
}
