package tidewatch

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestPierCheckpoint(t *testing.T) {
	root := filepath.Join(t.TempDir(), "Renamed course")
	if err := Setup(root); err != nil {
		t.Fatal(err)
	}
	if !IsCourse(root) {
		t.Fatal("missing course identity")
	}
	if err := Setup(root); !errors.Is(err, os.ErrExist) {
		t.Fatal("overwrote a course")
	}
	lesson := filepath.Join(root, "Practice 01")
	if err := Practice(lesson, 1); err != nil {
		t.Fatal(err)
	}
	if err := Practice(lesson, 0); !errors.Is(err, os.ErrExist) {
		t.Fatal("overwrote a checkpoint")
	}
	read := func(dir string) rombuild.Manifest {
		t.Helper()
		path := filepath.Join(dir, "smsengine.json")
		m, err := rombuild.ReadProject(path)
		if err != nil {
			t.Fatal(err)
		}
		if err = m.ValidateWorkspace(); err != nil {
			t.Fatal(err)
		}
		if _, err = rombuild.BuildWithUsage(path, filepath.Join(dir, "build", "game.sms")); err != nil {
			t.Fatal(err)
		}
		return m
	}
	starter := read(filepath.Join(root, "Practice"))
	m := read(lesson)
	for y, row := range starter.Environment {
		for x, c := range row {
			if x == 24 && y == 13 {
				c.Properties = tilemap.Solid
			}
			if x == 25 && y == 14 {
				c.Properties = 0
			}
			if c != m.Environment[y][x] {
				t.Fatalf("unexpected route cell %d,%d", x, y)
			}
		}
	}
	art, pair, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if pair[0][3] != 0x35 {
		t.Fatal("missing dusk sky")
	}
	lib := assetlibrary.Library{Dir: filepath.Join(root, "Course library")}
	if err = lib.PublishPalette("Dusk coast", pair[0]); err != nil {
		t.Fatal(err)
	}
	if err = lib.PublishTileSetWithPalettes("Pier lights", art.CopySetWithSheet(5), pair); err != nil {
		t.Fatal(err)
	}
	browse, err := lib.TileSets()
	if err != nil || len(browse) != 1 {
		t.Fatal(browse, err)
	}
	drawing, err := lib.LoadTileSet(browse[0])
	if err != nil {
		t.Fatal(err)
	}
	if len(drawing.Catalog.Sheets[0].Groups) != 3 || !slices.Equal(drawing.Tiles, art.Tiles[283:]) {
		t.Fatal("changed sheet or groups")
	}
	imports, _, err := read(filepath.Join(root, "Imports")).Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if err = imports.ImportSet("Pier lights", browse[0].ID, drawing); err != nil {
		t.Fatal(err)
	}
	drawing.Tiles[0][0] ^= 1
	again, err := lib.LoadTileSet(browse[0])
	if err != nil || !slices.Equal(again.Tiles, art.Tiles[283:]) {
		t.Fatal("editing a copy changed the published patterns", err)
	}
	first, err := os.ReadFile(filepath.Join(root, "Practice", "build", "game.sms"))
	if err != nil {
		t.Fatal(err)
	}
	second, err := os.ReadFile(filepath.Join(root, "Imports", "build", "game.sms"))
	if err != nil || !bytes.Equal(first, second) {
		t.Fatal("the two starting projects differ", err)
	}
}
