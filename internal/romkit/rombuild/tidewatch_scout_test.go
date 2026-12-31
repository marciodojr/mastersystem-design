package rombuild_test

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func TestTidewatchScout(t *testing.T) {
	rom := buildCopiedWorkspace(t, filepath.Join(filepath.Dir(mode4Example), "tidewatch", "starter"))
	for _, tc := range []struct {
		name, keys         string
		win, plain, hearts byte
	}{
		{"Skitter", "L", 7, 6, 1},
		{"Barnacle", "LR", 8, 7, 1},
		{"Shellback", "LRR", 5, 3, 0},
		{"Broodpod", "LRRR", 9, 8, 1},
		{"Ray", "LRRRR", 5, 3, 0},
		{"Inkling", "LRRRRR", 5, 3, 0},
		{"Mender", "LRRRRRR", 5, 3, 0},
		{"Courier", "LLLLLL", 4, 3, 1},
		{"Jammer", "LLLLL", 5, 4, 1},
		{"Burrower", "LLLL", 5, 3, 0},
		{"Leech", "LLL", 5, 3, 1},
		{"Conductor", "LL", 5, 3, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			check := func(keys string, coins, health byte) []pierFrame {
				t.Helper()
				frames := tidewatchTrace(t, rom, keys)
				last := frames[len(frames)-1]
				if last.finished != 1 || last.coins != coins || last.health != health || last.remaining != 0 || last.life != [5]byte{} {
					t.Errorf("%s: unexpected result: %+v", keys, last)
				}
				return frames
			}
			check(tc.keys+"Z", tc.win, 2)
			plain := check(tc.keys+"XZ", tc.plain, tc.hearts)
			if tc.name == "Broodpod" {
				// Both hatchlings start level. The first Bolt must hit slot zero.
				for _, state := range plain {
					if state.life[4] != 0 && (state.life[0] != 3 || state.life[4] != 3) {
						if state.life != [5]byte{2, 1, 1, 1, 3} || state.remaining != 5 || state.coins != 4 {
							t.Fatalf("wrong tie break: %+v", state)
						}
						return
					}
				}
				t.Fatal("split never filled all five slots")
			}
		})
	}
	t.Run("Simultaneous hatchling leaks", func(t *testing.T) {
		// Stall just the next shot after the real split. The siblings now
		// reach the door on the same update with all three escorts alive.
		stalled := false
		frames := tracePier(t, rom, "LRRRXZ", func(f pierFrame, ram z80.Memory) {
			if !stalled && f.life == [5]byte{3, 1, 1, 1, 3} {
				ram.Write(0xc02c, 240) // cooldown in game.go
				stalled = true
			}
		})
		for n, f := range frames {
			if f.finished == 0 {
				continue
			}
			if !stalled || frames[n-1].health != 2 || frames[n-1].remaining != 5 || f.health != 0 || f.coins != 4 || f.remaining != 3 || f.life != [5]byte{0, 1, 1, 1, 0} {
				t.Fatalf("incorrect leak accounting: %+v", f)
			}
			return
		}
		t.Fatal("no result")
	})
	t.Run("Leave after shield loss", func(t *testing.T) {
		frames := tidewatchTrace(t, rom, "LLXZ"+strings.Repeat("-", 28)+"ZURZZZ")
		last := frames[len(frames)-1]
		if last.coins != 4 || last.health != 2 || last.finished != 1 {
			t.Fatalf("trial leaked into shop: %+v", last)
		}
	})
}

// Change only the saved timeline and identify the two moving poses on
// the rendered pier. Check complete holds after the first transition.
func TestTidewatchWalk(t *testing.T) {
	root := t.TempDir()
	src := filepath.Join(filepath.Dir(mode4Example), "tidewatch")
	if err := os.CopyFS(root, os.DirFS(filepath.Join(src, "starter"))); err != nil {
		t.Fatal(err)
	}
	p, err := rombuild.ReadProject(filepath.Join(src, "checkpoints", "03-enemies.json"))
	if err != nil {
		t.Fatal(err)
	}
	colors, err := p.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	build := func() *emulator.Machine {
		t.Helper()
		name := filepath.Join(root, workspaceFilename)
		data, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, data, 0644); err != nil {
			t.Fatal(err)
		}
		m, err := emulator.NewROMMachine(emulator.DefaultConfig(), buildTestROM(t, name))
		if err != nil {
			t.Fatal(err)
		}
		advanceRoom(t, m, 0, 100)
		return m
	}
	a := &p.ActorLibrary.Animations[1]
	a.Frames[0].Ticks = 3
	a.Frames[1].Ticks = 11
	m := build()
	for _, b := range []input.Button{input.ButtonRight, input.ButtonRight, input.Button1} {
		advanceRoom(t, m, b, 8)
		advanceRoom(t, m, 0, 12)
	}
	matches := func(x, slot int) bool {
		pixels := m.CompletedFrame().Pixels
		for i, ink := range p.Tiles.Tiles[slot] {
			if ink == 0 {
				continue
			}
			c := colors[1][ink]
			pos := 3 * ((112+i/8)*256 + x + i%8)
			if [3]byte(pixels[pos:pos+3]) != [3]byte{(c & 3) * 85, (c >> 2 & 3) * 85, (c >> 4 & 3) * 85} {
				return false
			}
		}
		return true
	}
	var transitions []int
	last := -1
	for frame := 0; frame < 34; frame++ {
		got := -1
		for x := 16; x <= 42; x++ {
			if matches(x, 61) {
				got = 0
				break
			}
			if matches(x, 62) {
				got = 1
				break
			}
		}
		if got < 0 {
			t.Fatalf("no Dart pose at frame %d", frame)
		}
		if got != last {
			if len(transitions) > 0 {
				span := frame - transitions[len(transitions)-1]
				if span != int(a.Frames[last].Ticks) {
					t.Fatalf("pose %d held for %d frames", last, span)
				}
			}
			if last >= 0 {
				transitions = append(transitions, frame)
			}
			last = got
		}
		advanceRoom(t, m, 0, 1)
	}
	if len(transitions) < 3 {
		t.Fatal("walk did not loop")
	}
	// A single still graphic is valid in the editor but cannot supply a walk.
	e := &p.ActorLibrary.Entities[0]
	e.Animation = ""
	e.Sprite = a.Frames[0].Sprite
	m = build()
	for i, c := range "CHECK WALK" {
		glyph := strings.IndexRune(" 0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ?", c)
		checkRoomPixels(t, m, 20, 3+i, func(n int) byte { return colors[0][p.Tiles.Tiles[glyph][n]] })
	}
}
