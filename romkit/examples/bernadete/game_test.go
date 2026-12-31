package bernadete_test

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/sound"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

// Keep the controller routes reproducible on an independent emulator. Each step
// uses just one button so the validate-rom helper can play the same input.
func TestBernadete(t *testing.T) {
	const restartPrompt = "PRESS 1 OR 2 TO RESTART"
	example := "."
	workspace := romtest.ReadWorkspace(t, example)
	build := func() []byte {
		t.Helper()
		root := t.TempDir()
		romtest.StageSources(t, example, root, workspace.Sources)
		manifest := filepath.Join(root, romtest.ManifestName)
		romtest.CopyFile(t, filepath.Join(example, romtest.ManifestName), manifest)
		output := filepath.Join(root, "game.sms")
		usage, err := rombuild.BuildWithUsage(manifest, output)
		if err != nil {
			t.Fatal(err)
		}
		image, err := os.ReadFile(output)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%x, %s, RAM %d, stack %d", sha256.Sum256(image), usage, usage.StaticRAMBytes, usage.StackBudgetBytes)
		return image
	}
	rom := build()
	if len(rom) != 256*1024 || !bytes.Equal(rom, build()) {
		t.Fatal("expected identical 256 KiB cartridges")
	}
	for _, route := range []string{"retry", "camera", "patrol", "water", "pickups", "miss", "arena", "boots", "wind", "roof", "direct", "berries"} {
		t.Run(route, func(t *testing.T) {
			if testing.Short() && route != "retry" && route != "camera" {
				t.Skip("full game replay")
			}
			m, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
			if err != nil {
				t.Fatal(err)
			}
			var script strings.Builder
			var controls []byte
			keys := map[input.Button]string{0: "wait", input.Button1: "1", input.Button2: "2", input.ButtonLeft: "left", input.ButtonRight: "right"}
			hold := func(key input.Button, n int) bool {
				fmt.Fprintf(&script, "%s:%d ", keys[key], n)
				controls = append(controls, bytes.Repeat([]byte{^byte(key)}, n)...)
				return romtest.Advance(t, m, key, n)
			}
			wait := func(n int) { hold(0, n) }
			act := func(n int) { hold(input.Button2, 2); wait(n) }
			jump := func() { hold(input.Button1, 1); wait(55) }
			leap := func() { hold(input.Button1, 1); wait(15) }
			doubleJump := func() { leap(); hold(input.Button1, 1); wait(39) }
			hearts := func(n int) {
				t.Helper()
				for i := range 3 {
					pattern := 80
					if i < n {
						pattern = 220
					}
					pat := workspace.Tiles.Tiles[pattern]
					romtest.CheckPixels(t, m, 0, 6+i, func(pixel int) byte { return workspace.Tiles.Palette[pat[pixel]] })
				}
			}
			pose := func(pattern, x, y int) {
				t.Helper()
				if !bernadetePose(m, workspace, pattern, x, y) {
					t.Fatalf("missing pose %d at (%d,%d) on frame %d", pattern, x, y, m.FrameNumber())
				}
			}
			// Check one complete bob against the editable pickup tile.
			floating := func(pattern, left, center int) {
				t.Helper()
				first, prev, highest, lowest := 0, 0, center, center
				for tick := 0; tick <= 128; tick += 8 {
					if tick > 0 {
						wait(8)
					}
					y := center - 3
					for y <= center+3 && !bernadetePose(m, workspace, pattern, left, y) {
						y++
					}
					if y > center+3 || tick > 0 && (y > prev+1 || y < prev-1) {
						t.Fatalf("pickup %d moved from y=%d to %d at tick %d", pattern, prev, y, tick)
					}
					if tick == 0 {
						first = y
					}
					prev, highest, lowest = y, min(highest, y), max(lowest, y)
				}
				if first != prev || highest != center-3 || lowest != center+3 {
					t.Fatalf("pickup %d: start %d, end %d, range %d..%d", pattern, first, prev, highest, lowest)
				}
			}
			// Compare pixels from the completed frame, without reading game RAM.
			text := func(row, col int, want string) {
				t.Helper()
				for i, ch := range want {
					pat := workspace.Tiles.Tiles[48+int(ch)]
					romtest.CheckPixels(t, m, row, col+i, func(pixel int) byte { return workspace.Tiles.Palette[pat[pixel]] })
				}
			}
			borders := func(top, bottom int) {
				t.Helper()
				pat := workspace.Tiles.Tiles[183]
				for _, row := range []int{top, bottom} {
					for col := 2; col < 30; col++ {
						romtest.CheckPixels(t, m, row, col, func(pixel int) byte { return workspace.Tiles.Palette[pat[pixel]] })
					}
				}
			}
			panel := func(want string) {
				t.Helper()
				borders(3, 11)
				text(5, 2+(28-len(want))/2, want)
				text(10, 2, strings.Repeat(" ", 28))
			}
			score := func(points, lives int) {
				t.Helper()
				text(0, 16, fmt.Sprintf("%04d", points))
				text(0, 29, fmt.Sprintf("%02d", lives))
			}
			// The press from the previous scene must not skip the greeting.
			// Each relative walks off the left edge before play starts.
			walkOff := func(name string, person int) {
				t.Helper()
				pose(person, 56, 128)
				pose(0, 16, 144)
				// The visible strip between the left mask and Bernadete.
				edge := func() []byte {
					pixels := m.CompletedFrame().Pixels
					var strip []byte
					for y := 142; y < 160; y++ {
						start := (y*256 + 8) * 3
						strip = append(strip, pixels[start:start+8*3]...)
					}
					return strip
				}
				empty := edge()
				hold(input.Button2, 2)
				wait(7) // Let the borders clear before sampling the walk.
				hold(input.ButtonRight, 20)
				pose(person, 44, 131)
				hold(input.Button1, 12)
				pose(person, 32, 144)
				pose(0, 16, 144)
				wait(30)
				if bytes.Equal(empty, edge()) {
					t.Fatalf("%s never reached the left edge", name)
				}
				pose(0, 16, 144)
				wait(26)
				if !bytes.Equal(empty, edge()) {
					t.Fatalf("%s remained on screen after the walk", name)
				}
				pose(0, 16, 144)
			}
			if !hold(0, 100) {
				t.Fatal("silent opening")
			}
			panel("BERNADETE'S ADVENTURES")
			if route == "retry" {
				hold(input.Button2, 70)
				wait(4)
			} else {
				act(35)
			}
			panel("IN THIS LITTLE TOWN")
			hold(input.Button2, 48)
			wait(6)
			text(0, 2, "1-1")
			borders(2, 6)
			text(3, 4, "GRANDPA: A DOG IS HURT!")
			text(4, 3, "A MAN LOCKED IT IN A CAGE.")
			text(5, 4, "CAN YOU FETCH BANDAGES?")
			garden := func() []byte { return m.CompletedFrame().Pixels[56*256*3 : 96*256*3] }
			rooftops := bytes.Clone(garden())
			walkOff("Grandpa", 186)
			wait(14)
			if !bytes.Equal(rooftops, garden()) {
				t.Fatal("Grandpa's departure replaced the garden")
			}
			text(1, 2, "BANDAGES")
			score(0, 3)
			if route == "camera" {
				// Tapping and holding produce the same 32-frame arc. The last
				// two ascent frames and first descent frame share the peak.
				ascent := [...]int{0, 4, 8, 12, 16, 19, 22, 25, 28, 30, 32, 34, 36, 38, 39, 40, 40}
				header := bytes.Clone(m.CompletedFrame().Pixels[:16*256*3])
				for _, held := range []input.Button{0, input.Button1} {
					hold(input.Button1, 1)
					hold(held, 1) // The last grounded frame is still being displayed.
					for tick := 1; tick <= 32; tick++ {
						hold(held, 1)
						if !bytes.Equal(m.CompletedFrame().Pixels[:len(header)], header) || !bytes.Equal(garden(), rooftops) {
							t.Fatalf("single jump moved the scenery or HUD at frame %d", m.FrameNumber())
						}
						pose(65, 164, 154)
						if tick == 32 {
							pose(0, 16, 144)
						} else {
							pose(8, 16, 144-ascent[min(tick, 32-tick)])
						}
					}
					wait(3)
					pose(0, 16, 144)
				}
				return
			}
			if route == "pickups" {
				floating(64, 92, 120-16)
			}
			if route == "patrol" {
				for _, left := range []int{164, 172, 180} {
					pose(65, left, 154)
				}
				// Follow both wings out and back with a stationary camera.
				beetle := func(tile, left int) {
					pose(tile, left, 146)
					pose(tile+1, left+8, 146)
				}
				wait(1)
				beetle(69, 121)
				wait(8)
				beetle(73, 125)
				wait(40)
				beetle(69, 107)
				wait(32)
				beetle(69, 121)
				hold(input.ButtonRight, 50)
				wait(7)
				hearts(2)
				wait(75)
				hearts(2)
				score(0, 3)
				return
			}
			// Clear the first beetle and the three tips beyond it from X 96.
			firstBank := func() {
				hold(input.Button1, 1)
				hold(input.ButtonRight, 28)
				wait(34)
				hold(input.Button1, 1)
				hold(input.ButtonRight, 27)
				wait(34)
			}
			if route == "water" {
				// Walk over the hill, clear both hazards, then walk off the bank.
				hold(input.ButtonRight, 20)
				wait(4)
				pose(0, 56, 128)
				hold(input.ButtonRight, 16)
				firstBank()
				hearts(3)
				hold(input.ButtonRight, 13)
				// The upper playfield includes the entire old panel area.
				scenery := func() []byte { return m.CompletedFrame().Pixels[16*256*3 : 96*256*3] }
				bank := bytes.Clone(scenery())
				wait(36)
				if !bytes.Equal(bank, scenery()) {
					t.Fatal("life loss replaced the water crossing")
				}
				hearts(0)
				score(0, 2)
				// Button presses cannot skip the tune or the two-second lock.
				frozen := bytes.Clone(m.CompletedFrame().Pixels)
				if !hold(input.Button2, 12) {
					t.Fatal("silent life-loss tune")
				}
				wait(40)
				if hold(input.Button1, 20) || hold(input.ButtonRight, 20) || hold(0, 7) {
					t.Fatal("music resumed during the retry lock")
				}
				if !bytes.Equal(frozen, m.CompletedFrame().Pixels) {
					t.Fatal("water crossing moved during the lock")
				}
				// Carry Jump across the end of the lock, then release it
				// and move. Only a new press can leave the frozen map.
				if hold(input.Button1, 12) {
					t.Fatal("music resumed as the prompt appeared")
				}
				text(1, 4, restartPrompt)
				if hold(input.Button1, 48) || hold(input.ButtonRight, 30) || hold(0, 30) {
					t.Fatal("music resumed before restart")
				}
				text(1, 4, restartPrompt)
				if !bytes.Equal(frozen[16*256*3:], m.CompletedFrame().Pixels[16*256*3:]) {
					t.Fatal("restart prompt changed the playfield")
				}
				hold(input.Button1, 24)
				wait(6)
				pose(0, 16, 144)
				hearts(3)

				// Fall short of the opposite shore with all hearts intact.
				hold(input.ButtonRight, 36)
				firstBank()
				hold(input.Button1, 1)
				hold(input.ButtonRight, 22)
				wait(85)
				text(1, 2, "BANDAGES")
				hearts(0)
				score(0, 1)
				wait(165)
				text(1, 4, restartPrompt)
				act(24)
				pose(0, 16, 144)
				hearts(3)

				// Jump through both ledges, then fall from the high one.
				hold(input.ButtonRight, 36)
				hold(input.Button1, 1)
				hold(input.ButtonRight, 20)
				wait(35)
				pose(0, 104, 112)
				hold(input.Button1, 1)
				hold(input.ButtonRight, 20)
				wait(20)
				pose(0, 104, 88)
				hold(input.ButtonRight, 28)
				wait(84)
				text(1, 2, "BANDAGES")
				hearts(0)
				score(0, 0)
				wait(120)
				panel("GAME OVER")
				text(9, 4, restartPrompt)
				hold(input.Button1, 100)
				panel("BERNADETE'S ADVENTURES")
				score(0, 3)
				return
			}
			if route == "retry" {
				for lives := 2; lives >= 0; lives-- {
					hearts(3)
					hold(input.ButtonRight, 36)
					jump()
					if lives == 0 {
						// All three jumps over the same berry should produce one cue.
						checkBernadeteMusic(t, rom, controls, workspace.Sound,
							map[string]int{"Berry pop": 1, "Boss hit": 2, "Player hit": 6, "Life lost": 2}, "Berry Lane")
					}
					score(100, lives+1)
					// Drop through the platform to defeat the beetle on each life.
					hold(input.Button1, 1)
					hold(input.ButtonRight, 14)
					act(36)
					hearts(3)
					pose(0, 104, 144)
					// The first tip takes one heart per contact. Recoil
					// moves her 30 pixels left. Let the blink wear off.
					hold(input.ButtonRight, 18)
					wait(10)
					hearts(2)
					pose(8, 104, 132)
					wait(65)
					hold(input.ButtonRight, 15)
					wait(75)
					hearts(1)
					score(100, lives+1)
					hold(input.ButtonRight, 15)
					wait(53)
					hearts(0)
					score(100, lives)
					text(1, 2, "BANDAGES")
					wait(120)
					if lives > 0 {
						text(1, 4, restartPrompt)
						if hold(0, 30) {
							t.Fatal("music continued at restart prompt")
						}
						act(24)
						pose(0, 16, 144)
					}
				}
				panel("GAME OVER")
				if hold(0, 5) {
					t.Fatal("music continued after Game Over")
				}
				act(100)
				panel("BERNADETE'S ADVENTURES")
				hearts(3)
				score(0, 3)
				return
			}

			// Jump in place under optional fruit and keep moving for the other jumps.
			goals := []string{"", "", "CAGE OPEN. PAW BANDAGED!", "", "", "UNCLE CAUGHT THE BASKET!", "", "FIRST CAT SAFE!", "YOU SAVED THE SECOND CAT!", "", "", "DOT IS WELL!"}
			points := 0
			for phase := range goals {
				t.Logf("phase %d at frame %d", phase+1, m.FrameNumber())
				text(0, 2, fmt.Sprintf("%d-%d", phase/3+1, phase%3+1))
				if phase == 3 {
					borders(2, 5)
					text(3, 2, "UNCLE: MY HEN IS UP A TREE!")
					text(4, 5, "BERNADETE: I CAN JUMP!")
					score(points, 3+points/1000)
					walkOff("Uncle", 190)
					text(1, 2, "DOUBLE JUMP FOR GRAIN. 2 GET")
				} else if phase == 6 {
					borders(2, 6)
					text(3, 4, "GRAMMA: CAN YOU HELP ME?")
					text(4, 4, "TWO CATS WERE LEFT ALONE")
					text(5, 5, "INSIDE THE WAREHOUSE.")
					score(points, 3+points/1000)
					walkOff("Gramma", 82)
					text(1, 3, "2 AT HOOK > 2 CLIMB STAIRS")
				}
				if phase == 9 {
					borders(2, 6)
					text(3, 5, "AUNT: I FOUND A STRAY!")
					text(4, 10, "THIS IS DOT.")
					text(5, 8, "FIND HER PILLS!")
					walkOff("Aunt", 325)
					text(1, 4, "COLLECT THE PILLS    0/3")
				}
				x := 24
				walk := func(to int) {
					if to > x {
						hold(input.ButtonRight, (to-x)/2)
					} else if to < x {
						hold(input.ButtonLeft, (x-to)/2)
					}
					x = to
				}
				if phase == 7 {
					text(1, 4, "JUMP THE GAPS > CHIMNEY")
					berry := func() {
						if route == "berries" {
							doubleJump()
							points += 100
							score(points, 3+points/1000)
						}
					}
					cross := func(to, settle int) {
						hold(input.Button1, 1)
						walk(to)
						wait(settle)
					}
					if route == "roof" {
						// Both brick sides block a walk. Clear the chimney from
						// the left, walk back into it, then fall off the roof.
						hold(input.ButtonRight, 32)
						wait(4)
						pose(0, 46, 144)
						hold(input.ButtonLeft, 11)
						x = 32
						cross(96, 24)
						hold(input.ButtonLeft, 12)
						wait(4)
						pose(12, 80, 144)
						hold(input.ButtonRight, 34)
						wait(50)
						hearts(0)
						score(3500, 5)
						wait(115)
						text(1, 4, restartPrompt)
						act(25)
						pose(0, 16, 144)
						hearts(3)
						x = 24
					}
					walk(32)
					cross(96, 24)
					berry()
					walk(142)
					cross(204, 12) // One jump spans the first hole.
					pose(0, 104, 144)
					cross(264, 14)
					walk(272)
					berry()
					walk(288)
					cross(352, 24)
					walk(376)
					wait(2)
					if route == "roof" {
						// The same jump falls short at the 80-pixel opening.
						cross(436, 60)
						hearts(0)
						score(3500, 4)
						wait(115)
						text(1, 4, restartPrompt)
						hold(input.Button1, 2)
						wait(25)
						hearts(3)
						score(3500, 4)
						pose(0, 16, 144)
						t.Logf("roof retry at frame %d, route %s", m.FrameNumber(), script.String())
						return
					}
					hold(input.Button1, 1)
					walk(406)
					cross(472, 16)
					pose(0, 104, 144)
					walk(486)
					cross(544, 16)
					berry()
					walk(558)
					wait(24)
					x = 128 // Close-up at the base of the chimney.
					text(1, 2, "CLIMB! 2 RESCUE CAT    00/10")
					pose(0, 120, 144)
					for i, to := range []int{166, 120, 82, 128, 166, 120, 82, 128, 166, 120} {
						// A short hop followed by a double jump climbs a pair.
						if i%2 == 1 {
							hold(input.Button1, 1)
							if to > x {
								walk(x + 30)
							} else {
								walk(x - 30)
							}
						}
						if i == 1 {
							// At the crest the planks move down six pixels on
							// screen while the counter stays in the header.
							cross(to, 5)
							pose(86, 112, 72+6)
							pose(86, 160, 128+6)
							text(1, 25, "01/10")
							wait(77)
						} else {
							cross(to, 82)
						}
						text(1, 25, fmt.Sprintf("%02d/10", i+1))
						y := 112
						if i%2 == 1 {
							y = 88
						}
						if i == 9 {
							y = 56
						}
						pattern := 0
						if to == 120 || to == 82 {
							pattern = 12
						}
						pose(pattern, to-8, y)
					}
					hearts(3)
					act(40)
					borders(12, 14)
					text(1, 8, goals[phase])
					text(13, 2, "LAST CAT BEHIND THE SORTER!")
					if !bernadetePose(m, workspace, 36, 132, 56) && !bernadetePose(m, workspace, 236, 132, 56) {
						t.Fatal("first cat missing from the chimney")
					}
					points += 500
					score(points, 3+points/1000)
					act(35)
					text(1, 2, "LAST CAT BEHIND THE SORTER!")
					continue
				}
				rock := func(offset int) {
					if phase%3 == 1 {
						walk(offset + 32)
						hold(input.Button1, 1)
						walk(offset + 80)
						wait(18)
					}
				}
				crossWater := func(offset int) {
					walk(offset + 216)
					hold(input.Button1, 1)
					walk(offset + 260)
					wait(18)
				}
				if route == "boots" && phase == 1 {
					// Walking into the boulder stops at the top of the slope.
					hold(input.ButtonRight, 20)
					wait(5)
					pose(0, 46, 130)
					hold(input.ButtonLeft, 15)
				}
				rock(0)
				for j, pos := range []int{96, 272, 448} {
					if j == 1 {
						crossWater(0)
					}
					walk(pos)
					if route == "pickups" && phase == 0 && j != 0 {
						wait(4)
						floating(64, 108, 120-16)
					}
					if route == "berries" {
						if phase >= 3 && j == 1 {
							doubleJump()
						} else {
							jump()
						}
						points += 100
						score(points, 3+points/1000)
					}
					if j == 0 {
						firstBank()
						x = 206
					} else if j == 1 {
						rock(256)
						walk(346)
						hold(input.Button1, 1)
						walk(404)
						wait(34)
						// Delay moving over the second beetle to pass under
						// the last berry on a run without fruit.
						hold(input.Button1, 1)
						wait(7)
						walk(448)
						wait(12)
					}
				}
				remaining := 3
				if phase >= 9 && route == "berries" {
					remaining--
				} // One sensor hit in 3–3.
				hearts(remaining)
				wait(6)
				crossWater(256)
				if phase == 9 {
					// First and last are over the path. Jump from the hill
					// for the middle capsule before heading for the third.
					hold(input.ButtonRight, 24)
					wait(10)
					text(1, 25, "1/3")
					hold(input.Button1, 1)
					hold(input.ButtonRight, 16)
					wait(35)
					text(1, 25, "2/3")
					hold(input.ButtonRight, 38)
					wait(60)
					pose(320, 196, 120)
					text(1, 25, "3/3")
					points += 500
					score(points, 3+points/1000)
					wait(280)
					continue
				}
				if phase == 10 {
					rock(512)
					walk(662)
					wait(6)
					text(1, 6, "DOT TO VET. 2 ENTER")
					pose(324, 204, 152)
					for n := 0; n < 2; n++ {
						if !bernadetePose(m, workspace, 308, 172, 144) && !bernadetePose(m, workspace, 312, 172, 144) {
							t.Fatal("Dot did not follow Bernadete to the vet")
						}
						wait(16)
					}
					act(42)
					points += 500
					score(points, 3+points/1000)
					continue
				}
				if phase%3 == 2 {
					walk(528)
					// Hold action throughout the walk-in. Neither movement
					// nor the dialogue may be skipped by a buffered press.
					hold(input.Button2, 32)
					pose(4, 98, 144)
					switch phase {
					case 2:
						pose(75, 238, 151) // Keeper's leading and trailing boots.
						pose(76, 246, 151)
					case 5:
						pose(48, 238, 103)
					case 8:
						pose(52, 166, 119)
					}
					backdrop := func() []byte { return m.CompletedFrame().Pixels[16*256*3 : 96*256*3] }
					scenery := bytes.Clone(backdrop())
					hold(input.Button2, 48)
					wait(6)
					x = 544 // The walk-in covers the last sixteen pixels.
					intro := func(name, warning, reply string, pattern, left, top, delay int) {
						t.Helper()
						pose(0, 104, 144)
						pose(pattern, left, top)
						text(1, 2+(28-len(name))/2, name)
						borders(2, 5)
						text(3, 2+(28-len(warning))/2, warning)
						text(4, 2+(28-len(reply))/2, reply)
						if !bytes.Equal(scenery[32*256*3:], backdrop()[32*256*3:]) {
							t.Fatal("map changed during boss dialogue")
						}
						act(delay)
						if !bytes.Equal(scenery, backdrop()) {
							t.Fatal("dialogue did not restore the map")
						}
					}
					if phase == 11 {
						intro("GIANT TICK", "TICK: SHE IS MINE!", "LET DOT GO!", 292, 184, 128, 40)
						pose(296, 200, 128)
						pose(300, 184, 144)
						pose(304, 200, 144)
						fan := func(center int) {
							t.Helper()
							pose(321, center-40, 140)
							pose(321, center+32, 140)
							pose(321, center-22, 122)
							pose(321, center+14, 122)
							pose(321, center-4, 104)
						}
						dodge := func() {
							hold(input.Button1, 1)
							wait(14)
							hold(input.Button1, 1)
						}
						for hit := 1; hit <= 3; hit++ {
							// Jump each low shot. Double jump over both crossings.
							hold(input.Button1, 1)
							wait(4)
							fan(200)
							wait(55)
							dodge()
							wait(4)
							pose(292, 118, 113)
							pose(329, 118, 137)
							pose(330, 142, 137)
							wait(53)
							hold(input.Button1, 1)
							wait(12)
							fan(56)
							wait(40)
							dodge()
							wait(80)
							hold(input.Button1, 1)
							wait(4)
							fan(200)
							wait(47)
							hearts(remaining)
							pose(316, 192, 144)
							hold(input.ButtonRight, 44)
							wait(6)
							leap()
							act(8)
							if hit < 3 {
								hold(input.ButtonLeft, 44)
								wait(26)
								text(1, 27, fmt.Sprintf("%d/3", hit))
							}
						}
						wait(180)
						text(1, 8, "GET THE COLLAR!")
						hold(input.ButtonLeft, 32)
						wait(65)
						borders(2, 4)
						text(3, 7, "A COLLAR FOR DOT!")
						pose(322, 128, 110)
						wait(300)
						hold(input.ButtonRight, 47)
						wait(6)
						text(1, 8, "2 TAKE DOT HOME")
						hold(input.Button2, 64)
						wait(16)
						borders(2, 4)
						text(1, 10, goals[phase])
						text(3, 6, "THANK YOU BERNADETE!")
						if !bernadetePose(m, workspace, 308, 200, 144) && !bernadetePose(m, workspace, 312, 200, 144) {
							t.Fatal("Dot missing from clinic rescue")
						}
						points += 500
						score(points, 3+points/1000)
						act(55)
						continue
					}
					switch phase {
					case 2:
						intro("THE CAGE KEEPER", "KEEPER: YOU CANNOT PASS!", "BERNADETE: LET HIM GO!", 44, 232, 144, 28)
						if route == "arena" {
							walk(536)
							wait(44)
							// The keeper catches a late leftward jump. Holding
							// left still sends Bernadete up and to the right.
							hold(input.Button1, 1)
							wait(1)
							hold(input.ButtonLeft, 8)
							hearts(2)
							pose(20, 108, 126)
							hold(input.ButtonLeft, 90)
							wait(15)
							pose(12, 8, 144)
							hold(input.ButtonRight, 176)
							wait(13)
							pose(0, 240, 144)
							hearts(1)
							return
						}
						// Jump onto the right platform. Sample both arcs of
						// each double jump and the single jump from center.
						walk(552)
						hold(input.Button1, 1)
						walk(600)
						checkKeeper := func(after, center, height int) {
							t.Helper()
							wait(after)
							// The keeper follows the same slope as Bernadete.
							height += max(0, min(16, center-120, 168-center))
							pose(44, center-8, 144-height)
							text(1, 27, "0/3")
						}
						// Check the midpoint and the very next frame so
						// a four-pixel step every other frame cannot pass.
						checkKeeper(17, 128, 0)
						checkKeeper(1, 126, 0)
						checkKeeper(55, 16, 0)
						pose(0, 160, 112)
						checkKeeper(28, 72, 32)
						checkKeeper(12, 96, 24)
						checkKeeper(30, 156, 60)
						checkKeeper(42, 240, 0)
						checkKeeper(56, 128, 0)
						checkKeeper(28, 72, 32)
						checkKeeper(28, 16, 0)
						checkKeeper(112, 240, 0)
						wait(20)
						hold(input.Button1, 1)
						checkKeeper(7, 184, 32)
						checkKeeper(12, 160, 24)
						checkKeeper(30, 100, 60)
						checkKeeper(42, 16, 0)
						checkKeeper(112, 240, 1) // First breath.
						pose(248, 232, 123)
						wait(19)
						hearts(3)
						if route == "miss" {
							// Miss beside the keeper, press on the ground,
							// drop too low and jump without attacking.
							walk(652)
							leap()
							act(16)
							walk(672)
							act(3)
							hold(input.Button1, 2)
							act(10)
							hold(input.Button1, 1)
							wait(35)
							text(1, 27, "0/3")
							// The opening expires. Drop on the moving keeper
							// and hold the action button through his attack.
							hold(input.Button1, 5)
							hold(input.Button2, 65)
							text(1, 27, "0/3")
							wait(150)
							text(1, 2, "DODGE!")
							wait(350)
							hearts(0)
							score(1000, 3)
							text(1, 4, restartPrompt)
							act(24)
							text(0, 2, "1-3")
							pose(0, 16, 144)
							hearts(3)
							return
						}
						walk(672)
						wait(4)
					case 5:
						intro("THE NORTH WIND", "WIND: I WILL BLOW YOU AWAY!", "BERNADETE: I CAN JUMP!", 48, 232, 104, 22)
						if route == "wind" {
							// A seated drop into the moving cloud costs a heart.
							// The first volley passes during recoil protection.
							wait(12)
							leap()
							leap()
							act(2)
							pose(252, 104, 66+6)
							wait(15)
							hearts(2)
							text(1, 27, "0/3")
							wait(191)
							// The return volley reaches her before the cloud.
							pose(0, 74, 144)
							pose(212, 96, 140)
							pose(48, 164, 104)
							hearts(2)
							wait(20)
							hearts(1)
							text(1, 27, "0/3")
							return
						}
					case 8:
						intro("THE RUNAWAY SORTER", "SORTER: STAND CLEAR!", "BERNADETE: THE CATS NEED ME!", 52, 160, 120, 68)
						hold(input.Button1, 1)
						wait(111)
						hold(input.Button1, 1)
						wait(65)
						walk(600)
					}
					for hit := 1; hit <= 3; hit++ {
						if phase == 5 {
							// Each 112-frame pass ends in a low throw. Jump the
							// faster leaves, then land before the cloud arrives.
							if hit == 1 {
								wait(108)
							} else {
								wait(59)
							}
							for turn := range 6 {
								left, direction, delay, frame := 8, 1, 12, 214
								if turn%2 == 1 {
									left, direction, delay, frame = 232, -1, 20, 212
								}
								pose(48, left, 136)
								wait(8)
								pose(frame, left+direction*32, 140)
								wait(delay - 8)
								hold(input.Button1, 1)
								wait(36 - delay - 1)
								pose(212, left+direction*144, 140)
								text(1, 27, fmt.Sprintf("%d/3", hit-1))
								if turn < 5 {
									wait(112 - 36)
								}
							}
							wait(19)
							if bernadetePose(m, workspace, 248, 232, 106) {
								t.Fatal("wind opened before the final leaves cleared")
							}
							wait(1)
							pose(248, 232, 106)
							pose(48, 232, 126)
							hearts(3)
							wait(4)
							walk(672)
						}
						wait(4)
						text(1, 27, fmt.Sprintf("%d/3", hit-1))
						leap()
						act(2)
						pose(252, x-432-8, 106)
						text(1, 27, fmt.Sprintf("%d/3", hit-1))
						wait(12)
						text(1, 27, fmt.Sprintf("%d/3", hit))
						score(points, 3+points/1000)
						hearts(3)
						if hit == 3 {
							break
						}
						// Each new opening needs another successful dodge.
						switch phase {
						case 2:
							wait(2)
							if bernadetePose(m, workspace, 44, 232, 146) {
								t.Fatal("keeper did not blink on impact")
							}
							wait(4)
							pose(44, 232, 146)
							act(15) // A second press on the bounce cannot score.
							hold(input.Button1, 1)
							walk(600)
							wait(445)
							hold(input.Button1, 1)
							wait(222)
							walk(672)
							wait(4)
						case 5:
							wait(24)
							walk(544)
						case 8:
							wait(34)
							hold(input.Button1, 1)
							wait(111)
							hold(input.Button1, 1)
							wait(92)
						}
					}
					wait(38)
					switch phase {
					case 2:
						// Follow the keeper across the sky and below the floor.
						pose(44, 156, 66)
						wait(31)
						pose(44, 120, 156)
						wait(21)
						pose(0, 232, 144)
						text(1, 3, "WALK TO THE SPRING BOOTS!")
						if route == "boots" {
							// Pressing jump twice still gives one ordinary jump.
							leap()
							hold(input.Button1, 1)
							wait(22)
							pose(0, 232, 144)
							floating(79, 120, 128)
							floating(79, 128, 128)
						}
						walk(580)
						wait(8)
						text(1, 3, "WALK TO THE SPRING BOOTS!")
						// The treetops and middle platform stay in place while
						// the instructions appear above them, without a panel.
						yard := func() []byte { return m.CompletedFrame().Pixels[48*256*3 : 104*256*3] }
						trees := bytes.Clone(yard())
						walk(568)
						wait(40)
						text(1, 5, "YOU WON SPRING BOOTS!")
						borders(2, 5)
						text(3, 8, "PRESS 1 TO JUMP.")
						text(4, 2, "PRESS AGAIN TO DOUBLE JUMP!")
						pose(79, 128, 112)
						pose(79, 136, 112)
						if !bytes.Equal(trees, yard()) {
							t.Fatal("boot instructions replaced the arena")
						}
						act(251)
						text(4, 2, "PRESS AGAIN TO DOUBLE JUMP!")
						wait(26)
						text(1, 3, "DOUBLE JUMP! 2 OPENS CAGE")
						score(points, 3+points/1000)
					case 5:
						text(1, 7, "WALK TO THE ROPE!")
						pose(48, 128, 44)
						wait(27)
						pose(48, 120, 156)
						wait(35)
						floating(210, 120, 128)
						walk(580)
						wait(12)
						text(1, 7, "WALK TO THE ROPE!")
						sky := func() []byte { return m.CompletedFrame().Pixels[40*256*3 : 88*256*3] }
						trees := bytes.Clone(sky())
						walk(568)
						wait(60)
						borders(2, 4)
						text(3, 8, "YOU WON A ROPE!")
						pose(210, 128, 110)
						if !bytes.Equal(trees, sky()) {
							t.Fatal("rope pickup replaced the orchard")
						}
						wait(220)
						borders(2, 4)
						text(3, 8, "YOU WON A ROPE!")
						wait(65)
						text(1, 4, "2 FEED HEN. 2 LOWER HER.")
						// The hen must already be flapping on the upper branch
						// before Bernadete moves or presses the feed button.
						first, second := 32, 232
						if bernadetePose(m, workspace, 232, 208, 32) {
							first, second = second, first
						}
						pose(first, 208, 32)
						wait(16)
						pose(second, 208, 32)
					case 8:
						// The sorter hops to the middle of the hill and falls
						// through the floor. Its cloak waits there until contact.
						text(1, 7, "WALK TO THE CLOAK!")
						pose(52, 120, 66)
						wait(31)
						pose(52, 120, 156)
						wait(21)
						floating(88, 120, 128)
						walk(580)
						wait(12)
						text(1, 7, "WALK TO THE CLOAK!")
						wall := func() []byte { return m.CompletedFrame().Pixels[48*256*3 : 88*256*3] }
						warehouse := bytes.Clone(wall())
						walk(568)
						wait(60)
						borders(2, 4)
						text(3, 5, "YOU WON INVISIBILITY!")
						pose(88, 128, 110)
						if !bytes.Equal(warehouse, wall()) {
							t.Fatal("cloak pickup replaced the warehouse")
						}
						// Holding through the fanfare must not activate the cloak.
						hold(input.Button2, 310)
						wait(4)
						text(1, 4, "2  HIDE BEFORE THE BEAM")
						pose(72, 172, 152)
						beam := workspace.Tiles.Tiles[218]
						for row := 12; row < 19; row++ {
							romtest.CheckPixels(t, m, row, 22, func(pixel int) byte { return workspace.Tiles.Palette[beam[pixel]] })
						}
						if !bernadetePose(m, workspace, 40, 208, 144) && !bernadetePose(m, workspace, 240, 208, 144) {
							t.Fatal("second cat missing behind the sensor")
						}
						if route == "berries" {
							// Walk into the live beam and recover on the map.
							walk(624)
							wait(78)
							x = 594
							hearts(2)
							text(1, 4, "2  HIDE BEFORE THE BEAM")
							pose(72, 164, 152)
						}
						warehouse = bytes.Clone(wall())
						act(35)
						text(1, 7, "2  RESCUE THE CAT")
						if !bytes.Equal(warehouse, wall()) {
							t.Fatal("using the cloak replaced the warehouse")
						}
					}
				}
				rock(512)
				if phase == 4 || phase == 5 {
					walk(626)
					doubleJump()
					leap()
					hold(input.Button1, 1)
				}
				if phase == 6 {
					walk(610)
					act(86)
					x = 640 // The rope drops her beside the stairs.
					pose(0, 168, 40)
					for i, pattern := range []int{256, 256, 256, 258} {
						pat := workspace.Tiles.Tiles[pattern]
						romtest.CheckPixels(t, m, 6-i, 25+i, func(pixel int) byte { return workspace.Tiles.Palette[pat[pixel]] })
					}
					score(points, 3+points/1000)
					walk(662)
					wait(6)
					act(30)
					text(0, 2, "3-1")
					points += 500
					score(points, 3+points/1000)
					wait(50)
					pose(0, 16, 144)
					continue
				}
				walk(662)
				if route == "boots" && phase == 2 {
					// Holding, or pressing one tick early and holding
					// through the crest, must leave the cage out of reach.
					hold(input.Button1, 56)
					act(35)
					text(1, 3, "DOUBLE JUMP! 2 OPENS CAGE")
					hold(input.Button1, 1)
					wait(10)
					hold(input.Button1, 45)
					act(35)
					text(1, 3, "DOUBLE JUMP! 2 OPENS CAGE")
					score(1000, 4)
					// The same takeoff can produce a low double jump or clear
					// the cage. Track the clouds above the player's highest pose.
					const stride = 256 * 3
					start := m.CompletedFrame().Pixels
					header := bytes.Clone(start[:16*stride])
					clouds := bytes.Clone(start[24*stride : 64*stride])
					checkJump := func(second, crestY int, want []int) {
						t.Helper()
						motion := []int{0}
						crest := false
						for tick := range second + 44 {
							if tick == 0 || tick == second || tick == second+14 {
								hold(input.Button1, 1) // A third press must not add height.
							} else {
								wait(1)
							}
							pixels := m.CompletedFrame().Pixels
							top := bytes.Index(pixels, clouds)
							if !bytes.Equal(pixels[:16*stride], header) || top < 0 || top%stride != 0 {
								t.Fatalf("lost the HUD or clouds at frame %d", m.FrameNumber())
							}
							crest = crest || bernadetePose(m, workspace, 8, 190, crestY)
							lift := top/stride - 24
							if lift != motion[len(motion)-1] {
								motion = append(motion, lift)
							}
						}
						if !crest {
							t.Fatalf("second press at %d never reached y=%d", second, crestY)
						}
						if !slices.Equal(motion, want) {
							t.Fatalf("second press at %d moved the camera %v, want %v", second, motion, want)
						}
					}
					checkJump(30, 144-48, []int{0})
					pose(0, 190, 144)
					checkJump(12, 144-76+6, []int{0, 2, 4, 6, 4, 2, 0})
					pose(0, 190, 80)
				} else if phase == 2 {
					// Press again at the crest. Account for the six-pixel camera lift.
					leap()
					leap()
					wait(2) // Let the second crest reach the completed frame.
					pose(8, 190, 144-80+6)
					wait(22)
				} else if phase == 3 {
					doubleJump()
				}
				if phase == 4 {
					// Landing at the fork starts the next map without Button 2.
					wait(30)
					text(0, 2, "2-3")
					text(1, 2, "REACH THE CHICKEN FOR UNCLE")
					pose(0, 16, 144)
					points += 500
					score(points, 3+points/1000)
					continue
				}
				if phase == 5 {
					wait(30)
				}
				wait(6)
				if phase == 0 || phase == 1 || phase == 3 {
					item, elevation := 66+phase, 0 // Bandages or cage key.
					if phase == 3 {
						item, elevation = 68, 64 // The grain is on a ledge.
					}
					if route == "pickups" {
						floating(item, 204, 152-16-elevation)
					}
					// One press starts the fanfare. The item and the player stay
					// on the map even through repeated input during the pause.
					act(38)
					pose(item, 194, 120-elevation)
					pose(0, 190, 144-elevation)
					points += 500
					score(points, 3+points/1000)
					hold(input.Button1, 20)
					hold(input.Button2, 18)
					hold(input.ButtonRight, 10)
					wait(210) // 298 frames from the initial press.
					pose(item, 194, 120-elevation)
					pose(0, 190, 144-elevation)
					wait(20)
					pose(0, 16, 144)
					score(points, 3+points/1000)
					if route == "pickups" && phase == 3 {
						return
					}
					continue
				}
				switch phase {
				case 2:
					yard := func() []byte { return m.CompletedFrame().Pixels[40*256*3 : 80*256*3] }
					rooftops := bytes.Clone(yard())
					hold(input.Button2, 64) // Opening the cage must not also dismiss the dialogue.
					text(1, 4, goals[phase])
					borders(2, 4)
					text(3, 4, "GRANDPA: HE IS SAFE NOW!")
					pose(0, 190, 80)
					pose(186, 228, 144)
					pose(228, 212, 144)
					wait(16)
					pose(28, 212, 144)
					wait(18)
					if !bytes.Equal(rooftops, yard()) {
						t.Fatal("dog rescue dialogue replaced the yard")
					}
				case 5:
					// The message sits below the high branch. The trees below
					// it stay still through feeding and the basket descent.
					rows := func(top, bottom int) []byte {
						return m.CompletedFrame().Pixels[top*256*3 : bottom*256*3]
					}
					orchard := bytes.Clone(rows(88, 140))
					behind := bytes.Clone(rows(56, 88))
					hold(input.Button2, 36)
					wait(1)
					text(1, 5, "2  LOWER HER TO UNCLE")
					borders(7, 9)
					text(8, 7, "SHE ATE THE GRAIN!")
					score(points, 3+points/1000)
					pose(0, 190, 32)
					if !bytes.Equal(orchard, rows(88, 140)) {
						t.Fatal("feeding replaced the orchard")
					}
					// Bernadete overlaps the hen. Only the wing should move.
					wing := bytes.Clone(rows(32, 48))
					wait(16)
					pose(0, 190, 32)
					if bytes.Equal(wing, rows(32, 48)) {
						t.Fatal("hen stopped flapping while eating")
					}
					act(19)
					if !bytes.Equal(behind, rows(56, 88)) {
						t.Fatal("feeding dialogue did not restore the branches")
					}
					text(1, 5, "2  LOWER HER TO UNCLE")
					hold(input.Button2, 99)
					wait(1)
					text(1, 4, goals[phase])
					borders(7, 10)
					text(8, 6, "THANK YOU BERNADETE!")
					text(9, 6, "1000 POINTS  +1 LIFE")
					pose(0, 190, 32)
					pose(190, 224, 144)
					pose(232, 200, 142)
					wait(16)
					pose(32, 200, 142)
					if !bytes.Equal(orchard, rows(88, 140)) {
						t.Fatal("basket dialogue replaced the orchard")
					}
				case 8:
					pose(24, 190, 144)
					wall := func() []byte { return m.CompletedFrame().Pixels[48*256*3 : 128*256*3] }
					warehouse := bytes.Clone(wall())
					hold(input.Button2, 64)
					text(1, 3, goals[phase])
					borders(2, 5)
					text(3, 6, "BOTH CATS ARE SAFE!")
					text(4, 6, "THANK YOU BERNADETE!")
					pose(0, 184, 144)
					first, second := 40, 240
					if bernadetePose(m, workspace, second, 200, 144) {
						first, second = second, first
					}
					pose(first, 200, 144)
					wait(16)
					pose(second, 200, 144)
					if !bytes.Equal(warehouse, wall()) {
						t.Fatal("second cat dialogue replaced the warehouse")
					}
				}
				if route == "boots" && phase == 2 {
					score(1500, 4)
					return
				}
				points += 500
				score(points, 3+points/1000)
				if phase == 2 || phase == 5 || phase == 8 {
					// Holding through the map change must not skip the greeting.
					hold(input.Button2, 48)
					wait(6)
				} else {
					act(35)
				}
			}
			panel("EVERYONE IS HOME!")
			score(points, 3+points/1000)
			pops := 10 // Eight goals and the two individual pill chimes.
			playerHits := 0
			if route == "berries" {
				pops += 36
				playerHits = 1
			}
			checkBernadeteMusic(t, rom, controls, workspace.Sound,
				map[string]int{"Berry pop": pops, "Boss hit": 12, "Player hit": playerHits, "Found it": 8},
				"Berry Lane", "Stand Fast", "Berry Lane",
				"Branch Hop", "Stand Fast", "Branch Hop",
				"Soft Paws", "Stand Fast", "Soft Paws",
				"Berry Lane", "Stand Fast", "Berry Lane", "Home Again")
			t.Logf("frame %d, score %d, route %s", m.FrameNumber(), points, script.String())
			// The reunion is stationary. All five animals must change
			// pose in 16 frames and return to their first pose in 32.
			pets := func() [5][]byte {
				frame := m.CompletedFrame()
				var crops [5][]byte
				for i, at := range [][2]int{{40, 144}, {68, 144}, {178, 112}, {206, 112}, {210, 144}} {
					for row := range 16 {
						start := 3 * ((at[1]+row)*int(frame.Width) + at[0])
						crops[i] = append(crops[i], frame.Pixels[start:start+48]...)
					}
				}
				return crops
			}
			first := pets()
			wait(16)
			second := pets()
			wait(16)
			third := pets()
			for i, name := range []string{"dog", "chicken", "rooftop cat", "loft cat", "Dot"} {
				if bytes.Equal(first[i], second[i]) || !bytes.Equal(first[i], third[i]) {
					t.Errorf("%s did not loop through two poses", name)
				}
			}
			act(100)
			panel("BERNADETE'S ADVENTURES")
			score(0, 3)
		})
	}
}

// Compare opaque pixels from a single icon, a pair of tiles or a full pose.
func bernadetePose(m *emulator.Machine, workspace romtest.Workspace, first, left, top int) bool {
	frame := m.CompletedFrame()
	width, height := 16, 16
	if first >= 64 && first < 80 || first == 86 || first == 320 || first == 321 || first == 324 || first == 329 || first == 330 {
		width, height = 8, 8
	} else if first == 88 || first == 322 || first >= 210 && first < 216 {
		height = 8
	}
	for y := range height {
		for x := range width {
			pattern := workspace.Tiles.Tiles[first+y/8*2+x/8]
			index := pattern[y%8*8+x%8]
			if index == 0 {
				continue
			}
			color := workspace.Palettes[1][index]
			want := [3]byte{(color & 3) * 85, (color >> 2 & 3) * 85, (color >> 4 & 3) * 85}
			offset := ((top+y)*int(frame.Width) + left + x) * 3
			if got := [3]byte(frame.Pixels[offset : offset+3]); got != want {
				return false
			}
		}
	}
	return true
}

// Replay the controller script on the cartridge bus with one ready VBlank
// per wait. Compare the PSG writes with the editable score. A pop borrows
// Tone 1, and hits also borrow Noise. Both jingles borrow all channels.
// The underlying score keeps advancing during both pauses.
func checkBernadeteMusic(t *testing.T, rom, controls []byte, library sound.Library, wantCounts map[string]int, playlist ...string) {
	t.Helper()
	type chord [4]sound.Update
	tracks := make(map[string][]chord)
	cues := []string{"Berry pop", "Player hit", "Boss hit", "Life lost", "Found it"}
	for _, effect := range library.Effects {
		if effect.Loop == slices.Contains(cues, effect.Name) {
			t.Fatalf("unexpected preview loop setting for %s", effect.Name)
		}
		var notes chord
		for _, step := range effect.Steps {
			for _, u := range step.Updates {
				notes[u.Channel] = u
			}
			for range step.Frames {
				tracks[effect.Name] = append(tracks[effect.Name], notes)
			}
		}
	}
	for _, name := range playlist {
		if len(tracks[name]) == 0 {
			t.Fatalf("missing theme %q", name)
		}
	}
	b := &romtest.TraceBus{Controls: controls}
	cpu := b.Machine(t, rom)
	for i := 0; len(b.Writes) < len(controls); i++ {
		if i > len(controls)*5000 {
			t.Fatal("music replay timed out")
		}
		cpu.Step()
	}
	track, position := 0, 0
	heard := make(map[string]int)
	byTone := make(map[sound.Update]string)
	for _, name := range cues {
		if len(tracks[name]) == 0 {
			t.Fatalf("missing cue %q", name)
		}
		byTone[tracks[name][0][0]] = name
	}
	if len(tracks["Life lost"]) != 60 || len(tracks["Found it"]) != 300 {
		t.Fatal("expected a one-second loss tune and a five-second discovery fanfare")
	}
	var quiet int
	var cueName string
	var cue []chord
	var got chord
	for frame, writes := range b.Writes[:len(b.Writes)-1] {
		if frame == 0 && len(writes) == 0 {
			continue // initial tile upload
		}
		if len(writes) != 10 && len(writes) != 11 {
			t.Fatalf("frame %d: incomplete PSG mix %x", frame, writes)
		}
		for ch := range 3 {
			w := writes[3*ch:]
			got[ch] = sound.Update{Channel: ch, Value: int(w[0]&15) + int(w[1])*16, Attenuation: int(w[2] & 15)}
		}
		// The mixer writes the noise control only when its mode changes.
		if len(writes) == 11 {
			got[3] = sound.Update{Channel: 3, Value: int(writes[9] & 7)}
		}
		got[3].Attenuation = int(writes[len(writes)-1] & 15)
		want := tracks[playlist[track]][position]
		if quiet == 0 && len(cue) == 0 && got[0] != want[0] {
			cueName = byTone[got[0]]
			cue = tracks[cueName]
			if len(cue) > 0 {
				heard[cueName]++
			}
		}
		fullCue := len(cue) > 0 && (cueName == "Found it" || cueName == "Life lost")
		if !fullCue && quiet == 0 && !slices.Equal(got[1:3], want[1:3]) && track+1 < len(playlist) {
			track++
			position = 0
			want = tracks[playlist[track]][position]
		}
		if quiet > 0 {
			for i := range want {
				want[i].Attenuation = 15
			}
			// After the two-second lock, the score stays muted through
			// the first fresh restart press. Controller inputs are active low.
			const buttons = byte(input.Button1 | input.Button2)
			if quiet > 1 || controls[frame]&^controls[frame+1]&buttons != 0 {
				quiet--
			}
		} else if len(cue) > 0 {
			switch cueName {
			case "Found it", "Life lost":
				want = cue[0]
				if cueName == "Life lost" && len(cue) == 1 {
					quiet = 120 - len(tracks[cueName])
				}
			case "Berry pop":
				want[0] = cue[0][0]
			default:
				want[0], want[3] = cue[0][0], cue[0][3]
			}
			cue = cue[1:]
		}
		if got != want {
			t.Fatalf("frame %d: %s at %d: got %v, want %v", frame, playlist[track], position, got, want)
		}
		position = (position + 1) % len(tracks[playlist[track]])
	}
	if track+1 != len(playlist) || len(cue) != 0 {
		t.Fatalf("played %d/%d themes with %d cue frames left", track+1, len(playlist), len(cue))
	}
	for _, name := range cues {
		if want := wantCounts[name]; heard[name] != want {
			t.Errorf("heard %s %d times, want %d", name, heard[name], want)
		}
	}
}
