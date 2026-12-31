package gopickuproom_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestPickupRoomUsesAuthoredGameplay(t *testing.T) {
	root := t.TempDir()
	example := "."
	if err := os.CopyFS(root, os.DirFS(example)); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, romtest.ManifestName)
	project, err := rombuild.ReadProject(manifest)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := project.Palettes.Resolve()
	spritePalette := pair[1]
	if err != nil {
		t.Fatal(err)
	}

	image := romtest.Build(t, manifest)
	if again := romtest.Build(t, manifest); !bytes.Equal(image, again) {
		t.Fatal("independent builds produced different cartridges")
	}
	t.Logf("coin-tree cartridge SHA-256 %x", sha256.Sum256(image))
	newGame := func(image []byte) *emulator.Machine {
		t.Helper()
		machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
		if err != nil {
			t.Fatal(err)
		}
		if romtest.Advance(t, machine, 0, 50) {
			t.Fatal("startup played a pickup chime")
		}
		return machine
	}
	layers, err := project.RoomLayers()
	if err != nil {
		t.Fatal(err)
	}
	check := func(t *testing.T, machine *emulator.Machine, row, column, sprite int) {
		t.Helper()
		cell := layers.Visual[row][column]
		scenery := layers.Scenery[row][column]
		palettes := pair
		bg, bank, err := tilemap.Composite(cell, scenery, project.Tiles.Tiles, palettes)
		if err != nil {
			t.Fatal(err)
		}
		priority := cell.Priority || scenery != nil && scenery.Priority
		romtest.CheckPixels(t, machine, row, column, func(pixel int) byte {
			base := bg[pixel]
			if sprite != 0 && (!priority || base == 0) {
				if value := project.Tiles.Tiles[sprite][pixel]; value != 0 {
					return spritePalette[value]
				}
			}
			return palettes[bank][base]
		})
	}
	moveOne := func(t *testing.T, machine *emulator.Machine, direction input.Button) bool {
		t.Helper()
		romtest.Advance(t, machine, 0, 7)
		played := romtest.Advance(t, machine, direction, 2)
		return romtest.Advance(t, machine, 0, 2) || played
	}
	approach := func(t *testing.T, machine *emulator.Machine, row, column int) {
		t.Helper()
		check(t, machine, 11, 10, 3)
		travelRow := 11
		if row > travelRow {
			for ; travelRow < row; travelRow++ {
				moveOne(t, machine, input.ButtonDown)
			}
		}
		for col := 10; col > column; col-- {
			moveOne(t, machine, input.ButtonLeft)
		}
		for col := 10; col < column; col++ {
			moveOne(t, machine, input.ButtonRight)
		}
		for ; travelRow > row; travelRow-- {
			moveOne(t, machine, input.ButtonUp)
		}
		check(t, machine, row, column, 3)
		romtest.Advance(t, machine, 0, 45)
	}

	checkCounterDigit := func(t *testing.T, machine *emulator.Machine, column, digit int) {
		t.Helper()
		romtest.Advance(t, machine, 0, 2)
		romtest.CheckPixels(t, machine, 23, column, func(pixel int) byte {
			return pair[0][project.Tiles.Tiles[178+digit][pixel]]
		})
	}

	t.Run("clear the starter room after moving a pickup", func(t *testing.T) {
		original, err := os.ReadFile(manifest)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.WriteFile(manifest, original, 0o644); err != nil {
				t.Error(err)
			}
		})
		var edited rombuild.Manifest
		if err := json.Unmarshal(original, &edited); err != nil {
			t.Fatal(err)
		}
		for i, placement := range edited.Placements {
			if placement.ID == "animated-coin" {
				edited.Placements[i].Column = 14
			}
		}
		encoded, err := json.Marshal(edited)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifest, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
		cartridge := romtest.Build(t, manifest)
		machine := newGame(cartridge)
		step := func(direction input.Button, count int) bool {
			heard := false
			for range count {
				heard = moveOne(t, machine, direction) || heard
			}
			return heard
		}
		step(input.ButtonRight, 4)
		checkCounterDigit(t, machine, 3, 2)
		romtest.Advance(t, machine, 0, 40)
		if !step(input.ButtonUp, 1) {
			t.Fatal("the relocated pickup did not play its chime")
		}
		checkCounterDigit(t, machine, 30, 1)
		step(input.ButtonDown, 1)
		step(input.ButtonLeft, 8)
		step(input.ButtonUp, 3)
		checkCounterDigit(t, machine, 30, 2)
		step(input.ButtonDown, 3)
		step(input.ButtonRight, 16)
		step(input.ButtonUp, 3)
		checkCounterDigit(t, machine, 30, 3)
		step(input.ButtonDown, 11)
		checkCounterDigit(t, machine, 30, 4)
		check(t, machine, 23, 11, 0)
		romtest.Advance(t, machine, 0, 40)
		if !step(input.ButtonRight, 1) {
			t.Fatal("the final pickup did not play its chime")
		}
		checkCounterDigit(t, machine, 30, 5)
		clearSign := edited.ActorLibrary.Sprites[5]
		for i, part := range clearSign.Parts {
			romtest.CheckPixels(t, machine, 23, 11+i, func(pixel int) byte {
				return pair[0][project.Tiles.Tiles[part.Tile][pixel]]
			})
		}
		step(input.ButtonDown, 2)
		check(t, machine, 20, 23, 0)
		check(t, newGame(cartridge), 23, 11, 0)
	})

	t.Run("rebind pickup to a noise effect", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(example)); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, romtest.ManifestName)
		edited, err := rombuild.ReadProject(path)
		if err != nil {
			t.Fatal(err)
		}
		// Leave Pickup intact. Only the newly bound effect changes between builds.
		edited.Effects["Chime"] = "Burst"
		burst := sound.Effect{Name: "Burst", Steps: []sound.Step{
			{Frames: 8, Updates: []sound.Update{{Channel: 3, Value: 4}}},
		}}
		edited.Sound.Effects = append(edited.Sound.Effects, burst)
		for _, attenuation := range []int{4, 15} {
			burst.Steps[0].Updates[0].Attenuation = attenuation
			data, err := json.Marshal(edited)
			if err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0o644); err != nil {
				t.Fatal(err)
			}
			machine := newGame(romtest.Build(t, path))
			if got := moveOne(t, machine, input.ButtonRight); got != (attenuation < 15) {
				t.Fatalf("Burst attenuation %d, heard pickup = %v", attenuation, got)
			}
			romtest.Advance(t, machine, 0, 12)
			if romtest.Advance(t, machine, 0, 5) {
				t.Fatal("Burst continued past its end")
			}
		}
	})

	t.Run("shared gems score independently", func(t *testing.T) {
		machine := newGame(image)
		check(t, machine, 11, 11, 188)
		frame := machine.CompletedFrame()
		// The first gem's second part crosses into the neighboring cell.
		firstPart := project.Tiles.Tiles[189]
		for dy := 0; dy < 4; dy++ {
			for dx := 2; dx < 8; dx++ {
				value := firstPart[dy*8+dx]
				if value == 0 {
					continue
				}
				x, y := 11*8+6+dx, 11*8-4+dy
				index := (y*int(frame.Width) + x) * 3
				color := spritePalette[value]
				want := [3]byte{(color & 3) * 85, (color >> 2 & 3) * 85, (color >> 4 & 3) * 85}
				if got := [3]byte(frame.Pixels[index : index+3]); got != want {
					t.Fatalf("metasprite glint pixel (%d, %d) = %v, want %v", x, y, got, want)
				}
			}
		}
		check(t, machine, 8, 22, 1)
		if !moveOne(t, machine, input.ButtonRight) {
			t.Fatal("first gem did not play its chime")
		}
		checkCounterDigit(t, machine, 3, 1)
		checkCounterDigit(t, machine, 30, 0)
		check(t, machine, 11, 12, 188)
		romtest.Advance(t, machine, 0, 45)
		if !moveOne(t, machine, input.ButtonRight) {
			t.Fatal("second gem did not play its chime")
		}
		check(t, machine, 11, 11, 0)
		checkCounterDigit(t, machine, 3, 2)
	})

	t.Run("editing a shared definition updates both placements", func(t *testing.T) {
		original, err := os.ReadFile(manifest)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() {
			if err := os.WriteFile(manifest, original, 0o644); err != nil {
				t.Error(err)
			}
		})
		var variant rombuild.Manifest
		if err := json.Unmarshal(original, &variant); err != nil {
			t.Fatal(err)
		}
		variant.ActorLibrary.Sprites[2].Parts = variant.ActorLibrary.Sprites[1].Parts
		variant.ActorLibrary.Entities[1].Pickup.Value = 200
		encoded, err := json.Marshal(variant)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifest, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
		machine := newGame(romtest.Build(t, manifest))
		check(t, machine, 11, 11, 1)
		check(t, machine, 11, 12, 1)
		moveOne(t, machine, input.ButtonRight)
		checkCounterDigit(t, machine, 3, 2)
		check(t, machine, 11, 12, 1)
		romtest.Advance(t, machine, 0, 45)
		moveOne(t, machine, input.ButtonRight)
		checkCounterDigit(t, machine, 3, 4)
	})

	t.Run("animated coin loops and stays collected", func(t *testing.T) {
		machine := newGame(image)
		pixel := func() [3]byte {
			frame := machine.CompletedFrame()
			index := ((10*tile.Side+3)*int(frame.Width) + 13*tile.Side + 1) * 3
			return [3]byte(frame.Pixels[index : index+3])
		}
		previous := pixel()
		var transitions []uint64
		for range 40 {
			romtest.Advance(t, machine, 0, 1)
			next := pixel()
			if next != previous {
				transitions = append(transitions, machine.FrameNumber())
				previous = next
			}
		}
		if len(transitions) < 4 {
			t.Fatalf("expected repeated animation changes, saw frames %v", transitions)
		}
		for i := 1; i < len(transitions); i++ {
			if spacing := transitions[i] - transitions[i-1]; spacing < 7 || spacing > 9 {
				t.Fatalf("want eight-frame animation timing, saw frames %v", transitions)
			}
		}
		approach(t, machine, 11, 13)
		if !moveOne(t, machine, input.ButtonUp) {
			t.Fatal("animated coin did not play its chime")
		}
		checkCounterDigit(t, machine, 30, 1)
		moveOne(t, machine, input.ButtonDown)
		romtest.Advance(t, machine, 0, 32)
		check(t, machine, 10, 13, 0)
	})

	t.Run("moving an animated player preserves a finished one-shot", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.CopyFS(dir, os.DirFS(example)); err != nil {
			t.Fatal(err)
		}
		path := filepath.Join(dir, romtest.ManifestName)
		edited, err := rombuild.ReadProject(path)
		if err != nil {
			t.Fatal(err)
		}
		lib := edited.ActorLibrary
		lib.Entities[0].Sprite = ""
		lib.Entities[0].Animation = lib.Animations[0].ID
		lib.Animations[0].Loop = false
		// Keep the neighboring gem's sparkle out of the checked cell.
		for i, placement := range edited.Placements {
			if placement.ID == "animated-coin" {
				edited.Placements[i].Column = 14
			}
		}
		data, err := json.Marshal(edited)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o644); err != nil {
			t.Fatal(err)
		}
		machine := newGame(romtest.Build(t, path))
		check(t, machine, 11, 10, 190)
		moveOne(t, machine, input.ButtonUp)
		romtest.Advance(t, machine, 0, 24)
		check(t, machine, 11, 10, 0)
		check(t, machine, 10, 10, 190)
		check(t, machine, 10, 14, 190)
	})

	t.Run("A hidden collectible", func(t *testing.T) {
		machine := newGame(image)
		check(t, machine, 8, 6, 1)
		approach(t, machine, 9, 6)
		if !moveOne(t, machine, input.ButtonUp) {
			t.Fatal("hidden coin did not play its chime")
		}
		check(t, machine, 8, 6, 3)
		checkCounterDigit(t, machine, 30, 1)
		moveOne(t, machine, input.ButtonDown)
		check(t, machine, 8, 6, 0)
		romtest.Advance(t, machine, 0, 45)
		if moveOne(t, machine, input.ButtonUp) {
			t.Fatal("re-entering a collected cell played the chime again")
		}
	})
	t.Run("B visible collectible", func(t *testing.T) {
		machine := newGame(image)
		check(t, machine, 8, 22, 1)
		approach(t, machine, 9, 22)
		if !moveOne(t, machine, input.ButtonUp) {
			t.Fatal("visible coin did not play its chime")
		}
		romtest.Advance(t, machine, 0, 2)
		check(t, machine, 8, 22, 3)
		moveOne(t, machine, input.ButtonDown)
		check(t, machine, 8, 22, 0)
	})
	t.Run("C collision with either priority", func(t *testing.T) {
		checkBlocked := func(cartridge []byte) {
			machine := newGame(cartridge)
			approach(t, machine, 20, 6)
			if moveOne(t, machine, input.ButtonUp) {
				t.Fatal("blocked movement played a chime")
			}
			check(t, machine, 20, 6, 3)
			check(t, machine, 19, 6, 0)
		}
		checkBlocked(image)
		cell := project.Scenery[19][6]
		if cell == nil || !cell.Priority {
			t.Fatal("the solid trunk must start with scenery priority")
		}
		cell.Priority = false
		layers.Scenery[19][6].Priority = false
		defer func() { cell.Priority = true }()
		encoded, err := json.Marshal(project)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifest, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
		checkBlocked(romtest.Build(t, manifest))
		cell.Priority = true
		layers.Scenery[19][6].Priority = true
		terrain := &project.Environment[19][6]
		originalProperties := terrain.Properties
		terrain.Properties &^= tilemap.Solid
		defer func() { terrain.Properties = originalProperties }()
		encoded, err = json.Marshal(project)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifest, encoded, 0o644); err != nil {
			t.Fatal(err)
		}
		machine := newGame(romtest.Build(t, manifest))
		approach(t, machine, 20, 6)
		moveOne(t, machine, input.ButtonUp)
		check(t, machine, 19, 6, 3)
		check(t, machine, 20, 6, 0)
	})
	t.Run("D mixed-priority tree and color zero", func(t *testing.T) {
		machine := newGame(image)
		base := layers.Visual[19][22]
		scenery := layers.Scenery[19][22]
		background, _, err := tilemap.Composite(base, scenery, project.Tiles.Tiles,
			pair)
		if err != nil {
			t.Fatal(err)
		}
		var covered, exposed int
		for pixel, value := range project.Tiles.Tiles[1] {
			if value == 0 {
				continue
			}
			if background[pixel] == 0 {
				exposed++
			} else {
				covered++
			}
		}
		if scenery == nil || !scenery.Priority || covered == 0 || exposed == 0 {
			t.Fatal("the high-priority trunk must cover some coin pixels and reveal others")
		}
		check(t, machine, 19, 22, 1)
		check(t, machine, 19, 23, 1)
		approach(t, machine, 20, 22)
		if !moveOne(t, machine, input.ButtonUp) {
			t.Fatal("partially hidden coin did not play its chime")
		}
		check(t, machine, 19, 22, 3)
		romtest.Advance(t, machine, 0, 45)
		if !moveOne(t, machine, input.ButtonRight) {
			t.Fatal("normal-priority coin did not play its chime")
		}
		check(t, machine, 19, 23, 3)
		check(t, machine, 19, 22, 0)
		moveOne(t, machine, input.ButtonDown)
		check(t, machine, 19, 23, 0)
	})
}

func TestPickupRoomRejectsMissingMapID(t *testing.T) {
	m, err := rombuild.ReadProject(romtest.ManifestName)
	if err != nil {
		t.Fatal(err)
	}
	g, _, err := m.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	g.EnsureCatalog()
	m.Tiles.Catalog = g.Catalog
	(*m.Tilemap)[0][0] = tilemap.Cell{TileID: 9999}
	if _, err := m.RoomLayers(); err == nil || !strings.Contains(err.Error(), "9999") {
		t.Fatalf("missing map identity: %v", err)
	}
	room := tilemap.NewLayers()
	room.Visual[0][0] = (*m.Tilemap)[0][0]
	if _, err := room.WithTileIDs(g); err == nil || !strings.Contains(err.Error(), "9999") {
		t.Fatalf("saved unresolved ID as slot zero: %v", err)
	}
}
