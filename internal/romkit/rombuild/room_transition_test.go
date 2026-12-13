package rombuild

import (
	"bytes"
	"os"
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
	if expanded.AssetBytes-base.AssetBytes != 2*tilemap.Size+1+6 {
		t.Fatal("unexpected cost for two grids and palette marker plus spawn record")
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
	m.Assets = slices.DeleteFunc(slices.Clone(m.Assets), func(a Asset) bool { return a.Room == "dungeon" })
	woods := tilemap.NewLayers()
	for r, row := range woods.Visual {
		for c := range row {
			row[c].Tile = 5 + 2*(r%2) + c%2
			woods.Environment[r][c].Properties = tilemap.Solid
			if r == 16 && c < 3 {
				row[c].Tile = 3
				woods.Environment[r][c].Properties = 0
			}
		}
	}

	m.Rooms = []Room{{ID: "forest", Tilemap: woods.Visual, Environment: woods.Environment, Placements: []tilemap.Placement{{ID: "arrival", Type: tilemap.Spawn, Row: 16, Column: 0, DefinitionID: "traveler"}}}}
}

// Compare the authored chamber against the same patterns without its maps.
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
	measure := func(m Manifest) (gocompile.Usage, []gocompile.Asset) {
		t.Helper()
		assets, err := m.buildAssets(root)
		if err != nil {
			t.Fatal(err)
		}
		_, usage, err := gocompile.CompileWithUsage(sources, assets...)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%d rooms: %s, static RAM %d B, stack budget %d B", 1+len(m.Rooms), usage, usage.StaticRAMBytes, usage.StackBudgetBytes)
		return usage, assets
	}
	if len(m.Rooms) != 2 || m.Rooms[1].ID != "dungeon" {
		t.Fatal("missing ruined chamber")
	}
	pair := m
	pair.Rooms = m.Rooms[:1]
	pair.Assets = slices.DeleteFunc(slices.Clone(m.Assets), func(a Asset) bool { return a.Room == "dungeon" })
	base, _ := measure(pair)
	expanded, assets := measure(m)
	if expanded.CodeBytes != base.CodeBytes || expanded.StaticRAMBytes != base.StaticRAMBytes || expanded.StackBudgetBytes != base.StackBudgetBytes || expanded.AssetBytes-base.AssetBytes != 2*tilemap.Size+1+16+6 {
		t.Fatal("expected two grids, alternate palette, marker and spawn table")
	}
	for _, a := range assets {
		if a.Name == "VillageTiles" {
			count := len(a.Data) / 32
			t.Logf("%d patterns, %d background slots left", count, tilemap.PatternLimit-count)
		}
	}
	// Keep the entire game linked, including the normal walk loop. Only the
	// temporary build enters the probe after loading the traveler.
	src, err := os.ReadFile(sources[0])
	if err != nil {
		t.Fatal(err)
	}
	hook := []byte("walk(sms.EntityPosition(Objects, entry))")
	if bytes.Count(src, hook) != 1 {
		t.Fatal("expected one traveler startup call")
	}
	temp := filepath.Join(t.TempDir(), "main.go")
	if err := os.WriteFile(temp, bytes.Replace(src, hook, append([]byte("probeDungeon()\n"), hook...), 1), 0600); err != nil {
		t.Fatal(err)
	}
	sources[0] = temp
	sources = append(sources, filepath.Join("testdata", "dungeon", "main.go"))
	code, usage, err := gocompile.CompileWithUsage(sources, assets...)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("playable probe: %s, static RAM %d B, stack budget %d B", usage, usage.StaticRAMBytes, usage.StackBudgetBytes)
	rom, err := cartridge(code)
	if err != nil {
		t.Fatal(err)
	}
	checkDungeon(t, rom)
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

func checkDungeon(t *testing.T, rom []byte) {
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	run := roomController(t, machine)
	frame := func() []byte { return bytes.Clone(machine.CompletedFrame().Pixels) }
	press := func(key input.Button, blank int) []byte {
		t.Helper()
		n := 0
		for range 12 {
			run(key, 1)
			p := machine.CompletedFrame().Pixels
			if bytes.Equal(p[3:], p[:len(p)-3]) {
				n++
			}
		}
		if n != blank {
			t.Fatalf("got %d blank frames, want %d", n, blank)
		}
		// Compare complete rooms at the same flame phase. A transfer
		// spends one extra VBlank staging the destination.
		run(0, 20+blank)
		return frame()
	}
	run(0, 70)
	forest := frame()
	closed := press(input.ButtonRight, 1)
	// All six flames must flicker while the torch holders stay fixed.
	for step := 1; step <= 4; step++ {
		run(0, 8)
		current := frame()
		for _, pos := range [][2]int{{4, 2}, {10, 2}, {21, 2}, {27, 2}, {22, 9}, {26, 9}} {
			changed := false
			for y := 0; y < 8; y++ {
				start := ((pos[1]*8+y)*256 + pos[0]*8) * 3
				if !bytes.Equal(current[start:start+24], closed[start:start+24]) {
					if y >= 6 {
						t.Fatalf("torch base changed at %v", pos)
					}
					changed = true
				}
			}
			if changed != (step != 4) {
				t.Fatalf("unexpected torch phase at %v after %d frames", pos, step*8)
			}
		}
	}
	if bytes.Equal(forest, closed) || !bytes.Equal(closed, press(input.ButtonRight, 0)) {
		t.Fatal("expected closed chamber floor")
	}
	opened := press(input.Button2, 0)
	if bytes.Equal(closed, opened) {
		t.Fatal("floor did not change")
	}
	for i, v := range closed {
		x, y := (i/3)%256, i/(3*256)
		if opened[i] != v && (x/8 != 14 || y/8 != 16) {
			t.Fatalf("unexpected pixel change at %d,%d", x, y)
		}
	}
	if bytes.Equal(opened, press(input.ButtonRight, 0)) || !bytes.Equal(opened, press(input.ButtonLeft, 0)) {
		t.Fatal("could not walk across changed floor and back")
	}
	if !bytes.Equal(forest, press(input.ButtonLeft, 1)) || !bytes.Equal(opened, press(input.ButtonRight, 1)) {
		t.Fatal("forest or opened chamber changed on revisit")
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
