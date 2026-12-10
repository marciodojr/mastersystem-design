package tilemap

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestLayersComposeSceneryAndKeepGameplaySeparate(t *testing.T) {
	layers := NewLayers()
	tiles := make([]tile.Tile, 2)
	tiles[0][0], tiles[0][4], tiles[1][7] = 1, 2, 3
	for column := range 2 {
		layers.Scenery[0][column] = &Cell{Tile: 1, Transform: FlipHorizontal, Priority: true}
	}
	layers.Placements = []Placement{{ID: "item", Type: Pickup, Column: 1}, {ID: "player", Type: Spawn, Column: 1}}
	layers.Environment[0][3].Properties = Solid | Slippery | Hazard
	layers.Environment[0][4].Properties = Water | Slow

	nameTable, generated, err := layers.EncodeBackground(tiles, [2][tile.Colors]byte{})
	if err != nil {
		t.Fatal(err)
	}
	if len(generated) != 1 || generated[0][0] != 3 || generated[0][4] != 2 {
		t.Fatalf("expected a shared composite, got %v", generated)
	}
	for column := range 2 {
		if word := binary.LittleEndian.Uint16(nameTable[column*2:]); word != 2|priorityFlag {
			t.Fatalf("cell (0, %d) encoded as %04x", column, word)
		}
	}
	if err := layers.ValidatePlacements(); err != nil {
		t.Fatal(err)
	}
	env := layers.EncodeEnvironment()
	entities := layers.EncodeEntities()
	if got := Properties(binary.LittleEndian.Uint16(env[6:])); got != Solid|Slippery|Hazard {
		t.Fatalf("properties at cell 3 = %x", got)
	}
	if got := Properties(binary.LittleEndian.Uint16(env[8:])); got != Water|Slow {
		t.Fatalf("properties at cell 4 = %x", got)
	}
	if want := []byte{2, 0, 1, 0, 2, 0, 1, 0, 1, 0}; !bytes.Equal(entities, want) {
		t.Fatalf("co-located entities encoded as %v", entities)
	}

	data, err := json.Marshal(layers)
	if err != nil {
		t.Fatal(err)
	}
	var reopened Layers
	if err := json.Unmarshal(data, &reopened); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(env, reopened.EncodeEnvironment()) || !bytes.Equal(entities, reopened.EncodeEntities()) {
		t.Fatal("round trip changed gameplay assets")
	}
	reopened.Placements = reopened.Placements[1:]
	after, _, err := reopened.EncodeBackground(tiles, [2][tile.Colors]byte{})
	if err != nil || !bytes.Equal(nameTable, after) || !bytes.Equal(env, reopened.EncodeEnvironment()) {
		t.Fatalf("removing a pickup changed scenery or collision: %v", err)
	}
}

func TestLayersRejectColorsThatCannotSharePalette(t *testing.T) {
	layers := NewLayers()
	layers.Scenery[2][3] = &Cell{Tile: 1, Palette: 1}
	tiles := make([]tile.Tile, 2)
	tiles[0][1], tiles[1][0] = 1, 1
	palettes := [2][tile.Colors]byte{{0, 3}, {0, 12}}
	if _, _, err := layers.EncodeBackground(tiles, palettes); err == nil || !strings.Contains(err.Error(), "(2, 3)") {
		t.Fatalf("expected a coordinate for the palette conflict, got %v", err)
	}
	palettes[1][2] = 3
	pattern, bank, err := Composite(Cell{}, layers.Scenery[2][3], tiles, palettes)
	if err != nil || bank != 1 || pattern[0] != 1 || pattern[1] != 2 {
		t.Fatalf("matching a base color in the scenery bank gave %v, %v, %v", pattern, bank, err)
	}
}

func TestLayersMigrateLegacyMapProperties(t *testing.T) {
	legacy := NewLayers()
	legacy.Visual[0][0] = Cell{Tile: 1, Solid: true}
	legacy.Visual[0][1] = Cell{Tile: 1, Object: Pickup, PickupFront: true}
	legacy.Visual[0][2] = Cell{Object: Spawn}
	legacy.Environment[0][1].Tile = &Cell{Tile: 1, Palette: 1, Priority: true}
	layers, err := LoadLayers(legacy.Visual, nil, legacy.Environment, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if layers.Visual[0][0] != (Cell{Tile: 1}) || layers.Environment[0][0].Properties != Solid ||
		layers.Scenery[0][1] == nil || !layers.Scenery[0][1].Priority || layers.Scenery[0][1].Palette != 1 ||
		len(layers.Placements) != 2 || layers.Placements[0].Type != Pickup ||
		layers.Placements[1].Type != Spawn {
		t.Fatal("migration lost artwork, scenery, collision, or placements")
	}
	if !legacy.Visual[0][0].Solid || legacy.Visual[0][1].Object != Pickup {
		t.Fatal("loading layers changed the original manifest")
	}
}
