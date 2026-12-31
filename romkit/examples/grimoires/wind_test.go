package grimoires_test

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

// Recover the second page on a return visit, without meeting the bellringer.
func TestGrimoiresWindPage(t *testing.T) {
	path := romtest.ManifestName
	project, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	colors, err := project.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), romtest.Build(t, path))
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
		romtest.Advance(t, m, button, frames)
		romtest.Advance(t, m, 0, release)
	}
	walk := func(dir input.Button, steps int) { press(dir, steps*8, 6) }
	tap := func(button input.Button) { press(button, 8, 28) }
	tile := func(row, col, slot int) {
		t.Helper()
		romtest.CheckPixels(t, m, row, col, func(i int) byte { return colors[0][project.Tiles.Tiles[slot][i]] })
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
	fromVillage := func() {
		toGrimoiresArch(press)
		visit()
	}
	romtest.Advance(t, m, 0, 100)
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
		romtest.CheckPixels(t, m, 9, 25, func(i int) byte { return colors[floor.Palette][project.Tiles.Tiles[floor.Tile][i]] })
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
		text(21, 2, "ONE RING ASKS IF YOU ARRIVED")
		text(0, 5, "LIGHT")
		tap(z)
		text(21, 2, "TWO RINGS MEAN YOU ARE SAFE")
		tap(z)
	}
	collect()
	press(z, 23, 6)
	text(0, 5, "LIGHT")
	press(z, 66, 6)
	text(0, 5, "WIND ")
	// The third gust pose is 18 pixels either side of the traveler.
	romtest.Advance(t, m, x, 12)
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
	romtest.Advance(t, m, 0, 92)
	tile(0, 3, 181)
	romtest.Advance(t, m, 0, 160)
	tile(0, 2, 181)
	romtest.Advance(t, m, 0, 160)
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
	romtest.Advance(t, m, 0, 100)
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
	romtest.Advance(t, m, 0, 18)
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
	romtest.Advance(t, m, left, 7)
	sprite(128, 94, 198) // Wind reversed the bridge guard.
	sprite(202, 96, 199) // The tablet guard kept its normal speed.
	// Release Left halfway through the seventh step. Waiting for the
	// next tile boundary can queue an eighth step on the last input sample.
	press(left, 45, 10)
	sprite(13*8, 15*8, 48) // The traveler stopped on the west bank.
	tile(0, 3, 180)        // Still three hearts.
}

// Play the ceremony, learn Light, clear the roots and reach the forest arch.
func toGrimoiresArch(press func(input.Button, int, int)) {
	const (
		up    = input.ButtonUp
		down  = input.ButtonDown
		left  = input.ButtonLeft
		right = input.ButtonRight
		z     = input.Button1
		x     = input.Button2
	)
	walk := func(dir input.Button, steps int) { press(dir, steps*8, 6) }
	tap := func(button input.Button) { press(button, 8, 28) }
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
}

// Reach the third opening with Light selected and the final cast still pending.
func toGrimoiresFinalHit(press func(input.Button, int, int)) {
	const (
		right = input.ButtonRight
		left  = input.ButtonLeft
		up    = input.ButtonUp
		z     = input.Button1
		x     = input.Button2
	)
	for range 6 {
		press(z, 8, 28)
	}
	press(z, 8, 102)
	// Dodge each set of volleys to the west and close in during the rest.
	press(up, 24, 16)
	press(left, 72, 112)
	for i, distance := range []int{96, 72, 48} {
		press(right, 8, 152)
		if i == 0 {
			press(left, 8, 132)
		} else {
			press(left, 8, 146)
		}
		press(right, distance, 4)
		if i < 2 {
			press(x, 6, 24)
			press(left, distance, 170-distance)
		}
	}
}

func TestGrimoiresMural(t *testing.T) {
	path := romtest.ManifestName
	project, err := rombuild.ReadProject(path)
	if err != nil {
		t.Fatal(err)
	}
	colors, err := project.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	graphics, _, err := project.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	room, err := project.Rooms[2].Layers(graphics)
	if err != nil {
		t.Fatal(err)
	}
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), romtest.Build(t, path))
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
		romtest.Advance(t, m, button, frames)
		romtest.Advance(t, m, 0, release)
	}
	tap := func(button input.Button) { press(button, 8, 28) }
	hud := func(row, col, slot int) {
		t.Helper()
		romtest.CheckPixels(t, m, row, col, func(i int) byte { return colors[0][project.Tiles.Tiles[slot][i]] })
	}
	cell := func(row, col int, open bool) {
		t.Helper()
		c := room.Visual[row][col]
		if !open {
			c = *room.Scenery[row][col]
			if row == 10 && (col == 15 || col == 16) && m.CompletedFrame().Pixels[(80*256+120)*3] == 0 {
				c.Tile = 382 // Raised hem.
			}
		}
		ink := c.Transform.Apply(project.Tiles.Tiles[c.Tile])
		romtest.CheckPixels(t, m, row, col, func(i int) byte { return colors[c.Palette][ink[i]] })
	}
	wall := func(open bool) {
		t.Helper()
		for row := 10; row <= 12; row++ {
			cell(row, 28, open)
		}
		t.Helper()
		for row := 3; row <= 10; row++ {
			for col := 8; col <= 23; col++ {
				cell(row, col, open)
			}
		}
	}
	enter := func() {
		romtest.Advance(t, m, 0, 100)
		toGrimoiresArch(press)
		press(up, 24, 28)
		press(right, 104, 6)
		tap(x)
		press(right, 88, 6)
		press(up, 56, 6)
		for range 4 {
			tap(z)
		} // Read the tablet, leaving Wind behind.
		press(down, 48, 6)
		press(left, 192, 6)
		press(right, 56, 6)
		press(up, 96, 6)
		tap(x)
		press(up, 24, 28)
		wall(false)
	}
	enter()
	toGrimoiresFinalHit(press)
	// Keep the cast held across the last hit, flight and conversation.
	press(x, 142, 0)
	press(x|z, 8, 0)
	press(x, 40, 0)
	press(x|right, 24, 6)
	wall(false)
	press(down, 24, 6)
	press(down, 24, 28)
	press(up, 24, 28)
	press(up, 52, 10)
	tap(x) // Light at the mural.
	wall(false)
	leave := func() {
		press(down, 52, 10)
		press(down, 24, 28)
	}
	leave()
	// Retrieve the page and return to the quiet chamber.
	press(down, 84, 10)
	press(right, 132, 10)
	press(up, 44, 10)
	press(right, 8, 6)
	press(up, 8, 6)
	press(z, 38, 6)
	tap(z)
	tap(z)
	press(left, 8, 6)
	press(down, 48, 6)
	press(left, 136, 6)
	press(up, 88, 6)
	press(up, 24, 28)
	wall(false)
	press(z, 24, 6)
	tap(x) // Wind from the staircase.
	press(up, 44, 10)
	press(x, 44, 0) // One row too far away.
	press(x|up, 8, 0)
	press(x, 40, 8) // Walking into range with X held must not open it.
	wall(false)
	press(x, 44, 0)
	cell(7, 15, true)
	cell(7, 16, true)
	cell(7, 8, false)
	cell(7, 23, false)
	// The arch remains solid during the sweep. The lintel lights first.
	cell(10, 28, false)
	press(x, 58, 0)
	cell(3, 8, true)
	cell(3, 23, true)
	cell(10, 28, true)
	cell(11, 28, false)
	cell(12, 28, false)
	press(x, 42, 12)
	wall(true)
	leave()
	press(up, 24, 56)
	wall(true)
	// Lose a life to the bridge guard, return from the dungeon spawn.
	press(down, 24, 28)
	press(down, 84, 10)
	press(right, 68, 480)
	press(right, 52, 10)
	press(up, 84, 10)
	press(up, 24, 36)
	hud(1, 2, 201) // Two lives and three full hearts after respawn.
	hud(1, 3, 183)
	wall(true)
	m.Reset()
	enter()
	romtest.Advance(t, m, 0, 40)
	for i, ch := range "LADY" {
		hud(21, 14+i, 98+int(ch-'A'))
	}
}
