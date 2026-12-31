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
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestOrientationROM(t *testing.T) {
	pixels := bytes.ReplaceAll(readOrientationFile(t, "../tilemap/testdata/orientations.txt"), []byte("\n"), nil)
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
	m := orientationManifest(rows)
	if out := os.Getenv("SMS_TILESET_FIXTURE"); out != "" {
		writeTileSetFixture(t, out, m, recipe.Palette, src.Bytes())
	}
	if err := m.SetGraphics(p); err != nil {
		t.Fatal(err)
	}
	rom, patterns, table := buildOrientation(t, m)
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
	romtest.CheckMode4Frame(t, rom, func(x, y int) [3]byte {
		c := colors[pixels[y%24*32+x%32]-'0']
		return [3]byte{c.R, c.G, c.B}
	})
	if out := os.Getenv("SMS_ORIENTATION_PROBE"); out != "" {
		if err := os.WriteFile(filepath.Join(out, "orientations.sms"), rom, 0644); err != nil {
			t.Fatal(err)
		}
	}
}

func readOrientationFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func orientationManifest(rows [][]tilemap.Cell) rombuild.Manifest {
	return rombuild.Manifest{Name: "Orientations", Version: rombuild.ProjectVersion, Sources: []string{"cmd/main.go"}, Tilemap: &rows, Assets: []rombuild.Asset{
		{Name: "Patterns", Type: "tiles", Path: "build/assets/tiles.bin"},
		{Name: "Colors", Type: "palette", Path: "build/assets/colors.bin"},
		{Name: "Room", Type: "tilemap", Path: "build/assets/room.bin"},
	}}
}

func buildOrientation(t *testing.T, m rombuild.Manifest) ([]byte, []byte, []byte) {
	t.Helper()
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
	rom := romtest.Build(t, path)
	if !bytes.Equal(rom, romtest.Build(t, path)) {
		t.Fatal("unstable ROM")
	}
	patterns := readOrientationFile(t, filepath.Join(dir, "build/assets/tiles.bin"))
	table := readOrientationFile(t, filepath.Join(dir, "build/assets/room.bin"))

	if !bytes.Equal(manifest, readOrientationFile(t, path)) {
		t.Fatal("build rewrote project")
	}
	return rom, patterns, table
}

func TestSheetPatternROM(t *testing.T) {
	p := tile.NewProject()
	p.EnsureCatalog()
	a := tile.Tile{1, 2, 3, 4, 0, 1, 0, 2, 4, 1}
	if err := p.AddTiles(1, []tile.Tile{a, a, tile.FlipHorizontal.Apply(a), {4}}); err != nil {
		t.Fatal(err)
	}
	for i := 1; i < len(p.Catalog.Slots); i++ {
		p.Catalog.Slots[i].SheetOnly = true
	}
	sheet := tile.Sheet{Set: 1, Columns: 6, Rows: 1, Optimize: true}
	for _, slot := range p.Catalog.Slots {
		sheet.Cells = append(sheet.Cells, tile.SheetCell{TileID: slot.ID})
	}
	sheet.Cells = append(sheet.Cells, tile.SheetCell{TileID: sheet.Cells[1].TileID, Transform: tile.Rotate90})
	p.Catalog.Sheets = []tile.Sheet{sheet}
	// Leave the fourth nonblank slot unplaced. The final occurrence needs a quarter turn.
	order := []int{0, 1, 2, 3, 5}
	rows := tilemap.NewLayers().Visual
	for y, row := range rows {
		for x := range row {
			c := sheet.Cells[order[(x+y)%len(order)]]
			row[x] = tilemap.Cell{TileID: c.TileID, Transform: c.Transform}
		}
	}
	m := orientationManifest(rows)

	if err := m.SetGraphics(p); err != nil {
		t.Fatal(err)
	}
	rom, patterns, table := buildOrientation(t, m)
	usage, err := m.BackgroundUsage()
	if err != nil || usage.Editable != 2 || usage.Generated != 1 || usage.Slots != 3 || usage.PatternBytes != 96 || len(patterns) != 96 || len(table) != tilemap.Size {
		t.Fatal(usage, len(patterns), err)
	}
	// A blank, the original and a rotated pattern. Only the reflected
	// occurrence needs a hardware flag. Check every emitted name word.
	words := []uint16{0, 1, 1, 1 | 0x200, 2}
	for y, row := range rows {
		for x := range row {
			word := binary.LittleEndian.Uint16(table[2*(y*tilemap.Columns+x):])
			if word != words[(x+y)%len(words)] {
				t.Fatalf("cell %d,%d got %#x", x, y, word)
			}
		}
	}
	colors := [][3]byte{{}, {255, 255, 255}, {255, 0, 0}, {0, 255, 0}, {0, 0, 255}}
	romtest.CheckMode4Frame(t, rom, func(x, y int) [3]byte {
		px, py := x%8, y%8
		switch order[(x/8+y/8)%len(order)] {
		case 0:
			return colors[0]
		case 3:
			px = 7 - px
		case 5:
			px, py = py, 7-px
		}
		return colors[a[py*8+px]]
	})
}
