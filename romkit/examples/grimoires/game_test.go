package grimoires_test

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestGrimoiresBanked(t *testing.T) {
	example := "."
	build := func() ([]byte, string) {
		t.Helper()
		root := t.TempDir()
		for _, name := range []string{romtest.ManifestName, "cmd/main.go"} {
			data, err := os.ReadFile(filepath.Join(example, name))
			if err != nil {
				t.Fatal(err)
			}
			path := filepath.Join(root, name)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, data, 0644); err != nil {
				t.Fatal(err)
			}
		}
		output := filepath.Join(root, "village.sms")
		usage, err := rombuild.BuildWithUsage(filepath.Join(root, romtest.ManifestName), output)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%s, RAM %d, stack %d", usage, usage.StaticRAMBytes, usage.StackBudgetBytes)
		rom, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		return rom, filepath.Join(root, romtest.ManifestName)
	}
	rom, manifest := build()
	again, _ := build()
	if len(rom) != 65536 || !bytes.Equal(rom, again) {
		t.Fatal("expected identical village cartridges of the selected size")
	}
	checkFountainAudio(t, rom)
	checkCrossingAudio(t, rom)
	machine, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
	if err != nil {
		t.Fatal(err)
	}
	romtest.Advance(t, machine, 0, 50)
	project, err := rombuild.ReadProject(manifest)
	if err != nil {
		t.Fatal(err)
	}
	checkPageAudio(t, rom, project)
	graphics, _, err := project.Graphics()
	if err != nil {
		t.Fatal(err)
	}
	primary, err := project.RoomLayers()
	if err != nil {
		t.Fatal(err)
	}
	maps := []tilemap.Layers{primary}
	for _, other := range project.Rooms {
		layers, err := other.Layers(graphics)
		if err != nil {
			t.Fatal(err)
		}
		maps = append(maps, layers)
	}
	// The two blocked columns must span the whole screen. A gap off
	// the road would let the traveler walk around the spell puzzle.
	for y, row := range project.Rooms[0].Environment {
		for _, x := range []int{12, 13} {
			if row[x].Properties&tilemap.Solid == 0 {
				t.Fatalf("gap in forest barrier at (%d,%d)", x, y)
			}
		}
	}
	colors, err := project.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	// Priority only hides sprites behind nonzero background pixels.
	for row := 3; row <= 4; row++ {
		for col := 15; col <= 16; col++ {
			cell := primary.Visual[row][col]
			pattern := project.Tiles.Tiles[cell.Tile]
			if !cell.Priority || slices.Contains(pattern[:], 0) {
				t.Fatalf("tower cell (%d, %d) must fully cover the traveler", col, row)
			}
		}
	}
	// The doorway and road must show through the keeper’s silhouette.
	for row, base := range map[int]int{9: 17, 10: 36} {
		if primary.Scenery == nil || primary.Scenery[row][16] == nil || primary.Visual[row][16].Tile != base {
			t.Fatalf("missing keeper overlay or background on row %d", row)
		}
		ink := project.Tiles.Tiles[primary.Scenery[row][16].Tile]
		if ink[0] != 0 || ink[7] != 0 || ink[3] == 0 {
			t.Fatalf("keeper silhouette on row %d", row)
		}
	}
	// The scribe and stone are base tiles. Only the feet and stone block movement.
	for _, cell := range []struct{ x, y, slot int }{{22, 11, 427}, {22, 12, 428}, {24, 12, 429}} {
		if c := primary.Visual[cell.y][cell.x]; c.Tile != cell.slot || c.Palette != 0 {
			t.Fatalf("wrong village art at (%d,%d)", cell.x, cell.y)
		}
	}
	// The bell and bellringer overlays now belong only to the city.
	city := maps[4]
	for _, sheet := range []struct{ x, y, width, start int }{{21, 10, 2, 313}, {24, 11, 1, 319}} {
		for col := sheet.x; col < sheet.x+sheet.width; col++ {
			for row := sheet.y; row <= 13; row++ {
				wantSolid := row == 12 && (col == 22 || col == 24)
				if primary.Scenery[row][col] != nil || (project.Environment[row][col].Properties&tilemap.Solid != 0) != wantSolid {
					t.Fatalf("unexpected village overlay or collision at (%d,%d)", col, row)
				}
				if (city.Environment[row][col].Properties&tilemap.Solid != 0) != (row == 12) {
					t.Fatalf("unexpected city collision at (%d,%d)", col, row)
				}
				if row == 13 {
					continue
				}
				slot := sheet.start + (row-sheet.y)*sheet.width + col - sheet.x
				if c := city.Scenery[row][col]; c == nil || c.Tile != slot || c.Palette != 0 {
					t.Fatalf("wrong city overlay at (%d,%d)", col, row)
				}
			}
		}
	}
	// Locate the white glint above the parchment in the rendered frame.
	pageTop := func() int {
		t.Helper()
		frame := machine.CompletedFrame()
		for y := 93; y <= 95; y++ {
			i := (y*int(frame.Width) + 68) * 3
			if [3]byte(frame.Pixels[i:i+3]) == [3]byte{255, 255, 255} {
				return y
			}
		}
		t.Fatal("missing page above the pedestal")
		return 0
	}
	// Synchronize to the jet reaching its peak, then predict both water
	// tiles from elapsed frames even while the traveler is moving.
	atPeak := func() bool {
		frame := machine.CompletedFrame()
		offset := (112*int(frame.Width) + 127) * 3
		return frame.Pixels[offset] == 255
	}
	seekPeak := func() {
		t.Helper()
		for range 32 {
			previous := atPeak()
			romtest.Advance(t, machine, 0, 1)
			if !previous && atPeak() {
				return
			}
		}
		t.Fatal("fountain did not reach its peak within 32 frames")
	}
	seekPeak()
	peak := machine.FrameNumber()
	// Compare the whole screen, including the background left behind by
	// each step. Coordinates refer to the traveler's feet in pixels.
	const (
		village = iota
		forest
		dungeon
		chamber
	)
	room := village
	var patrolStart, bridgeStart, guardStart uint64
	var bridgeFrozen bool
	var frozen bool
	hearts := 3
	lives := 3
	fruitTaken := false
	tabletRead, passage := false, false
	possessed, freed := false, false
	speeches := [][3]string{
		{"LADY", "AT LAST THE SON OF VELIS HAS", "RETURNED AFTER SO MANY YEARS"},
		{"TRAVELER", "I HAVE JUST RECEIVED", "MY GRIMOIRE"},
		{"TRAVELER", "AND I AM IN SEARCH", "OF MY PAST"},
		{"DEMON", "YOU FOOLISH TRAVELER", "HA  HA  HA"},
		{"DEMON", "IT SEEMS YOU HAVE COME", "SEEKING YOUR OWN END"},
		{"DEMON", "NO ONE WHO HAS ENTERED THIS", "ROOM HAS EVER LEFT ALIVE"},
		{"LADY", "GO BACK", "I DONT WANNA HURT YOU"},
	}
	speech := -1
	centeredGlyph := func(line string, col int) int {
		if i := col - (28-len(line))/2; i >= 0 && i < len(line) && line[i] != ' ' {
			return 98 + int(line[i]-'A')
		}
		return 97
	}
	for y := 3; y <= 10; y++ {
		for x := 8; x <= 23; x++ {
			c := maps[chamber].Scenery[y][x]
			if c == nil || c.Palette != 1 || slices.Contains(project.Tiles.Tiles[c.Tile][:], 0) {
				t.Fatalf("curtain does not cover (%d,%d)", x, y)
			}
		}
	}
	// The first pixel of the center seam is red at rest and black in a draft.
	raised := func() bool { return machine.CompletedFrame().Pixels[(80*256+120)*3] == 0 }
	if maps[1].Visual[5][24].Tile != 197 {
		t.Fatal("missing fruit in the northern clearing")
	}
	// Verify each horizontal patrol covers its entire connected strip of floor.
	for _, lane := range []struct{ room, row, left, right int }{
		{forest, 8, 16, 31}, {dungeon, 12, 18, 29},
	} {
		row := project.Rooms[lane.room-1].Environment[lane.row]
		for x := lane.left - 1; x <= lane.right+1 && x < len(row); x++ {
			if (row[x].Properties&tilemap.Solid != 0) != (x < lane.left || x > lane.right) {
				t.Fatalf("patrol boundary mismatch in room %d at (%d,%d)", lane.room, x, lane.row)
			}
		}
	}
	collected, lit, trail, stones := false, false, false, false
	check := func(x, y int, pose string) {
		t.Helper()
		top := -8
		if !collected && room == village {
			top = pageTop()
		}
		flight := machine.FrameNumber() - patrolStart
		left, width := 128, 120
		if room == dungeon {
			left, width = 144, 88
		}
		offset := int(flight/2) % (2 * width)
		moth := left + min(offset, 2*width-offset)
		bridgeFlight := machine.FrameNumber() - bridgeStart
		bridgeOffset := int(bridgeFlight/2) % 176
		bridgeY := 64 + min(bridgeOffset, 176-bridgeOffset)
		bridgeWing := 198 + bridgeFlight/8%2
		if bridgeFrozen {
			bridgeWing = 200
		}
		wing := 198 + flight/8%2
		if frozen {
			wing = 200
		}
		phase := (machine.FrameNumber() - peak) % 32 / 8
		torchPhase := phase
		if room == chamber && flight == 0 {
			// Staging the map and then showing the lady take two updates.
			// The dungeon torches keep their last image until the next refresh.
			torchPhase = (machine.FrameNumber() - peak - 2) % 32 / 8
		} else if room == chamber && (machine.FrameNumber()-peak)%32 == 0 && raised() {
			// Uploading the raised hem delays this torch change by one frame.
			torchPhase = 3
		}
		water := [4]int{85, 87, 27, 83}[phase]
		cape := [4]int{91, 90, 89, 90}[phase]
		capeX := max(0, x-4)
		if strings.HasPrefix(pose, "west") {
			cape += 3
			capeX = x + 4
		}
		sprites := project.ActorLibrary.Sprites
		index := slices.IndexFunc(sprites, func(s actor.Sprite) bool { return s.ID == pose })
		if index < 0 {
			t.Fatalf("missing pose %s", pose)
		}
		background, scenery := maps[room].Visual, maps[room].Scenery
		for row, cells := range background {
			for col, cell := range cells {
				if room != village {
					switch cell.Tile {
					case 163:
						cell.Tile = [4]int{177, 178, 163, 176}[torchPhase]
					case 177:
						cell.Tile = [4]int{163, 176, 177, 178}[torchPhase]
					}
				}
				if room == forest && fruitTaken && row == 5 && col == 24 {
					cell.Tile = 0
				}
				if row < 2 && col >= 1 && col <= 3 {
					cell.Palette = 0
					cell.Tile = 180 + 3*row
					if row == 1 && col <= lives {
						cell.Tile += 18
					}
					if col > hearts {
						cell.Tile++
					}
				}
				if room == dungeon && col == 7 && (tabletRead && row == 2 || passage && row >= 3 && row <= 4) {
					cell.Tile, cell.Palette = 203+row-2, 0
				}
				if room == dungeon && tabletRead && col == 25 && row == 9 {
					cell.Tile, cell.Palette = 82, 0
				}
				if room == dungeon && stones && row == 16 && col >= 14 && col <= 17 {
					cell.Tile, cell.Palette = 179, 0
				}
				if room == forest && trail && (col == 12 || col == 13) {
					switch row {
					case 15:
						cell.Tile = 138 + col - 12
					case 16:
						cell.Tile = 3 + col - 12
					}
				}
				if room == village && lit && row == 12 && col >= 25 && col <= 29 {
					cell.Tile = 124 + col - 25
				}
				if room == village && row == 14 && (col == 15 || col == 16) {
					cell.Tile = water + col - 15
				}
				if room == chamber && speech >= 0 && row >= 21 && col >= 2 && col < 30 {
					glyph := centeredGlyph(speeches[speech][row-21], col-2)
					romtest.CheckPixels(t, machine, row, col, func(i int) byte {
						return colors[0][project.Tiles.Tiles[glyph][i]]
					})
					continue
				}
				var overlayInk tile.Tile
				if scenery != nil && scenery[row][col] != nil {
					overlay := *scenery[row][col]
					if room == chamber && row == 10 && (col == 15 || col == 16) && raised() {
						overlay.Tile = 382
					}
					overlayInk = overlay.Transform.Apply(project.Tiles.Tiles[overlay.Tile])
				}
				romtest.CheckPixels(t, machine, row, col, func(pixel int) byte {
					bg, bank := project.Tiles.Tiles[cell.Tile][pixel], cell.Palette
					if ink := overlayInk[pixel]; ink != 0 {
						bg, bank = ink, scenery[row][col].Palette
					}
					if cell.Priority && bg != 0 {
						return colors[bank][bg]
					}
					for _, part := range sprites[index].Parts {
						dx := 8*col + pixel%8 - x - part.X
						dy := 8*row + pixel/8 - y - part.Y
						if dx < 0 || dx >= 8 || dy < 0 || dy >= 8 {
							continue
						}
						if ink := project.Tiles.Tiles[part.Tile][8*dy+dx]; ink != 0 {
							return colors[1][ink]
						}
					}
					if room == village && col == 8 {
						dy := row*8 + pixel/8 - top
						if dy >= 0 && dy < 8 {
							if ink := project.Tiles.Tiles[82][dy*8+pixel%8]; ink != 0 {
								return colors[1][ink]
							}
						}
						if row == 12 {
							return colors[0][project.Tiles.Tiles[0][pixel]]
						}
					}
					if room == forest && row == 8 || room == dungeon && row == 12 {
						offset := 8*col + pixel%8 - moth
						if offset >= 0 && offset < 8 {
							if ink := project.Tiles.Tiles[wing][pixel/8*8+offset]; ink != 0 {
								return colors[1][ink]
							}
						}
					}
					dx, dy := 8*col+pixel%8-capeX, 8*row+pixel/8-y
					if dx >= 0 && dx < 8 && dy >= 0 && dy < 8 {
						if ink := project.Tiles.Tiles[cape][8*dy+dx]; ink != 0 {
							return colors[1][ink]
						}
					}
					if room == forest && row == 6 {
						step := int((machine.FrameNumber()-guardStart)/2) % 96
						offset := 8*col + pixel%8 - 136 - min(step, 96-step)
						if offset >= 0 && offset < 8 {
							if ink := project.Tiles.Tiles[155][pixel/8*8+offset]; ink != 0 {
								return colors[1][ink]
							}
						}
					}
					if room == chamber {
						// The shadow first appears with the demon's own words.
						if speech >= 3 {
							dx, dy := col*8+pixel%8-172, row*8+pixel/8-101
							if dx >= 0 && dx < 8 && dy >= 0 && dy < 8 {
								if ink := project.Tiles.Tiles[326][dy*8+dx]; ink != 0 {
									return colors[1][ink]
								}
							}
						}
						start, left, top, width := 322, 116, 104, 16
						if freed {
							left = 144
						} else if possessed {
							start, left, top, width = 333, 112, 88, 24
						}
						dx, dy := col*8+pixel%8-left, row*8+pixel/8-top
						if dx >= 0 && dx < width && dy >= 0 && dy < 120-top {
							slot := start + (dy/8)*(width/8) + dx/8
							if ink := project.Tiles.Tiles[slot][dy%8*8+dx%8]; ink != 0 {
								return colors[1][ink]
							}
						}
					}
					if room == dungeon && col == 16 {
						dy := row*8 + pixel/8 - bridgeY
						if dy >= 0 && dy < 8 {
							if ink := project.Tiles.Tiles[bridgeWing][8*dy+pixel%8]; ink != 0 {
								return colors[1][ink]
							}
						}
					}
					return colors[bank][bg]
				})
			}
		}
	}
	move := func(direction input.Button, steps, row, col int, pose string) {
		t.Helper()
		romtest.Advance(t, machine, direction, 8*steps)
		romtest.Advance(t, machine, 0, 4)
		check(col*8, row*8, pose)
	}
	// Compare the first complete destination frame and the held landing.
	transfer := func(key input.Button, destination, col, row int, pose string) {
		t.Helper()
		blanks := 0
		for i := range 6 {
			romtest.Advance(t, machine, key, 1)
			pixels := machine.CompletedFrame().Pixels
			if bytes.Equal(pixels[3:], pixels[:len(pixels)-3]) {
				blanks++
			} else if blanks > 0 {
				if blanks != 1 {
					t.Fatalf("crossing blank for %d frames", blanks)
				}
				room = destination
				possessed = false
				if room != village {
					patrolStart = machine.FrameNumber()
					bridgeStart = patrolStart
					guardStart = patrolStart
				}
				t.Logf("destination room=%d visible on frame %d of press", room, i+1)
				check(col*8, row*8, pose)
				romtest.Advance(t, machine, key, 24)
				if room == chamber && !freed {
					speech = 0
				}
				check(col*8, row*8, pose)
				romtest.Advance(t, machine, 0, 4)
				return
			}
		}
		t.Fatal("missing room transition")
	}
	cross := func(row int) {
		t.Helper()
		if room == forest {
			transfer(input.ButtonLeft, village, 31, row, "west0")
		} else {
			transfer(input.ButtonRight, forest, 0, row, "east0")
		}
	}
	// Damage during the return trip must preserve the quest. Hold Down
	// through the last hit so the landing cannot start a new step.
	thorns := func() {
		t.Helper()
		move(input.ButtonRight, 6, 16, 6, "east0")
		romtest.Advance(t, machine, input.ButtonDown, 16)
		romtest.Advance(t, machine, 0, 6)
		// The traveler blinks off, revealing the thorn pattern underfoot.
		romtest.CheckPixels(t, machine, 18, 6, func(pixel int) byte { return colors[0][project.Tiles.Tiles[182][pixel]] })
		romtest.Advance(t, machine, input.ButtonUp, 8)
		romtest.Advance(t, machine, input.ButtonDown, 8) // re-enter during grace
		romtest.Advance(t, machine, 0, 4)
		hearts = 2
		check(48, 144, "south0")
		romtest.Advance(t, machine, input.ButtonRight, 8) // still on the same patch
		romtest.Advance(t, machine, 0, 80)                // still protected after 114 updates
		check(56, 144, "east0")
		romtest.Advance(t, machine, 0, 16) // second hit after 120 updates
		hearts = 1
		check(56, 144, "east0")
		romtest.Advance(t, machine, input.ButtonUp, 8)
		romtest.Advance(t, machine, 0, 132) // off the patch when protection expires
		check(56, 136, "north0")
		romtest.Advance(t, machine, input.ButtonDown, 144)
		hearts = 3
		lives--
		check(0, 128, "east0")
		romtest.Advance(t, machine, 0, 4)
	}
	var cycle [64]int
	var holds [3]int
	for i := range 128 {
		top := pageTop()
		if i < len(cycle) {
			cycle[i] = top
			holds[top-93]++
		} else if top != cycle[i-64] {
			t.Fatalf("page cycle changed at frame %d", i)
		}
		if i%8 == 0 || i%8 == 7 || top != cycle[(i-1)%64] {
			check(120, 160, "south0")
		}
		romtest.Advance(t, machine, 0, 1)
	}
	if holds != [3]int{20, 20, 24} {
		t.Fatalf("unexpected page heights: %v", holds)
	}
	romtest.Advance(t, machine, input.Button1, 20) // too far away
	romtest.Advance(t, machine, 0, 4)
	check(120, 160, "south0")
	romtest.Advance(t, machine, input.ButtonUp, 6)
	check(120, 156, "north2")
	romtest.Advance(t, machine, input.ButtonUp, 8)
	check(120, 148, "north1")
	romtest.Advance(t, machine, 0, 6)
	check(120, 144, "north0")
	move(input.ButtonUp, 4, 16, 15, "north0") // fountain blocks the third step
	move(input.ButtonLeft, 1, 16, 14, "west0")
	move(input.ButtonUp, 6, 10, 14, "north0")
	move(input.ButtonRight, 1, 10, 15, "east0")
	move(input.ButtonUp, 1, 10, 15, "north0") // ceremony hall
	move(input.ButtonLeft, 1, 10, 14, "west0")
	move(input.ButtonRight, 2, 10, 15, "east0") // The keeper blocks the step out of the doorway.
	move(input.ButtonDown, 1, 11, 15, "south0")
	// Approach the keeper from the west. Adjacency alone is insufficient.
	move(input.ButtonRight, 1, 11, 16, "east0")
	romtest.Advance(t, machine, input.Button1, 20)
	romtest.Advance(t, machine, 0, 4)
	check(128, 88, "east0")
	move(input.ButtonUp, 1, 11, 16, "north0")
	readPanel := func(line string) {
		t.Helper()
		for col := 0; col < 28; col++ {
			glyph := centeredGlyph(line, col)
			romtest.CheckPixels(t, machine, 21, col+2, func(pixel int) byte { return colors[0][project.Tiles.Tiles[glyph][pixel]] })
		}
	}
	press := func() {
		romtest.Advance(t, machine, 0, 4)
		romtest.Advance(t, machine, input.Button1, 24)
	}
	romtest.Advance(t, machine, input.Button1, 50)
	readPanel("TAKE THIS GRIMOIRE")
	romtest.Advance(t, machine, input.ButtonLeft, 16)
	readPanel("TAKE THIS GRIMOIRE")
	press()
	readPanel("EVERY PAGE IS BLANK")
	press()
	romtest.Advance(t, machine, 0, 4)
	check(128, 88, "north0")
	move(input.ButtonLeft, 1, 11, 15, "west0")
	move(input.ButtonRight, 1, 11, 16, "east0")
	move(input.ButtonUp, 1, 11, 16, "north0")
	press()
	readPanel("FIND THE PAGE TO THE WEST")
	press()
	romtest.Advance(t, machine, 0, 4)
	check(128, 88, "north0")
	move(input.ButtonLeft, 2, 11, 14, "west0")
	move(input.ButtonUp, 1, 10, 14, "north0")
	// Walk behind each roof. The next row toward the front stays solid.
	move(input.ButtonLeft, 4, 10, 10, "west0")
	move(input.ButtonUp, 5, 5, 10, "north0")
	move(input.ButtonLeft, 5, 5, 5, "west0")
	move(input.ButtonDown, 1, 5, 5, "south0")
	move(input.ButtonLeft, 3, 5, 2, "west0")
	move(input.ButtonUp, 1, 4, 2, "north0")
	move(input.ButtonRight, 11, 4, 13, "east0")
	move(input.ButtonDown, 1, 4, 13, "south0")
	move(input.ButtonRight, 2, 4, 15, "east0") // behind the tower
	move(input.ButtonRight, 7, 4, 22, "east0")
	move(input.ButtonDown, 1, 5, 22, "south0")
	move(input.ButtonRight, 4, 5, 26, "east0")
	move(input.ButtonDown, 1, 5, 26, "south0")
	move(input.ButtonRight, 3, 5, 29, "east0")
	move(input.ButtonLeft, 7, 5, 22, "west0")
	move(input.ButtonDown, 6, 11, 22, "south0")
	move(input.ButtonLeft, 8, 11, 14, "west0")
	move(input.ButtonDown, 3, 14, 14, "south0")
	move(input.ButtonLeft, 6, 14, 8, "west0")
	move(input.ButtonUp, 1, 14, 8, "north0") // page pedestal
	move(input.ButtonLeft, 9, 14, 0, "west0")
	move(input.ButtonRight, 14, 14, 14, "east0")
	move(input.ButtonUp, 1, 13, 14, "north0")
	move(input.ButtonRight, 12, 13, 24, "east0") // west pillar
	press()                                      // Facing the gatepost must not start the conversation.
	romtest.Advance(t, machine, 0, 4)
	check(192, 104, "east0")
	move(input.ButtonDown, 3, 16, 24, "south0")
	move(input.ButtonRight, 3, 16, 27, "east0")
	move(input.ButtonUp, 2, 14, 27, "north0")
	move(input.ButtonRight, 2, 14, 28, "east0") // east pillar
	move(input.ButtonLeft, 1, 14, 27, "west0")
	move(input.ButtonUp, 1, 13, 27, "north0") // head behind the keystone
	move(input.ButtonUp, 2, 11, 27, "north0") // emerge on the cottage path
	move(input.ButtonDown, 5, 16, 27, "south0")
	move(input.ButtonRight, 4, 16, 31, "east0")
	move(input.ButtonLeft, 14, 16, 17, "west0")
	move(input.ButtonDown, 8, 23, 17, "south0")

	// Replay the quest from reset, including an early visit and a premature cast.
	machine.Reset()
	romtest.Advance(t, machine, 0, 50)
	seekPeak()
	peak = machine.FrameNumber()
	closePanel := func() {
		press()
		romtest.Advance(t, machine, 0, 4)
	}
	cast := func() {
		romtest.Advance(t, machine, input.Button2, 32)
		romtest.Advance(t, machine, 0, 4)
	}
	move(input.ButtonUp, 4, 16, 15, "north0")
	move(input.ButtonRight, 9, 16, 24, "east0")
	move(input.ButtonUp, 3, 13, 24, "north0")
	move(input.ButtonUp, 1, 13, 24, "north0") // ivy stone
	press()
	readPanel("THE IVY HIDES THE LAST NAMES")
	closePanel()
	move(input.ButtonLeft, 1, 13, 23, "west0")
	move(input.ButtonUp, 1, 12, 23, "north0")
	move(input.ButtonLeft, 1, 12, 23, "west0")
	press()
	readPanel("THE IVY HIDES THE LAST NAMES")
	closePanel()
	move(input.ButtonDown, 1, 13, 23, "south0")
	move(input.ButtonLeft, 2, 13, 21, "west0")
	move(input.ButtonUp, 1, 12, 21, "north0")
	move(input.ButtonRight, 1, 12, 21, "east0")
	press()
	readPanel("THE IVY HIDES THE LAST NAMES")
	closePanel()
	move(input.ButtonDown, 1, 13, 21, "south0")
	move(input.ButtonRight, 3, 13, 24, "east0")
	move(input.ButtonDown, 3, 16, 24, "south0")
	move(input.ButtonRight, 3, 16, 27, "east0")
	cast()
	check(216, 128, "east0")
	move(input.ButtonRight, 4, 16, 31, "east0")
	// Both painted road edges cross in either direction. Grass just
	// beyond them stays in the same room, even when the cell is walkable.
	move(input.ButtonUp, 1, 15, 31, "north0")
	cross(15)
	move(input.ButtonUp, 1, 14, 0, "north0")
	move(input.ButtonLeft, 1, 14, 0, "west0")
	move(input.ButtonDown, 1, 15, 0, "south0")
	cross(15)
	move(input.ButtonDown, 2, 17, 31, "south0")
	cross(17)
	move(input.ButtonDown, 1, 18, 0, "south0")
	move(input.ButtonLeft, 1, 18, 0, "west0")
	move(input.ButtonUp, 1, 17, 0, "north0")
	cross(17)
	move(input.ButtonUp, 1, 16, 31, "north0")
	cross(16)
	move(input.ButtonUp, 4, 14, 0, "north0") // tree at row 13
	move(input.ButtonDown, 2, 16, 0, "south0")
	move(input.ButtonRight, 8, 16, 8, "east0")
	move(input.ButtonUp, 2, 14, 8, "north0")
	press() // No pedestal interaction at the same coordinates in the forest.
	check(64, 112, "north0")
	move(input.ButtonDown, 2, 16, 8, "south0")
	move(input.ButtonRight, 6, 16, 11, "east0")
	cast() // The unlearned spell cannot clear the roots.
	move(input.ButtonRight, 2, 16, 11, "east0")
	move(input.ButtonLeft, 11, 16, 0, "west0")
	cross(16)
	move(input.ButtonLeft, 23, 16, 8, "west0")
	move(input.ButtonUp, 3, 14, 8, "north0")
	press()
	readPanel("BRING A BOOK FROM THE HALL")
	closePanel()
	check(64, 112, "north0")
	move(input.ButtonRight, 6, 14, 14, "east0")
	move(input.ButtonUp, 3, 11, 14, "north0")
	move(input.ButtonRight, 2, 11, 16, "east0")
	move(input.ButtonUp, 1, 11, 16, "north0")
	press()
	readPanel("TAKE THIS GRIMOIRE")
	press()
	readPanel("EVERY PAGE IS BLANK")
	closePanel()
	move(input.ButtonLeft, 2, 11, 14, "west0")
	move(input.ButtonDown, 5, 16, 14, "south0")
	move(input.ButtonRight, 17, 16, 31, "east0")
	cross(16)
	thorns() // The book must still unlock the loose page after respawn.
	cross(16)
	move(input.ButtonLeft, 17, 16, 14, "west0")
	move(input.ButtonUp, 2, 14, 14, "north0")
	move(input.ButtonLeft, 6, 14, 8, "west0")
	move(input.ButtonUp, 1, 14, 8, "north0")
	press()
	readPanel("LIGHT LEARNED  BUTTON TWO")
	collected = true
	press()
	readPanel("CAST LIGHT AT THE EAST GATE")
	closePanel()
	press() // An empty pedestal cannot award the page again.
	romtest.Advance(t, machine, 0, 4)
	check(64, 112, "north0")
	// Hold Button 2 through the entire cast. Inspect the center star over
	// the cleared pedestal and the two rising sparks at their brightest.
	romtest.Advance(t, machine, input.Button2, 1)
	for step, pattern := range []int{130, 131, 129, 132, 131, 133} {
		romtest.Advance(t, machine, input.Button2, 4)
		romtest.CheckPixels(t, machine, 12, 8, func(pixel int) byte {
			if ink := project.Tiles.Tiles[pattern][pixel]; ink != 0 {
				return colors[1][ink]
			}
			return colors[0][project.Tiles.Tiles[0][pixel]]
		})
		if step == 3 {
			frame := machine.CompletedFrame()
			for _, x := range []int{55, 79} {
				offset := (107*int(frame.Width) + x) * 3
				if [3]byte(frame.Pixels[offset:offset+3]) != [3]byte{255, 255, 255} {
					t.Fatalf("missing Light spark at %d", x)
				}
			}
		}
	}
	romtest.Advance(t, machine, input.Button2, 7)
	check(64, 112, "north0")
	romtest.Advance(t, machine, 0, 4)
	move(input.ButtonDown, 2, 16, 8, "south0")
	// With the page collected but Velis still hidden, a forest cast
	// must preserve the learned spell without changing the village gate.
	move(input.ButtonRight, 23, 16, 31, "east0")
	cross(16)
	cast()
	check(0, 128, "east0")
	cross(16)
	move(input.ButtonLeft, 4, 16, 27, "west0")
	move(input.ButtonUp, 2, 14, 27, "north0")
	cast()
	readPanel("VELIS  THE FOURTH KINGDOM")
	lit = true
	closePanel()
	check(216, 112, "north0")
	cast()
	check(216, 112, "north0")
	move(input.ButtonDown, 2, 16, 27, "south0")
	move(input.ButtonLeft, 5, 16, 22, "west0")
	move(input.ButtonUp, 3, 13, 22, "north0")
	press()
	readPanel("THESE NAMES ARE FROM VELIS")
	closePanel()
	move(input.ButtonDown, 3, 16, 22, "south0")
	move(input.ButtonRight, 9, 16, 31, "east0")
	cross(16)
	waitFlight := func(period, target uint64) {
		elapsed := machine.FrameNumber() - patrolStart
		romtest.Advance(t, machine, 0, int((period+target-elapsed%period)%period))
	}
	visitChamber := func() {
		t.Helper()
		move(input.ButtonRight, 7, 16, 7, "east0")
		move(input.ButtonUp, 10, 6, 7, "north0")
		if !passage {
			move(input.ButtonDown, 1, 7, 7, "south0")
			cast() // Two rows away. The carving and both patrols are unchanged.
			move(input.ButtonUp, 3, 5, 7, "north0")
			cast()
			passage = true
			check(56, 40, "north0")
		} else {
			move(input.ButtonUp, 1, 5, 7, "north0")
		}
		transfer(input.ButtonUp, chamber, 15, 20, "north0")
		if !freed {
			// The greeting waits at the stair even while the hem stirs.
			lifts := 0
			for range 64 {
				romtest.Advance(t, machine, 0, 1)
				if raised() {
					lifts++
				}
			}
			if lifts != 12 {
				t.Fatalf("hem raised for %d frames", lifts)
			}
			check(120, 160, "north0")
			// Walking, casting and holding the advance button cannot skip pages.
			romtest.Advance(t, machine, input.ButtonDown, 16)
			romtest.Advance(t, machine, input.Button2, 12)
			check(120, 160, "north0")
			for page := 1; page < len(speeches); page++ {
				romtest.Advance(t, machine, input.Button1, 40)
				romtest.Advance(t, machine, 0, 4)
				speech = page
				check(120, 160, "north0")
			}
			romtest.Advance(t, machine, 0, 64)
			check(120, 160, "north0")
			speech = -1
			romtest.Advance(t, machine, input.Button1, 8)
			romtest.Advance(t, machine, 0, 36)
			// Check every opaque pixel of the flying shadow and the changing face.
			visible := func(slot, x, y int) bool {
				t.Helper()
				frame := machine.CompletedFrame()
				for i, ink := range project.Tiles.Tiles[slot] {
					if ink == 0 {
						continue
					}
					offset := ((y+i/8)*int(frame.Width) + x + i%8) * 3
					value := colors[1][ink]
					want := [3]byte{(value & 3) * 85, (value >> 2 & 3) * 85, (value >> 4 & 3) * 85}
					if got := [3]byte(frame.Pixels[offset : offset+3]); got != want {
						return false
					}
				}
				return true
			}
			checkSprite := func(slot, x, y int) {
				t.Helper()
				if !visible(slot, x, y) {
					t.Fatalf("sprite %d at (%d,%d) missing at frame %d", slot, x, y, machine.FrameNumber())
				}
			}
			checkSprite(326, 160, 101)
			romtest.Advance(t, machine, 0, 24)
			checkSprite(327, 116, 96)
			checkSprite(328, 124, 96)
			romtest.Advance(t, machine, 0, 56)
			possessed = true
			check(120, 160, "north0")
			// Release halfway through the last committed tile, leaving room
			// for input sampling to vary by a frame during the attack.
			step := func(dir input.Button, distance int) {
				romtest.Advance(t, machine, dir, distance-4)
				romtest.Advance(t, machine, 0, 4)
			}
			// The exit is locked even after control returns. Dodge the first
			// volley along row 17, west of all the possible whip positions.
			romtest.Advance(t, machine, input.ButtonDown, 4)
			step(input.ButtonUp, 24)
			step(input.ButtonLeft, 72)
			// Follow the visible pose instead of assuming a particular random seed.
			findLady := func(base, dx, dy, wait int) (int, int) {
				for frame := 0; frame <= wait; frame++ {
					for y := 112; y <= 152; y += 8 {
						for x := 80; x <= 160; x += 8 {
							if visible(base, x+dx, y+dy) && visible(base+1, x+dx+8, y+dy) {
								return x, y
							}
						}
					}
					romtest.Advance(t, machine, 0, 1)
				}
				t.Fatalf("missing lady pose %d at frame %d", base, machine.FrameNumber())
				return 0, 0
			}
			dodge := func() {
				step(input.ButtonRight, 8)
				romtest.Advance(t, machine, 0, 152)
				step(input.ButtonLeft, 8)
				romtest.Advance(t, machine, 0, 144)
			}
			romtest.Advance(t, machine, 0, 50)
			bx, by := findLady(333, -8, -24, 0)
			for row, reach := range []int{15, 19, 24, 21, 20, 24} {
				checkSprite(387+2*row, bx-reach, by-24+8*row)
				checkSprite(388+2*row, bx+reach, by-24+8*row)
			}
			romtest.Advance(t, machine, 0, 36)
			dodge()
			// Find the first short pose. Cast out of range and hold X through
			// the last possible frame. All 120 updates must be available.
			bx, by = findLady(327, -4, -16, 20)
			checkHoverGone := func() {
				t.Helper()
				for height := 24; height <= 28; height++ {
					if visible(326, bx+12, by-height) {
						t.Fatalf("demon still hovering after the opening at frame %d", machine.FrameNumber())
					}
				}
			}
			// The demon rises and falls beside the independently pulsing star.
			checkSprite(326, bx+12, by-24)
			checkSprite(131, bx, by-32)
			romtest.Advance(t, machine, input.Button2, 4)
			checkSprite(327, bx-4, by-16) // A miss must not trigger the damage blink.
			checkSprite(130, bx, by-32)
			romtest.Advance(t, machine, input.Button2, 24)
			checkSprite(326, bx+12, by-28)
			romtest.Advance(t, machine, input.Button2, 32)
			checkSprite(326, bx+12, by-24)
			romtest.Advance(t, machine, input.Button2, 59)
			checkSprite(326, bx+12, by-25)
			checkSprite(327, bx-4, by-16)
			romtest.Advance(t, machine, 0, 1)
			checkHoverGone()
			checkSprite(386, 48, 16)
			x := 48
			for hit := 1; hit <= 3; hit++ {
				// Move away from the locked lane, then dodge two more volleys.
				if hit == 1 {
					step(input.ButtonRight, 8)
					romtest.Advance(t, machine, 0, 156)
					step(input.ButtonLeft, 8)
					romtest.Advance(t, machine, 0, 152)
					step(input.ButtonRight, 8)
					romtest.Advance(t, machine, 0, 152)
					x = 56
				} else {
					step(input.ButtonLeft, x-48)
					romtest.Advance(t, machine, 0, 160-(x-48))
					dodge()
					romtest.Advance(t, machine, 0, 16)
					x = 48
				}
				bx, by = findLady(327, -4, -16, 0)
				// Cast at maximum range so the sparks do not cover her face.
				target := bx - 24
				if target > x {
					step(input.ButtonRight, target-x)
				}
				romtest.Advance(t, machine, 0, 4)
				// Every hit, including the last, blinks in place three times
				// at the traveler's four-frame cadence. Holding X scores once.
				for blink := range 3 {
					romtest.Advance(t, machine, input.Button2, 4)
					if visible(328, bx+4, by-16) {
						t.Fatalf("lady still visible on hit %d, blink %d", hit, blink+1)
					}
					romtest.Advance(t, machine, input.Button2, 4)
					checkSprite(328, bx+4, by-16)
					checkHoverGone()
				}
				romtest.Advance(t, machine, 0, 6)
				x = target
			}
			romtest.Advance(t, machine, 0, 20)
			checkSprite(322, 116, 104)
			romtest.Advance(t, machine, 0, 78)
			readPanel("LADY")
			for i, line := range []string{"I RANG THE BELL THAT NIGHT", "TO ASK IF YOU GOT HOME SAFE"} {
				for col := range 28 {
					glyph := centeredGlyph(line, col)
					romtest.CheckPixels(t, machine, 22+i, col+2, func(i int) byte { return colors[0][project.Tiles.Tiles[glyph][i]] })
				}
			}
			freed = true
			possessed = false
			press()
			romtest.Advance(t, machine, 0, 24)
			if x < 120 {
				step(input.ButtonRight, 120-x)
			}
			if x > 120 {
				step(input.ButtonLeft, x-120)
			}
			move(input.ButtonDown, 3, 20, 15, "south0")
		} else {
			romtest.Advance(t, machine, 0, 64)
			check(120, 160, "north0")
		}
		transfer(input.ButtonDown, dungeon, 7, 5, "south0")
		move(input.ButtonDown, 11, 16, 7, "south0")
		move(input.ButtonLeft, 7, 16, 0, "west0")
	}
	visitTablet := func() {
		// Cast one cell outside the trigger, step into range and press
		// again during cooldown. Holding the rejected press must not queue it.
		move(input.ButtonRight, 9, 16, 9, "east0")
		romtest.Advance(t, machine, input.Button2, 2)
		romtest.Advance(t, machine, input.ButtonRight, 8)
		romtest.Advance(t, machine, input.Button2, 30)
		check(80, 128, "east0")
		move(input.ButtonRight, 4, 16, 11, "east0") // Learning Light alone leaves the trail blocked.
		cast()
		trail = true
		check(88, 128, "east0")
		cast() // A second cast cannot close the trail.
		check(88, 128, "east0")
		if lit {
			// Reach the clearing beyond the roots at full health.
			move(input.ButtonRight, 13, 16, 24, "east0")
			waitFlight(480, 0)
			move(input.ButtonUp, 11, 5, 24, "north0")
			waitFlight(480, 240)
			check(192, 40, "north0")
			move(input.ButtonDown, 11, 16, 24, "south0")
			move(input.ButtonLeft, 18, 16, 6, "west0")
			romtest.Advance(t, machine, input.ButtonDown, 16)
			romtest.Advance(t, machine, 0, 130)
			hearts = 1
			check(48, 144, "south0")
			romtest.Advance(t, machine, input.ButtonUp, 16)
			romtest.Advance(t, machine, 0, 120)
			move(input.ButtonRight, 18, 16, 24, "east0")
			waitFlight(480, 0)
			move(input.ButtonUp, 10, 6, 24, "north0")
			fruitTaken = true
			hearts = 2
			move(input.ButtonUp, 1, 5, 24, "north0")
			// Revisit while still hurt, cross rooms and respawn.
			move(input.ButtonDown, 1, 6, 24, "south0")
			move(input.ButtonUp, 1, 5, 24, "north0")
			waitFlight(480, 240)
			check(192, 40, "north0")
			move(input.ButtonDown, 11, 16, 24, "south0")
			// Even with Light and the village inscription, the wall stays sealed before the tablet.
			move(input.ButtonRight, 4, 16, 28, "east0")
			move(input.ButtonUp, 2, 14, 28, "north0")
			transfer(input.ButtonUp, dungeon, 0, 16, "east0")
			move(input.ButtonRight, 7, 16, 7, "east0")
			move(input.ButtonUp, 11, 5, 7, "north0")
			cast()
			move(input.ButtonUp, 1, 5, 7, "north0")
			move(input.ButtonDown, 11, 16, 7, "south0")
			move(input.ButtonLeft, 7, 16, 0, "west0")
			transfer(input.ButtonLeft, forest, 28, 14, "south0")
			move(input.ButtonDown, 2, 16, 28, "south0")
			move(input.ButtonLeft, 28, 16, 0, "west0")
			cross(16)
			cross(16)
			// Four rows away is outside Light's range. At three rows,
			// an accepted spell freezes the moth even while walking past.
			move(input.ButtonRight, 20, 16, 20, "east0")
			move(input.ButtonUp, 4, 12, 20, "north0")
			cast()
			check(160, 96, "north0")
			move(input.ButtonUp, 1, 11, 20, "north0")
			// Align the moth over the crossing at column 20.
			waitFlight(480, 63)
			romtest.Advance(t, machine, input.Button2, 2)
			romtest.Advance(t, machine, 0, 2)
			romtest.Advance(t, machine, input.Button2, 30) // early press held past cooldown
			romtest.Advance(t, machine, input.Button2|input.ButtonUp, 32)
			romtest.Advance(t, machine, input.Button2, 4)
			frozen = true
			patrolStart += 69
			check(160, 56, "north0")
			romtest.Advance(t, machine, input.Button2, 24)
			patrolStart += 24
			check(160, 56, "north0")
			romtest.Advance(t, machine, input.Button2, 4)
			patrolStart += 4
			frozen = false
			check(160, 56, "north0")
			romtest.Advance(t, machine, input.Button2|input.ButtonDown, 8)
			romtest.Advance(t, machine, input.Button2, 24)
			patrolStart += 24
			hearts = 1
			check(160, 64, "south0")
			romtest.Advance(t, machine, input.ButtonDown, 64)
			romtest.Advance(t, machine, 0, 120)
			move(input.ButtonLeft, 14, 16, 6, "west0")
			romtest.Advance(t, machine, input.ButtonDown, 16)
			romtest.Advance(t, machine, 0, 270)
			hearts = 3
			lives--
			check(0, 128, "east0")
			move(input.ButtonRight, 11, 16, 11, "east0")
		}
		move(input.ButtonRight, 18, 16, 29, "east0")
		// Approach the arch from the road and check both flanking pillars.
		move(input.ButtonUp, 2, 15, 29, "north0")
		move(input.ButtonLeft, 1, 15, 28, "west0")
		move(input.ButtonUp, 1, 14, 28, "north0")
		move(input.ButtonRight, 1, 14, 28, "east0")
		move(input.ButtonLeft, 1, 14, 28, "west0")
		// Return immediately, then revisit and walk as far as the broken floor.
		transfer(input.ButtonUp, dungeon, 0, 16, "east0")
		transfer(input.ButtonLeft, forest, 28, 14, "south0")
		transfer(input.ButtonUp, dungeon, 0, 16, "east0")
		move(input.ButtonUp, 1, 16, 0, "north0")
		move(input.ButtonDown, 1, 16, 0, "south0")
		move(input.ButtonRight, 10, 16, 10, "east0")
		cast() // Two cells short of the star.
		move(input.ButtonRight, 5, 16, 13, "east0")
		waitFlight(352, 0)
		cast()
		stones = true
		check(104, 128, "east0")
		cast()
		check(104, 128, "east0")
		for x := 14; x <= 17; x++ {
			move(input.ButtonRight, 1, 16, x, "east0")
			move(input.ButtonUp, 1, 16, x, "north0")
			move(input.ButtonDown, 1, 16, x, "south0")
		}
		move(input.ButtonRight, 2, 16, 19, "east0")
		move(input.ButtonRight, 5, 16, 24, "east0")
		if lit {
			// Cast from three rows below the tablet guard.
			move(input.ButtonUp, 1, 15, 24, "north0")
			waitFlight(352, 95)
			cast()
			frozen = true
			patrolStart += 35
			check(192, 120, "north0") // The bridge moth kept moving.
			frozen = false
			romtest.Advance(t, machine, input.ButtonUp, 40)
			romtest.Advance(t, machine, 0, 56)
			patrolStart += 86
			check(192, 80, "north0")
		} else {
			waitFlight(352, 0)
			move(input.ButtonUp, 7, 10, 24, "north0")
		}
		for range 2 {
			press()
			readPanel("VELIS SENT ONE CHILD AWAY")
			tabletRead = true
			closePanel()
			patrolStart += 42 // Both sentries pause through the panel restore.
			bridgeStart += 42
			check(192, 80, "north0")
		}
		waitFlight(352, 176)
		check(192, 80, "north0")
		move(input.ButtonDown, 6, 16, 24, "south0")
		move(input.ButtonLeft, 11, 16, 13, "west0")
		move(input.ButtonLeft, 13, 16, 0, "west0")
		transfer(input.ButtonLeft, forest, 28, 14, "south0")
		transfer(input.ButtonUp, dungeon, 0, 16, "east0")
		if lit {
			// The tablet enables the carving. Re-enter without casting again.
			visitChamber()
			transfer(input.ButtonLeft, forest, 28, 14, "south0")
			transfer(input.ButtonUp, dungeon, 0, 16, "east0")
			visitChamber()
			transfer(input.ButtonLeft, forest, 28, 14, "south0")
			transfer(input.ButtonUp, dungeon, 0, 16, "east0")
		}
		// Stun the bridge moth at the west lip. The tablet guard
		// must keep moving and animating throughout the stun.
		move(input.ButtonRight, 13, 16, 13, "east0")
		waitFlight(352, 143) // Cast between pixel steps, as in the tablet test.
		cast()
		bridgeFrozen = true
		bridgeStart += 35
		check(104, 128, "east0")
		romtest.Advance(t, machine, input.ButtonRight, 40)
		romtest.Advance(t, machine, 0, 4)
		bridgeStart += 44
		check(144, 128, "east0")
		bridgeFrozen = false
		romtest.Advance(t, machine, 0, 170)
		bridgeStart += 42
		check(144, 128, "east0")
		move(input.ButtonLeft, 18, 16, 0, "west0")
		transfer(input.ButtonLeft, forest, 28, 14, "south0")
		move(input.ButtonDown, 1, 15, 28, "south0")
		move(input.ButtonLeft, 1, 15, 27, "west0")
		move(input.ButtonUp, 1, 15, 27, "north0")
		move(input.ButtonDown, 1, 16, 27, "south0")
		move(input.ButtonLeft, 27, 16, 0, "west0")

		cross(16)
		move(input.ButtonLeft, 4, 16, 27, "west0")
		move(input.ButtonUp, 2, 14, 27, "north0")
		move(input.ButtonUp, 1, 13, 27, "north0")
		move(input.ButtonUp, 2, 11, 27, "north0")
		move(input.ButtonLeft, 11, 11, 16, "west0")
		move(input.ButtonUp, 2, 11, 16, "north0")
		press()
		readPanel("I CARRIED YOU OUT OF VELIS")
		press()
		if lit {
			readPanel("I ERASED VELIS TO HIDE YOU")
		} else {
			readPanel("CAST LIGHT AT THE EAST GATE")
		}
		closePanel()
		check(128, 88, "north0")

	}
	visitTablet()

	move(input.ButtonRight, 11, 11, 27, "east0")
	move(input.ButtonDown, 5, 16, 27, "south0")
	move(input.ButtonRight, 4, 16, 31, "east0")
	cross(16)
	move(input.ButtonRight, 15, 16, 15, "east0") // Re-enter without another cast.
	// Carry two hearts through all three rooms, then verify reset refills health.
	move(input.ButtonLeft, 9, 16, 6, "west0")
	romtest.Advance(t, machine, input.ButtonDown, 16)
	romtest.Advance(t, machine, input.ButtonUp, 16)
	romtest.Advance(t, machine, 0, 132)
	hearts = 2
	check(48, 128, "north0")
	move(input.ButtonLeft, 6, 16, 0, "west0")
	cross(16)
	cross(16)
	move(input.ButtonRight, 28, 16, 28, "east0")
	move(input.ButtonUp, 2, 14, 28, "north0")
	transfer(input.ButtonUp, dungeon, 0, 16, "east0")
	// The third defeat comes on the hidden bridge. Held Z must not
	// dismiss the loss screen or carry quest state into a new game.
	move(input.ButtonRight, 16, 16, 16, "east0")
	romtest.Advance(t, machine, input.Button1, 640)
	for col, c := range "YOU LOSE    Z TO RESTART" {
		glyph := 0
		if c != ' ' {
			glyph = int(c-'A') + 1
		}
		romtest.CheckPixels(t, machine, 12, 4+col, func(pixel int) byte { return colors[0][project.Tiles.Tiles[97+glyph][pixel]] })
	}
	romtest.Advance(t, machine, 0, 4)
	romtest.Advance(t, machine, input.Button1, 4)
	room, trail, stones = village, false, false
	hearts, lives = 3, 3
	fruitTaken = false
	tabletRead, passage = false, false
	collected, lit = false, false
	romtest.Advance(t, machine, 0, 50)
	seekPeak()
	peak = machine.FrameNumber()
	check(120, 160, "south0")
	move(input.ButtonUp, 4, 16, 15, "north0")
	move(input.ButtonRight, 16, 16, 31, "east0")
	cross(16)
	move(input.ButtonRight, 15, 16, 11, "east0") // Reset restored both art and collision.
	move(input.ButtonLeft, 11, 16, 0, "west0")
	cross(16)
	move(input.ButtonLeft, 23, 16, 8, "west0")
	move(input.ButtonUp, 3, 14, 8, "north0")
	press()
	readPanel("BRING A BOOK FROM THE HALL")

	// Reset cleared both discoveries. Take the tablet-first route this time.
	closePanel()
	move(input.ButtonRight, 6, 14, 14, "east0")
	move(input.ButtonUp, 3, 11, 14, "north0")
	move(input.ButtonRight, 2, 11, 16, "east0")
	move(input.ButtonUp, 1, 11, 16, "north0")
	press()
	readPanel("TAKE THIS GRIMOIRE")
	press()
	closePanel()
	move(input.ButtonLeft, 2, 11, 14, "west0")
	move(input.ButtonDown, 3, 14, 14, "south0")
	move(input.ButtonLeft, 6, 14, 8, "west0")
	move(input.ButtonUp, 1, 14, 8, "north0")
	press()
	collected = true
	press()
	closePanel()
	move(input.ButtonDown, 2, 16, 8, "south0")
	move(input.ButtonRight, 23, 16, 31, "east0")
	cross(16)
	visitTablet()
	move(input.ButtonRight, 11, 11, 27, "east0")
	move(input.ButtonDown, 3, 14, 27, "south0")
	cast()
	readPanel("VELIS  THE FOURTH KINGDOM")
	lit = true
	closePanel()
	move(input.ButtonUp, 3, 11, 27, "north0")
	move(input.ButtonLeft, 11, 11, 16, "west0")
	move(input.ButtonUp, 1, 11, 16, "north0")
	press()
	readPanel("I CARRIED YOU OUT OF VELIS")
	press()
	readPanel("I ERASED VELIS TO HIDE YOU")
	closePanel()
	check(128, 88, "north0")
	room, trail, stones, collected, lit = village, false, false, false, false

	// Move the spawn east and close a previously walkable road cell.
	project.Placements[0].Column = 17
	project.Environment[19][17].Properties = tilemap.Solid
	encoded, err := json.Marshal(project)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifest, encoded, 0644); err != nil {
		t.Fatal(err)
	}
	machine, err = emulator.NewROMMachine(emulator.DefaultConfig(), romtest.Build(t, manifest))
	if err != nil {
		t.Fatal(err)
	}
	romtest.Advance(t, machine, 0, 50)
	seekPeak()
	peak = machine.FrameNumber()
	check(136, 160, "south0")
	move(input.ButtonUp, 1, 20, 17, "north0")
	move(input.ButtonLeft, 1, 20, 16, "west0")
	move(input.ButtonUp, 1, 19, 16, "north0")
}
