package rombuild_test

import (
	"crypto/sha256"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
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

	image := buildTestROM(t, filepath.Join(dir, "project.json"))
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}

	const left, right = 12, 19
	silent := [4]int{15, 15, 15, 15}
	button := input.ControllerState{Buttons: input.Buttons(input.Button1)}

	checkPSGWindow(t, machine, 2, silent, [4]int{})
	checkGem(t, machine, graphics, left)

	machine.SetState(input.Port1, button)
	firstSilent := checkPSGEffect(t, machine, effect, 3)
	checkGem(t, machine, graphics, right)
	for frame := firstSilent; frame < firstSilent+3; frame++ {
		checkPSGWindow(t, machine, frame, silent, [4]int{})
	}
	checkGem(t, machine, graphics, right)

	machine.SetState(input.Port1, input.ControllerState{})
	checkPSGWindow(t, machine, firstSilent+3, silent, [4]int{})
	checkGem(t, machine, graphics, right)
	machine.SetState(input.Port1, button)
	secondSilent := checkPSGEffect(t, machine, effect, firstSilent+4)
	checkGem(t, machine, graphics, left)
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

func checkGem(t *testing.T, machine *emulator.Machine, project tile.Project, column int) {
	t.Helper()
	const originY = 11 * tile.Side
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
