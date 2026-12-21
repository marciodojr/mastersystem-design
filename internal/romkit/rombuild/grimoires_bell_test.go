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
	// Compare against the city ground, including the flipped masonry
	// behind the white stars and the snow at both ends of the walk.
	g, _, err := project.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	city, err := project.Rooms[3].Layers(g)
	if err != nil {
		t.Fatal(err)
	}
	overlay := func(row, col, slot int) {
		t.Helper()
		c := city.Visual[row][col]
		base := c.Transform.Apply(g.Tiles[c.Tile])
		checkRoomPixels(t, m, row, col, func(i int) byte {
			if slot >= 0 && g.Tiles[slot][i] != 0 {
				return colors[1][g.Tiles[slot][i]]
			}
			return colors[c.Palette][base[i]]
		})
	}
	stars := func(count int) {
		t.Helper()
		for i := range 2 {
			slot := -1
			if i < count {
				slot = 129
			}
			overlay(9, 21+i, slot)
		}
	}
	toTablet := func() {
		press(0, 100, 0)
		toGrimoiresArch(press)
		press(up, 24, 28)
		walk(right, 13)
		tap(x)
		walk(right, 11)
		walk(up, 7)
	}
	toBell := func(count int) {
		press(up, 24, 28)
		stars(count)
		walk(up, 9)
		walk(right, 7)
		walk(up, 1)
	}
	toTablet()
	tap(z)
	tap(z)
	walk(right, 1)
	walk(up, 1)
	press(z, 38, 6)
	tap(z)
	tap(z)
	walk(right, 3)
	press(up, 36, 10)
	toBell(0)
	tap(x) // Light cannot ring the bell.
	press(z, 24, 6)
	stars(0)
	first := len(buttons)
	press(x, 112, 20)
	stars(1)
	walk(left, 7)
	walk(down, 10)
	press(down, 24, 28)
	press(down, 56, 1030) // Lose a life on the tablet moth's route.
	walk(right, 28)
	walk(up, 11)
	toBell(1)
	stars(1)
	tile(1, 3, 184) // One life spent and a hit on the way back.
	tile(0, 5, 120) // W of WIND.
	walk(left, 1)   // Both halves of the bell work.
	second := len(buttons)
	press(x, 8, 88)
	stars(2)
	for i := range 2 {
		overlay(11+i, 24, -1)
		overlay(14+i, 24, 319+i)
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
	overlay(21, 14, -1) // Closing the panel restores the city street.
	walk(left, 9)
	walk(down, 7)
	press(down, 24, 28)
	press(up, 24, 28)
	stars(2)
	overlay(15, 24, 320)
	press(down, 24, 28)
	walk(down, 11)
	walk(left, 28)
	press(left, 24, 28)
	walk(down, 2)
	walk(left, 28)
	press(left, 24, 28)
	walk(left, 4)
	press(z, 24, 6)
	tap(x)
	tap(z)
	walk(up, 5)
	press(left, 84, 10)
	walk(up, 1)
	say("I CARRIED YOU OUT OF VELIS")
	say("I ERASED VELIS TO HIDE YOU")
	tap(z)
	// On reset visit the city before collecting Wind.
	m.Reset()
	toTablet()
	walk(right, 4)
	press(up, 36, 10)
	toBell(0)
	walk(right, 2)
	walk(up, 1)
	say("ONE RING CAME FROM THE RUINS")
	say("OUR ROPE WAS ALREADY CUT")
	tap(z)
	overlay(21, 16, -1)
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
