package maps

import (
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestRoomSwapRemapsUsedTiles(t *testing.T) {
	room := Room{Layers: tilemap.NewLayers()}
	copy(room.Visual[0], []tilemap.Cell{{Tile: 1, Transform: tilemap.Rotate90}, {}, {Tile: 1}, {Tile: 2}})
	room.Scenery[0][1] = &tilemap.Cell{Tile: 2}
	want := []tilemap.Cell{{Tile: 2, Transform: tilemap.Rotate90}, {}, {Tile: 2}, {Tile: 1}}
	if !room.Swap(1, 2) || !slices.Equal(room.Visual[0][:len(want)], want) || room.Scenery[0][1].Tile != 1 || !room.Dirty {
		t.Fatalf("swap failed to preserve the artwork: %+v", room)
	}
	if room.Swap(2, tilemap.PatternLimit) || !slices.Equal(room.Visual[0][:len(want)], want) {
		t.Fatal("swap moved a used tile beyond the supported background patterns")
	}
}
