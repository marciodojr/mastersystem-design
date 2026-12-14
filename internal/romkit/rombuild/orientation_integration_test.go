package rombuild_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func TestOrientationROM(t *testing.T) {
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	pixels := bytes.ReplaceAll(read("../tilemap/testdata/orientations.txt"), []byte("\n"), nil)
	colors := []color.RGBA{{0, 0, 0, 255}, {255, 0, 0, 255}, {0, 255, 0, 255}, {0, 0, 255, 255}}
	img := image.NewRGBA(image.Rect(0, 0, 32, 24))
	for i, v := range pixels {
		img.SetRGBA(i%32, i/32, colors[v-'0'])
	}
	var src bytes.Buffer
	if err := png.Encode(&src, img); err != nil {
		t.Fatal(err)
	}
	recipe := artwork.Recipe{Name: "Orientations", Optimize: true, ExactGrid: true, Columns: 4, Rows: 3, Palette: tile.NewProject().Palette}
	copy(recipe.Palette[:], []byte{0, 3, 12, 48})
	result, err := artwork.Convert(src.Bytes(), nil, recipe, nil)
	if err != nil {
		t.Fatal(err)
	}
	if result.Usage != (artwork.Usage{SourceCells: 12, ExactPatterns: 10, Editable: 3, Generated: 1, Slots: 4, PatternBytes: 128, ExactBytes: 320, SavedBytes: 192}) {
		t.Fatal(result.Usage)
	}
	p, err := result.Project()
	if err != nil {
		t.Fatal(err)
	}
	sheet := p.Catalog.Sheets[0]
	rows := tilemap.NewLayers().Visual
	for y, row := range rows {
		for x := range row {
			c := sheet.Cells[(y%3)*4+x%4]
			row[x] = tilemap.Cell{TileID: c.TileID, Transform: c.Transform, Palette: c.Palette}
		}
	}
	m := rombuild.Manifest{Name: "Orientations", Version: rombuild.ProjectVersion, Sources: []string{"cmd/main.go"}, Tilemap: &rows, Assets: []rombuild.Asset{
		{Name: "Patterns", Type: "tiles", Path: "build/assets/tiles.bin"},
		{Name: "Colors", Type: "palette", Path: "build/assets/colors.bin"},
		{Name: "Room", Type: "tilemap", Path: "build/assets/room.bin"},
	}}
	if out := os.Getenv("SMS_TILESET_FIXTURE"); out != "" {
		writeTileSetFixture(t, out, m, recipe.Palette, src.Bytes())
	}
	if err := m.SetGraphics(p); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.Mkdir(filepath.Join(dir, "cmd"), 0755); err != nil {
		t.Fatal(err)
	}
	source := `//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(Colors)
	count := sms.TileCount(Patterns)
	for i := uint16(0); i < count && i < 448; i++ {
		sms.UploadTile(i, Patterns, i)
	}
	sms.UploadTilemap(Room)
}
`
	if err := os.WriteFile(filepath.Join(dir, "cmd/main.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}
	manifest, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "smsengine.json")
	if err := os.WriteFile(path, manifest, 0644); err != nil {
		t.Fatal(err)
	}
	rom := buildTestROM(t, path)
	if !bytes.Equal(rom, buildTestROM(t, path)) {
		t.Fatal("unstable ROM")
	}
	patterns := read(filepath.Join(dir, "build/assets/tiles.bin"))
	table := read(filepath.Join(dir, "build/assets/room.bin"))
	usage, err := m.BackgroundUsage()
	if err != nil || usage.PatternBytes != len(patterns) || len(patterns) != 128 || usage.Generated != 1 || len(table) != tilemap.Size {
		t.Fatal(usage, err)
	}
	// Decode native flip bits and four bitplanes independently of the encoder.
	for i, v := range pixels {
		x, y := i%32, i/32
		cell := result.Cells[y/8*4+x/8]
		displayed := cell.Transform.Apply(result.Patterns[cell.Pattern])
		word := binary.LittleEndian.Uint16(table[2*(y/8*32+x/8):])
		px, py := x%8, y%8
		if word&0x200 != 0 {
			px = 7 - px
		}
		if word&0x400 != 0 {
			py = 7 - py
		}
		offset := int(word&511)*32 + py*4
		var index byte
		for plane := range 4 {
			index |= ((patterns[offset+plane] >> (7 - px)) & 1) << plane
		}
		if index != v-'0' || displayed[y%8*8+x%8] != v-'0' {
			t.Fatalf("mismatch at %d,%d", x, y)
		}
	}
	checkMode4Frame(t, rom, func(x, y int) [3]byte {
		c := colors[pixels[y%24*32+x%32]-'0']
		return [3]byte{c.R, c.G, c.B}
	})
	if out := os.Getenv("SMS_ORIENTATION_PROBE"); out != "" {
		if err := os.WriteFile(filepath.Join(out, "orientations.sms"), rom, 0644); err != nil {
			t.Fatal(err)
		}
	}
}
