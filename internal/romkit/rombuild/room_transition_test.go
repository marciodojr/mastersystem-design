package rombuild

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild/gocompile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// TestGrimoiresRoomTransition runs a small controller program with two
// rooms exported by the workspace using the same village patterns.
func TestGrimoiresRoomTransition(t *testing.T) {
	root := filepath.Join("..", "..", "..", "romkit", "examples", "grimoires")
	m, err := ReadProject(filepath.Join(root, "smsengine.json"))
	if err != nil {
		t.Fatal(err)
	}
	baseProject := m
	baseProject.Rooms = nil
	baseProject.Assets = slices.DeleteFunc(slices.Clone(m.Assets), func(a Asset) bool { return a.Room != "" && a.Room != m.RoomID })
	assets, err := baseProject.buildAssets(root)
	if err != nil {
		t.Fatal(err)
	}
	// Keep the linker input independent of room names. The playable
	// game now references both sets of exports and cannot link with one.
	sources := []string{filepath.Join(root, "..", "gofill", "cmd", "main.go")}
	_, base, err := gocompile.CompileWithUsage(sources, assets...)
	if err != nil {
		t.Fatal(err)
	}
	installTestWall(&m)
	assets, err = m.buildAssets(root)
	if err != nil {
		t.Fatal(err)
	}
	_, expanded, err := gocompile.CompileWithUsage(sources, assets...)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("second room adds %d asset bytes", expanded.AssetBytes-base.AssetBytes)
	if expanded.AssetBytes-base.AssetBytes != tilemap.Size+tilemap.EnvironmentSize/2+1+6 {
		t.Fatal("unexpected cost for visual grid, compact environment and palette marker plus spawn record")
	}
	// Use a separate small driver to test both crossings and collision. A
	// held direction advances once, so it cannot skip the arrival cell.
	path := filepath.Join("testdata", "transition", "main.go")
	code, err := gocompile.Compile([]string{path}, assets...)
	if err != nil {
		t.Fatal(err)
	}
	rom, err := cartridge(code)
	if err != nil {
		t.Fatal(err)
	}
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	run := roomController(t, machine)
	snapshot := func() []byte { return bytes.Clone(machine.CompletedFrame().Pixels) }
	press := func(key input.Button) []byte { run(key, 8); run(0, 4); return snapshot() }
	run(0, 60)
	village := snapshot()
	entry := press(input.ButtonRight)
	// Compare a cell far from the player so moving the sprite alone
	// cannot be mistaken for a successful room change.
	at := (16*8*int(machine.CompletedFrame().Width) + 28*8) * 3
	if bytes.Equal(entry[at:at+24], village[at:at+24]) {
		t.Fatal("east exit did not switch maps")
	}
	middle := press(input.ButtonRight)
	edge := press(input.ButtonRight)
	if bytes.Equal(entry, middle) || bytes.Equal(middle, edge) || !bytes.Equal(edge, press(input.ButtonRight)) {
		t.Fatal("expected two open steps and a solid tree")
	}
	if !bytes.Equal(press(input.ButtonLeft), middle) || !bytes.Equal(press(input.ButtonLeft), entry) || !bytes.Equal(press(input.ButtonLeft), village) {
		t.Fatal("return did not restore the village and player")
	}
	if !bytes.Equal(press(input.ButtonRight), entry) {
		t.Fatal("second crossing differed")
	}
}

func installTestWall(m *Manifest) {
	m.Cartridge = "" // Keep this synthetic two-room fixture on the fixed 32 KiB target.
	m.Assets = slices.DeleteFunc(slices.Clone(m.Assets), func(a Asset) bool { return a.Room != "" && a.Room != m.RoomID && a.Room != "forest" })
	woods := tilemap.NewLayers()
	for r, row := range woods.Visual {
		for c := range row {
			row[c].TileID = m.Tiles.Catalog.Slots[5+2*(r%2)+c%2].ID
			woods.Environment[r][c].Properties = tilemap.Solid
			if r == 16 && c < 3 {
				row[c].TileID = m.Tiles.Catalog.Slots[3].ID
				woods.Environment[r][c].Properties = 0
			}
		}
	}

	m.Rooms = []Room{{ID: "forest", Tilemap: woods.Visual, Environment: woods.Environment, Placements: []tilemap.Placement{{ID: "arrival", Type: tilemap.Spawn, Row: 16, Column: 0, DefinitionID: "traveler"}}}}
}

// Measure the playable game including the four stepping stones.
func TestGrimoiresDungeonBudget(t *testing.T) {
	root := filepath.Join("..", "..", "..", "romkit", "examples", "grimoires")
	m, err := ReadProject(filepath.Join(root, "smsengine.json"))
	if err != nil {
		t.Fatal(err)
	}
	sources, err := resolveSources(root, m.Sources)
	if err != nil {
		t.Fatal(err)
	}
	assets, err := m.buildAssets(root)
	if err != nil {
		t.Fatal(err)
	}
	_, _, game, err := gocompile.CompileBanked(sources, bankedKiB[m.Cartridge], assets...)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("game: %s, static RAM %d B, stack budget %d B", game, game.StaticRAMBytes, game.StackBudgetBytes)
	for _, a := range assets {
		if a.Name == "VillageTiles" {
			count := len(a.Data) / 32
			t.Logf("%d patterns, %d background slots left", count, tilemap.PatternLimit-count)
		}
	}
}

func roomController(t *testing.T, machine *emulator.Machine) func(input.Button, int) {
	return func(key input.Button, n int) {
		t.Helper()
		machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(key)})
		end := machine.FrameNumber() + uint64(n)
		for machine.FrameNumber() < end {
			if _, err := machine.Step(); err != nil {
				t.Fatal(err)
			}
		}
		machine.DrainAudio()
	}
}

func TestGrimoiresRuinsLayout(t *testing.T) {
	m, err := ReadProject(filepath.Join("..", "..", "..", "romkit", "examples", "grimoires", "smsengine.json"))
	if err != nil {
		t.Fatal(err)
	}
	forest, ruins := m.Rooms[0], m.Rooms[1]
	if len(ruins.Placements) != 1 || ruins.Placements[0].Type != tilemap.Spawn || ruins.Placements[0].Column != 0 || ruins.Placements[0].Row != 16 {
		t.Fatal("expected a landing at the west doorway")
	}
	check := func(r Room, x, y int, blocked bool) {
		t.Helper()
		if (r.Environment[y][x].Properties&tilemap.Solid != 0) != blocked {
			t.Fatalf("%s (%d,%d): want solid=%v", r.ID, x, y, blocked)
		}
		if !blocked && (r.Tilemap[y][x].Priority || r.Tilemap[y-1][x].Priority) {
			t.Fatalf("priority hides traveler at %s (%d,%d)", r.ID, x, y)
		}
	}
	graphics, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	sheet, ok := graphics.SheetFor(2)
	if !ok || sheet.Columns != 2 || sheet.Rows != 2 || len(sheet.Cells) != 4 {
		t.Fatal("missing broken pillar sheet")
	}
	for i, c := range sheet.Cells {
		x, y := 5+i%2, 10+i/2
		check(ruins, x, y, false)
		cell := ruins.Tilemap[y][x]
		if cell.TileID != c.TileID || cell.Palette != 1 || cell.Transform != c.Transform || ruins.Scenery[y][x] != nil || ruins.Environment[y][x].Properties != 0 {
			t.Fatalf("broken pillar at (%d,%d)", x, y)
		}
	}
	// The stepped stone surround narrows to three tiles at the crown.
	for y, halfWidth := range []int{1, 2, 2, 3, 3} {
		for x := 25; x <= 31; x++ {
			check(forest, x, 9+y, x >= 28-halfWidth && x <= 28+halfWidth)
		}
	}
	for x := 25; x <= 31; x++ {
		check(forest, x, 14, x != 28)
	}
	for y := 15; y <= 17; y++ {
		for x := 14; x <= 29; x++ {
			check(forest, x, y, false)
		}
		for x := 0; x < 14; x++ {
			check(ruins, x, y, x < 2 && y != 16)
		}
	}
	for _, y := range []int{14, 18} {
		check(ruins, 0, y, true)
	}
	for y := range ruins.Environment {
		for x := 14; x <= 17; x++ {
			check(ruins, x, y, true)
		}
	}
	for x := 18; x <= 24; x++ {
		check(ruins, x, 16, false)
	}
	for y := 10; y <= 16; y++ {
		check(ruins, 24, y, false)
	}
	check(ruins, 24, 9, true)
	check(ruins, 24, 8, true)
}
