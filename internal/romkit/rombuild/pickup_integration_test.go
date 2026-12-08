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
	restoreExport  = flag.String("restore-export", "", "pickup restore PSG export")
)

func TestPickupDemoROM(t *testing.T) {
	if !*verifyStarter {
		t.Skip("enable with -args -verify-starter")
	}
	dir := t.TempDir()
	psgExample := filepath.Join(mode4Example, "..", "psg")
	pickupExample := filepath.Join(mode4Example, "..", "pickup")
	copyExampleFile(t, filepath.Join(mode4Example, "startup.s"), filepath.Join(dir, "startup.s"))
	for _, name := range []string{"main.c", "project.json"} {
		copyExampleFile(t, filepath.Join(pickupExample, name), filepath.Join(dir, name))
	}
	for _, name := range []string{"player.c", "player.h"} {
		copyExampleFile(t, filepath.Join(psgExample, name), filepath.Join(dir, name))
	}
	graphics, effect := pickupAssets(t, dir, psgExample)
	checkPickupDemo(t, buildTestROM(t, filepath.Join(dir, "project.json")), graphics, effect)
}

func TestGoPickupDemoROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	pickupExample := filepath.Join(mode4Example, "..", "gopickup")
	for _, name := range []string{"main.go", "project.json"} {
		copyExampleFile(t, filepath.Join(pickupExample, name), filepath.Join(dir, name))
	}
	graphics, effect := pickupAssets(t, dir, filepath.Join(mode4Example, "..", "psg"))
	restore := pickupRestore(t, dir)
	manifest := filepath.Join(dir, "project.json")
	image := buildTestROM(t, manifest)
	comparison := manifest
	if *tileExport == "" && *soundExport == "" && *restoreExport == "" {
		comparison = filepath.Join(pickupExample, "project.json")
	}
	if !bytes.Equal(image, buildTestROM(t, comparison)) {
		t.Fatal("Go pickup builds produced different ROMs; check that the bundled assets match the editable projects")
	}
	checkGoPickupDemo(t, image, graphics, effect, restore)
}

func pickupRestore(t *testing.T, dir string) sound.Project {
	t.Helper()
	path := filepath.Join(mode4Example, "..", "psg", "pickup-restore.json")
	if (*restoreProject == "") != (*restoreExport == "") {
		t.Fatal("supply the restore project and export paths together")
	}
	if *restoreProject != "" {
		path = *restoreProject
	}
	restore, err := sound.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	export := *restoreExport
	if export == "" {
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

func checkPickupDemo(t *testing.T, image []byte, graphics tile.Project, effect sound.Project) {
	t.Helper()
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}

	const left, right = 12, 19
	silent := [4]int{15, 15, 15, 15}
	button := input.ControllerState{Buttons: input.Buttons(input.Button1)}

	checkPSGWindow(t, machine, 2, silent, [4]int{})
	checkGem(t, machine, graphics, 11, left)

	machine.SetState(input.Port1, button)
	firstSilent := checkPSGEffect(t, machine, effect, 3)
	checkGem(t, machine, graphics, 11, right)
	for frame := firstSilent; frame < firstSilent+3; frame++ {
		checkPSGWindow(t, machine, frame, silent, [4]int{})
	}
	checkGem(t, machine, graphics, 11, right)

	machine.SetState(input.Port1, input.ControllerState{})
	checkPSGWindow(t, machine, firstSilent+3, silent, [4]int{})
	checkGem(t, machine, graphics, 11, right)
	machine.SetState(input.Port1, button)
	secondSilent := checkPSGEffect(t, machine, effect, firstSilent+4)
	checkGem(t, machine, graphics, 11, left)
	checkPSGWindow(t, machine, secondSilent, silent, [4]int{})
	t.Logf("verified both gem positions, held-button silence and replay after release; ROM SHA-256 %x", sha256.Sum256(image))
}

func pickupAssets(t *testing.T, dir, psgExample string) (tile.Project, sound.Project) {
	t.Helper()
	tilesPath := filepath.Join(mode4Example, "pickup-gem.json")
	effectPath := filepath.Join(psgExample, "pickup-chime.json")
	if (*tileProject == "") != (*tileExport == "") || (*soundProject == "") != (*soundExport == "") {
		t.Fatal("supply each editor's project and export paths together")
	}
	if *tileProject != "" {
		tilesPath = *tileProject
	}
	if *soundProject != "" {
		effectPath = *soundProject
	}
	graphics, err := tile.Load(tilesPath)
	if err != nil {
		t.Fatal(err)
	}
	effect, err := sound.Load(effectPath)
	if err != nil {
		t.Fatal(err)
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
