package rombuild_test

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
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
		t.Fatal("name collision mutated the legacy project")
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
	if err != nil || !reflect.DeepEqual(stored, fixture.Tiles) {
		t.Fatalf("published snapshot changed: %v", err)
	}
}

func TestPickupRoomRejectsMissingMapID(t *testing.T) {
	m, err := rombuild.ReadProject(filepath.Join(filepath.Dir(mode4Example), "gopickuproom", workspaceFilename))
	if err != nil {
		t.Fatal(err)
	}
	m.Tiles.EnsureCatalog()
	(*m.Tilemap)[0][0] = tilemap.Cell{TileID: 9999}
	if _, err := m.RoomLayers(); err == nil || !strings.Contains(err.Error(), "9999") {
		t.Fatalf("missing map identity: %v", err)
	}
	room := tilemap.NewLayers()
	room.Visual[0][0] = (*m.Tilemap)[0][0]
	if _, err := room.WithTileIDs(*m.Tiles); err == nil || !strings.Contains(err.Error(), "9999") {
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
