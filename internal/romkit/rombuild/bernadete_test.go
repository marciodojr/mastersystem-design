package rombuild_test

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
)

// Keep the two routes reproducible on an independent emulator. Each step
// uses just one button so the validate-rom helper can play the same input.
func TestBernadete(t *testing.T) {
	example := filepath.Join(filepath.Dir(mode4Example), "bernadete")
	workspace := readExampleWorkspace(t, example)
	build := func() []byte {
		t.Helper()
		root := t.TempDir()
		stageExampleSources(t, example, root, workspace.Sources)
		manifest := filepath.Join(root, workspaceFilename)
		copyExampleFile(t, filepath.Join(example, workspaceFilename), manifest)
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
	if len(rom) != 65536 || !bytes.Equal(rom, build()) {
		t.Fatal("expected identical 64 KiB cartridges")
	}
	for _, route := range []string{"retry", "miss", "boots", "direct", "berries"} {
		t.Run(route, func(t *testing.T) {
			if testing.Short() && route != "retry" {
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
				return advanceRoom(t, m, key, n)
			}
			wait := func(n int) { hold(0, n) }
			act := func(n int) { hold(input.Button2, 2); wait(n) }
			const highJump = 24
			jump := func(ticks int) { hold(input.Button1, ticks); wait(56 - ticks) }
			leap := func() { hold(input.Button1, 1); wait(15) }
			// Compare pixels from the completed frame, without reading game RAM.
			text := func(row, col int, want string) {
				t.Helper()
				for i, ch := range want {
					pat := workspace.Tiles.Tiles[48+int(ch)]
					checkRoomPixels(t, m, row, col+i, func(pixel int) byte { return workspace.Tiles.Palette[pat[pixel]] })
				}
			}
			panel := func(want string) {
				t.Helper()
				text(5, 2+(28-len(want))/2, want)
				text(10, 2, strings.Repeat(" ", 28))
			}
			score := func(points, lives int) {
				t.Helper()
				text(0, 15, fmt.Sprintf("%04d", points))
				text(0, 29, fmt.Sprintf("%02d", lives))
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
			act(35)
			panel("GRANDPA: A DOG IS HURT!")
			act(35)
			score(0, 3)
			if route == "retry" {
				for lives := 2; lives >= 0; lives-- {
					hold(input.ButtonRight, 36)
					jump(1)
					if lives == 0 {
						// All three jumps over the same berry should produce one cue.
						checkBernadeteMusic(t, rom, controls, workspace.Sound, 1, "Berry Lane")
					}
					score(100, lives+1)
					hold(input.ButtonRight, 64)
					wait(25)
					score(100, lives)
					if lives > 0 {
						panel("TRY AGAIN!")
						act(35)
					}
				}
				panel("GAME OVER")
				if hold(0, 5) {
					t.Fatal("music continued after Game Over")
				}
				act(100)
				panel("BERNADETE'S ADVENTURES")
				score(0, 3)
				return
			}

			// World positions of the two hazards in each phase. Jump in place
			// under optional fruit and keep moving for the other jumps.
			hazards := [][2]int{{176, 356}, {148, 382}, {200, 336}, {168, 368}, {192, 344}, {164, 392}, {184, 352}, {212, 380}, {144, 328}}
			goals := []string{"BANDAGES FOR THE DOG!", "THE CAGE KEY!", "CAGE OPEN. PAW BANDAGED!", "GRAIN FOR THE CHICKEN!", "THERE! IN THE TREE TOP!", "UNCLE CAUGHT THE BASKET!", "ONE CAT SAFE ON THE DOCK!", "A CAT BEHIND THE SORTER!", "YOU SAVED THE SECOND CAT!"}
			points := 0
			for phase, pair := range hazards {
				t.Logf("phase %d at frame %d", phase+1, m.FrameNumber())
				text(0, 2, fmt.Sprintf("%d-%d", phase/3+1, phase%3+1))
				x := 24
				walk := func(to int) {
					if to > x {
						hold(input.ButtonRight, (to-x)/2)
					} else {
						hold(input.ButtonLeft, (x-to)/2)
					}
					x = to
				}
				for j, pos := range []int{96, 272, 448} {
					walk(pos)
					if route == "berries" {
						if phase >= 3 && j == 1 {
							jump(highJump)
						} else {
							jump(1)
						}
						points += 100
						score(points, 3+points/1000)
					}
					if j < 2 {
						walk(pair[j] - 20)
						hold(input.Button1, 1)
						walk(pair[j] + 20)
						wait(34)
					}
				}
				wait(6)
				if phase%3 == 2 {
					walk(544)
					wait(40)
					switch phase {
					case 2:
						panel("THE CAGE KEEPER")
						act(54)
						hold(input.Button1, 1)
						wait(65)
						if route == "miss" {
							// Miss beside the keeper, press on the ground,
							// drop too low and jump without attacking.
							walk(480)
							leap()
							act(18)
							walk(464)
							act(4)
							hold(input.Button1, 2)
							act(12)
							hold(input.Button1, 1)
							wait(35)
							text(1, 27, "0/3")
							// Let the window expire. Drop over the moving
							// keeper and hold 2 into the next opening.
							wait(12)
							walk(544)
							leap()
							hold(input.Button2, 54)
							wait(4)
							text(1, 27, "0/3")
							walk(464)
							leap()
							act(14)
							act(7) // Repeated input during the bounce.
							text(1, 27, "1/3")
							wait(130)
							panel("TRY AGAIN!")
							score(1000, 3)
							return
						}
						walk(464)
					case 5:
						panel("THE NORTH WIND")
						act(8)
						walk(488)
						wait(45)
						walk(552)
					case 8:
						panel("THE RUNAWAY SORTER")
						act(54)
						hold(input.Button1, 1)
						wait(111)
						hold(input.Button1, 1)
						wait(65)
						walk(600)
					}
					for hit := 1; hit <= 3; hit++ {
						wait(4)
						text(1, 27, fmt.Sprintf("%d/3", hit-1))
						leap()
						act(2)
						checkSeatedDrop(t, m, workspace, x-432-8, 106)
						text(1, 27, fmt.Sprintf("%d/3", hit-1))
						wait(12)
						text(1, 27, fmt.Sprintf("%d/3", hit))
						score(points, 3+points/1000)
						if hit == 3 {
							break
						}
						// Each new opening needs another successful dodge.
						switch phase {
						case 2:
							wait(102)
							hold(input.Button1, 1)
							wait(45)
						case 5:
							wait(24)
							walk(488)
							wait(45)
							walk(552)
						case 8:
							wait(34)
							hold(input.Button1, 1)
							wait(111)
							hold(input.Button1, 1)
							wait(92)
						}
					}
					wait(38)
					rewards := []string{"YOU WON SPRING BOOTS!", "YOU WON A ROPE!", "YOU WON INVISIBILITY!"}
					panel(rewards[phase/3])
					if phase == 2 {
						text(9, 2, "HOLD 1 FOR 0.4S TO JUMP HIGH")
					}
					act(35)
					if phase == 8 {
						act(35) // use the cloak
					}
				}
				if phase == 4 || phase == 5 {
					walk(626)
					jump(highJump)
					hold(input.Button1, highJump)
				}
				if phase == 6 || phase == 7 {
					walk(610)
					act(81)
					x = 640 // rope landing
				}
				walk(662)
				if route == "boots" && phase == 2 {
					// Neither a tap nor a press interrupted one tick early
					// can reach the cage, even if pressed again in midair.
					jump(1)
					act(35)
					text(1, 2, "HOLD 1 TO LEAP. 2 OPENS CAGE")
					hold(input.Button1, highJump-1)
					wait(1)
					hold(input.Button1, 40)
					act(35)
					text(1, 2, "HOLD 1 TO LEAP. 2 OPENS CAGE")
					score(1000, 4)
				}
				if phase == 2 || phase == 3 {
					jump(highJump)
				}
				if phase == 4 || phase == 5 {
					wait(47 - highJump)
				}
				wait(6)
				switch phase {
				case 2:
					act(96)
				case 5:
					act(35)
					panel("SHE ATE THE GRAIN!")
					score(points, 3+points/1000)
					act(35)
					act(98)
				default:
					act(35)
				}
				panel(goals[phase])
				if route == "boots" && phase == 2 {
					score(1500, 4)
					return
				}
				points += 500
				score(points, 3+points/1000)
				act(35)
			}
			panel("EVERYONE IS HOME!")
			score(points, 3+points/1000)
			pops := 9 // one for each goal
			if route == "berries" {
				pops += 27
			}
			checkBernadeteMusic(t, rom, controls, workspace.Sound, pops,
				"Berry Lane", "Stand Fast", "Berry Lane",
				"Branch Hop", "Stand Fast", "Branch Hop",
				"Soft Paws", "Stand Fast", "Soft Paws", "Home Again")
			t.Logf("frame %d, score %d, route %s", m.FrameNumber(), points, script.String())
			// The reunion is stationary. All four animals must change
			// pose in 16 frames and return to their first pose in 32.
			pets := func() [4][]byte {
				frame := m.CompletedFrame()
				var crops [4][]byte
				for i, at := range [][2]int{{40, 144}, {68, 144}, {178, 112}, {206, 112}} {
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
			for i, name := range []string{"dog", "chicken", "dock cat", "loft cat"} {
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

// Check the opaque pixels of all four seated tiles during descent.
// The background and boss differ between arenas.
func checkSeatedDrop(t *testing.T, m *emulator.Machine, workspace testWorkspace, left, top int) {
	t.Helper()
	frame := m.CompletedFrame()
	for y := range 16 {
		for x := range 16 {
			pattern := workspace.Tiles.Tiles[252+y/8*2+x/8]
			index := pattern[y%8*8+x%8]
			if index == 0 {
				continue
			}
			color := workspace.Palettes[1][index]
			want := [3]byte{(color & 3) * 85, (color >> 2 & 3) * 85, (color >> 4 & 3) * 85}
			offset := ((top+y)*int(frame.Width) + left + x) * 3
			if got := [3]byte(frame.Pixels[offset : offset+3]); got != want {
				t.Fatalf("seated drop at frame %d, pixel (%d,%d) = %v, want %v", m.FrameNumber(), x, y, got, want)
			}
		}
	}
}

// Replay the controller script on the cartridge bus with one ready VBlank
// per wait. Compare the PSG writes with the editable score. A pop borrows
// Tone 1 for five frames while every part of the music keeps advancing.
func checkBernadeteMusic(t *testing.T, rom, controls []byte, library sound.Library, pops int, playlist ...string) {
	t.Helper()
	type chord [4]sound.Update
	tracks := make(map[string][]chord)
	for _, effect := range library.Effects {
		if effect.Loop != (effect.Name != "Berry pop") {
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
	b := &trackBus{controls: controls}
	cpu := b.machine(t, rom)
	for i := 0; len(b.writes) < len(controls); i++ {
		if i > len(controls)*5000 {
			t.Fatal("music replay timed out")
		}
		cpu.Step()
	}
	track, position, heard := 0, 0, 0
	var cue []chord
	var got chord
	for frame, writes := range b.writes[:len(b.writes)-1] {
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
		if !slices.Equal(got[1:], want[1:]) && track+1 < len(playlist) {
			track++
			position = 0
			want = tracks[playlist[track]][position]
		}
		if len(cue) == 0 && got[0] != want[0] {
			cue = tracks["Berry pop"]
			heard++
		}
		if len(cue) > 0 {
			want[0] = cue[0][0]
			cue = cue[1:]
		}
		if got != want {
			t.Fatalf("frame %d: %s at %d: got %v, want %v", frame, playlist[track], position, got, want)
		}
		position = (position + 1) % len(tracks[playlist[track]])
	}
	if track+1 != len(playlist) || heard != pops || len(cue) != 0 {
		t.Fatalf("played %d/%d themes and %d/%d cues", track+1, len(playlist), heard, pops)
	}
}
