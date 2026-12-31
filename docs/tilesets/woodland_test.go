package tilesets_test

import (
	"bytes"
	"encoding/json"
	"flag"
	"image"
	"image/color"
	"image/draw"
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

const (
	woodland = "woodland-crossing"
	pines    = "woodland-pines"
)

var redrawAll = flag.Bool("redraw-tilesets", false, "regenerate all sheets, previews and scenes")
var redrawWoodland = flag.Bool("redraw-woodland", false, "regenerate both Woodland sheets, previews and scenes")

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func read(t *testing.T, dir, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join(dir, name))
	check(t, err)
	return b
}

// The source uses one hex digit per ink. Whitespace divides the 16-pixel blocks.
func render(t *testing.T, dir, name string, w, h int, at func(x, y int) color.RGBA) []byte {
	t.Helper()
	if *redrawAll || *redrawWoodland && (dir == woodland || dir == pines) {
		img := image.NewRGBA(image.Rect(0, 0, w, h))
		for y := range h {
			for x := range w {
				img.SetRGBA(x, y, at(x, y))
			}
		}
		var out bytes.Buffer
		check(t, png.Encode(&out, img))
		check(t, os.WriteFile(filepath.Join(dir, name), out.Bytes(), 0644))
	}
	b := read(t, dir, name)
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
	ID, Name, Download, Preview, Scene, Interior, Companion string
	Columns, Rows, TileSize                                 int
	Palette                                                 struct {
		Name   string
		Slot   byte
		Colors []byte
	}
	Groups []struct {
		tile.SheetGroup
		Places, InteriorPlaces [][2]int
	}
	colors [tile.Colors]byte
	data   []byte
	pixel  func(int, int) color.RGBA
}

func loadSheet(t *testing.T, id, companion string, rows int) sheetRecord {
	t.Helper()
	var record sheetRecord
	check(t, json.Unmarshal(read(t, id, "tileset.json"), &record))
	if record.ID != id || record.Companion != companion || record.Download != id+".png" ||
		record.Columns != 16 || record.Rows != rows || record.TileSize != tile.Side || record.Palette.Slot != 0 {
		t.Fatal("unexpected metadata for", id)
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
	record.colors = colors
	w, h := record.Columns*tile.Side, rows*tile.Side
	inks := strings.Join(strings.Fields(string(read(t, id, "sheet.txt"))), "")
	if len(inks) != w*h {
		t.Fatalf("%s: expected %d × %d inks", id, w, h)
	}
	record.pixel = func(x, y int) color.RGBA {
		i := strings.IndexByte("0123456789abcdef", inks[w*y+x])
		if i < 0 {
			t.Fatalf("unknown ink at %d,%d", x, y)
		}
		v := colors[i]
		return color.RGBA{R: (v & 3) * 85, G: (v >> 2 & 3) * 85, B: (v >> 4 & 3) * 85, A: 255}
	}
	record.data = render(t, id, record.Download, w, h, record.pixel)
	render(t, id, record.Preview, 4*w, 4*h, func(x, y int) color.RGBA { return record.pixel(x/4, y/4) })
	return record
}

func TestWoodlandCrossing(t *testing.T) {
	record := loadSheet(t, woodland, pines, 16)
	if len(record.Groups) != 1 || len(record.Groups[0].Places) != 1 {
		t.Fatal("expected one bridge group and placement")
	}
	verifyPair(t, record, "crossing", "pines", 8, 222, 326)
}

func TestSeaside(t *testing.T) {
	verifyPair(t, loadSheet(t, "seaside-shore", "seaside-pier", 12), "shore", "pier", 12, 174, 351)
}

func TestDesert(t *testing.T) {
	verifyPair(t, loadSheet(t, "desert-canyon", "desert-oasis", 12), "canyon", "oasis", 12, 165, 321)
}

func TestSnowVillage(t *testing.T) {
	verifyPair(t, loadSheet(t, "snow-lane", "snow-cabins", 12), "lane", "cabins", 12, 158, 318)
}

func TestUnderground(t *testing.T) {
	verifyPair(t, loadSheet(t, "mine-rails", "mine-carts", 12), "rails", "carts", 12, 118, 220)
}

func TestSpaceStation(t *testing.T) {
	verifyPair(t, loadSheet(t, "station-airlock", "station-cargo", 12), "airlock", "cargo", 12, 124, 284)
}

func TestDeepOcean(t *testing.T) {
	verifyPair(t, loadSheet(t, "ocean-reef", "ocean-wreck", 12), "reef", "wreck", 12, 119, 267,
		terrainStamp("Reef shelf", 8, 10, 12, 14, 16, 18, 20, 22))
}

func TestLavaCaves(t *testing.T) {
	verifyPair(t, loadSheet(t, "lava-crossing", "lava-vents", 12), "flow", "vents", 12, 96, 155,
		terrainStamp("Left turn", 18, 2), terrainStamp("Upper bank", 18, 4),
		terrainStamp("Left bank", 20, 2), terrainStamp("Molten current", 20, 4),
		terrainStamp("Left bank", 22, 2), terrainStamp("Molten current", 22, 4))
}

func TestMetropolis(t *testing.T) {
	verifyPair(t, loadSheet(t, "metro-junction", "metro-express", 12), "junction", "express", 12, 123, 276,
		terrainStamp("Elevated track", 10, 26, 28, 30))
}

func TestMedievalVillage(t *testing.T) {
	verifyPair(t, loadSheet(t, "medieval-square", "medieval-mill", 12), "square", "mill", 16, 141, 342,
		terrainStamp("Millrace", 12, 24), objectStamp("Waterwheel", 6, 24))
}

func TestVikingVillage(t *testing.T) {
	verifyPair(t, loadSheet(t, "viking-fjord", "viking-longship", 12), "fjord", "longship", 16, 148, 353,
		terrainStamp("Fjord water", 18, 18, 22, 26, 30), terrainStamp("Ripple", 18, 20, 24, 28),
		terrainStamp("Fjord water", 20, 18, 22, 26, 30), terrainStamp("Ripple", 20, 20, 24, 28),
		objectStamp("Longship", 8, 18))
}

func TestGreekVillage(t *testing.T) {
	verifyPair(t, loadSheet(t, "greek-terraces", "greek-fountain", 12), "terraces", "fountain", 16, 108, 321,
		terrainStamp("Courtyard paving", 14, 16, 18), terrainStamp("Courtyard paving", 16, 16, 18),
		terrainStamp("Courtyard paving", 18, 16, 18), objectStamp("Marble fountain", 14, 10))
}

func TestOrientalVillage(t *testing.T) {
	verifyPair(t, loadSheet(t, "lantern-canal", "lantern-garden", 12), "canal", "garden", 16, 118, 324,
		terrainStamp("Garden wall", 0, 16, 18), terrainStamp("Paver", 8, 10, 12, 14, 16),
		objectStamp("Moon gate", 0, 8))
}

func TestHeaven(t *testing.T) {
	verifyPair(t, loadSheet(t, "heaven-ascent", "heaven-gates", 12), "ascent", "wings", 16, 91, 198,
		terrainStamp("Clear sky", 0, 10), terrainStamp("Clear sky", 2, 10),
		terrainStamp("Clear sky", 4, 10), terrainStamp("Clear sky", 6, 10),
		terrainStamp("Marble ledge", 8, 12), terrainStamp("Gold landing", 8, 14),
		terrainStamp("Clear sky", 10, 12), terrainStamp("Clear sky", 12, 12),
		terrainStamp("Marble steps", 10, 14), terrainStamp("Marble steps", 12, 14),
		objectStamp("Winged gates", 0, 12))
}

func TestHell(t *testing.T) {
	verifyPair(t, loadSheet(t, "furnace-descent", "furnace-gates", 12), "descent", "iron", 16, 132, 280,
		terrainStamp("Furnace wall", 14, 10), terrainStamp("Embers", 20, 10),
		terrainStamp("Cracked stone", 22, 10), terrainStamp("Threshold", 12, 14),
		terrainStamp("Ember marker", 12, 18), objectStamp("Iron gates", 14, 12))
}

func outputDir() string {
	if dir := os.Getenv("SMS_TILESET_OUTPUT"); dir != "" {
		return dir
	}
	return os.Getenv("SMS_WOODLAND_OUTPUT")
}

type mapEdit struct {
	interior bool
	objects  bool
	group    string
	row      int
	columns  []int
}

func terrainStamp(group string, row int, columns ...int) mapEdit {
	return mapEdit{group: group, row: row, columns: columns}
}

func objectStamp(group string, row int, columns ...int) mapEdit {
	return mapEdit{objects: true, group: group, row: row, columns: columns}
}

type layout struct {
	blocks []string
	source func(int, int) image.Point
	pixel  func(int, int) color.RGBA
}

func readLayout(t *testing.T, record sheetRecord, file string) layout {
	t.Helper()
	blocks := strings.Fields(string(read(t, record.ID, file)))
	if len(blocks) != 16*12 {
		t.Fatal("expected 16 × 12 blocks")
	}
	source := func(x, y int) image.Point {
		code := blocks[y*16+x]
		if len(code) != 2 || code[0] < '0' || int(code[0]-'0') >= record.Rows/2 || code[1] < '0' || int(code[1]-'0') >= record.Columns/2 {
			t.Fatal("bad block", code)
		}
		return image.Pt(int(code[1]-'0')*2, int(code[0]-'0')*2)
	}
	scene := func(x, y int) color.RGBA {
		at := source(x/16, y/16)
		return record.pixel(at.X*8+x%16, at.Y*8+y%16)
	}
	return layout{blocks, source, scene}
}

func (scene layout) paint(t *testing.T, record sheetRecord, g *tile.Project, set tile.SetID) tilemap.Layers {
	t.Helper()
	layers := tilemap.NewLayers()
	stamp := func(region image.Rectangle, at image.Point) {
		brush, next, err := tilemap.SheetStamp(*g, set, region, tile.Identity, nil, false, false)
		check(t, err)
		*g = next
		if !brush.Fits(at) {
			t.Fatalf("stamp %v outside Map at %v", region, at)
		}
		brush.Paint(layers, at, false, func() {})
	}
	// Stamp named features as units. The layout gives an independent pixel
	// reference for their bounds and positions, as well as the loose blocks.
	var occupied [12][16]bool
	for _, group := range record.Groups {
		for _, place := range group.Places {
			at := image.Pt(place[0], place[1])
			if at.X%2 != 0 || at.Y%2 != 0 || group.Width%2 != 0 || group.Height%2 != 0 {
				t.Fatalf("%s must align with the terrain blocks", group.Name)
			}
			stamp(group.Bounds(), at)
			for y := range group.Height / 2 {
				for x := range group.Width / 2 {
					occupied[at.Y/2+y][at.X/2+x] = true
				}
			}
		}
	}
	for y := range 12 {
		for x := range 16 {
			if !occupied[y][x] {
				stamp(image.Rect(0, 0, 2, 2).Add(scene.source(x, y)), image.Pt(2*x, 2*y))
			}
		}
	}
	return layers
}

func verifyPair(t *testing.T, record sheetRecord, baseName, pairName string, objectRows, baseSlots, pairSlots int, edits ...mapEdit) {
	t.Helper()
	scene := readLayout(t, record, "scene.txt")
	terrain := render(t, record.ID, record.Scene, 256, 192, scene.pixel)
	root := outputDir()
	if root == "" {
		root = t.TempDir()
	} else {
		if record.ID != woodland {
			root = filepath.Join(root, baseName)
		}
		// Empty destination for a separate CLI replay.
		freshRoom(t, filepath.Join(root, "blank"), record.Palette.Name, record.colors)
	}
	p := freshRoom(t, filepath.Join(root, record.ID), record.Palette.Name, record.colors)
	g, set := record.importInto(t, p)
	g, err := g.WithGroups(set, record.groups())
	check(t, err)
	layers := scene.paint(t, record, &g, set)
	verifyRoom(t, p, g, layers, baseName, baseSlots, scene.pixel)
	t.Run(record.Companion, func(t *testing.T) {
		objects := loadSheet(t, record.Companion, record.ID, objectRows)
		if objects.colors != record.colors {
			t.Fatal("mismatched companion palette")
		}
		room, objectSet := verifyObjects(t, root, p, terrain, objects, pairName, pairSlots)
		if record.Interior != "" {
			verifyBuilding(t, room, set, objectSet, record, objects, pairName, pairSlots, edits)
		} else if len(edits) > 0 {
			verifyEdits(t, room, set, objectSet, record, objects, pairName, pairSlots, edits)
		}
	})
	if record.ID != woodland {
		return
	}
	// In a second project, narrow the banks and omit the four center columns.
	// Each code gives the row and column of a 2 × 2 block in the sheet.
	for i, row := range []string{
		"20 32 11 67 12 73",
		"04 40 41 44 45 04",
		"14 50 51 54 55 14",
		"24 60 61 64 65 24",
		"00 30 66 46 31 02",
	} {
		copy(scene.blocks[(4+i)*16+5:], strings.Fields(row))
	}
	// Repaint the changed layout without the original bridge group.
	record.Groups = nil
	layers = scene.paint(t, record, &g, set)
	short := freshRoom(t, filepath.Join(root, "short"), record.Palette.Name, record.colors)
	verifyRoom(t, short, g, layers, "short", 222, scene.pixel)
}

func (record sheetRecord) groups() []tile.SheetGroup {
	var groups []tile.SheetGroup
	for _, group := range record.Groups {
		groups = append(groups, group.SheetGroup)
	}
	return groups
}

func verifyObjects(t *testing.T, root string, baseProject project.Project, terrain []byte, record sheetRecord, name string, slots int) (project.Project, tile.SetID) {
	alone := freshRoom(t, filepath.Join(root, "objects"), record.Palette.Name, record.colors)
	record.importInto(t, alone)

	// Start with a copy of the saved terrain so the original stays usable on its own.
	m, err := baseProject.ReadConfig()
	check(t, err)
	p := freshRoom(t, filepath.Join(root, record.ID), record.Palette.Name, record.colors)
	check(t, p.SaveConfig(m))
	g, set := record.importInto(t, p)
	m, err = p.ReadConfig()
	check(t, err)
	layers, err := tilemap.LoadLayers(*m.Tilemap, nil, nil, nil)
	check(t, err)
	check(t, layers.ResolveTileIDs(g))
	g, err = g.WithGroups(set, record.groups())
	check(t, err)

	want := paintObjects(t, &g, set, layers, terrain, record)
	verifyRoom(t, p, g, layers, name, slots, want.RGBAAt)
	return p, set
}

func paintObjects(t *testing.T, g *tile.Project, set tile.SetID, layers tilemap.Layers, terrain []byte, record sheetRecord) *image.RGBA {
	t.Helper()
	// Compare map stamps with direct pixel copies from the two native PNGs.
	base, err := png.Decode(bytes.NewReader(terrain))
	check(t, err)
	objects, err := png.Decode(bytes.NewReader(record.data))
	check(t, err)
	want := image.NewRGBA(base.Bounds())
	draw.Draw(want, want.Bounds(), base, image.Point{}, draw.Src)
	for _, group := range record.Groups {
		if len(group.Places) == 0 {
			continue
		}
		brush, next, err := tilemap.SheetStamp(*g, set, group.Bounds(), tile.Identity, nil, false, false)
		check(t, err)
		*g = next
		for _, place := range group.Places {
			at := image.Pt(place[0], place[1])
			if !brush.Fits(at) {
				t.Fatalf("%s outside Map at %v", group.Name, at)
			}
			brush.Paint(layers, at, false, func() {})
			dest := image.Rectangle{Min: at.Mul(8), Max: at.Add(group.Bounds().Size()).Mul(8)}
			draw.Draw(want, dest, objects, group.Bounds().Min.Mul(8), draw.Src)
		}
	}
	render(t, record.ID, record.Scene, 256, 192, want.RGBAAt)
	return want
}

// Edit a copy of the reopened map using its saved groups, without importing
// either PNG again. Use the original artwork only as a pixel reference.
func verifyEdits(t *testing.T, room project.Project, terrainSet, objectSet tile.SetID, terrain, objects sheetRecord, name string, slots int, edits []mapEdit) {
	t.Helper()
	reopened, err := project.Existing(room.Root)
	check(t, err)
	m, err := reopened.ReadConfig()
	check(t, err)
	g, _, err := m.Graphics()
	check(t, err)
	layers, err := tilemap.LoadLayers(*m.Tilemap, nil, nil, nil)
	check(t, err)
	check(t, layers.ResolveTileIDs(g))
	want := applyEdits(t, &g, layers, terrainSet, objectSet, terrain, objects, edits)
	suffix := "-extended"
	if slices.ContainsFunc(edits, func(e mapEdit) bool { return e.objects }) {
		suffix = "-moved"
	}
	p := freshRoom(t, room.Root+suffix, terrain.Palette.Name, terrain.colors)
	check(t, p.SaveConfig(m))
	verifyRoom(t, p, g, layers, name+suffix, slots, want.RGBAAt)
}

func applyEdits(t *testing.T, g *tile.Project, layers tilemap.Layers, terrainSet, objectSet tile.SetID, terrain, objects sheetRecord, edits []mapEdit) *image.RGBA {
	t.Helper()
	base, err := png.Decode(bytes.NewReader(read(t, objects.ID, objects.Scene)))
	check(t, err)
	ground, err := png.Decode(bytes.NewReader(terrain.data))
	check(t, err)
	props, err := png.Decode(bytes.NewReader(objects.data))
	check(t, err)
	want := image.NewRGBA(base.Bounds())
	draw.Draw(want, want.Bounds(), base, image.Point{}, draw.Src)

	for _, edit := range edits {
		set, source := terrainSet, ground
		if edit.objects {
			set, source = objectSet, props
		}
		sheet, ok := g.SheetFor(set)
		if !ok {
			t.Fatal("missing saved sheet", set)
		}
		i := slices.IndexFunc(sheet.Groups, func(group tile.SheetGroup) bool { return group.Name == edit.group })
		if i < 0 {
			t.Fatal("missing saved group", edit.group)
		}
		bounds := sheet.Groups[i].Bounds()
		brush, next, err := tilemap.SheetStamp(*g, set, bounds, tile.Identity, nil, false, false)
		check(t, err)
		*g = next
		for _, x := range edit.columns {
			at := image.Pt(x, edit.row)
			if !brush.Fits(at) {
				t.Fatalf("%s outside Map at %v", edit.group, at)
			}
			brush.Paint(layers, at, false, func() {})
			dest := image.Rectangle{Min: at.Mul(tile.Side), Max: at.Add(bounds.Size()).Mul(tile.Side)}
			draw.Draw(want, dest, source, bounds.Min.Mul(tile.Side), draw.Src)
		}
	}
	return want
}

func (record sheetRecord) importInto(t *testing.T, p project.Project) (tile.Project, tile.SetID) {
	t.Helper()
	m, err := p.ReadConfig()
	check(t, err)
	recipe := artwork.Recipe{
		Name: record.Name, Native: true, Columns: record.Columns, Rows: record.Rows,
		Optimize: true, Palette: record.colors, Slot: record.Palette.Slot,
	}
	result, err := artwork.Convert(record.data, nil, recipe, nil)
	check(t, err)
	if result.ColorRMSE != 0 || len(result.Ambiguities) != 0 {
		t.Fatal("conversion changed the artwork")
	}
	before, _, err := m.Graphics()
	check(t, err)
	plan, err := tileset.PlanImport(m, tileset.Converted(result), nil)
	check(t, err)
	// The editor may defer allocation for the second sheet until a group is placed.
	if len(plan.Changes) != 0 || (plan.Stored != 0 && !before.HasMovableTail()) {
		t.Fatal("unexpected map changes or deferred patterns on import")
	}
	t.Logf("%s %+v, stored %d, project %+v", record.Name, result.Usage, plan.Stored, plan.Budget)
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
	for y := range record.Rows * tile.Side {
		for x := range record.Columns * tile.Side {
			if preview.RGBAAt(x, y) != record.pixel(x, y) {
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

func verifyRoom(t *testing.T, p project.Project, g tile.Project, layers tilemap.Layers, name string, maxSlots int, want func(int, int) color.RGBA) {
	t.Helper()
	m, err := p.ReadConfig()
	check(t, err)
	check(t, m.SetGraphics(g))
	room, err := layers.WithTileIDs(g)
	check(t, err)
	m.Tilemap = &room.Visual
	check(t, p.SaveConfig(m))
	machine := buildRoom(t, p, g, name, maxSlots)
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
}

func buildRoom(t *testing.T, p project.Project, g tile.Project, name string, maxSlots int) *emulator.Machine {
	t.Helper()
	reopened, err := project.Existing(p.Root)
	check(t, err)
	cfg, err := reopened.ReadConfig()
	check(t, err)
	saved, _, err := cfg.Graphics()
	check(t, err)
	for _, sheet := range g.Catalog.Sheets {
		got, ok := saved.SheetFor(sheet.Set)
		if !ok || !slices.Equal(got.Groups, sheet.Groups) {
			t.Fatalf("%s: groups on sheet %d changed after reopening", name, sheet.Set)
		}
	}
	usage, err := cfg.BackgroundUsage()
	check(t, err)
	if usage.Slots > maxSlots {
		t.Fatalf("%s exceeds the reviewed pattern count: %+v", name, usage)
	}
	t.Logf("%s %+v", name, usage)
	rom := romtest.Build(t, reopened.Manifest)
	if !bytes.Equal(rom, romtest.Build(t, reopened.Manifest)) {
		t.Fatal("builds differ")
	}
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	check(t, err)
	if root := outputDir(); root != "" {
		check(t, os.WriteFile(filepath.Join(root, name+".sms"), rom, 0644))
	}
	return machine
}

const displaySetup = `package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

func main() {
    sms.FillScreen(0)
    sms.WaitVBlank()
    sms.UploadPalette(Palette)
    count := sms.TileCount(Tiles)
    for i := uint16(0); i < count && i < 448; i++ {
        sms.UploadTile(i, Tiles, i)
    }
`

const displayRoom = displaySetup + `    sms.UploadTilemap(Room)
}
`
