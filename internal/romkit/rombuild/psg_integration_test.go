package rombuild_test

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

var soundProject = flag.String("sound-project", "", "saved sound editor project for the native export check")
var soundEffect = flag.String("sound-effect", "", "effect name when the saved sound project has multiple effects")
var soundExport = flag.String("sound-export", "", "matching sound editor export for the native export check")

func TestPSGEffectROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	project := sound.Project{Version: 1, Steps: []sound.Step{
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
		copyExampleFile(t, path, dest)
	case *soundProject != "" && *soundExport != "":
		project = loadSoundEffect(t, *soundProject, *soundEffect)
		copyExampleFile(t, *soundExport, dest)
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

	for _, name := range []string{"main.go", "project.json"} {
		copyExampleFile(t, filepath.Join(mode4Example, "..", "psg", name), filepath.Join(dir, name))
	}
	image := buildTestROM(t, filepath.Join(dir, "project.json"))
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	checkPSGWindow(t, machine, -1, [4]int{15, 15, 15, 15}, [4]int{})
	frame := checkPSGEffect(t, machine, project, 0)
	checkPSGWindow(t, machine, frame, [4]int{15, 15, 15, 15}, [4]int{})
	checkPSGWindow(t, machine, frame+1, [4]int{15, 15, 15, 15}, [4]int{})
	t.Logf("verified %d frames of PSG playback and terminal silence; ROM SHA-256 %x", frame, sha256.Sum256(image))
}

func loadSoundEffect(t *testing.T, path, name string) sound.Project {
	t.Helper()
	library, err := sound.LoadLibrary(path)
	if err != nil {
		t.Fatal(err)
	}
	if name == "" && len(library.Effects) == 1 {
		return library.Effects[0].Project()
	}
	for _, effect := range library.Effects {
		if effect.Name == name {
			return effect.Project()
		}
	}
	t.Fatalf("select an effect from %s by name (got %q)", path, name)
	return sound.Project{}
}

func checkPSGEffect(t *testing.T, machine *emulator.Machine, project sound.Project, frame int) int {
	t.Helper()
	volumes := [4]int{15, 15, 15, 15}
	var periods [4]int
	for _, step := range project.Steps {
		for _, update := range step.Updates {
			volumes[update.Channel] = update.Attenuation
			periods[update.Channel] = update.Value
		}
		for range step.Frames {
			checkPSGWindow(t, machine, frame, volumes, periods)
			frame++
		}
	}
	return frame
}

func checkPSGWindow(t *testing.T, machine *emulator.Machine, frame int, levels [4]int, periods [4]int) {
	t.Helper()
	// The modeled VDP sets status bit 7 at line 193. Sample the middle of
	// each VBlank-to-VBlank interval, after the ROM writes its PSG registers.
	offset := 193*342*2 + frame*int(emulator.NTSCFrameTicks)
	start := max(0, offset+30_000)
	end := max(20_000, offset+130_000)
	for int(machine.Now()) < start {
		if _, err := machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	machine.DrainAudio()
	for int(machine.Now()) < end {
		if _, err := machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	batch := machine.DrainAudio()
	if len(batch.Samples) == 0 {
		t.Fatalf("empty audio window at frame %d", frame)
	}
	audible, channel := 0, -1
	for index, level := range levels {
		if level != 15 {
			audible++
			channel = index
		}
	}
	var peak, transitions, previous int
	for _, sample := range batch.Samples {
		value := int(sample)
		peak = max(peak, value, -value)
		if (value > 0 && previous < 0) || (value < 0 && previous > 0) {
			transitions++
		}
		previous = value
	}
	if audible == 0 && peak != 0 {
		t.Fatalf("frame %d should be silent, peak = %d", frame, peak)
	}
	if audible == 1 {
		amplitude := [...]int{8191, 6507, 5168, 4105, 3261, 2590, 2057, 1634, 1298, 1031, 819, 651, 517, 411, 326, 0}
		wantPeak := amplitude[levels[channel]] / 4
		if peak != wantPeak {
			t.Fatalf("frame %d peak = %d, want %d", frame, peak, wantPeak)
		}
	}
	if audible == 1 && channel < 3 && periods[channel] > 1 {
		wantTransitions := (end - start) / (48 * periods[channel])
		if transitions < wantTransitions-1 || transitions > wantTransitions+1 {
			t.Fatalf("frame %d got %d transitions, want about %d", frame, transitions, wantTransitions)
		}
	}
}
