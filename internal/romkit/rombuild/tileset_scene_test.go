package rombuild_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

// Give the CLI the original PNG and an empty map with exactly four free slots.
// Only the CLI imports and places the sheet.
func writeTileSetFixture(t *testing.T, dir string, m rombuild.Manifest, palette [tile.Colors]byte, png []byte) {
	t.Helper()
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	rows := tilemap.NewLayers().Visual
	for _, row := range rows {
		for x := range row {
			row[x].TileID = 1
		}
	}
	m.Tilemap = &rows
	if err := os.Mkdir(filepath.Join(dir, "cmd"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := m.SetGraphics(tile.Project{Palette: palette, Tiles: make([]tile.Tile, 444)}); err != nil {
		t.Fatal(err)
	}
	manifest, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	source, err := os.ReadFile("testdata/tilesets/main.go")
	if err != nil {
		t.Fatal(err)
	}
	for file, data := range map[string][]byte{"smsengine.json": manifest, "orientations.png": png, "cmd/main.go": source} {
		if err := os.WriteFile(filepath.Join(dir, file), data, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

// Exercise the actual cartridge supplied by the placement skill.
func TestTileSetSkillScene(t *testing.T) {
	path := os.Getenv("SMS_TILESET_ROM")
	if path == "" {
		t.Skip("set SMS_TILESET_ROM to the CLI-built test scene")
	}
	rom, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	grid, err := os.ReadFile("../tilemap/testdata/orientations.txt")
	if err != nil {
		t.Fatal(err)
	}
	pixels := bytes.ReplaceAll(grid, []byte("\n"), nil)
	colors := [4][3]byte{{}, {255, 0, 0}, {0, 255, 0}, {0, 0, 255}}
	expected := func(x, y int) [3]byte {
		x -= 14 * 8
		y -= 10 * 8
		if x < 0 || x >= 32 || y < 0 || y >= 24 {
			return [3]byte{}
		}
		return colors[pixels[y*32+x]-'0']
	}
	romtest.CheckMode4Machine(t, machine, expected)
	romtest.Advance(t, machine, input.Button1, 4)
	colors[1] = [3]byte{255, 255, 255}
	romtest.CheckFrame(t, machine, expected)
	romtest.Advance(t, machine, 0, 4)
	colors[1] = [3]byte{255, 0, 0}
	romtest.CheckFrame(t, machine, expected)
}
