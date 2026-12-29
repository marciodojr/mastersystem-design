package rombuild

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func twoRooms(t *testing.T) Manifest {
	t.Helper()
	m, err := ReadProject(filepath.Join("..", "..", "..", "romkit", "examples", "grimoires", "smsengine.json"))
	if err != nil {
		t.Fatal(err)
	}
	installTestWall(&m)
	return m
}

func TestRoomExports(t *testing.T) {
	m := twoRooms(t)
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	write := func(path string, data []byte) {
		t.Helper()
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	build := func(root string) error {
		t.Helper()
		data, err := json.Marshal(m)
		if err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(root, "smsengine.json")
		write(path, data)
		return Build(path, filepath.Join(root, "game.sms"))
	}
	snapshot := func(root string) map[string][]byte {
		data := map[string][]byte{"rom": read(filepath.Join(root, "game.sms"))}
		for _, a := range m.Assets {
			data[a.Name] = read(filepath.Join(root, a.Path))
		}
		return data
	}
	clean := func() string {
		t.Helper()
		root := t.TempDir()
		if err := os.Mkdir(filepath.Join(root, "cmd"), 0755); err != nil {
			t.Fatal(err)
		}
		write(filepath.Join(root, "cmd", "main.go"), read("testdata/transition/main.go"))
		if err := build(root); err != nil {
			t.Fatal(err)
		}
		return root
	}
	root := clean()
	first := snapshot(root)
	// Display names are editor metadata. Changing them must leave every export byte intact.
	m.RoomName, m.Rooms[0].Name = "First map", "Second map"
	second := snapshot(clean())
	for name, data := range first {
		if !bytes.Equal(data, second[name]) {
			t.Fatalf("clean builds differ for %s", name)
		}
	}
	for _, names := range [][2]string{{"Village", "Woods"}, {"Terrain", "Trees"}, {"Objects", "ForestObjects"}} {
		if bytes.Equal(first[names[0]], first[names[1]]) {
			t.Fatalf("rooms alias %v", names)
		}
	}
	if len(first["Trees"]) != tilemap.EnvironmentSize || binary.LittleEndian.Uint16(first["Trees"][2*(16*32+3):]) != uint16(tilemap.Solid) {
		t.Fatal("environment export must retain 16-bit cells")
	}
	if got := binary.LittleEndian.Uint16(first["ForestObjects"][2:]); got != 16*32 {
		t.Fatalf("forest spawn at %d", got)
	}
	m.Rooms[0].Environment[16][3].Properties = 0
	if err := build(root); err != nil {
		t.Fatal(err)
	}
	edited := snapshot(root)
	for name, data := range first {
		wantChange := name == "rom" || name == "Trees"
		if changed := !bytes.Equal(data, edited[name]); changed != wantChange {
			t.Fatalf("unexpected change status for %s", name)
		}
	}
	// A validation failure and a link overflow must preserve every known output.
	assertFailure := func(term string) {
		t.Helper()
		if err := build(root); err == nil || !strings.Contains(err.Error(), term) {
			t.Fatalf("expected %q, got %v", term, err)
		}
		after := snapshot(root)
		for name, data := range edited {
			if !bytes.Equal(data, after[name]) {
				t.Fatalf("failed build replaced %s", name)
			}
		}
	}
	original := m.Rooms[0].Tilemap[2][3]
	m.Rooms[0].Tilemap[2][3].TileID = m.Tiles.Catalog.NextID
	assertFailure("room \"forest\"")
	m.Rooms[0].Tilemap[2][3] = original
	write(filepath.Join(root, "cmd", "main.go"), []byte("package main\nimport \"github.com/marciodojr/mastersystem-design/romkit/sms\"\nfunc main(){\n"+strings.Repeat("sms.FillScreen(0)\n", 5000)+"}"))
	assertFailure("ROM payload exceeds cartridge capacity")
}

func TestRoomBindings(t *testing.T) {
	for _, tc := range []struct {
		name, term string
		edit       func(*Manifest)
	}{
		{"empty primary", "roomId", func(m *Manifest) { m.RoomID = "" }},
		{"duplicate ID", "duplicate room", func(m *Manifest) { m.Rooms[0].ID = "village" }},
		{"unknown room", "bogus", func(m *Manifest) { m.Assets[len(m.Assets)-1].Room = "bogus" }},
		{"missing entities", "forest\": missing entities", func(m *Manifest) {
			m.Assets = slices.DeleteFunc(m.Assets, func(a Asset) bool { return a.Room == "forest" && a.Type == "entities" })
		}},
		{"duplicate binding", "forest\": duplicate tilemap", func(m *Manifest) {
			m.Assets = append(m.Assets, Asset{Name: "Other", Room: "forest", Type: "tilemap", Path: "build/assets/other.bin"})
		}},
		{"unknown base room", "declared room", func(m *Manifest) {
			m.Assets = append(m.Assets, Asset{Name: "Bare", Room: "other", Type: "base-tilemap", Path: "build/assets/bare.bin"})
		}},
		{"duplicate base", "duplicate base-tilemap", func(m *Manifest) {
			m.Assets = append(m.Assets, Asset{Name: "Bare", Room: "forest", Type: "base-tilemap", Path: "build/assets/bare.bin"},
				Asset{Name: "Repeat", Room: "forest", Type: "base-tilemap", Path: "build/assets/repeat.bin"})
		}},
		{"shared tiles", "shared tiles", func(m *Manifest) { m.Assets[0].Room = "forest" }},
		{"missing placement definition", "explicit definition", func(m *Manifest) { m.Rooms[0].Placements[0].DefinitionID = "" }},
		{"bad spawn", "forest\": entity", func(m *Manifest) { m.Rooms[0].Placements[0].Column = 3 }},
		{"unknown tile", "forest\": tilemap cell", func(m *Manifest) { m.Rooms[0].Tilemap[3][4].TileID = m.Tiles.Catalog.NextID }},
		{"asset budget", "exceeds remaining cartridge capacity", func(m *Manifest) {
			for i := 0; i < 10; i++ {
				room := m.Rooms[0]
				room.ID = fmt.Sprintf("room%d", i)
				m.Rooms = append(m.Rooms, room)
				for _, kind := range []string{"tilemap", "environment", "entities"} {
					name := kind + room.ID
					m.Assets = append(m.Assets, Asset{Name: name, Room: room.ID, Type: kind, Path: "build/assets/" + name + ".bin"})
				}
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := twoRooms(t)
			tc.edit(&m)
			if err := m.ValidateWorkspace(); err == nil || !strings.Contains(err.Error(), tc.term) {
				t.Fatalf("expected %q, got %v", tc.term, err)
			}
		})
	}
}

func TestBaseTilemap(t *testing.T) {
	m := twoRooms(t)
	// A covered cell still needs its own rotation, palette and priority
	// when the game takes the scenery away.
	(*m.Tilemap)[0][0] = tilemap.Cell{TileID: m.Tiles.Catalog.Slots[16].ID, Transform: tile.Rotate90, Palette: 1, Priority: true}
	m.Scenery[0][0] = &tilemap.Cell{TileID: m.Tiles.Catalog.Slots[3].ID}
	before, err := m.buildAssets("")
	if err != nil {
		t.Fatal(err)
	}
	m.Assets = append(m.Assets, Asset{Name: "Bare", Room: "village", Type: "base-tilemap", Path: "build/assets/bare.bin"})
	if err := m.ValidateWorkspace(); err != nil {
		t.Fatal(err)
	}
	usage, err := m.BackgroundUsage()
	if err != nil {
		t.Fatal(err)
	}
	after, err := m.buildAssets("")
	if err != nil {
		t.Fatal(err)
	}
	bare := after[len(before)]
	if bare.Name != "Bare" || bare.Kind != "tilemap" || bare.TilemapPalette == nil {
		t.Fatal("missing base map or alternate palette")
	}
	word := binary.LittleEndian.Uint16(bare.Data)
	if word&0x1800 != 0x1800 || int(word&511) != usage.Slots-1 {
		t.Fatalf("base cell %#x, expected generated slot %d with palette and priority", word, usage.Slots-1)
	}
	for i, a := range before {
		if a.Kind == "tiles" {
			if len(after[i].Data) != usage.PatternBytes || !bytes.HasPrefix(after[i].Data, a.Data) {
				t.Fatal("base map changed existing patterns or exceeded its planned size")
			}
		} else if !bytes.Equal(a.Data, after[i].Data) {
			t.Fatalf("base map changed %s", a.Name)
		}
	}
}

func TestSharedRoomPatterns(t *testing.T) {
	m := twoRooms(t)
	// The two-room fixture has no chamber. Its sheet-only repeats do
	// not occupy slots before the two generated composites.
	n := m.fixedSlots(m.Tiles.Catalog.Slots)
	m.Scenery = tilemap.NewLayers().Scenery
	m.Rooms[0].Scenery = tilemap.NewLayers().Scenery
	// Reuse one composite, then allocate a distinct one in the forest.
	for _, pos := range []struct {
		base    [][]tilemap.Cell
		scenery [][]*tilemap.Cell
	}{{*m.Tilemap, m.Scenery}, {m.Rooms[0].Tilemap, m.Rooms[0].Scenery}} {
		pos.base[0][0] = tilemap.Cell{TileID: m.Tiles.Catalog.Slots[3].ID}
		pos.scenery[0][0] = &tilemap.Cell{TileID: m.Tiles.Catalog.Slots[129].ID}
	}
	m.Rooms[0].Scenery[0][1] = &tilemap.Cell{TileID: m.Tiles.Catalog.Slots[130].ID}
	assets, err := m.buildAssets("")
	if err != nil {
		t.Fatal(err)
	}
	indexes := map[string]int{}
	for _, a := range assets {
		switch a.Name {
		case "Village", "Woods":
			indexes[a.Name] = int(binary.LittleEndian.Uint16(a.Data) & 511)
			if (a.TilemapPalette != nil) != (a.Name == "Village") {
				t.Fatalf("incorrect alternate palette on %s", a.Name)
			}
			if a.Name == "Woods" && int(binary.LittleEndian.Uint16(a.Data[2:])&511) != n+1 {
				t.Fatal("second composite overwrote first")
			}
		case "VillageTiles":
			if len(a.Data) != 32*(n+2) {
				t.Fatalf("got %d patterns", len(a.Data)/32)
			}
		}
	}
	if indexes["Village"] != n || indexes["Woods"] != n {
		t.Fatal(indexes)
	}
	original := m.Rooms[0].Tilemap[0][2]
	m.Rooms[0].Tilemap[0][2].TileID = m.Tiles.Catalog.NextID
	if err := m.ValidateWorkspace(); err == nil || !strings.Contains(err.Error(), "forest") {
		t.Fatalf("accepted reference to generated pattern: %v", err)
	}
	m.Rooms[0].Tilemap[0][2] = original
	graphics, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	// Fill a fixed table without pinning unused sheet identities.
	graphics.Tiles = graphics.Tiles[:n]
	graphics.Catalog.Slots = graphics.Catalog.Slots[:n]
	graphics.Catalog.Sheets = nil
	if err := graphics.AddTiles(1, make([]tile.Tile, tilemap.PatternLimit-1-n)); err != nil {
		t.Fatal(err)
	}
	if err := m.SetGraphics(graphics); err != nil {
		t.Fatal(err)
	}
	if err := m.ValidateWorkspace(); err == nil || !strings.Contains(err.Error(), "forest") || !strings.Contains(err.Error(), "448") {
		t.Fatalf("missing pattern limit diagnostic: %v", err)
	}
}

func TestRemovedMapFields(t *testing.T) {
	for _, tc := range []struct{ field, body string }{
		{"solid", `"environment":[[{"solid":true}]]`},
		{"tile", `"environment":[[{"tile":{"tileId":1}}]]`},
		{"entities", `"entities":[[{"object":"spawn"}]]`},
		{"object", `"tilemap":[[{"tileId":1,"object":"pickup"}]]`},
		{"pickupFront", `"scenery":[[{"tileId":1,"pickupFront":true}]]`},
	} {
		t.Run(tc.field, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "smsengine.json")
			data := `{"version":3,"sources":["cmd/main.go"],` + tc.body + `}`
			if err := os.WriteFile(path, []byte(data), 0644); err != nil {
				t.Fatal(err)
			}
			if _, err := ReadProject(path); err == nil || !strings.Contains(err.Error(), `unknown field "`+tc.field+`"`) {
				t.Fatalf("accepted retired map field or wrong diagnostic: %v", err)
			}
		})
	}
}
