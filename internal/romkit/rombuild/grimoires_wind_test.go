package rombuild_test

import (
	"path/filepath"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

// Recover the second page on a return visit, without meeting the bellringer.
func TestGrimoiresWindPage(t *testing.T) {
	path := filepath.Join(filepath.Dir(mode4Example), "grimoires", workspaceFilename)
	project, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	colors, err := project.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), buildTestROM(t, path))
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
	press := func(button input.Button, frames, release int) {
		advanceRoom(t, m, button, frames)
		advanceRoom(t, m, 0, release)
	}
	walk := func(dir input.Button, steps int) { press(dir, steps*8, 6) }
	tap := func(button input.Button) { press(button, 8, 28) }
	tile := func(row, col, slot int) {
		t.Helper()
		checkRoomPixels(t, m, row, col, func(i int) byte { return colors[0][project.Tiles.Tiles[slot][i]] })
	}
	text := func(row, col int, line string) {
		t.Helper()
		for i, ch := range line {
			slot := 97
			if ch != ' ' {
				slot += int(ch-'A') + 1
			}
			tile(row, col+i, slot)
		}
	}
	visit := func() {
		press(up, 24, 28)
		walk(right, 13)
		tap(x)
		walk(right, 11)
		walk(up, 7)
	}
	// Ceremony, first page, roots and forest arch.
	fromVillage := func() {
		walk(up, 4)
		walk(left, 1)
		walk(up, 5)
		walk(right, 2)
		walk(up, 1)
		for range 3 {
			tap(z)
		}
		walk(left, 2)
		walk(down, 3)
		walk(left, 6)
		walk(up, 1)
		for range 3 {
			tap(z)
		}
		walk(down, 2)
		walk(right, 23)
		press(right, 24, 28)
		walk(right, 14)
		tap(x)
		walk(right, 17)
		walk(up, 2)
		visit()
	}
	advanceRoom(t, m, 0, 100)
	fromVillage()
	graphics, _, err := project.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	ruins, err := project.Rooms[1].Layers(graphics)
	if err != nil {
		t.Fatal(err)
	}
	floor := ruins.Visual[9][25]
	checkFloor := func() {
		t.Helper()
		checkRoomPixels(t, m, 9, 25, func(i int) byte { return colors[floor.Palette][project.Tiles.Tiles[floor.Tile][i]] })
	}
	checkFloor()
	tap(z)
	text(21, 3, "VELIS SENT ONE CHILD AWAY")
	tap(z)
	tile(9, 25, 82)
	walk(down, 6)
	walk(left, 24)
	press(left, 24, 28)
	visit()
	tile(2, 7, 203)
	tile(9, 25, 82)
	collect := func() {
		walk(right, 1)
		walk(up, 1)
		press(z, 38, 6)
		text(21, 3, "ONE ASKS IF THE CHILD CAME")
		text(0, 5, "LIGHT")
		tap(z)
		text(21, 3, "TWO SAY THE CHILD IS SAFE")
		tap(z)
	}
	collect()
	press(z, 23, 6)
	text(0, 5, "LIGHT")
	press(z, 66, 6)
	text(0, 5, "WIND ")
	// The third gust pose is 18 pixels either side of the traveler.
	advanceRoom(t, m, x, 12)
	frame := m.CompletedFrame()
	for _, dx := range []int{-18, 18} {
		offset := ((80-12)*int(frame.Width) + 200 + dx + 4) * 3
		if got := [3]byte(frame.Pixels[offset : offset+3]); got != [3]byte{85, 255, 85} {
			t.Fatalf("missing green curl at offset %d: %v", dx, got)
		}
	}
	press(z, 36, 6) // A press made during Wind must not queue a turn.
	text(0, 5, "WIND ")
	walk(left, 1)
	walk(up, 1)
	press(z, 40, 6)
	text(21, 3, "VELIS SENT ONE CHILD AWAY")
	tap(z)
	text(0, 5, "WIND ")
	checkFloor()
	walk(down, 6)
	walk(left, 17)
	walk(up, 11)
	tap(x)
	walk(up, 1)
	text(0, 5, "WIND ")
	tile(2, 7, 203)
	press(z, 24, 6)
	text(0, 5, "LIGHT")
	tap(x)
	tile(3, 7, 204)
	press(z, 24, 6)
	// A press while the greeting is appearing must not skip it. Holding
	// Z to advance once must not turn the selected spell back to Light.
	press(up, 5, 1)
	press(z, 48, 6)
	text(21, 14, "LADY")
	text(0, 5, "WIND ")
	press(z, 48, 6)
	text(21, 12, "TRAVELER")
	for range 4 {
		tap(z)
	}
	text(21, 13, "DEMON")
	text(23, 4, "ROOM HAS EVER LEFT ALIVE")
	// Holding the last advance cannot dismiss the lady's warning.
	press(z, 72, 6)
	text(21, 14, "LADY")
	text(22, 12, "GO BACK")
	text(23, 5, "I DONT WANNA HURT YOU")
	// Hold X through the closing animation. It must not queue a gust.
	press(z, 8, 0)
	press(x, 80, 6)
	text(0, 5, "WIND ")
	press(down, 24, 28)
	text(0, 5, "WIND ")
	// The stair remains locked. Staying in the targeted lane costs a
	// heart per volley, then a life. Keep the learned page on retry.
	tile(0, 3, 180)
	advanceRoom(t, m, 0, 92)
	tile(0, 3, 181)
	advanceRoom(t, m, 0, 160)
	tile(0, 2, 181)
	advanceRoom(t, m, 0, 160)
	tile(0, 3, 180)
	tile(1, 3, 183)
	text(0, 5, "WIND ")
	press(z, 24, 6)
	text(0, 5, "LIGHT")
	// With these dialogue pauses she lands at (20, 16) on retry.
	// Wait just outside the strike, then enter its lower-left corner.
	walk(up, 2)
	press(right, 8, 40)
	tile(0, 3, 180) // (16, 18) is safe at full reach.
	walk(right, 1)
	tile(0, 3, 181) // (17, 18) costs one heart.
	tile(0, 2, 180)
	m.Reset()
	advanceRoom(t, m, 0, 100)
	village, err := project.RoomLayers()
	if err != nil {
		t.Fatal(err)
	}
	tile(0, 5, village.Visual[0][5].Tile)

	// Pick up Wind immediately this time. Both moths are in range from
	// (20, 16), one step outside Light's reach of the bridge.
	fromVillage()
	tap(z)
	tap(z)
	collect()
	press(z, 24, 6)
	walk(left, 1)
	walk(down, 6)
	walk(left, 4)
	advanceRoom(t, m, 0, 18)
	sprite := func(x, y, slot int) {
		t.Helper()
		frame := m.CompletedFrame()
		for i, ink := range project.Tiles.Tiles[slot] {
			if ink == 0 {
				continue
			}
			c := colors[1][ink]
			want := [3]byte{(c & 3) * 85, (c >> 2 & 3) * 85, (c >> 4 & 3) * 85}
			at := ((y+i/8)*int(frame.Width) + x + i%8) * 3
			if got := [3]byte(frame.Pixels[at : at+3]); got != want {
				t.Fatalf("sprite %d at (%d, %d), pixel %d = %v, want %v", slot, x, y, i, got, want)
			}
		}
	}
	sprite(128, 115, 198)
	sprite(208, 96, 198)
	press(x, 4, 2)
	advanceRoom(t, m, left, 7)
	sprite(128, 94, 198) // Wind reversed the bridge guard.
	sprite(202, 96, 199) // The tablet guard kept its normal speed.
	press(left, 49, 6)
	sprite(13*8, 15*8, 48) // The traveler stopped on the west bank.
	tile(0, 3, 180)        // Still three hearts.
}
