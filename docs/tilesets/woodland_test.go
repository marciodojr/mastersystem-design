package tilesets_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

const woodland = "woodland-crossing"

var redraw = flag.Bool("redraw-woodland", false, "regenerate the Woodland Crossing PNGs from the sheet and map")

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(woodland, name))
	check(t, err)
	return b
}

// The source uses one hex digit per ink. Whitespace divides the 16-pixel blocks.
func render(t *testing.T, name string, w, h int, at func(x, y int) color.RGBA) []byte {
	t.Helper()
	if *redraw {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				img.SetRGBA(x, y, at(x, y))
			}
		}
		var out bytes.Buffer
		check(t, png.Encode(&out, img))
		check(t, os.WriteFile(filepath.Join(woodland, name), out.Bytes(), 0644))
	}
	b := read(t, name)
	img, err := png.Decode(bytes.NewReader(b))
	check(t, err)
	if img.Bounds() != image.Rect(0, 0, w, h) {
		t.Fatalf("%s: %v", name, img.Bounds())
	}
	for y := range h {
		for x := range w {
			if color.RGBAModel.Convert(img.At(x, y)) != at(x, y) {
				t.Fatalf("%s: wrong pixel at %d,%d", name, x, y)
			}
		}
	}
	return b
}

type sheetRecord struct {
	ID, Name, Download, Preview, Scene string
	Columns, Rows, TileSize            int
	Palette                            struct {
		Name   string
		Slot   byte
		Colors []byte
	}
}

func loadWoodland(t *testing.T) (sheetRecord, [tile.Colors]byte) {
	var record sheetRecord
	check(t, json.Unmarshal(read(t, "tileset.json"), &record))
	if record.ID != woodland || record.Download != woodland+".png" ||
		record.Columns != 16 || record.Rows != 16 || record.TileSize != tile.Side || record.Palette.Slot != 0 {
		t.Fatal("unexpected Woodland Crossing metadata")
	}
	library := assetlibrary.Library{Dir: "../../romkit/library"}
	entries, err := library.Palettes()
	check(t, err)
	i := slices.IndexFunc(entries, func(e assetlibrary.Entry) bool { return e.Name == record.Palette.Name })
	if i < 0 {
		t.Fatal("missing library palette", record.Palette.Name)
	}
	colors, err := library.LoadPalette(entries[i])
	check(t, err)
	if !bytes.Equal(colors[:], record.Palette.Colors) {
		t.Fatal("swatches differ from the bundled palette")
	}
	return record, colors
}

func TestWoodlandCrossing(t *testing.T) {
	record, colors := loadWoodland(t)
	inks := strings.Join(strings.Fields(string(read(t, "sheet.txt"))), "")
	if len(inks) != 128*128 {
		t.Fatal("expected 128 × 128 inks")
	}
	pixel := func(x, y int) color.RGBA {
		i := strings.IndexByte("0123456789abcdef", inks[128*y+x])
		if i < 0 {
			t.Fatalf("unknown ink at %d,%d", x, y)
		}
		v := colors[i]
		return color.RGBA{R: (v & 3) * 85, G: (v >> 2 & 3) * 85, B: (v >> 4 & 3) * 85, A: 255}
	}
	data := render(t, record.Download, 128, 128, pixel)
	render(t, record.Preview, 512, 512, func(x, y int) color.RGBA { return pixel(x/4, y/4) })
	blocks := strings.Fields(string(read(t, "scene.txt")))
	if len(blocks) != 16*12 {
		t.Fatal("expected 16 × 12 blocks")
	}
	source := func(x, y int) image.Point {
		code := blocks[y*16+x]
		if len(code) != 2 || code[0] < '0' || code[0] > '7' || code[1] < '0' || code[1] > '7' {
			t.Fatal("bad block", code)
		}
		return image.Pt(int(code[1]-'0')*2, int(code[0]-'0')*2)
	}
	scene := func(x, y int) color.RGBA {
		at := source(x/16, y/16)
		return pixel(at.X*8+x%16, at.Y*8+y%16)
	}
	render(t, record.Scene, 256, 192, scene)
	root := os.Getenv("SMS_WOODLAND_OUTPUT")
	if root == "" {
		root = t.TempDir()
	} else {
		// Empty destination for a separate CLI replay.
		freshRoom(t, filepath.Join(root, "blank"), record.Palette.Name, colors)
	}
	p := freshRoom(t, filepath.Join(root, woodland), record.Palette.Name, colors)
	g, set := importWoodland(t, p, record, colors, data, pixel)
	bridge := tile.SheetGroup{ID: 1, Name: "Timber bridge", X: 0, Y: 8, Width: 12, Height: 6}
	g, err := g.WithGroups(set, []tile.SheetGroup{bridge})
	check(t, err)
	layers := tilemap.NewLayers()
	stamp := func(region image.Rectangle, at image.Point) {
		brush, next, err := tilemap.SheetStamp(g, set, region, tile.Identity, nil, false, false)
		check(t, err)
		g = next
		if !brush.Fits(at) {
			t.Fatalf("stamp %v outside Map at %v", region, at)
		}
		brush.Paint(layers, at, false, func() {})
	}
	bridgeArea := image.Rectangle{Max: bridge.Bounds().Size()}.Add(image.Pt(10, 10))
	for y := range 12 {
		for x := range 16 {
			point := image.Pt(2*x, 2*y)
			if point.In(bridgeArea) {
				continue
			}
			stamp(image.Rect(0, 0, 2, 2).Add(source(x, y)), point)
		}
	}
	stamp(bridge.Bounds(), bridgeArea.Min)
	verifyRoom(t, p, g, layers, "crossing", scene)
	// In a second project, narrow the banks and omit the four center columns.
	// Each code gives the row and column of a 2 × 2 block in the sheet.
	for i, row := range []string{
		"20 32 11 67 12 73",
		"04 40 41 44 45 04",
		"14 50 51 54 55 14",
		"24 60 61 64 65 24",
		"00 30 66 46 31 02",
	} {
		copy(blocks[(4+i)*16+5:], strings.Fields(row))
	}
	for _, y := range []int{4, 8} {
		for x := 5; x <= 10; x++ {
			stamp(image.Rect(0, 0, 2, 2).Add(source(x, y)), image.Pt(2*x, 2*y))
		}
	}
	stamp(image.Rect(8, 0, 10, 6), image.Pt(10, 10))
	stamp(image.Rect(0, 8, 4, 14), image.Pt(12, 10))
	stamp(image.Rect(8, 8, 12, 14), image.Pt(16, 10))
	stamp(image.Rect(8, 0, 10, 6), image.Pt(20, 10))
	short := freshRoom(t, filepath.Join(root, "short"), record.Palette.Name, colors)
	verifyRoom(t, short, g, layers, "short", scene)
}

func importWoodland(t *testing.T, p project.Project, record sheetRecord, colors [tile.Colors]byte, data []byte, pixel func(int, int) color.RGBA) (tile.Project, tile.SetID) {
	t.Helper()
	m, err := p.ReadConfig()
	check(t, err)
	recipe := artwork.Recipe{
		Name: record.Name, Native: true, Columns: record.Columns, Rows: record.Rows,
		Optimize: true, Palette: colors, Slot: record.Palette.Slot,
	}
	result, err := artwork.Convert(data, nil, recipe, nil)
	check(t, err)
	if result.ColorRMSE != 0 || len(result.Ambiguities) != 0 {
		t.Fatal("conversion changed the artwork")
	}
	plan, err := tileset.PlanImport(m, tileset.Converted(result), nil)
	check(t, err)
	if len(plan.Changes) != 0 || plan.Stored != 0 {
		t.Fatal("expected an allocated sheet with no map changes")
	}
	t.Logf("Sheet %+v, project %+v", result.Usage, plan.Budget)
	check(t, p.SaveConfig(plan.Manifest))
	p, err = project.Existing(p.Root)
	check(t, err)
	m, err = p.ReadConfig()
	check(t, err)
	g, pair, err := m.Graphics()
	check(t, err)
	saved, err := tileset.Inspect(g, pair, record.Name)
	check(t, err)
	preview, err := saved.Preview()
	check(t, err)
	for y := range 128 {
		for x := range 128 {
			if preview.RGBAAt(x, y) != pixel(x, y) {
				t.Fatalf("reopened sheet differs at %d,%d", x, y)
			}
		}
	}
	return g, plan.SetID
}

func freshRoom(t *testing.T, folder, palette string, colors [tile.Colors]byte) project.Project {
	t.Helper()
	p, err := project.Create(folder)
	check(t, err)
	m, err := p.ReadConfig()
	check(t, err)
	id, err := m.Palettes.Add(palette, colors)
	check(t, err)
	m.Palettes.Slots[0] = id
	g, _, err := m.Graphics()
	check(t, err)
	empty, err := tilemap.NewLayers().WithTileIDs(g)
	check(t, err)
	m.Tilemap = &empty.Visual
	m.Assets = append(m.Assets, rombuild.Asset{Name: "Room", Type: "tilemap", Path: "build/assets/room.bin"})
	check(t, os.WriteFile(filepath.Join(p.Root, "cmd/main.go"), []byte(displayRoom), 0644))
	check(t, p.SaveConfig(m))
	return p
}

func verifyRoom(t *testing.T, p project.Project, g tile.Project, layers tilemap.Layers, name string, want func(int, int) color.RGBA) {
	t.Helper()
	m, err := p.ReadConfig()
	check(t, err)
	check(t, m.SetGraphics(g))
	room, err := layers.WithTileIDs(g)
	check(t, err)
	m.Tilemap = &room.Visual
	check(t, p.SaveConfig(m))
	reopened, err := project.Existing(p.Root)
	check(t, err)
	cfg, err := reopened.ReadConfig()
	check(t, err)
	usage, err := cfg.BackgroundUsage()
	check(t, err)
	if usage.Slots > 222 {
		t.Fatalf("%s exceeds the reviewed pattern count: %+v", name, usage)
	}
	t.Logf("%s %+v", name, usage)
	rom := romtest.Build(t, reopened.Manifest)
	if !bytes.Equal(rom, romtest.Build(t, reopened.Manifest)) {
		t.Fatal("builds differ")
	}
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	check(t, err)
	for range 2 {
		if romtest.Advance(t, machine, 0, 100) {
			t.Fatal("unexpected audio")
		}
		romtest.CheckFrame(t, machine, func(x, y int) [3]byte {
			c := want(x, y)
			return [3]byte{c.R, c.G, c.B}
		})
		machine.Reset()
	}
	if root := os.Getenv("SMS_WOODLAND_OUTPUT"); root != "" {
		check(t, os.WriteFile(filepath.Join(root, name+".sms"), rom, 0644))
	}
}

const displayRoom = `package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
    sms.FillScreen(0)
    sms.WaitVBlank()
    sms.UploadPalette(Palette)
    count := sms.TileCount(Tiles)
    for i := uint16(0); i < count && i < 448; i++ {
        sms.UploadTile(i, Tiles, i)
    }
    sms.UploadTilemap(Room)
}
`
