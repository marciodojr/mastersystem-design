package redsuns_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"image"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func redSunsProject(t *testing.T, name string) (string, rombuild.Manifest) {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(name)); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, romtest.ManifestName)
	project, err := rombuild.ReadProject(manifest)
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "build", "game.sms")
	usage, err := rombuild.BuildWithUsage(manifest, output)
	if err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile(output)
	if err != nil {
		t.Fatal(err)
	}
	if len(image) != 32768 || !bytes.Equal(image, romtest.Build(t, manifest)) {
		t.Fatal("expected two identical fixed cartridges")
	}
	t.Logf("%s %x, %s, %d B static RAM, %d B stack", name, sha256.Sum256(image), usage.String(), usage.StaticRAMBytes, usage.StackBudgetBytes)
	return manifest, project
}

func startRedSuns(t *testing.T, manifest string) *emulator.Machine {
	t.Helper()
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), romtest.Build(t, manifest))
	if err != nil {
		t.Fatal(err)
	}
	romtest.Advance(t, machine, 0, 100)
	return machine
}

func TestRedSunsStarter(t *testing.T) {
	manifest, project := redSunsProject(t, "starter")
	machine := startRedSuns(t, manifest)
	pair, err := project.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	for ink := range 16 {
		romtest.CheckPixels(t, machine, 9, 8+ink, func(int) byte { return pair[0][ink] })
		romtest.CheckPixels(t, machine, 13+2*(ink/8), 12+ink%8, func(int) byte {
			if ink == 0 {
				return pair[0][0]
			}
			return pair[1][ink]
		})
	}
}

func TestRedSunsSpriteCheckpoint(t *testing.T) {
	root := "."
	read := func(path string) rombuild.Manifest {
		t.Helper()
		m, err := rombuild.ReadProject(filepath.Join(root, path))
		if err != nil {
			t.Fatal(err)
		}
		if err := m.ValidateWorkspace(); err != nil {
			t.Fatal(err)
		}
		return m
	}
	project := read("checkpoints/04-sprites-and-animations.json")
	lib := project.ActorLibrary
	if lib == nil || len(lib.Sprites) != 8 || len(lib.Animations) != 3 || len(lib.Entities) != 0 {
		t.Fatal("lesson 4 needs eight poses and three loops before placing entities")
	}
	project.ActorLibrary = nil
	if !reflect.DeepEqual(project, read("checkpoints/03-maps.json")) {
		t.Fatal("lesson 4 changed the maps or their source assets")
	}

	// The packaged game keeps the lesson’s Crew slots and boot offsets.
	complete := read("complete-game/smsengine.json")
	if complete.ActorLibrary == nil || len(complete.ActorLibrary.Sprites) < len(lib.Sprites) {
		t.Fatal("missing complete game reference poses")
	}
	for i, pose := range lib.Sprites {
		want := complete.ActorLibrary.Sprites[i]
		if pose.Name != want.Name || len(pose.Parts) != len(want.Parts) || pose.OriginX != 0 || pose.OriginY != 0 {
			t.Fatalf("pose %d: expected %s at the shared origin", i+1, want.Name)
		}
		for j, part := range pose.Parts {
			ref := want.Parts[j]
			if part.X != ref.X || part.Y != ref.Y || part.Tile != ref.Tile || part.Tile > 255 ||
				project.Tiles.Tiles[part.Tile] != complete.Tiles.Tiles[ref.Tile] {
				t.Fatalf("%s part %d: wrong offset or sprite pattern", pose.Name, j+1)
			}
		}
	}
	for i, want := range []struct {
		name, first, second string
		hold                uint32
		peak                int
	}{
		{"Walk", "Stride A", "Stride B", 8, 2},
		{"Patrol", "Alien A", "Alien B", 16, 1},
		{"Walk left", "Stride left A", "Stride left B", 8, 2},
	} {
		a := lib.Animations[i]
		if a.Name != want.name || !a.Loop || len(a.Frames) != 2 || a.Duration() != 2*want.hold {
			t.Fatalf("expected a two-frame %s loop of %d ticks", want.name, 2*want.hold)
		}
		for j, name := range []string{want.first, want.second} {
			frame := a.Frames[j]
			pose, ok := lib.Sprite(frame.Sprite)
			if !ok || pose.Name != name || uint32(frame.Ticks) != want.hold || a.Translation(pose, frame) != (image.Point{}) {
				t.Fatalf("%s frame %d: expected %s for %d ticks without drift", a.Name, j+1, name, want.hold)
			}
		}
		if u := lib.Usage(a, project.Tiles.Tiles); u.Peak != want.peak || u.Warnings != 0 {
			t.Fatalf("%s: unexpected SMS inspector usage %+v", a.Name, u)
		}
	}
}

func TestRedSunsCompleteGame(t *testing.T) {
	manifest, project := redSunsProject(t, "complete-game")
	graphics, pair, err := project.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	romtest.CheckSheetCoverage(t, graphics)
	world, ok := graphics.SheetFor(graphics.SetForSlot(49).ID)
	if !ok || graphics.SetForSlot(49).Name != "World" {
		t.Fatal("expected World after Ink samples, Crew and Flight")
	}
	pixels, err := graphics.SheetPixels(world.Set)
	if err != nil {
		t.Fatal(err)
	}
	// Compare the on-screen prompt with its named row in the editable sheet.
	check := func(t *testing.T, m *emulator.Machine, row int, name string) {
		t.Helper()
		for _, g := range world.Groups {
			if g.Name != name {
				continue
			}
			for column := range g.Width {
				pattern := pixels[g.Y*world.Columns+g.X+column]
				romtest.CheckPixels(t, m, row, 22+column, func(i int) byte { return pair[0][pattern[i]] })
			}
			return
		}
		t.Fatalf("missing prompt %q", name)
	}
	land := func(t *testing.T) *emulator.Machine {
		t.Helper()
		m := startRedSuns(t, manifest)
		romtest.Advance(t, m, input.Button1, 4)
		romtest.Advance(t, m, 0, 140)
		check(t, m, 1, "GET BOTH")
		return m
	}
	t.Run("transparent flight through the wormhole", func(t *testing.T) {
		flight := graphics.SetForSlot(37)
		pose, err := graphics.SheetPixels(flight.ID)
		if err != nil || flight.Name != "Flight" || len(pose) != 12 {
			t.Fatalf("expected the 3 × 4 Flight sheet at slot 37: %v", err)
		}
		if pose[0][0] != 0 || pose[8][63] != 0 || pose[10][0] != 0 || pose[10][3] == 0 {
			t.Fatal("expected clear edges around the rocket and a lit exhaust")
		}

		// Compare every position with the same sky after the ship has vanished.
		// Suit ink 0 must reveal even the nonuniform spiral behind the hull.
		m := startRedSuns(t, manifest)
		romtest.Advance(t, m, input.Button1, 4)
		romtest.Advance(t, m, 0, 4)
		var frames [][]byte
		for range 72 {
			frames = append(frames, m.CompletedFrame().Pixels)
			romtest.Advance(t, m, 0, 1)
		}
		sky := m.CompletedFrame()
		for step, frame := range frames {
			for y := range 32 {
				for x := range 24 {
					offset := ((96-step+y)*int(sky.Width) + 116 + x) * 3
					want := [3]byte(sky.Pixels[offset : offset+3])
					if ink := pose[y/8*3+x/8][y%8*8+x%8]; ink != 0 {
						v := pair[1][ink]
						want = [3]byte{(v & 3) * 85, (v >> 2 & 3) * 85, (v >> 4 & 3) * 85}
					}
					if got := [3]byte(frame[offset : offset+3]); got != want {
						t.Fatalf("flight step %d pixel (%d,%d) = %v, want %v", step, x, y, got, want)
					}
				}
			}
		}
	})
	t.Run("turn and keep facing", func(t *testing.T) {
		m := land(t)
		// Compare both directions against the right-facing artwork. The
		// mirror axis runs through the center of the eight-pixel boot cell.
		checkPose := func(x, y, stride int, left bool) {
			t.Helper()
			frame := m.CompletedFrame()
			for _, part := range project.ActorLibrary.Sprites[stride].Parts {
				for i, ink := range graphics.Tiles[part.Tile] {
					if ink == 0 {
						continue
					}
					dx := part.X + i%8
					if left {
						dx = 7 - dx
					}
					px, py := x+dx, y+part.Y+i/8
					offset := (py*int(frame.Width) + px) * 3
					value := pair[1][ink]
					want := [3]byte{(value & 3) * 85, (value >> 2 & 3) * 85, (value >> 4 & 3) * 85}
					if got := [3]byte(frame.Pixels[offset : offset+3]); got != want {
						t.Fatalf("stride %d left=%t pixel (%d,%d) = %v, want %v", stride, left, px, py, got, want)
					}
				}
			}
		}
		checkPose(32, 112, 0, false)
		romtest.Advance(t, m, input.ButtonLeft, 6)
		checkPose(28, 112, 1, true)
		romtest.Advance(t, m, input.ButtonLeft, 10)
		romtest.Advance(t, m, 0, 12)
		checkPose(16, 112, 0, true)
		romtest.Advance(t, m, input.ButtonDown, 6)
		checkPose(16, 116, 1, true)
		romtest.Advance(t, m, input.ButtonDown, 2)
		romtest.Advance(t, m, 0, 8)
		checkPose(16, 120, 0, true)
		romtest.Advance(t, m, input.ButtonRight, 6)
		checkPose(20, 120, 1, false)
		romtest.Advance(t, m, input.ButtonRight, 10)
		romtest.Advance(t, m, 0, 10)
		checkPose(32, 120, 0, false)
	})
	t.Run("return below ridge", func(t *testing.T) {
		m := land(t)
		romtest.Advance(t, m, 0, 8)
		romtest.Advance(t, m, input.ButtonRight, 32)
		romtest.Advance(t, m, input.ButtonUp, 40)
		if !romtest.Advance(t, m, input.ButtonRight, 16) {
			t.Fatal("missing ration sound")
		}
		check(t, m, 1, "GET AIR")
		romtest.Advance(t, m, input.ButtonRight, 120)
		romtest.Advance(t, m, input.ButtonDown, 80)
		check(t, m, 1, "TO HATCH")
		romtest.Advance(t, m, input.ButtonLeft, 168)
		romtest.Advance(t, m, input.ButtonUp, 40)
		romtest.Advance(t, m, 0, 4)
		check(t, m, 1, "1 LAUNCH")
		// Hold through launch. Shoal must start with both slots empty.
		if !romtest.Advance(t, m, input.Button1, 164) {
			t.Fatal("missing launch sound")
		}
		check(t, m, 1, "GET BOTH")
		romtest.Advance(t, m, input.ButtonRight, 24)
		romtest.Advance(t, m, input.ButtonUp, 104)
		romtest.Advance(t, m, 0, 8)
		check(t, m, 1, "GET FOOD") // Oxygen is across Shoal's west bridge.
	})
	t.Run("contact and retry", func(t *testing.T) {
		m := land(t)
		romtest.Advance(t, m, 0, 8)
		romtest.Advance(t, m, input.ButtonRight, 32)
		romtest.Advance(t, m, input.ButtonUp, 40)
		romtest.Advance(t, m, input.ButtonRight, 80)
		romtest.Advance(t, m, input.ButtonDown, 32)
		romtest.Advance(t, m, 0, 160)
		check(t, m, 1, "CAUGHT")
		check(t, m, 2, "1 RETRY")
		romtest.Advance(t, m, input.Button1, 4)
		romtest.Advance(t, m, 0, 50)
		check(t, m, 1, "GET BOTH")
		romtest.Advance(t, m, input.Button1, 2)
		romtest.Advance(t, m, 0, 60)
		check(t, m, 1, "GET BOTH")
		if !testing.Short() {
			romtest.Advance(t, m, 0, 1750)
			check(t, m, 1, "TOO LATE")
			check(t, m, 2, "1 RETRY")
		}
	})
	t.Run("move cylinder below hatch", func(t *testing.T) {
		for i, p := range project.Placements {
			if p.Column == 25 && p.Row == 9 {
				project.Placements[i].Column = 4
				project.Placements[i].Row = 15
			}
		}
		data, err := json.Marshal(project)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(manifest, data, 0644); err != nil {
			t.Fatal(err)
		}
		m := land(t)
		romtest.Advance(t, m, input.ButtonUp, 12) // The rocket blocks this step.
		romtest.Advance(t, m, input.ButtonDown, 8)
		romtest.Advance(t, m, 0, 4)
		check(t, m, 1, "GET FOOD")
	})
}
