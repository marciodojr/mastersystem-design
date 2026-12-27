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
		advanceRoom(t, m, input.Button1, 80)
		check(t, m, 1, "ESCAPED")
		check(t, m, 2, "1 AGAIN")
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
