package tidewatch_test

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

// The macro starts with the pointer on the bend. Between waves we keep the
// same gun and Drum unless a shore change clears them. Dash waits 24 ticks.
var echoFleet = map[int]string{
	1:  "ZZLURZUZLZLZZ",             // Breach at the bend, Drum on the straight
	2:  "RRDRZZXZ",                  // Spring
	11: "ZLLZLLZLZLLUZUZRRRDRZZXZ",  // Flare, Double Time, Spring
	21: "ZLLZLLZLZLLURZUZRRRDRZZXZ", // Flare, Echo, Spring
	24: "RRLLZZXZZ",                 // Horn at launch
	27: "RRLLZZXZZ",
}

var fuseFleet = map[int]string{
	1:  "ZZLURZLZLZRDZZXZ",                   // Chisel, Drum, Lens
	2:  "RRDZRZRZZXZ",                        // move Lens and install Spring
	11: "ZLLZLURZUZLZLZRDRZZXZ",              // Grounding, Drum, Spring
	13: "LUZRRZ",                             // Cadence for the Mender
	21: "ZLLZLLZLZLLUZUZRRRLZZXZ----------Z", // Double Time, timed Fuse
	22: "RRDRZZXZ",
	24: "RRLLZZXZZ",
	25: "RRLZZXZ----------Z",
	27: "RRLLZZXZZ",
	29: "RRLZZXZ----------Z",
	30: "RRLZZXZ----------Z",
}

func TestTidewatchVoyage(t *testing.T) {
	src := "."
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS(filepath.Join(src, "starter"))); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(src, "checkpoints", "06-fleet.json"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(dir, romtest.ManifestName)
	if err = os.WriteFile(manifest, data, 0644); err != nil {
		t.Fatal(err)
	}
	rom := romtest.Build(t, manifest)
	for _, tc := range []struct {
		name     string
		loadout  map[int]string
		balances [3]byte
	}{
		{"Echo", echoFleet, [3]byte{80, 55, 50}},
		{"Fuse", fuseFleet, [3]byte{80, 54, 42}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			lit := voyage(t, rom, tc.loadout, tc.balances, false)
			dim := voyage(t, rom, tc.loadout, tc.balances, true)
			if !bytes.Equal(lit, dim) {
				t.Fatal("hiding effects changed health, targets, rewards or timing")
			}
		})
	}
}

// Use the same cartridge bus and ready VBlank as tracePier. Drive each
// purchase and wait for an actual result rather than assuming its duration.
func voyage(t *testing.T, rom []byte, loadout map[int]string, balances [3]byte, quiet bool) []byte {
	t.Helper()
	b := &romtest.TraceBus{Controls: bytes.Repeat([]byte{0xff}, 60000)}
	cpu := b.Machine(t, rom)
	read := cpu.Memory.Read
	// Declaration order in game.go, two bytes per scalar.
	const (
		coins     = 0xc000
		hearts    = 0xc002
		tower     = 0xc004
		fighting  = 0xc00e
		finished  = 0xc010
		life      = 0xc01c
		remaining = 0xc02a
		supply    = 0xc038
		stage     = 0xc042
		shore     = 0xc044
		round     = 0xc046
		reserve   = 0xc048
		boss      = 0xc04a
		lower     = 0xc04c
		rescued   = 0xc04e
	)
	var trace []byte
	var start, peak, last, peakWrite uint64
	var writes, peakWave int
	run := func(ticks int) {
		t.Helper()
		goal := len(b.Writes) + ticks
		for steps := 0; steps < 9000000; steps++ {
			frame, before := len(b.Writes), b.VideoWrites
			now := cpu.Step().TotalTStates
			if frame == len(b.Writes) {
				if before != b.VideoWrites {
					last = now - start
				}
				continue
			}
			// Ignore startup and full name-table transfers while blanked.
			if frame >= 50 && before < 32*24*2 {
				if now-start > peak {
					peak, peakWave = now-start, int(read(stage))
				}
				peakWrite = max(peakWrite, last)
				writes = max(writes, before)
				if now-start >= 59736 || last >= 15960 {
					t.Fatalf("wave %d update %d: %d T-states, last write %d", read(stage), frame, now-start, last)
				}
				if read(fighting) != 0 {
					trace = append(trace, read(coins), read(hearts), read(remaining))
					for i := range 5 {
						trace = append(trace, read(life+uint16(i*2)))
					}
				}
			}
			start, last = now, 0
			if len(b.Writes) >= goal {
				return
			}
		}
		t.Fatal("cartridge stalled on wave", read(stage))
	}
	buttons := map[rune]byte{'-': 255, 'D': 253, 'L': 251, 'R': 247, 'U': 254, 'Z': 239, 'X': 223}
	play := func(keys string) {
		t.Helper()
		for _, key := range keys {
			button, ok := buttons[key]
			if !ok {
				t.Fatalf("unknown key %q", key)
			}
			for i := range 8 {
				b.Controls[len(b.Writes)+i] = button
			}
			run(24)
		}
	}
	battle := func(keys string) {
		t.Helper()
		play(keys)
		for n := 0; n < 1600 && read(finished) == 0; n += 8 {
			run(8)
		}
		run(32)
		if read(finished) == 0 {
			t.Fatalf("no result on wave %d after %q", read(stage), keys)
		}
	}
	run(70)
	if quiet {
		play("D")
	}
	play("X")
	run(72)
	for n := 1; n <= 30; n++ {
		if n > 1 {
			play("R")
			run(72)
		}
		r := (n-1)%10 + 1
		if int(read(stage)) != n || int(read(shore)) != (n-1)/10+1 || int(read(round)) != r || (read(boss) != 0) != (r == 10) || (read(lower) != 0) != (n > 20 && n%2 == 0) {
			t.Fatalf("wrong route or boss before wave %d", n)
		}
		if (read(reserve) != 0) != (r >= 5 && r <= 9 || n == 30) {
			t.Fatalf("wrong escort on wave %d", n)
		}
		if r == 1 && (read(coins) != 11 || read(hearts) != 2 || read(tower) != 3 || read(supply) != 0) {
			t.Fatal("shore inherited purchases", n)
		}
		if r == 10 {
			// On the Fuse route, prove that a working Flare without jam
			// protection loses to the Eel. Otherwise sell the gun.
			balance := read(coins)
			if n == 30 && loadout[n] != "" {
				battle("RZ")
			} else {
				battle("ZZRZ")
			}
			if read(hearts) != 0 || read(rescued) != 0 {
				t.Fatalf("unexpected survival on wave %d", n)
			}
			play("Z")
			run(48)
			if read(coins) != balance || read(hearts) != 2 || read(tower) != 1 || read(finished) != 0 || int(read(stage)) != n {
				t.Fatal("retry did not restore the defense", n)
			}
		}
		keys := loadout[n]
		if keys == "" {
			keys = "RZ"
		}
		battle(keys)
		if read(hearts) != 2 || read(remaining) != 0 || read(reserve) != 0 || read(supply) != 0 || (read(rescued) != 0) != (n == 30) {
			t.Fatalf("wave %d: hearts %d, remaining %d, supply %d, rescue %d", n, read(hearts), read(remaining), read(supply), read(rescued))
		}
		if r == 10 && read(coins) != balances[n/10-1] {
			t.Fatalf("wave %d: %d coins", n, read(coins))
		}
	}
	if loadout[30] == "" {
		play("Z")
		run(72)
		if read(stage) != 1 || read(coins) != 11 || read(tower) != 3 || read(rescued) != 0 {
			t.Fatal("could not begin a new voyage")
		}
		play("D")
	} else {
		play("X")
	}
	run(72)
	if read(stage) != 0 || read(coins) != 6 {
		t.Fatal("could not return to practice")
	}
	t.Logf("quiet %t: peak %d T-states on wave %d, %d data writes, last at %d", quiet, peak, peakWave, writes, peakWrite)
	return trace
}
