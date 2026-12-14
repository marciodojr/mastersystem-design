package rombuild_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestExampleTileImportOwnership(t *testing.T) {
	fixture := readExampleWorkspace(t, mode4Example)
	lib := assetlibrary.Library{Dir: t.TempDir()}
	if err := lib.PublishTileSet("Example", fixture.Tiles); err != nil {
		t.Fatal(err)
	}
	if err := lib.PublishTileSet(" EXAMPLE ", fixture.Tiles); err == nil {
		t.Fatal("duplicate publication")
	}
	entries, err := lib.TileSets()
	if err != nil || len(entries) != 1 {
		t.Fatalf("entries: %v, %v", entries, err)
	}
	entry := entries[0]
	missing := entry
	missing.ID = strings.Repeat("0", 64)
	if _, err := lib.LoadTileSet(missing); !os.IsNotExist(err) {
		t.Fatalf("missing publication: %v", err)
	}
	source, err := lib.LoadTileSet(entry)
	if err != nil {
		t.Fatal(err)
	}
	target := readExampleWorkspace(t, mode4Example).Tiles
	if err := target.ImportSet("Example", "", source); err == nil {
		t.Fatal("missing source ID")
	}
	if err := target.ImportSet("default tile set", entry.ID, source); err == nil || !reflect.DeepEqual(target, fixture.Tiles) {
		t.Fatal("name collision mutated the destination project")
	}
	first := len(target.Tiles)
	if err := target.ImportSet("Example", entry.ID, source); err != nil {
		t.Fatal(err)
	}
	if target.SetForSlot(first).LibraryID != entry.ID || target.Catalog.Slots[first].ID == target.Catalog.Slots[0].ID {
		t.Fatal("lost provenance or reused local identity")
	}
	target.Tiles[first][0] ^= 1
	blocked := assetlibrary.Library{Dir: filepath.Join(lib.Dir, "blocked")}
	if err := os.WriteFile(blocked.Dir, nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := blocked.PublishTileSet("Revision", target); err == nil {
		t.Fatal("published through a regular file")
	}
	stored, err := lib.LoadTileSet(entry)
	if err != nil || !reflect.DeepEqual(stored, source) || !reflect.DeepEqual(stored.Tiles, fixture.Tiles.Tiles) || stored.SetForSlot(0).PreviewPaletteIDs != [2]string{} {
		t.Fatalf("published snapshot changed: %v", err)
	}
}

func TestPickupRoomRejectsMissingMapID(t *testing.T) {
	m, err := rombuild.ReadProject(filepath.Join(filepath.Dir(mode4Example), "gopickuproom", workspaceFilename))
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	g.EnsureCatalog()
	m.Tiles.Catalog = g.Catalog
	(*m.Tilemap)[0][0] = tilemap.Cell{TileID: 9999}
	if _, err := m.RoomLayers(); err == nil || !strings.Contains(err.Error(), "9999") {
		t.Fatalf("missing map identity: %v", err)
	}
	room := tilemap.NewLayers()
	room.Visual[0][0] = (*m.Tilemap)[0][0]
	if _, err := room.WithTileIDs(g); err == nil || !strings.Contains(err.Error(), "9999") {
		t.Fatalf("saved unresolved ID as slot zero: %v", err)
	}
}

func TestBlockedExportPreservesEarlierFiles(t *testing.T) {
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(mode4Example)); err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "build", "assets")
	assets := readExampleWorkspace(t, root).Assets
	if err := os.MkdirAll(filepath.Join(root, assets[1].Path), 0755); err != nil {
		t.Fatal(err)
	}
	first := filepath.Join(root, assets[0].Path)
	before := []byte("previous export")
	if err := os.WriteFile(first, before, 0600); err != nil {
		t.Fatal(err)
	}
	if err := rombuild.Build(filepath.Join(root, workspaceFilename), filepath.Join(root, "game.sms")); err == nil || !strings.Contains(err.Error(), filepath.Base(assets[1].Path)) {
		t.Fatalf("blocked export: %v", err)
	}
	if data, err := os.ReadFile(first); err != nil || !bytes.Equal(data, before) {
		t.Fatalf("partial export: %v", err)
	}
	if files, err := os.ReadDir(dir); err != nil || len(files) != 2 {
		t.Fatalf("left staging files: %v, %v", files, err)
	}
}

// TestTreePaletteOwnership uses the same two workspaces as the desktop walkthrough.
func TestTreePaletteOwnership(t *testing.T) {
	const fixtures = "testdata/trees"
	source := readExampleWorkspace(t, filepath.Join(fixtures, "source")).Tiles
	lib := assetlibrary.Library{Dir: t.TempDir()}
	if err := lib.PublishPalette("Forest", source.Palette); err != nil {
		t.Fatal(err)
	}
	palettes, err := lib.Palettes()
	if err != nil || len(palettes) != 1 {
		t.Fatalf("palettes: %v %v", palettes, err)
	}
	previews := [2]string{palettes[0].ID, ""}
	source.Catalog.Sets[0].PreviewPaletteIDs = previews
	if err := lib.PublishTileSet("Tree", source.CopySet(1)); err != nil {
		t.Fatal(err)
	}
	sets, err := lib.TileSets()
	if err != nil || len(sets) != 1 {
		t.Fatalf("sets: %v %v", sets, err)
	}
	tree, err := lib.LoadTileSet(sets[0])
	if err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(fixtures, "scene"))); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, workspaceFilename)
	scene, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	g, banks, err := scene.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if err := g.ImportSet("Tree", sets[0].ID, tree); err != nil {
		t.Fatal(err)
	}
	if err := scene.SetGraphics(g); err != nil {
		t.Fatal(err)
	}
	id := g.Catalog.Slots[1].ID
	for slot := range 2 {
		(*scene.Tilemap)[8][9+slot] = tilemap.Cell{TileID: id, Palette: uint8(slot)}
	}
	save := func() {
		t.Helper()
		data, err := json.Marshal(scene)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0644); err != nil {
			t.Fatal(err)
		}
	}
	save()
	// Both the set and its preview disappear before the project reopens.
	if err := os.Rename(lib.Dir, filepath.Join(t.TempDir(), "offline")); err != nil {
		t.Fatal(err)
	}
	scene, err = rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	reopened, got, err := scene.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if got != banks || len(reopened.Tiles) != 2 || reopened.Tiles[1] != source.Tiles[0] {
		t.Fatal("import changed the map banks or tree pattern")
	}
	local := reopened.SetForSlot(1)
	if local.PreviewPaletteIDs != previews || local.LibraryID != sets[0].ID || reopened.Catalog.Slots[1].ID != id || id == reopened.Catalog.Slots[0].ID {
		t.Fatal("lost local tile identity, publication or previews")
	}
	read := func(file string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, "build", "assets", file))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	before := buildTestROM(t, path)
	checkTreeColors(t, before, source.Tiles[0], 7)
	tiles, table, summer, autumn := read("tiles.bin"), read("tilemap.bin"), read("palette.bin"), read("palette1.bin")
	if len(tiles) != 64 || !bytes.Equal(summer, banks[0][:]) || !bytes.Equal(autumn, banks[1][:]) {
		t.Fatal("unexpected initial tree exports")
	}
	alternate := scene.Palettes.Index(scene.Palettes.Slots[1])
	scene.Palettes.Assets[alternate].Colors[2] = 3
	save()
	after := buildTestROM(t, path)
	checkTreeColors(t, after, source.Tiles[0], 3)
	autumn[2] = 3
	if !bytes.Equal(tiles, read("tiles.bin")) || !bytes.Equal(table, read("tilemap.bin")) || !bytes.Equal(summer, read("palette.bin")) || !bytes.Equal(autumn, read("palette1.bin")) {
		t.Fatal("palette edit changed exports beyond autumn index 2")
	}
}

func checkTreeColors(t *testing.T, rom []byte, tree tile.Tile, leaves byte) {
	t.Helper()
	checkMode4Frame(t, rom, func(x, y int) [3]byte {
		c := byte(16)
		if y/8 == 8 && (x/8 == 9 || x/8 == 10) {
			switch tree[(y%8)*8+x%8] {
			case 1:
				c = 6
			case 2:
				c = 12
				if x/8 == 10 {
					c = leaves
				}
			}
		}
		return [3]byte{(c & 3) * 85, (c >> 2 & 3) * 85, (c >> 4 & 3) * 85}
	})
}
