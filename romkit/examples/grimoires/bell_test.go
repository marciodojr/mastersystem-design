package grimoires_test

import (
	"bytes"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

// The bell is beyond the mural. Lose a life between strikes, then try
// to repeat the reply and finish the keeper's story.
func TestGrimoiresBell(t *testing.T) {
	path := romtest.ManifestName
	project, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	colors, err := project.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	rom := romtest.Build(t, path)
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
		romtest.Advance(t, m, button, frames)
		romtest.Advance(t, m, 0, release)
		// Port DC is active low. Replay these same inputs against the PSG.
		buttons = append(buttons, bytes.Repeat([]byte{^byte(button)}, frames)...)
		buttons = append(buttons, bytes.Repeat([]byte{0xff}, release)...)
	}
	walk := func(dir input.Button, tiles int) { press(dir, 8*tiles, 6) }
	tap := func(key input.Button) { press(key, 8, 28) }
	tile := func(row, col, slot int) {
		t.Helper()
		romtest.CheckPixels(t, m, row, col, func(i int) byte { return colors[0][project.Tiles.Tiles[slot][i]] })
	}
	readLine := func(line string) {
		t.Helper()
		for i, ch := range line {
			slot := 97
			if ch != ' ' {
				slot += int(ch-'A') + 1
			}
			tile(21, 2+(28-len(line))/2+i, slot)
		}
	}
	say := func(line string) {
		t.Helper()
		tap(z)
		readLine(line)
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
		romtest.CheckPixels(t, m, row, col, func(i int) byte {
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
	arch := func(open bool) {
		t.Helper()
		for i, slot := range []int{145, 145, 147} {
			if open {
				slot = 203 + i
			}
			romtest.CheckPixels(t, m, 10+i, 28, func(p int) byte { return colors[1][g.Tiles[slot][p]] })
		}
	}
	toBell := func(count int) {
		walk(right, 13)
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
	walk(left, 1)
	walk(down, 6)
	walk(left, 17)
	walk(up, 11)
	tap(x)
	press(up, 24, 28)
	toGrimoiresFinalHit(press)
	press(x, 8, 134)
	press(z, 8, 40)
	press(right, 20, 12)
	press(up, 28, 12)
	// The rescue alone cannot open the side passage.
	walk(right, 13)
	press(up, 24, 28)
	walk(left, 13)
	arch(false)
	press(z, 24, 6)
	reveal := len(buttons)
	press(x, 8, 148)
	arch(true)
	enter := len(buttons) + 13*8 + 6
	toBell(0)
	walk(right, 2)
	walk(up, 1)
	say("TELL VELIS YOU ARE SAFE")
	say("CAST WIND AT THE BELL TWICE")
	tap(z)
	overlay(21, 16, -1)
	walk(left, 2)
	press(z, 24, 6)
	tap(x) // Light cannot ring the bell.
	press(z, 24, 6)
	stars(0)
	first := len(buttons)
	press(x, 112, 20)
	stars(1)
	walk(left, 7)
	walk(down, 10)
	leave := len(buttons)
	press(down, 24, 28)
	walk(left, 13)
	arch(true)
	press(down, 52, 10)
	press(down, 24, 28)
	press(down, 84, 10)
	press(right, 68, 480) // Lose a life to the bridge guard.
	press(right, 52, 10)
	press(up, 84, 10)
	press(up, 24, 36)
	press(up, 52, 10)
	arch(true)
	toBell(1)
	tile(1, 2, 201) // Two lives remaining.
	tile(0, 5, 120) // W of WIND.
	walk(right, 2)
	walk(up, 1)
	say("TELL VELIS YOU ARE SAFE")
	say("RING IT ONCE MORE WITH WIND")
	tap(z)
	stars(1)
	walk(left, 2)
	walk(left, 1) // Both halves of the bell work.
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
	checkBellAudio(t, rom, buttons, reveal, enter, leave, first, second, third)
	walk(down, 3)
	walk(right, 3)
	walk(up, 1)
	say("I CUT THE ROPE")
	say("THE KEEPER ASKED ME TO")
	tap(z)
	say("NOW VELIS KNOWS YOU ARE SAFE")
	tap(z)
	overlay(21, 14, -1) // Closing the panel restores the city street.
	walk(left, 9)
	// The page is still available after the confession. A held pickup
	// cannot turn it, and heating the bowl cannot change the two replies.
	walk(left, 11)
	walk(up, 2)
	press(z, 40, 6)
	tile(0, 5, 120) // WIND
	readLine("FIRE PAGE  LIGHT THIS BOWL")
	say("BURN IVY TO REVEAL THE NAMES")
	tap(z)
	press(z, 24, 6)
	tile(0, 5, 103) // FIRE
	tap(x)
	readLine("GATE MARK  BURN IVY AT HOME")
	tap(z)
	stars(2)
	press(z, 24, 6)
	tile(0, 5, 109) // LIGHT
	press(z, 24, 6)
	tile(0, 5, 120) // WIND
	walk(right, 11)
	walk(down, 8)
	press(down, 24, 28)
	press(up, 24, 28)
	stars(2)
	overlay(15, 24, 320)
	tile(13, 4, 178) // The brazier stays lit across the city transition.
	press(down, 24, 28)
	walk(left, 13)
	arch(true)
	press(down, 52, 10)
	press(down, 24, 28)
	press(down, 84, 10)
	press(left, 52, 10)
	press(left, 24, 28)
	walk(down, 2)
	// Return with the third page. From three rows below the patrol,
	// burn the shell and cast again. The entire lane stays clear.
	walk(left, 8)
	walk(up, 7)
	press(z, 24, 6)
	tile(0, 5, 103) // FIRE
	woods, err := project.Rooms[0].Layers(g)
	if err != nil {
		t.Fatal(err)
	}
	for range 2 {
		tap(x)
		for col := 17; col <= 23; col++ {
			c := woods.Visual[6][col]
			base := c.Transform.Apply(g.Tiles[c.Tile])
			romtest.CheckPixels(t, m, 6, col, func(i int) byte { return colors[c.Palette][base[i]] })
		}
	}
	walk(down, 7)
	walk(left, 20)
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
	// Both clues are known. Fire at the stone must not change the
	// inscription, and advancing the question cannot commit a decision.
	walk(down, 2)
	walk(right, 8)
	press(z, 24, 6)
	press(z, 24, 6)
	walk(up, 1)
	tile(0, 5, 103)
	say("FACE THE IVY AND CAST FIRE")
	tap(z)
	tap(x)
	say("THE KEEPER AND A CHILD")
	say("Z NEXT X CONFIRM DOWN LEAVE")
	press(z, 8, 0)
	press(x, 40, 6)  // Started before the choice finished drawing.
	tile(21, 3, 115) // R of READ ALOUD
	press(down, 2, 32)
	walk(up, 1)
	say("THE KEEPER AND A CHILD")
	say("Z NEXT X CONFIRM DOWN LEAVE")
	say("READ ALOUD TO THE VILLAGE")
	say("KEEP PRIVATE FOR FAMILIES")
	say("READ ALOUD TO THE VILLAGE")
	tap(x)
	tile(10, 14, 427)
	tile(11, 14, 428)
	tile(12, 22, 0)
	say("THE KEEPER AND A CHILD")
	tap(z)
	walk(left, 8)
	walk(up, 3)
	say("I CARRIED YOU OUT OF VELIS")
	say("I ERASED VELIS TO HIDE YOU")
	say("NOW ALL CAN REMEMBER THEM")
	tap(z)
	// The old doorway by the tablet is ordinary masonry.
	m.Reset()
	toTablet()
	walk(right, 4)
	press(up, 72, 28)
	for row := 2; row <= 3; row++ {
		romtest.CheckPixels(t, m, row, 28, func(p int) byte { return colors[1][g.Tiles[145][p]] })
	}
}

// Compare the two bell envelopes against the same journey with the casts
// released. The city melody must stay in time throughout both tolls.
func checkBellAudio(t *testing.T, rom, buttons []byte, reveal, enter, leave, first, second, third int) {
	t.Helper()
	trace := func(keys []byte) [][]byte {
		b := &romtest.TraceBus{Controls: keys}
		cpu := b.Machine(t, rom)
		for range len(keys) * 5000 {
			cpu.Step()
			if len(b.Writes) == len(keys) {
				return b.Writes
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
	// The scrape starts just after the 96 curtain updates. Returning from
	// the snow restores Ruins without replaying the opening cue.
	scrape := []byte{0xa7, 0x35, 0xb5, 0xc0, 0x3f, 0xd7}
	for i, w := range playing {
		if bytes.Contains(w, scrape) != (i >= reveal+96 && i < reveal+100) {
			t.Fatalf("passage sound at %d relative to Wind: %x", i-reveal, w)
		}
	}
	for i, want := range map[int][]byte{
		enter + 1: {0x86, 0x0d, 0x96, 0xa7, 0x35, 0xba, 0xcb, 0x23, 0xdc},
		leave + 1: {0x89, 0x3f, 0x99, 0xa7, 0x2a, 0xbb, 0xca, 0x0a, 0xdf},
	} {
		if !bytes.HasPrefix(playing[i], want) {
			t.Fatalf("ambience at %d: %x, want %x", i, playing[i], want)
		}
	}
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
