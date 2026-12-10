package rombuild_test

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

var (
	restoreProject = flag.String("restore-project", "", "pickup restore sound project used to verify the PSG export")
	restoreEffect  = flag.String("restore-effect", "", "restore effect name when the saved project has multiple effects")
	restoreExport  = flag.String("restore-export", "", "pickup restore PSG export")
)

func TestGoPickupDemoROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	pickupExample := filepath.Join(mode4Example, "..", "gopickup")
	stageExportTestProject(t, pickupExample, dir, "")
	graphics, effect := pickupAssets(t, dir)
	restore := pickupRestore(t, dir)
	manifest := filepath.Join(dir, "project.json")
	image := buildTestROM(t, manifest)
	if *tileExport == "" && *soundExport == "" && *restoreExport == "" &&
		!bytes.Equal(image, buildCopiedWorkspace(t, pickupExample)) {
		t.Fatal("Go pickup builds produced different ROMs; check that the bundled assets match the editable projects")
	}
	checkGoPickupDemo(t, image, graphics, effect, restore)
}

func pickupRestore(t *testing.T, dir string) sound.Project {
	t.Helper()
	restore := pickupSound(t, "Restore")
	if (*restoreProject == "") != (*restoreExport == "") {
		t.Fatal("supply the restore project and export paths together")
	}
	if *restoreProject != "" {
		restore = loadSoundEffect(t, *restoreProject, *restoreEffect)
	}
	export := *restoreExport
	if export == "" {
		var err error
		export, err = restore.Export(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
	}
	copyExampleFile(t, export, filepath.Join(dir, "restore.psg"))
	return restore
}

func checkGoPickupDemo(t *testing.T, image []byte, graphics tile.Project, transform, restore sound.Project) {
	t.Helper()
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	green := graphics
	green.Palette[4] = 0x04
	green.Palette[7] = 0x1d
	silent := [4]int{15, 15, 15, 15}
	frame := 2
	advance := func(buttons input.Button, frames int) {
		t.Helper()
		machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(buttons)})
		for range frames {
			checkPSGWindow(t, machine, frame, silent, [4]int{})
			frame++
		}
	}
	play := func(button input.Button, effect sound.Project) {
		t.Helper()
		machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(button)})
		frame = checkPSGEffect(t, machine, effect, frame)
		advance(button, 3)
	}

	for _, position := range []struct {
		input       input.Button
		frames      int
		row, column int
	}{
		{0, 1, 11, 12},
		{input.ButtonUp, 2, 10, 12},
		{0, 1, 10, 12},
		{input.ButtonRight, 2, 10, 13},
		{0, 1, 10, 13},
		{input.ButtonDown, 2, 11, 13},
		{0, 1, 11, 13},
		{input.ButtonLeft, 2, 11, 12},
		{0, 1, 11, 12},
		{input.ButtonUp | input.ButtonLeft, 80, 0, 0},
		{0, 1, 0, 0},
		{input.ButtonDown | input.ButtonRight, 200, 23, 31},
	} {
		advance(position.input, position.frames)
		checkGem(t, machine, graphics, position.row, position.column)
	}

	advance(input.Button2, 3)
	checkGem(t, machine, graphics, 23, 31)
	play(input.Button1, transform)
	checkGem(t, machine, green, 23, 31)
	advance(0, 2)
	advance(input.Button1, 3)
	checkGem(t, machine, green, 23, 31)
	advance(input.ButtonLeft, 2)
	checkGem(t, machine, green, 23, 30)
	play(input.Button2, restore)
	checkGem(t, machine, graphics, 23, 30)
	advance(0, 2)
	advance(input.Button2, 3)
	checkGem(t, machine, graphics, 23, 30)
	play(input.Button1, transform)
	checkGem(t, machine, green, 23, 30)
	t.Logf("verified four directions, screen bounds, both gem colors and both one-shot effects; ROM SHA-256 %x", sha256.Sum256(image))
}

func pickupAssets(t *testing.T, dir string) (tile.Project, sound.Project) {
	t.Helper()
	graphics := readExampleWorkspace(t, filepath.Join(filepath.Dir(mode4Example), "gopickup")).Tiles
	effect := pickupSound(t, "Pickup")
	var err error
	if (*tileProject == "") != (*tileExport == "") || (*soundProject == "") != (*soundExport == "") {
		t.Fatal("supply each editor's project and export paths together")
	}
	if *tileProject != "" {
		graphics, err = tile.Load(*tileProject)
		if err != nil {
			t.Fatal(err)
		}
	}
	if *soundProject != "" {
		effect = loadSoundEffect(t, *soundProject, *soundEffect)
	}
	tileDir := *tileExport
	if tileDir == "" {
		tileDir, err = graphics.Export(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
	}
	effectFile := *soundExport
	if effectFile == "" {
		effectFile, err = effect.Export(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"tiles.bin", "palette.bin"} {
		copyExampleFile(t, filepath.Join(tileDir, name), filepath.Join(dir, name))
	}
	copyExampleFile(t, effectFile, filepath.Join(dir, "effect.psg"))
	return graphics, effect
}

func pickupSound(t *testing.T, name string) sound.Project {
	t.Helper()
	workspace := readExampleWorkspace(t, filepath.Join(filepath.Dir(mode4Example), "gopickup"))
	for _, effect := range workspace.Sound.Effects {
		if effect.Name == name {
			return effect.Project()
		}
	}
	t.Fatalf("pickup workspace is missing effect %q", name)
	return sound.Project{}
}

func checkGem(t *testing.T, machine *emulator.Machine, project tile.Project, row, column int) {
	t.Helper()
	originY := row * tile.Side
	originX := column * tile.Side
	checkCompletedFrame(t, machine, func(x, y int) [3]byte {
		index := byte(0)
		if x >= originX && x < originX+tile.Side && y >= originY && y < originY+tile.Side {
			index = project.Tiles[0][(y-originY)*tile.Side+x-originX]
		}
		value := project.Palette[index]
		return [3]byte{(value & 3) * 85, (value >> 2 & 3) * 85, (value >> 4 & 3) * 85}
	})
}
