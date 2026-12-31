package tidewatch_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/romkit/examples/tidewatch"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

// Play the same offline project as Welcome. Check the emulator PCM output
// so empty or permanently muted PSG writes cannot pass as a cue.
func TestTidewatchFreshCopyAudio(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "Lantern Pier")
	if err := tidewatch.Practice(dir, tidewatch.LessonCount); err != nil {
		t.Fatal(err)
	}
	rom := romtest.Build(t, filepath.Join(dir, romtest.ManifestName))
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	check := func(label string, key input.Button, frames int, audible bool) {
		t.Helper()
		if got := romtest.Advance(t, m, key, frames); got != audible {
			t.Errorf("%s at frame %d: audible = %t, want %t", label, m.FrameNumber(), got, audible)
		}
	}
	check("beacon", 0, 100, true)
	check("idle pier", 0, 30, false)
	tap := func(label string, key input.Button) {
		t.Helper()
		check(label, key, 10, true)
		romtest.Advance(t, m, 0, 14)
	}
	tap("bend", input.ButtonRight)
	tap("shop", input.Button1)
	tap("build", input.Button1)
	tap("send", input.Button1)
	check("waiting for the first target", 0, 120, false)
	check("tower firing", 0, 210, true)
	check("last enemies and result", 0, 320, true)
	check("idle result", 0, 40, false)
}

// A winning Bolt and an undefended pier should have distinct terminal cues.
// Compare against the editable effect data rather than a ROM address.
func TestTidewatchWaveCues(t *testing.T) {
	rom := romtest.BuildCopy(t, "starter")
	cues := map[string][]byte{}
	for _, effect := range romtest.ReadWorkspace(t, "starter").Sound.Effects {
		encoded, err := effect.Project().Encode()
		if err != nil {
			t.Fatal(err)
		}
		// Duration and command count precede each step's PSG writes.
		cues[effect.Name] = encoded[2 : 2+int(encoded[1])]
	}
	for _, tc := range []struct {
		keys               string
		shots, leaks, wins int
	}{
		{"RZZZ", 7, 0, 1}, // The eighth shot clears the wave.
		{"RRZ", 0, 2, 0},
	} {
		_, trace := tracePierSound(t, rom, tc.keys, nil)
		for name, want := range map[string]int{"Wave horn": 1, "Tower shot": tc.shots, "Heart lost": tc.leaks, "Wave clear": tc.wins} {
			cue, ok := cues[name]
			if !ok {
				t.Fatalf("missing sound effect %q", name)
			}
			got := 0
			for _, frame := range trace {
				if bytes.Equal(frame, cue) {
					got++
				}
			}
			if got != want {
				t.Errorf("%s: %s played %d times, want %d", tc.keys, name, got, want)
			}
		}
	}
}
