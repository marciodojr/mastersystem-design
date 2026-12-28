package rombuild_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func redSunsProject(t *testing.T, name string) (string, rombuild.Manifest) {
	t.Helper()
	root := t.TempDir()
	if err := os.CopyFS(root, os.DirFS(filepath.Join(filepath.Dir(mode4Example), "redsuns", name))); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, workspaceFilename)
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
	if len(image) != 32768 || !bytes.Equal(image, buildTestROM(t, manifest)) {
		t.Fatal("expected two identical fixed cartridges")
	}
	t.Logf("%s %x, %s, %d B static RAM, %d B stack", name, sha256.Sum256(image), usage.String(), usage.StaticRAMBytes, usage.StackBudgetBytes)
	return manifest, project
}

func startRedSuns(t *testing.T, manifest string) *emulator.Machine {
	t.Helper()
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), buildTestROM(t, manifest))
	if err != nil {
		t.Fatal(err)
	}
	advanceRoom(t, machine, 0, 100)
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
		checkRoomPixels(t, machine, 9, 8+ink, func(int) byte { return pair[0][ink] })
		checkRoomPixels(t, machine, 13+2*(ink/8), 12+ink%8, func(int) byte {
			if ink == 0 {
				return pair[0][0]
			}
			return pair[1][ink]
		})
	}
}

func TestRedSunsCinder(t *testing.T) {
	manifest, project := redSunsProject(t, "cinder")
	graphics, pair, err := project.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	checkSheetCoverage(t, graphics)
	world, _ := graphics.SheetFor(graphics.SetForSlot(0).ID)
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
				checkRoomPixels(t, m, row, 22+column, func(i int) byte { return pair[0][pattern[i]] })
			}
			return
		}
		t.Fatalf("missing prompt %q", name)
	}
	t.Run("turn and keep facing", func(t *testing.T) {
		m := startRedSuns(t, manifest)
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
		advanceRoom(t, m, input.Button1, 1)
		advanceRoom(t, m, input.ButtonLeft, 6)
		checkPose(28, 112, 1, true)
		advanceRoom(t, m, input.ButtonLeft, 10)
		advanceRoom(t, m, 0, 12)
		checkPose(16, 112, 0, true)
		advanceRoom(t, m, input.ButtonDown, 6)
		checkPose(16, 116, 1, true)
		advanceRoom(t, m, input.ButtonDown, 2)
		advanceRoom(t, m, 0, 8)
		checkPose(16, 120, 0, true)
		advanceRoom(t, m, input.ButtonRight, 6)
		checkPose(20, 120, 1, false)
		advanceRoom(t, m, input.ButtonRight, 10)
		advanceRoom(t, m, 0, 10)
		checkPose(32, 120, 0, false)
	})
	t.Run("return below ridge", func(t *testing.T) {
		m := startRedSuns(t, manifest)
		check(t, m, 1, "1 START")
		advanceRoom(t, m, input.Button1, 1)
		advanceRoom(t, m, input.ButtonRight, 32)
		advanceRoom(t, m, input.ButtonUp, 40)
		advanceRoom(t, m, input.ButtonRight, 16)
		check(t, m, 1, "GET AIR")
		advanceRoom(t, m, input.ButtonRight, 120)
		advanceRoom(t, m, input.ButtonDown, 80)
		check(t, m, 1, "TO HATCH")
		advanceRoom(t, m, input.ButtonLeft, 168)
		advanceRoom(t, m, input.ButtonUp, 40)
		advanceRoom(t, m, 0, 4)
		check(t, m, 1, "1 LAUNCH")
		// Composite the editable Flight pose over Base for every moving
		// frame. Even between tile boundaries, the pad, coast and lava
		// must show through around the hull and on both sides of the flame.
		room, err := project.RoomLayers()
		if err != nil {
			t.Fatal(err)
		}
		flight := graphics.SetForSlot(196)
		pose, err := graphics.SheetPixels(flight.ID)
		if err != nil || flight.Name != "Flight" || len(pose) != 12 {
			t.Fatalf("expected the 3 × 4 Flight sheet at slot 196: %v", err)
		}
		if pose[0][0] != 0 || pose[8][63] != 0 || pose[10][0] != 0 || pose[10][3] == 0 {
			t.Fatal("expected clear edges around the rocket and a lit exhaust")
		}
		advanceRoom(t, m, input.Button1, 5)
		for step := 1; step <= 36; step++ {
			advanceRoom(t, m, input.Button1, 1)
			top := 88 - step - max(0, step-24)
			for row := 5; row <= 14; row++ {
				for col := 3; col <= 5; col++ {
					cell := room.Visual[row][col]
					checkRoomPixels(t, m, row, col, func(i int) byte {
						y := row*8 + i/8 - top
						if y >= 0 && y < 32 {
							ink := pose[y/8*3+col-3][y%8*8+i%8]
							if ink != 0 {
								return pair[1][ink]
							}
						}
						return pair[cell.Palette][graphics.Tiles[cell.Tile][i]]
					})
				}
			}
		}
		advanceRoom(t, m, input.Button1, 39)
		check(t, m, 1, "ESCAPED")
		check(t, m, 2, "1 AGAIN")
		advanceRoom(t, m, 0, 2)
		advanceRoom(t, m, input.Button1, 2)
		advanceRoom(t, m, 0, 10)
		check(t, m, 1, "GET BOTH")
	})
	t.Run("contact and retry", func(t *testing.T) {
		m := startRedSuns(t, manifest)
		advanceRoom(t, m, input.Button1, 1)
		advanceRoom(t, m, 0, 88)
		advanceRoom(t, m, input.ButtonRight, 32)
		advanceRoom(t, m, input.ButtonUp, 40)
		advanceRoom(t, m, input.ButtonRight, 115)
		check(t, m, 1, "CAUGHT")
		check(t, m, 2, "1 RETRY")
		advanceRoom(t, m, input.Button1, 2)
		advanceRoom(t, m, 0, 10)
		check(t, m, 1, "GET BOTH")
		advanceRoom(t, m, input.Button1, 2)
		advanceRoom(t, m, 0, 60)
		check(t, m, 1, "GET BOTH")
		if !testing.Short() {
			advanceRoom(t, m, 0, 1750)
			check(t, m, 1, "TOO LATE")
			check(t, m, 2, "1 RETRY")
		}
	})
	t.Run("move cylinder below hatch", func(t *testing.T) {
		for i, p := range project.Placements {
			if p.DefinitionID == "oxygen" {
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
		m := startRedSuns(t, manifest)
		advanceRoom(t, m, input.Button1, 1)
		advanceRoom(t, m, input.ButtonUp, 12) // The rocket blocks this step.
		advanceRoom(t, m, input.ButtonDown, 8)
		advanceRoom(t, m, 0, 4)
		check(t, m, 1, "GET FOOD")
	})
}
