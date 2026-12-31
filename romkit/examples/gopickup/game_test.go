package gopickup_test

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
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

var (
	restoreProject = flag.String("restore-project", "", "pickup restore sound project used to verify the PSG export")
	restoreEffect  = flag.String("restore-effect", "", "restore effect name when the saved project has multiple effects")
	restoreExport  = flag.String("restore-export", "", "pickup restore PSG export")
)

var exports = romtest.RegisterExportFlags()

func TestGoPickupDemoROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	pickupExample := "."
	romtest.StageExport(t, pickupExample, dir, "")
	graphics, effect := exports.StagePickup(t, ".", dir)
	restore := pickupRestore(t, dir)
	manifest := filepath.Join(dir, "project.json")
	image := romtest.Build(t, manifest)
	if *exports.TileExport == "" && *exports.SoundExport == "" && *restoreExport == "" &&
		!bytes.Equal(image, romtest.BuildCopy(t, pickupExample)) {
		t.Fatal("Go pickup builds produced different ROMs; check that the bundled assets match the editable projects")
	}
	checkGoPickupDemo(t, image, graphics, effect, restore)
}

func pickupRestore(t *testing.T, dir string) sound.Project {
	t.Helper()
	restore := romtest.PickupSound(t, ".", "Restore")
	if (*restoreProject == "") != (*restoreExport == "") {
		t.Fatal("supply the restore project and export paths together")
	}
	if *restoreProject != "" {
		restore = romtest.LoadEffect(t, *restoreProject, *restoreEffect)
	}
	export := *restoreExport
	if export == "" {
		var err error
		export, err = restore.Export(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
	}
	romtest.CopyFile(t, export, filepath.Join(dir, "restore.psg"))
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
			romtest.CheckPSGWindow(t, machine, frame, silent, [4]int{})
			frame++
		}
	}
	play := func(button input.Button, effect sound.Project) {
		t.Helper()
		machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(button)})
		frame = romtest.CheckPSGEffect(t, machine, effect, frame)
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
		romtest.CheckGem(t, machine, graphics, position.row, position.column)
	}

	advance(input.Button2, 3)
	romtest.CheckGem(t, machine, graphics, 23, 31)
	play(input.Button1, transform)
	romtest.CheckGem(t, machine, green, 23, 31)
	advance(0, 2)
	advance(input.Button1, 3)
	romtest.CheckGem(t, machine, green, 23, 31)
	advance(input.ButtonLeft, 2)
	romtest.CheckGem(t, machine, green, 23, 30)
	play(input.Button2, restore)
	romtest.CheckGem(t, machine, graphics, 23, 30)
	advance(0, 2)
	advance(input.Button2, 3)
	romtest.CheckGem(t, machine, graphics, 23, 30)
	play(input.Button1, transform)
	romtest.CheckGem(t, machine, green, 23, 30)
	t.Logf("verified four directions, screen bounds, both gem colors and both one-shot effects; ROM SHA-256 %x", sha256.Sum256(image))
}
