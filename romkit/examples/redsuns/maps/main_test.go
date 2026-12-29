package main

import (
	"bytes"
	"crypto/sha256"
	"image"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/examples/redsuns"
)

func TestMapFlight(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "flight")
	source := filepath.Join("..", "checkpoints", "03-maps.json")
	if err := redsuns.Prepare(source, dir, redsuns.Terrain); err != nil {
		t.Fatal(err)
	}
	if err := redsuns.Prepare(source, dir, redsuns.Terrain); !os.IsExist(err) {
		t.Fatalf("existing project was not protected: %v", err)
	}
	manifest := filepath.Join(dir, "smsengine.json")
	decl, err := rombuild.GoAssetDeclarations(manifest)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(filepath.Join(dir, "cmd", "manifest_assets.go"))
	if err != nil || !bytes.Equal(decl, got) {
		t.Fatal("incorrect declarations in probe copy")
	}
	project, err := rombuild.ReadProject(manifest)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "game.sms")
	usage, err := rombuild.BuildWithUsage(manifest, path)
	if err != nil {
		t.Fatal(err)
	}
	rom, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Logf("%x, %s, %d B static RAM, %d B stack", sha256.Sum256(rom), usage.String(), usage.StaticRAMBytes, usage.StackBudgetBytes)
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	hold := func(b input.Button, frames int) {
		t.Helper()
		m.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(b)})
		until := m.FrameNumber() + uint64(frames)
		for m.FrameNumber() < until {
			if _, err := m.Step(); err != nil {
				t.Fatal(err)
			}
		}
		m.DrainAudio()
	}
	// The probe fills the entire cell with white. Check every turn on the
	// actual cartridge, including the first attempt to walk into the ship.
	check := func(at image.Point) {
		t.Helper()
		f := m.CompletedFrame()
		for y := range 8 {
			p := ((at.Y*8+y)*int(f.Width) + at.X*8) * 3
			if !bytes.Equal(f.Pixels[p:p+24], bytes.Repeat([]byte{255}, 24)) {
				t.Fatalf("frame %d: missing probe at %v", m.FrameNumber(), at)
			}
		}
	}
	hold(0, 100)
	for _, planet := range []struct {
		name             string
		env              [][]tilemap.EnvironmentCell
		solid            int
		hatch, food, air image.Point
		turns            []image.Point
	}{
		{"Cinder", project.Environment, 273, image.Pt(4, 14), image.Pt(8, 9), image.Pt(25, 9),
			[]image.Point{{8, 14}, {8, 9}, {25, 9}, {25, 19}, {4, 19}, {4, 14}}},
		{"Shoal", project.Rooms[0].Environment, 308, image.Pt(4, 20), image.Pt(27, 18), image.Pt(7, 7),
			[]image.Point{{7, 20}, {7, 7}, {24, 7}, {24, 18}, {27, 18}, {27, 20}, {4, 20}}},
		{"Shard", project.Rooms[1].Environment, 283, image.Pt(4, 14), image.Pt(27, 8), image.Pt(15, 18),
			[]image.Point{{4, 18}, {15, 18}, {15, 20}, {27, 20}, {27, 8}, {27, 10}, {15, 10}, {15, 8}, {8, 8}, {8, 14}, {4, 14}}},
	} {
		count := 0
		for _, row := range planet.env {
			for _, cell := range row {
				if cell.Properties&tilemap.Solid != 0 {
					count++
				}
			}
		}
		if count != planet.solid {
			t.Fatalf("%s: %d solid cells, want %d", planet.name, count, planet.solid)
		}
		checkConnected(t, planet.name, planet.env, planet.hatch)
		// Holding launch must not skip the landing. On departure, the
		// wormhole crosses behind the nose of the moving ship.
		hold(input.Button1, 56)
		if planet.name == "Cinder" {
			f := m.CompletedFrame()
			pixel := func(x, y int) [3]byte {
				p := (y*int(f.Width) + x) * 3
				return [3]byte(f.Pixels[p : p+3])
			}
			if pixel(132, 50) != [3]byte{85, 255, 255} || pixel(127, 50) != [3]byte{255, 255, 0} ||
				pixel(127, 56) != [3]byte{} {
				t.Fatal("expected a cyan spiral beside the gold nose and an opaque black window rim")
			}
		}
		hold(input.Button1, 145-56)
		hold(0, 6)
		at := planet.hatch
		check(at)
		hold(input.ButtonUp, 8)
		check(at)
		visited := map[image.Point]bool{}
		for _, turn := range planet.turns {
			for at != turn {
				var b input.Button
				switch {
				case turn.X > at.X:
					at.X++
					b = input.ButtonRight
				case turn.X < at.X:
					at.X--
					b = input.ButtonLeft
				case turn.Y > at.Y:
					at.Y++
					b = input.ButtonDown
				default:
					at.Y--
					b = input.ButtonUp
				}
				hold(b, 8)
				visited[at] = true
			}
			check(at)
		}
		if at != planet.hatch || !visited[planet.food] || !visited[planet.air] {
			t.Fatalf("%s route missed cargo or hatch", planet.name)
		}
		t.Log(planet.name, count, "solid, both supplies reachable and back at hatch")
	}
	hold(input.Button1, 8)
	hold(0, 250)
	f := m.CompletedFrame()
	// First yellow pixel in the H of HOME.
	p := (21*8*int(f.Width) + 12*8 + 1) * 3
	if !bytes.Equal(f.Pixels[p:p+3], []byte{255, 255, 85}) {
		t.Fatal("missing HOME after Shard")
	}
}

// An irregular coast can leave a pocket behind a cliff even when the
// supply route and the total number of solid cells both look right.
func checkConnected(t *testing.T, name string, env [][]tilemap.EnvironmentCell, hatch image.Point) {
	t.Helper()
	ground := make(map[image.Point]bool)
	for y, row := range env {
		if y < 4 { // Sky and instruments
			continue
		}
		for x, cell := range row {
			if cell.Properties&tilemap.Solid == 0 {
				ground[image.Pt(x, y)] = true
			}
		}
	}
	queue := []image.Point{hatch}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if !ground[p] {
			continue
		}
		delete(ground, p)
		for _, step := range [...]image.Point{{0, -1}, {0, 1}, {-1, 0}, {1, 0}} {
			queue = append(queue, p.Add(step))
		}
	}
	for p := range ground {
		t.Fatalf("%s: open cell %v is unreachable from %v", name, p, hatch)
	}
}
