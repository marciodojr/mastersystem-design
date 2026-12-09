package rombuild_test

import (
	"bytes"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

var (
	roomTileSnapshot  = flag.String("room-tile-snapshot", "", "use a desktop tile export for the library room")
	roomSoundSnapshot = flag.String("room-sound-snapshot", "", "use a desktop sound export for the library room")
)

var roomSoundFiles = []string{"ambience", "boss-battle", "boss-victory", "player-death", "map-complete", "power-up", "attack"}

func TestLibraryRoomROM(t *testing.T) {
	t.Setenv("PATH", t.TempDir())
	example := filepath.Join(mode4Example, "..", "golibraryroom")
	directory := t.TempDir()
	assets := filepath.Join(directory, "assets")
	if err := os.Mkdir(assets, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"main.go", "room.go", "audio.go", "project.json"} {
		copyExampleFile(t, filepath.Join(example, name), filepath.Join(directory, name))
	}
	graphics, err := tile.Load(filepath.Join(example, "room-tiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	tileSnapshot := *roomTileSnapshot
	if tileSnapshot == "" {
		tileSnapshot, err = graphics.Export(t.TempDir())
		if err != nil {
			t.Fatal(err)
		}
	}
	for _, name := range []string{"tiles.bin", "palette.bin"} {
		copyExampleFile(t, filepath.Join(tileSnapshot, name), filepath.Join(assets, name))
	}
	library, err := sound.LoadLibrary(filepath.Join(example, "room-audio.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(library.Effects) != len(roomSoundFiles) {
		t.Fatal("room audio project and manifest disagree")
	}
	for index, name := range roomSoundFiles {
		effect := library.Effects[index]
		var path string
		if *roomSoundSnapshot == "" {
			path, err = effect.Project().Export(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
		} else {
			path = filepath.Join(*roomSoundSnapshot, roomExportName(index, effect.Name))
		}
		copyExampleFile(t, path, filepath.Join(assets, name+".psg"))
	}
	packaged := buildTestROM(t, filepath.Join(example, "project.json"))
	fresh := buildTestROM(t, filepath.Join(directory, "project.json"))
	if len(fresh) != 0x8000 || !bytes.Equal(packaged, fresh) {
		t.Fatal("fresh exports must reproduce the fixed 32 KiB bundled ROM")
	}
	checkLibraryRoom(t, fresh, graphics, library)
}

func roomExportName(index int, name string) string {
	return fmt.Sprintf("%02d-%s.psg", index+1, name)
}

type roomProbe struct {
	machine *emulator.Machine
	frame   int
}

func (probe *roomProbe) advance(t *testing.T, buttons input.Button) []int16 {
	t.Helper()
	probe.machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(buttons)})
	// Sample after the VBlank game logic, including frames with two tile writes.
	start := emulator.Tick(193*342*2+75_000) + emulator.NTSCFrameTicks*emulator.Tick(probe.frame)
	end := start + 65_000
	for probe.machine.Now() < start {
		if _, err := probe.machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	probe.machine.DrainAudio()
	for probe.machine.Now() < end {
		if _, err := probe.machine.Step(); err != nil {
			t.Fatal(err)
		}
	}
	probe.frame++
	return probe.machine.DrainAudio().Samples
}

func (probe *roomProbe) walk(t *testing.T, direction input.Button, cells int) {
	t.Helper()
	for range cells {
		probe.advance(t, direction)
		for range 5 {
			probe.advance(t, 0)
		}
	}
}

func (probe *roomProbe) tile(t *testing.T, graphics tile.Project, row, column, number int) {
	t.Helper()
	frame := probe.machine.CompletedFrame()
	for index, pixel := range graphics.Tiles[number-1] {
		x, y := column*8+index%8, row*8+index/8
		color := graphics.Palette[pixel]
		want := []byte{(color & 3) * 85, (color >> 2 & 3) * 85, (color >> 4 & 3) * 85}
		offset := (y*int(frame.Width) + x) * 3
		if !bytes.Equal(frame.Pixels[offset:offset+3], want) {
			t.Fatalf("at frame %d tile (%d,%d) pixel (%d,%d) = %v, want pattern %d", probe.frame, row, column, x, y, frame.Pixels[offset:offset+3], number)
		}
	}
}

func (probe *roomProbe) play(t *testing.T, effect sound.Effect, firstPress, hold input.Button, skipFirst bool) {
	t.Helper()
	levels := [4]int{15, 15, 15, 15}
	first := true
	for _, step := range effect.Steps {
		for _, update := range step.Updates {
			levels[update.Channel] = update.Attenuation
		}
		for range step.Frames {
			if first && skipFirst {
				first = false
				continue
			}
			button := hold
			if first {
				button = firstPress
			}
			probe.checkMix(t, effect.Name, probe.advance(t, button), levels)
			first = false
		}
	}
}

func (probe *roomProbe) firstNote(t *testing.T, effect sound.Effect, samples []int16) {
	t.Helper()
	levels := [4]int{15, 15, 15, 15}
	for _, update := range effect.Steps[0].Updates {
		levels[update.Channel] = update.Attenuation
	}
	probe.checkMix(t, effect.Name, samples, levels)
}

func (probe *roomProbe) checkMix(t *testing.T, label string, samples []int16, levels [4]int) {
	t.Helper()
	amplitudes := [...]int{8191, 6507, 5168, 4105, 3261, 2590, 2057, 1634, 1298, 1031, 819, 651, 517, 411, 326, 0}
	allowed := make(map[int16]bool)
	for polarities := range 16 {
		var sum int
		for channel, level := range levels {
			amplitude := amplitudes[level]
			if polarities&(1<<channel) == 0 {
				sum += amplitude
			} else {
				sum -= amplitude
			}
		}
		allowed[int16(sum/4)] = true
	}
	if len(samples) == 0 {
		t.Fatalf("%s frame %d: no PCM samples", label, probe.frame)
	}
	for _, sample := range samples {
		if !allowed[sample] {
			t.Fatalf("%s frame %d: PCM sample %d doesn't match channel levels %v", label, probe.frame, sample, levels)
		}
	}
}

func checkLibraryRoom(t *testing.T, image []byte, graphics tile.Project, library sound.Library) {
	t.Helper()
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), image)
	if err != nil {
		t.Fatal(err)
	}
	probe := roomProbe{machine: machine}
	ambience, battle := library.Effects[0], library.Effects[1]
	victory, death, complete := library.Effects[2], library.Effects[3], library.Effects[4]
	power, attack := library.Effects[5], library.Effects[6]

	// Find the first beat after the room's initial VBlank-paced drawing.
	for {
		samples := probe.advance(t, 0)
		if slices.ContainsFunc(samples, func(sample int16) bool { return sample != 0 }) {
			probe.firstNote(t, ambience, samples)
			break
		}
		if probe.frame > 30 {
			t.Fatal("room never started ambience")
		}
	}
	probe.play(t, ambience, 0, 0, true)
	probe.firstNote(t, ambience, probe.advance(t, 0))
	probe.tile(t, graphics, 6, 6, 4)
	probe.tile(t, graphics, 6, 25, 5)
	probe.tile(t, graphics, 11, 8, 7)
	probe.tile(t, graphics, 11, 12, 6)
	probe.tile(t, graphics, 11, 24, 10)

	probe.walk(t, input.ButtonRight, 3)
	probe.tile(t, graphics, 11, 11, 7)
	probe.play(t, attack, input.Button1, input.Button1, false)
	probe.firstNote(t, ambience, probe.advance(t, input.Button1))
	probe.play(t, power, input.ButtonRight, 0, false)
	probe.firstNote(t, ambience, probe.advance(t, 0))
	probe.tile(t, graphics, 11, 12, 7)

	probe.walk(t, input.ButtonRight, 3)
	probe.walk(t, input.ButtonDown, 1)
	probe.play(t, death, input.ButtonDown, 0, false)
	probe.firstNote(t, ambience, probe.advance(t, 0))
	probe.tile(t, graphics, 11, 8, 7)
	probe.tile(t, graphics, 13, 15, 8)

	probe.walk(t, input.ButtonRight, 8)
	probe.play(t, battle, input.ButtonRight, 0, false)
	probe.firstNote(t, battle, probe.advance(t, 0))
	probe.walk(t, input.ButtonRight, 2)
	probe.play(t, victory, input.Button1, input.Button1, false)
	probe.firstNote(t, ambience, probe.advance(t, 0))
	probe.tile(t, graphics, 11, 20, 2)
	probe.tile(t, graphics, 11, 24, 11)

	probe.walk(t, input.ButtonRight, 4)
	probe.play(t, complete, input.ButtonRight, 0, false)
	for range 4 {
		probe.checkMix(t, "completed room", probe.advance(t, input.Button1), [4]int{15, 15, 15, 15})
	}
	probe.tile(t, graphics, 11, 24, 7)

	silence := [4]int{15, 15, 15, 15}
	probe.checkMix(t, "restart held", probe.advance(t, input.Button2), silence)
	probe.checkMix(t, "restart released", probe.advance(t, 0), silence)
	for range 18 {
		probe.advance(t, 0)
	}
	probe.tile(t, graphics, 11, 8, 7)
	probe.tile(t, graphics, 11, 12, 6)
	probe.tile(t, graphics, 11, 24, 10)
}

func TestLibraryRoomSourcesMatchCatalog(t *testing.T) {
	example := filepath.Join(mode4Example, "..", "golibraryroom")
	graphics, err := tile.Load(filepath.Join(example, "room-tiles.json"))
	if err != nil {
		t.Fatal(err)
	}
	source, err := tile.Load(filepath.Join(example, "..", "..", "library", "tiles", "f18c4141dfb68c571e5fb6f4ed84cc6fa5e13fb51ddeebd7ea610883062040fa", "project.json"))
	if err != nil {
		t.Fatal(err)
	}
	for index, pattern := range source.Tiles {
		if graphics.Tiles[index] != pattern {
			t.Fatalf("room changed the approved source tile %d", index)
		}
		for _, color := range pattern {
			if graphics.Palette[color] != source.Palette[color] {
				t.Fatalf("room changed the approved color at palette slot %d", color)
			}
		}
	}
	audio, err := sound.LoadLibrary(filepath.Join(example, "room-audio.json"))
	if err != nil {
		t.Fatal(err)
	}
	ids := []string{
		"09cca61ae1425cf59b9a99911bd39ea87ab10f76006513a56acec416b7467be0",
		"efad26d2a4ce72d2bc7cbb3c9acf3383dd69096958dcd72a84e6d2606958ac89",
		"7feccd8b203eb58d714029eb4e22120123f298b8fb835975b64dc3f92e8f6d24",
		"99b1fe672ddb1fd2570bd13dc1719985851cda2d785d939d9acc0543403e4d55",
		"bc3064a10a1150787997b939f0ab2b08752ec9546c8cf7140868ef63aa1fdff9",
		"68f6abd9eaca68d6675da40e280d681df540fc909b0ce503c85c7ad3d75798ca",
		"c42183abbf604eb8e9be9864ce4849d546af150cf7f03a42c7fe03dba77d890f",
	}
	for index, id := range ids {
		sourceAudio, err := sound.LoadLibrary(filepath.Join(example, "..", "..", "library", "sound", id, "project.json"))
		if err != nil {
			t.Fatal(err)
		}
		if len(sourceAudio.Effects) != 1 || !reflect.DeepEqual(audio.Effects[index], sourceAudio.Effects[0]) {
			t.Fatalf("room audio changed the approved %s project", roomSoundFiles[index])
		}
	}
}
