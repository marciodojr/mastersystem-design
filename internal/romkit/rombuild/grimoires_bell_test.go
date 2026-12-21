package rombuild_test

import (
	"bytes"
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

// Answer before meeting the bellringer or the lady. Lose a life between
// strikes, then try to repeat the reply and finish the keeper's story.
func TestGrimoiresBell(t *testing.T) {
	path := filepath.Join(filepath.Dir(mode4Example), "grimoires", workspaceFilename)
	project, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	colors, err := project.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	rom := buildTestROM(t, path)
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	const (
		right = input.ButtonRight
		left  = input.ButtonLeft
		up    = input.ButtonUp
		down  = input.ButtonDown
		z     = input.Button1
		x     = input.Button2
	)
	var buttons []byte
	press := func(button input.Button, frames, release int) {
		advanceRoom(t, m, button, frames)
		advanceRoom(t, m, 0, release)
		// Port DC is active low. Replay these same inputs against the PSG.
		buttons = append(buttons, bytes.Repeat([]byte{^byte(button)}, frames)...)
		buttons = append(buttons, bytes.Repeat([]byte{0xff}, release)...)
	}
	walk := func(dir input.Button, tiles int) { press(dir, 8*tiles, 6) }
	tap := func(key input.Button) { press(key, 8, 28) }
	tile := func(row, col, slot int) {
		t.Helper()
		checkRoomPixels(t, m, row, col, func(i int) byte { return colors[0][project.Tiles.Tiles[slot][i]] })
	}
	say := func(line string) {
		t.Helper()
		tap(z)
		for i, ch := range line {
			slot := 97
			if ch != ' ' {
				slot += int(ch-'A') + 1
			}
			tile(21, 2+(28-len(line))/2+i, slot)
		}
	}
	// Both stars are drawn over plain grass.
	stars := func(count int) {
		t.Helper()
		for i := range 2 {
			checkRoomPixels(t, m, 9, 21+i, func(p int) byte {
				if ink := project.Tiles.Tiles[129][p]; i < count && ink != 0 {
					return colors[1][ink]
				}
				return colors[0][project.Tiles.Tiles[0][p]]
			})
		}
	}
	press(0, 100, 0)
	stars(0)
	toGrimoiresArch(press)
	press(up, 24, 28)
	walk(right, 13)
	tap(x)
	walk(right, 11)
	walk(up, 7)
	tap(z)
	tap(z)
	walk(right, 1)
	walk(up, 1)
	press(z, 38, 6)
	tap(z)
	tap(z)
	walk(left, 1)
	walk(down, 6)
	walk(left, 24)
	press(left, 24, 28)
	walk(down, 2)
	walk(left, 28)
	toBell := func() {
		press(left, 24, 28)
		walk(left, 9)
		walk(up, 3)
	}
	toBell()
	tap(x) // Light under the bell.
	press(z, 24, 6)
	stars(0)
	first := len(buttons)
	press(x, 112, 20)
	stars(1)
	walk(down, 3)
	walk(right, 9)
	press(right, 24, 28)
	walk(right, 6)
	press(down, 16, 310) // Wait on the thorns until respawn.
	toBell()
	stars(1)
	tile(1, 3, 183) // One life spent.
	tile(0, 5, 120) // W of WIND.
	walk(left, 1)   // Both halves of the bell work.
	second := len(buttons)
	press(x, 8, 88)
	stars(2)
	tile(11, 24, 0)
	tile(12, 24, 2)
	// The same clothes and face now stand at the roadside.
	for i, base := range []int{3, 4} {
		checkRoomPixels(t, m, 14+i, 24, func(p int) byte {
			if ink := project.Tiles.Tiles[319+i][p]; ink != 0 {
				return colors[0][ink]
			}
			return colors[0][project.Tiles.Tiles[base][p]]
		})
	}
	third := len(buttons)
	tap(x)
	stars(2)
	checkBellAudio(t, rom, buttons, first, second, third)
	walk(down, 3)
	walk(right, 3)
	walk(up, 1)
	say("I CUT THE ROPE")
	say("THE KEEPER ASKED ME TO")
	tap(z)
	say("NOW THEY KNOW YOU ARE SAFE")
	tap(z)
	walk(right, 3)
	press(z, 24, 6)
	tap(x)
	tap(z)
	walk(left, 4)
	walk(up, 5)
	walk(left, 7)
	walk(up, 1)
	say("I CARRIED YOU OUT OF VELIS")
	say("I ERASED VELIS TO HIDE YOU")
	tap(z)
	stars(2)
	m.Reset()
	advanceRoom(t, m, 0, 100)
	stars(0)
	walk(up, 4)
	walk(right, 9)
	walk(up, 3)
	say("ONE RING CAME FROM THE RUINS")
}

// Compare the two bell envelopes against the same journey with the casts
// released. The village melody must stay in time throughout both tolls.
func checkBellAudio(t *testing.T, rom, buttons []byte, first, second, third int) {
	t.Helper()
	trace := func(keys []byte) [][]byte {
		b := &trackBus{controls: keys}
		cpu := b.machine(t, rom)
		for range len(keys) * 5000 {
			cpu.Step()
			if len(b.writes) == len(keys) {
				return b.writes
			}
		}
		t.Fatal("bell replay timed out")
		return nil
	}
	silent := bytes.Clone(buttons)
	for i := first; i < len(buttons); i++ {
		silent[i] |= byte(input.Button2)
	}
	playing, quiet := trace(buttons), trace(silent)
	for i := first; i < len(buttons)-1; i++ {
		writes, score := playing[i], quiet[i]
		if len(writes) < 9 || len(score) < 9 || !bytes.Equal(writes[:3], score[:3]) {
			t.Fatalf("melody changed at %d: got %x, want %x", i, writes, score)
		}
		if i == first || i == second {
			if !bytes.HasPrefix(writes[3:], []byte{0xa6, 0x0d, 0xb4, 0xc9, 0x05, 0xd3}) {
				t.Fatalf("missing strike at %d: %x", i, writes)
			}
		}
		if i >= second && i < second+68 {
			if !bytes.Equal(writes[3:9], playing[first+i-second][3:9]) {
				t.Fatalf("tolls differ at frame %d", i-second)
			}
		}
		if i >= first+68 && (i < second || i >= second+68) && !bytes.Equal(writes[3:9], score[3:9]) {
			t.Fatalf("unexpected bell or missed music at %d: %x vs %x", i, writes, score)
		}
	}
	if got := playing[third]; got[len(got)-1] != 0xfc {
		t.Fatalf("expected ordinary Wind after the reply: %x", got)
	}
}
