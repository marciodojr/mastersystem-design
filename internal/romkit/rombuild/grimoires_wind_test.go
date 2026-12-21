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
	// Ceremony, first page, roots and forest arch.
	advanceRoom(t, m, 0, 100)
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
	visit := func() {
		press(up, 24, 28)
		walk(right, 13)
		tap(x)
		walk(right, 11)
		walk(up, 7)
	}
	visit()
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
	walk(right, 1)
	walk(up, 1)
	press(z, 38, 6)
	text(21, 3, "ONE ASKS IF THE CHILD CAME")
	text(0, 5, "LIGHT")
	tap(z)
	text(21, 3, "TWO SAY THE CHILD IS SAFE")
	tap(z)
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
	press(up, 24, 28)
	text(0, 5, "WIND ")
	press(down, 24, 28)
	text(0, 5, "WIND ")
	checkFloor()
	m.Reset()
	advanceRoom(t, m, 0, 100)
	village, err := project.RoomLayers()
	if err != nil {
		t.Fatal(err)
	}
	tile(0, 5, village.Visual[0][5].Tile)
}
