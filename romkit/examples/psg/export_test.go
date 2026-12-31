package psg_test

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

var soundProject = flag.String("sound-project", "", "saved sound editor project for the native export check")
var soundEffect = flag.String("sound-effect", "", "effect name when the saved sound project has multiple effects")
var soundExport = flag.String("sound-export", "", "matching sound editor export for the native export check")

func TestPSGEffectROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	project := sound.Project{Steps: []sound.Step{
		{Frames: 3},
		{Frames: 5, Updates: []sound.Update{{Channel: 0, Value: 254, Attenuation: 4}}},
		{Frames: 2},
		{Frames: 4, Updates: []sound.Update{{Channel: 0, Value: 127, Attenuation: 0}}},
		{Frames: 5, Updates: []sound.Update{{Channel: 0, Value: 127, Attenuation: 15}, {Channel: 3, Value: 4, Attenuation: 6}}},
	}}
	dir := t.TempDir()
	dest := filepath.Join(dir, "effect.psg")
	switch {
	case *soundProject == "" && *soundExport == "":
		path, err := project.Export(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
		romtest.CopyFile(t, path, dest)
	case *soundProject != "" && *soundExport != "":
		project = romtest.LoadEffect(t, *soundProject, *soundEffect)
		romtest.CopyFile(t, *soundExport, dest)
	default:
		t.Fatal("supply both -sound-project and -sound-export")
	}
	want, err := project.Encode()
	if err != nil {
		t.Fatal(err)
	}
	export, err := os.ReadFile(dest)
	if err != nil || !bytes.Equal(export, want) {
		t.Fatalf("effect export does not match the saved project: %v", err)
	}

	romtest.StageExport(t, ".", dir, "")
	image := romtest.Build(t, filepath.Join(dir, "project.json"))
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	romtest.CheckPSGWindow(t, machine, -1, [4]int{15, 15, 15, 15}, [4]int{})
	frame := romtest.CheckPSGEffect(t, machine, project, 0)
	romtest.CheckPSGWindow(t, machine, frame, [4]int{15, 15, 15, 15}, [4]int{})
	romtest.CheckPSGWindow(t, machine, frame+1, [4]int{15, 15, 15, 15}, [4]int{})
	t.Logf("verified %d frames of PSG playback and terminal silence; ROM SHA-256 %x", frame, sha256.Sum256(image))
}
