package romtest

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
)

func LoadEffect(t *testing.T, path, name string) sound.Project {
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

func CheckPSGEffect(t *testing.T, machine *emulator.Machine, project sound.Project, frame int) int {
	t.Helper()
	volumes := [4]int{15, 15, 15, 15}
	var periods [4]int
	for _, step := range project.Steps {
		for _, update := range step.Updates {
			volumes[update.Channel] = update.Attenuation
			periods[update.Channel] = update.Value
		}
		for range step.Frames {
			CheckPSGWindow(t, machine, frame, volumes, periods)
			frame++
		}
	}
	return frame
}

func CheckPSGWindow(t *testing.T, machine *emulator.Machine, frame int, levels [4]int, periods [4]int) {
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
