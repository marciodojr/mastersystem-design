package main

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/examples/redsuns"
)

const soundCheckpoint = "../checkpoints/06-sounds.json"

// The ready-to-open project should always be what a reader gets from Lesson 6.
func TestCompleteGameMatchesCourse(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "play")
	if err := redsuns.Prepare(soundCheckpoint, dir, redsuns.Sounds); err != nil {
		t.Fatal(err)
	}
	read := func(root string) rombuild.Manifest {
		t.Helper()
		project, err := rombuild.ReadProject(filepath.Join(root, "smsengine.json"))
		if err != nil {
			t.Fatal(err)
		}
		return project
	}
	want := read(dir)
	if !reflect.DeepEqual(read("../complete-game"), want) {
		t.Fatal("refresh complete-game/smsengine.json from the Lesson 6 playable copy")
	}
	for _, name := range append(want.Sources, "cmd/manifest_assets.go") {
		expected, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		got, err := os.ReadFile(filepath.Join("../complete-game", name))
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, expected) {
			t.Fatalf("refresh complete-game/%s from the Lesson 6 playable copy", name)
		}
	}
}

func TestSoundBindings(t *testing.T) {
	if err := redsuns.BindSounds(&rombuild.Manifest{}); err == nil {
		t.Fatal("accepted missing Sound project")
	}
	m, err := rombuild.ReadProject(soundCheckpoint)
	if err != nil {
		t.Fatal(err)
	}
	slices.Reverse(m.Sound.Effects)
	if err := redsuns.BindSounds(&m); err != nil {
		t.Fatal(err)
	}
	if len(m.Effects) != 5 {
		t.Fatal("expected five one-shots")
	}
	for _, effect := range m.Sound.Effects {
		if m.Effects[effect.Name] != effect.Name || effect.Loop {
			t.Fatalf("incorrect binding for %q", effect.Name)
		}
	}
	m.Sound.Effects[0].Loop = true
	if err := redsuns.BindSounds(&m); err == nil {
		t.Fatal("accepted looping cue")
	}
	m.Sound.Effects = m.Sound.Effects[1:]
	if err := redsuns.BindSounds(&m); err == nil {
		t.Fatal("accepted missing cue")
	}
}

// Measure the cartridge output, including all the silence between events.
// An audio block can straddle the VBlank that starts or ends a cue.
func TestSoundFlight(t *testing.T) {
	rom, _ := buildCrew(t, soundCheckpoint, redsuns.Sounds)
	type span struct{ first, last int }
	var machine *emulator.Machine
	var heard []span
	hold := func(key input.Button, frames int) {
		t.Helper()
		machine.SetState(input.Port1, input.ControllerState{Buttons: input.Buttons(key)})
		for range frames {
			n := machine.FrameNumber()
			for machine.FrameNumber() == n {
				if _, err := machine.Step(); err != nil {
					t.Fatal(err)
				}
			}
			for _, sample := range machine.DrainAudio().Samples {
				if sample == 0 {
					continue
				}
				frame := int(n + 1)
				if len(heard) != 0 && heard[len(heard)-1].last == frame-1 {
					heard[len(heard)-1].last = frame
				} else {
					heard = append(heard, span{frame, frame})
				}
				break
			}
		}
	}
	land := func() {
		t.Helper()
		var err error
		machine, err = emulator.NewROMMachine(emulator.DefaultConfig(), rom)
		if err != nil {
			t.Fatal(err)
		}
		heard = nil
		hold(0, 100)
		hold(input.Button1, 4)
		hold(0, 140)
		hold(input.Button1, 4) // An early launch stays silent.
		hold(0, 4)
	}
	check := func(want ...span) {
		t.Helper()
		near := func(a, b int) bool { return a >= b-1 && a <= b+1 }
		if !slices.EqualFunc(heard, want, func(a, b span) bool {
			return near(a.first, b.first) && near(a.last, b.last)
		}) {
			t.Fatalf("frames with audio: got %v, want %v", heard, want)
		}
	}
	returnToHatch := func() {
		t.Helper()
		land()
		hold(input.ButtonRight, 32)
		hold(input.ButtonUp, 40)
		hold(input.ButtonRight, 136)
		hold(input.ButtonDown, 80)
		hold(input.ButtonLeft, 168)
		hold(input.ButtonUp, 40)
	}
	returnToHatch()
	hold(0, 1100) // Wait through several blinks at the hatch.
	hold(input.Button1, 120)
	hold(0, 140)
	check(span{326, 329}, span{331, 335}, // Ration
		span{462, 486},                     // Oxygen
		span{1707, 1717}, span{1723, 1733}, // Warning
		span{1859, 1899}) // Launch
	land()
	hold(input.ButtonRight, 32)
	hold(input.ButtonUp, 40)
	hold(input.ButtonRight, 80)
	hold(input.ButtonDown, 32)
	hold(0, 160)
	hold(input.Button1, 4)
	hold(0, 50)
	check(span{326, 329}, span{331, 335}, span{415, 429}) // Contact and retry

	if testing.Short() {
		return
	}
	// The last playable frame accepts launch. One frame later, the
	// timer wins even with both cargo slots full and Button 1 held.
	for _, delay := range []int{1255, 1256} {
		returnToHatch()
		hold(0, delay)
		hold(input.Button1, 24)
		hold(0, 165)
		want := []span{{326, 329}, {331, 335}, {462, 486}, {1707, 1717}, {1723, 1733}}
		if delay == 1255 {
			want = append(want, span{2014, 2054})
		}
		check(want...)
	}
}
