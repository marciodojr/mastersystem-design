package rombuild_test

import (
	"bytes"
	"crypto/sha256"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
)

func TestTidewatch(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(filepath.Dir(mode4Example), "tidewatch", "starter")
	if err := os.CopyFS(root, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, workspaceFilename)
	project, err := rombuild.ReadProject(manifest)
	if err != nil {
		t.Fatal(err)
	}
	if err = project.ValidateWorkspace(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(root, "game.sms")
	usage, err := rombuild.BuildWithUsage(manifest, out)
	if err != nil {
		t.Fatal(err)
	}
	rom, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if len(rom) != 32768 || !bytes.Equal(rom, buildTestROM(t, manifest)) {
		t.Fatal("expected two identical fixed cartridges")
	}
	t.Logf("%x, %s, %d B static RAM, %d B stack, %d patterns", sha256.Sum256(rom), usage.String(), usage.StaticRAMBytes, usage.StackBudgetBytes, len(project.Tiles.Tiles))
	pair, err := project.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		buttons []input.Button
		outcome string
	}{
		{"loss", []input.Button{input.ButtonRight, input.ButtonRight, input.Button1}, "60OUT  RETRY"},
		{"leak", []input.Button{input.Button1, input.Button1, input.Button1}, "31LEAK RETRY"},
		{"win", []input.Button{input.ButtonRight, input.Button1, input.Button1, input.Button1}, "42WIN  RETRY"},
		{"storm", []input.Button{input.ButtonUp, input.ButtonRight, input.Button1, input.Button1, input.Button1}, "52WIN  RETRY"},
		{"quiet", []input.Button{input.ButtonDown, input.ButtonUp, input.ButtonRight, input.Button1, input.Button1, input.Button1}, "52WIN  RETRY"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m, err := emulator.NewROMMachine(emulator.DefaultConfig(), rom)
			if err != nil {
				t.Fatal(err)
			}
			advanceRoom(t, m, 0, 100)
			tap := func(b input.Button) { advanceRoom(t, m, b, 12); advanceRoom(t, m, 0, 8) }
			first := bytes.Clone(m.CompletedFrame().Pixels)
			// Holding confirm must stop at the price prompt. Back out, then
			// buy and undo before committing to this route.
			tap(input.Button1)
			tap(input.Button2)
			if !bytes.Equal(first, m.CompletedFrame().Pixels) {
				t.Fatal("cancellation changed the board")
			}
			tap(input.Button1)
			tap(input.Button1)
			tap(input.Button2)
			if !bytes.Equal(first, m.CompletedFrame().Pixels) {
				t.Fatal("undo did not refund the Bolt")
			}
			for _, b := range tc.buttons {
				tap(b)
			}
			if tc.name == "storm" {
				// Same point as GX 510 after the extra six 20-frame taps.
				advanceRoom(t, m, 0, 311)
				pixels := m.CompletedFrame().Pixels
				for _, part := range [][2]int{{3, 48}, {61, 43}, {81, 42}, {101, 43}, {121, 42}, {141, 44}, {149, 45}, {156, 46}} {
					x, pattern := part[0], part[1]
					for i, ink := range project.Tiles.Tiles[pattern] {
						if ink == 0 {
							continue
						}
						c := pair[1][ink]
						pos := 3 * ((112+i/8)*256 + x + i%8)
						if [3]byte(pixels[pos:pos+3]) != [3]byte{(c & 3) * 85, (c >> 2 & 3) * 85, (c >> 4 & 3) * 85} {
							t.Fatalf("missing pattern %d at x=%d on the eight-sprite row, pixel %d", pattern, x, i)
						}
					}
				}
				advanceRoom(t, m, 0, 489)
			} else {
				advanceRoom(t, m, 0, 800)
			}
			for i, c := range tc.outcome {
				row, col := 20, 3+i-2
				if i < 2 {
					row, col = 1, 12+3*i
				}
				glyph := strings.IndexRune(" 0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ?", c)
				checkRoomPixels(t, m, row, col, func(n int) byte { return pair[0][project.Tiles.Tiles[glyph][n]] })
			}
			tap(input.Button1)
			if tc.name == "quiet" {
				tap(input.ButtonDown)
			}
			if tc.name == "storm" || tc.name == "quiet" {
				tap(input.ButtonUp)
			}
			if !bytes.Equal(first, m.CompletedFrame().Pixels) {
				t.Fatal("retry did not restore the board")
			}
			if tc.name != "loss" {
				return
			}
			// Win on this same cartridge after a retry, including after a loss.
			for _, b := range []input.Button{input.ButtonRight, input.Button1, input.Button1, input.Button1} {
				tap(b)
			}
			advanceRoom(t, m, 0, 600)
			checkRoomPixels(t, m, 20, 3, func(n int) byte { return pair[0][project.Tiles.Tiles[33][n]] })
		})
	}
	t.Run("budget", func(t *testing.T) {
		loud := tidewatchTrace(t, rom, false)
		quiet := tidewatchTrace(t, rom, true)
		if !slices.Equal(loud, quiet) {
			t.Fatal("hiding effects changed hit timing, targets or rewards")
		}
	})
}

// Run the linked program with one ready VBlank per update to measure work,
// excluding idle polling. Machine tests above use the real NTSC clock.
func tidewatchTrace(t *testing.T, rom []byte, quiet bool) [][7]byte {
	b := &trackBus{controls: bytes.Repeat([]byte{0xff}, 1000)}
	press := func(start int, key byte) {
		for i := range 8 {
			b.controls[start+i] = key
		}
	}
	if quiet {
		press(50, 0xdf)
	}
	press(70, 0xfe)
	press(90, 0xf7)
	for _, n := range []int{110, 130, 150} {
		press(n, 0xef)
	}
	cpu := b.machine(t, rom)
	var start, peak, last, peakWrite uint64
	var writes, hits int
	var trace [][7]byte
	// Fixed ROM globals in game.go declaration order, two bytes each. Compare coins,
	// beacon and all five life counters on every frame.
	for steps := 0; steps < 5000000; steps++ {
		frame, before := len(b.writes), b.videoWrites
		ticks := cpu.Step().TotalTStates
		if frame == len(b.writes) {
			if before != b.videoWrites {
				last = ticks - start
			}
			continue
		}
		if frame >= 40 {
			peak = max(peak, ticks-start)
			peakWrite = max(peakWrite, last)
			writes = max(writes, before)
			if ticks-start >= 59736 || last >= 15960 {
				t.Fatalf("update %d: %d T-states, final video write %d (%d bytes)", frame, ticks-start, last, before)
			}
		}
		if frame >= 150 {
			state := [7]byte{cpu.Memory.Read(0xc000), cpu.Memory.Read(0xc002)}
			for i := range 5 {
				state[2+i] = cpu.Memory.Read(0xc01c + 2*uint16(i))
				if len(trace) > 0 && state[2+i] < trace[len(trace)-1][2+i] {
					hits++
				}
			}
			trace = append(trace, state)
		}
		start, last = ticks, 0
		if frame == 950 {
			t.Logf("quiet=%v, peak %d T-states, %d data writes, last at %d, hits %d, final %v", quiet, peak, writes, peakWrite, hits, trace[len(trace)-1])
			if hits != 11 || trace[len(trace)-1] != [7]byte{5, 2} {
				t.Fatal("incomplete storm")
			}
			return trace
		}
	}
	t.Fatal("storm trace timed out")
	return nil
}
