package rombuild

import (
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestSheetExportRemapsOnlyNewSlots(t *testing.T) {
	g := tile.NewProject()
	g.EnsureCatalog()
	a := tile.Tile{1, 2, 3}
	if err := g.AddTiles(1, []tile.Tile{a, a, tile.FlipHorizontal.Apply(a), {4}}); err != nil {
		t.Fatal(err)
	}
	for i := 3; i < 5; i++ {
		g.Catalog.Slots[i].SheetOnly = true
	}
	pinned := g
	m := Manifest{ActorLibrary: &actor.Library{Sprites: []actor.Sprite{{Parts: []actor.Part{{Tile: 4}}}}}}
	if m.compactSheetPatterns(&pinned) != nil {
		t.Fatal("renumbered sprite slots")
	}
	exported := g
	mapping := (Manifest{}).compactSheetPatterns(&exported)
	if len(exported.Tiles) != 4 || len(g.Tiles) != 5 || len(g.Catalog.Slots) != 5 || mapping[2].slot != 2 || mapping[3].slot != 1 || mapping[4].slot != 3 {
		t.Fatal("unexpected mapping", mapping)
	}
	for _, orientation := range tile.Orientations() {
		l := tilemap.Layers{Visual: [][]tilemap.Cell{{{Tile: 3, Transform: orientation}}}, Scenery: [][]*tilemap.Cell{{{Tile: 4}}}}
		remapSheetLayers(l, mapping)
		c := l.Visual[0][0]
		if c.Transform.Apply(exported.Tiles[c.Tile]) != orientation.Apply(g.Tiles[3]) || l.Scenery[0][0].Tile != 3 {
			t.Fatal("changed rendered pixels", orientation)
		}
	}
}

func TestRoomExportDropsUnusedSheetPatterns(t *testing.T) {
	g := tile.NewProject()
	g.EnsureCatalog()
	a := tile.Tile{1, 2, 3}
	if err := g.AddTiles(1, []tile.Tile{a, {4}, {5}, tile.FlipHorizontal.Apply(a)}); err != nil {
		t.Fatal(err)
	}
	for i := 2; i < 5; i++ {
		g.Catalog.Slots[i].SheetOnly = true
	}
	before := g.Clone()
	cells := [][]tilemap.Cell{{{TileID: g.Catalog.Slots[4].ID}}}
	m := Manifest{Tilemap: &cells, Rooms: []Room{{Scenery: [][]*tilemap.Cell{{{Tile: 3}}}}}}
	out := g
	mapping := m.compactSheetPatterns(&out)
	if len(out.Tiles) != 3 || mapping[2].slot != -1 || mapping[3].slot != 2 || mapping[4].slot != 1 || mapping[4].flip.Apply(out.Tiles[1]) != g.Tiles[4] || !reflect.DeepEqual(g, before) {
		t.Fatal("wrong export", mapping)
	}
}
