package editor

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/draw"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	mapeditor "github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/maps"
)

const treeSource = `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() {
 sms.FillScreen(0)
 sms.WaitVBlank()
 sms.UploadPalette(Summer)
 sms.UploadSpritePalette(Autumn)
 for i:=uint16(0); i<sms.TileCount(Patterns);i++ {sms.UploadTile(i,Patterns,i)}
 sms.UploadTilemap(Room)
 sms.SetSprite(0,16,40,3)
 sms.SetSpriteCount(1)
}
`

func TestIndexedMapMatchesROM(t *testing.T) {
	for _, second := range []bool{true, false} {
		name := "two banks"
		if !second {
			name = "slot zero background"
		}
		t.Run(name, func(t *testing.T) { checkIndexedMap(t, second) })
	}
}

func checkIndexedMap(t *testing.T, second bool) {
	root := t.TempDir()
	summer, autumn := [16]byte{0x10, 6, 12, 63, 15: 21}, [16]byte{0x20, 6, 7, 3, 15: 42}
	tree := tile.Tile{
		0, 0, 0, 2, 2, 0, 0, 0,
		0, 0, 2, 2, 2, 2, 0, 0,
		0, 2, 2, 2, 2, 2, 2, 0,
		2, 2, 2, 2, 2, 2, 2, 2,
		0, 2, 2, 2, 2, 2, 2, 0,
		0, 0, 0, 1, 1, 0, 0, 0,
		0, 0, 0, 1, 1, 0, 0, 0,
		0, 0, 0, 1, 1, 0, 0, 0,
	}
	g := tile.Project{Palette: summer, Tiles: []tile.Tile{{}, {1, 0, 1, 0, 4, 8, 15}, tree, {3, 3, 0, 0}}}
	g.EnsureCatalog()
	// Deliberately separate the saved tree ID from its hardware index.
	g.Catalog.Slots[2].ID = 91
	g.Catalog.NextID = 92
	layers := tilemap.NewLayers()
	layers.Visual[3][2] = tilemap.Cell{Tile: 2}
	layers.Visual[3][3] = tilemap.Cell{Tile: 2}
	if second {
		layers.Visual[3][3].Palette = 1
	}
	layers.Visual[5][2] = tilemap.Cell{Tile: 1, Priority: true}
	layers.Visual[6][2] = tilemap.Cell{Tile: 2, Transform: tilemap.Rotate180, Priority: true}
	layers.Placements = []tilemap.Placement{{ID: "player", DefinitionID: "default-player", Type: tilemap.Spawn, Row: 5, Column: 2}}
	saved, err := layers.WithTileIDs(g)
	if err != nil {
		t.Fatal(err)
	}
	p := projectassets.NewPalettes(summer)
	p.Assets[0].Name = "Summer"
	p.Slots[1], err = p.Add("Autumn", autumn)
	if err != nil {
		t.Fatal(err)
	}
	library := actor.Defaults(len(g.Tiles))
	m := rombuild.Manifest{ActorLibrary: &library,
		Version: rombuild.ProjectVersion, Name: "Two trees",
		Palettes: p, Tilemap: &saved.Visual, Placements: saved.Placements,
		Sources: []string{"main.go"},
		Assets: []rombuild.Asset{
			{Name: "Summer", Type: "palette", Path: "build/assets/summer.bin"},
			{Name: "Autumn", Type: "palette1", Path: "build/assets/autumn.bin"},
			{Name: "Patterns", Type: "tiles", Path: "build/assets/patterns.bin"},
			{Name: "Room", Type: "tilemap", Path: "build/assets/room.bin"},
		},
	}
	if err := m.SetGraphics(g); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, "smsengine.json")
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, data, 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "main.go"), []byte(treeSource), 0644); err != nil {
		t.Fatal(err)
	}
	if err := rombuild.Build(manifest, filepath.Join(root, "game.sms")); err != nil {
		t.Fatal(err)
	}
	read := func(path string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	checkTreeExport(t, read, g, summer, autumn, second)
	r := mapeditor.Room{Layers: layers, AlternatePalette: &autumn}
	r.Overlays[mapeditor.NormalArtwork], r.Overlays[mapeditor.HighArtwork] = true, true
	background, sprites := r.RasterScene(g, actor.Defaults(len(g.Tiles)))
	// A priority pixel hides the sprite, background index zero admits it,
	// and sprite index zero leaves the background visible.
	if sprites.RGBAAt(16, 40).A != 0 || sprites.RGBAAt(17, 40).R != 255 || sprites.RGBAAt(19, 40).A != 0 {
		t.Fatal("priority, sprite bank or transparency mismatch")
	}
	draw.Draw(background, background.Bounds(), sprites, image.Point{}, draw.Over)
	checkTreeFrame(t, read("game.sms"), background)
}

func checkTreeExport(t *testing.T, read func(string) []byte, g tile.Project, summer, autumn [16]byte, second bool) {
	t.Helper()
	table := read("build/assets/room.bin")
	word := func(y, x int) uint16 { return binary.LittleEndian.Uint16(table[2*(y*32+x):]) }
	right := uint16(2)
	if second {
		right |= 1 << 11
	}
	if word(3, 2) != 2 || word(3, 3) != right || word(6, 2) != 0x1602 {
		t.Fatalf("name words %04x %04x %04x", word(3, 2), word(3, 3), word(6, 2))
	}
	cram := append(read("build/assets/summer.bin"), read("build/assets/autumn.bin")...)
	if len(cram) != 32 || !bytes.Equal(cram[:16], summer[:]) || !bytes.Equal(cram[16:], autumn[:]) {
		t.Fatalf("CRAM %x", cram)
	}
	patterns := read("build/assets/patterns.bin")
	if len(patterns) != 4*32 {
		t.Fatalf("pattern bytes %d", len(patterns))
	}
	for i, pattern := range g.Tiles {
		for j, want := range pattern {
			var index byte
			for plane := range 4 {
				index |= ((patterns[i*32+j/8*4+plane] >> (7 - j%8)) & 1) << plane
			}
			if index != want {
				t.Fatalf("pattern %d pixel %d = %d, want %d", i, j, index, want)
			}
		}
	}
}

func checkTreeFrame(t *testing.T, rom []byte, background *image.RGBA) {
	t.Helper()
	t.Logf("ROM SHA-256 %x", sha256.Sum256(rom))
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	for step := 0; machine.FrameNumber() < 6 && step < 300000; step++ {
		if _, err := machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	frame := machine.CompletedFrame()
	if machine.FrameNumber() != 6 || frame.Width != 256 || frame.Height != 192 {
		t.Fatal("missing complete frame")
	}
	for y := range 192 {
		for x := range 256 {
			offset := (y*256 + x) * 3
			c := background.RGBAAt(x, y)
			if got := frame.Pixels[offset : offset+3]; !bytes.Equal(got, []byte{c.R, c.G, c.B}) {
				t.Fatalf("pixel (%d,%d): ROM %v Map %v", x, y, got, c)
			}
		}
	}
}
