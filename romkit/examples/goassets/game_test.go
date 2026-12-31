package goassets_test

import (
	"crypto/sha256"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

var exports = romtest.RegisterExportFlags()

func TestGoROMAssets(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	dir := t.TempDir()
	romtest.StageExport(t, ".", dir, "")
	graphics, effect := exports.StagePickup(t, filepath.Join("..", "gopickup"), dir)
	image := romtest.Build(t, filepath.Join(dir, "project.json"))
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	silent := [4]int{15, 15, 15, 15}
	romtest.CheckPSGWindow(t, machine, 2, silent, [4]int{})
	romtest.CheckFrame(t, machine, func(_, _ int) [3]byte { return [3]byte{} })
	machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(input.Button1)})
	end := romtest.CheckPSGEffect(t, machine, effect, 3)
	romtest.CheckGem(t, machine, graphics, 11, 15)
	romtest.CheckPSGWindow(t, machine, end, silent, [4]int{})
	romtest.CheckPSGWindow(t, machine, end+1, silent, [4]int{})
	t.Logf("verified Go asset upload, Button 1, and %d frames of PSG playback; ROM SHA-256 %x", end-3, sha256.Sum256(image))
}
