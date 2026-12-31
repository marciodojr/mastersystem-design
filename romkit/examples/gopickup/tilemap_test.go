package gopickup_test

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestGoPickupTilemapROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	root := t.TempDir()
	pickup := romtest.ManifestName
	project, err := rombuild.ReadProject(pickup)
	if err != nil {
		t.Fatal(err)
	}
	graphics, _, err := project.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	if err := graphics.AddTiles(1, make([]tile.Tile, 257-len(graphics.Tiles))); err != nil {
		t.Fatal(err)
	}
	if err := project.SetGraphics(graphics); err != nil {
		t.Fatal(err)
	}
	project.Tiles.Tiles[256] = project.Tiles.Tiles[0]
	project.Tiles.Tiles[256][1] = 7
	project.Tiles.Tiles[0] = tile.Tile{}

	layers := tilemap.NewLayers()
	room := layers.Visual
	transforms := []tilemap.Transform{
		tilemap.Identity, tilemap.FlipHorizontal, tilemap.FlipVertical,
		tilemap.Rotate180, tilemap.Rotate90, tilemap.Rotate270, tilemap.Rotate90,
		tilemap.FlipDiagonal, tilemap.FlipAntidiagonal,
	}
	for column, transform := range transforms {
		room[3][column] = tilemap.Cell{Tile: 256, Transform: transform}
	}
	room[3][1].Priority = true
	room[3][3].Palette = 1
	room[23][31] = tilemap.Cell{Tile: 256, Transform: tilemap.Rotate270, Palette: 1, Priority: true}
	var alternate [tile.Colors]byte
	for i, value := range project.Palettes.Assets[0].Colors {
		alternate[i] = (value + 13) & 63
	}
	project.Palettes.Assets = append(project.Palettes.Assets, projectassets.Palette{ID: 2, Name: "Alternate", Colors: alternate})
	project.Palettes.Slots[1] = 2
	saved, err := layers.WithTileIDs(graphics)
	if err != nil {
		t.Fatal(err)
	}
	project.Tilemap = &saved.Visual
	project.Assets = append(project.Assets, rombuild.Asset{
		Name: "Room", Type: "tilemap", Path: "build/assets/room.bin",
	})
	project.Sources = []string{"cmd/main.go"}

	manifest := filepath.Join(root, romtest.ManifestName)
	data, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, data, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "cmd"), 0o755); err != nil {
		t.Fatal(err)
	}
	const source = `package main
import "github.com/marciodojr/mastersystem-design/romkit/sms"
func main() {
	sms.FillScreen(0)
	sms.WaitVBlank()
	sms.UploadPalette(GemColors)
	count := sms.TileCount(GemTiles)
	for index := uint16(256); index < count; index++ {
		sms.UploadTile(index, GemTiles, index)
	}
	sms.UploadTilemap(Room)
}
`
	if err := os.WriteFile(filepath.Join(root, "cmd", "main.go"), []byte(source), 0o644); err != nil {
		t.Fatal(err)
	}

	image := romtest.Build(t, manifest)
	table, err := os.ReadFile(filepath.Join(root, "build", "assets", "room.bin"))
	if err != nil {
		t.Fatal(err)
	}
	for column, want := range []uint16{256, 0x1300, 0x0500, 0x0f00, 257, 0x0701, 257, 258, 0x0702} {
		offset := (3*tilemap.Columns + column) * 2
		if got := binary.LittleEndian.Uint16(table[offset:]); got != want {
			t.Fatalf("name-table word at column %d = %#x, want %#x", column, got, want)
		}
	}
	if word := binary.LittleEndian.Uint16(table[len(table)-2:]); word != 0x1f01 {
		t.Fatalf("last cell word = %#x, want %#x", word, 0x1f01)
	}
	patterns, err := os.Stat(filepath.Join(root, "build", "assets", "tiles.bin"))
	if err != nil {
		t.Fatal(err)
	}
	if patterns.Size() != 259*32 {
		t.Fatalf("expected two shared generated patterns, got %d total patterns", patterns.Size()/32)
	}
	romtest.CheckMode4Frame(t, image, func(x, y int) [3]byte {
		cell := room[y/tile.Side][x/tile.Side]
		sx, sy := x%tile.Side, y%tile.Side
		switch cell.Transform {
		case tilemap.FlipHorizontal:
			sx = 7 - sx
		case tilemap.FlipVertical:
			sy = 7 - sy
		case tilemap.Rotate180:
			sx, sy = 7-sx, 7-sy
		case tilemap.Rotate90:
			sx, sy = sy, 7-sx
		case tilemap.Rotate270:
			sx, sy = 7-sy, sx
		case tilemap.FlipDiagonal:
			sx, sy = sy, sx
		case tilemap.FlipAntidiagonal:
			sx, sy = 7-sy, 7-sx
		}
		pixel := project.Tiles.Tiles[cell.Tile][sy*tile.Side+sx]
		value := project.Palettes.Assets[0].Colors[pixel]
		if cell.Palette == 1 {
			value = alternate[pixel]
		}
		return [3]byte{(value & 3) * 85, (value >> 2 & 3) * 85, (value >> 4 & 3) * 85}
	})
	t.Logf("all 49,152 pixels match the saved room; ROM SHA-256 %x", sha256.Sum256(image))
}
