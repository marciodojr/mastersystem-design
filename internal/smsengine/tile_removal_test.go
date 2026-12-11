package smsengine

import (
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestRemapRemovedTilesChecksAllReferencesBeforeApplying(t *testing.T) {
	w := &workspace{}
	w.room.Layers = tilemap.NewLayers()
	w.room.Visual[0][0].Tile = 3
	w.room.Scenery[0][1] = &tilemap.Cell{Tile: 1}
	w.actors.library.Sprites = []actor.Sprite{{Name: "Coin", Parts: []actor.Part{{Tile: 1}}}}
	remap := tile.SlotRemap{0, -1, 1, 2}
	if err := w.remapRemovedTiles(tile.SlotRemap{-1, 0, 1, 2}, 3); err == nil || !strings.Contains(err.Error(), "Map base") {
		t.Fatalf("missing base map reference error: %v", err)
	}
	if err := w.remapRemovedTiles(remap, 3); err == nil || !strings.Contains(err.Error(), "Map scenery") {
		t.Fatalf("missing scenery reference error: %v", err)
	}
	w.room.Scenery[0][1].Tile = 2
	if err := w.remapRemovedTiles(remap, 3); err == nil || !strings.Contains(err.Error(), "Coin") {
		t.Fatalf("missing sprite reference error: %v", err)
	}
	if w.room.Visual[0][0].Tile != 3 || w.room.Scenery[0][1].Tile != 2 || w.room.dirty || w.actors.dirty {
		t.Fatal("rejected removal partially edited the workspace")
	}
	w.actors.library.Sprites[0].Parts[0].Tile = 3
	w.room.recordEdit()
	if err := w.remapRemovedTiles(remap, 3); err != nil {
		t.Fatal(err)
	}
	if w.room.Visual[0][0].Tile != 2 || w.room.Scenery[0][1].Tile != 1 ||
		w.actors.library.Sprites[0].Parts[0].Tile != 2 || !w.room.dirty || !w.actors.dirty || len(w.room.history.undo) != 0 {
		t.Fatal("removal did not preserve surviving artwork or clear outdated history")
	}
}
