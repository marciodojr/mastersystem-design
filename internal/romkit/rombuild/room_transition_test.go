package rombuild

import (
	"bytes"
	"path/filepath"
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
	assets, err := m.buildAssets(root)
	if err != nil {
		t.Fatal(err)
	}
	sources, err := resolveSources(root, m.Sources)
	if err != nil {
		t.Fatal(err)
	}
	_, base, err := gocompile.CompileWithUsage(sources, assets...)
	if err != nil {
		t.Fatal(err)
	}
	addForest(&m)
	assets, err = m.buildAssets(root)
	if err != nil {
		t.Fatal(err)
	}
	_, expanded, err := gocompile.CompileWithUsage(sources, assets...)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("full game free %d, with second room data %d, added %d", base.RemainingBytes(), expanded.RemainingBytes(), expanded.AssetBytes-base.AssetBytes)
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
	run := func(key input.Button, n int) {
		machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(key)})
		end := machine.FrameNumber() + uint64(n)
		for machine.FrameNumber() < end {
			if _, err := machine.Step(); err != nil {
				t.Fatal(err)
			}
		}
		machine.DrainAudio()
	}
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

func addForest(m *Manifest) {
	m.RoomID = "village"
	for i, a := range m.Assets {
		switch a.Type {
		case "tilemap", "environment", "entities":
			m.Assets[i].Room = m.RoomID
		}
	}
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
	m.Assets = append(m.Assets,
		Asset{Name: "Woods", Type: "tilemap", Room: "forest", Path: "build/assets/woods.bin"},
		Asset{Name: "Trees", Type: "environment", Room: "forest", Path: "build/assets/trees.bin"},
		Asset{Name: "ForestObjects", Type: "entities", Room: "forest", Path: "build/assets/forest-objects.bin"})
}
