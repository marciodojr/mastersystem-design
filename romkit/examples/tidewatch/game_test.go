package tidewatch_test

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestTidewatch(t *testing.T) {
	root := t.TempDir()
	source := "starter"
	if err := os.CopyFS(root, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, romtest.ManifestName)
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
	if len(rom) != 65536 || !bytes.Equal(rom, romtest.Build(t, manifest)) {
		t.Fatal("expected two identical banked cartridges")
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
			romtest.Advance(t, m, 0, 100)
			tap := func(b input.Button) { romtest.Advance(t, m, b, 12); romtest.Advance(t, m, 0, 8) }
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
				romtest.Advance(t, m, 0, 311)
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
				romtest.Advance(t, m, 0, 489)
			} else {
				romtest.Advance(t, m, 0, 800)
			}
			for i, c := range tc.outcome {
				row, col := 20, 3+i-2
				if i < 2 {
					row, col = 1, 12+3*i
				}
				glyph := strings.IndexRune(" 0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ?", c)
				romtest.CheckPixels(t, m, row, col, func(n int) byte { return pair[0][project.Tiles.Tiles[glyph][n]] })
			}
			tap(input.Button1)
			if tc.name == "quiet" {
				tap(input.ButtonDown)
			}
			if tc.name == "storm" || tc.name == "quiet" {
				tap(input.ButtonUp)
				tap(input.ButtonUp)
			}
			if !bytes.Equal(first, m.CompletedFrame().Pixels) {
				t.Fatal("retry did not restore the board")
			}
			if tc.name == "leak" {
				// Uploading the complete fleet sheet extends the blank interval
				// at boot. Check the settled board after a warm reset too.
				m.Reset()
				romtest.Advance(t, m, 0, 100)
				if !bytes.Equal(first, m.CompletedFrame().Pixels) {
					t.Fatal("reset did not restore the empty pier")
				}
			}
			if tc.name != "loss" {
				return
			}
			// Win on this same cartridge after a retry, including after a loss.
			for _, b := range []input.Button{input.ButtonRight, input.Button1, input.Button1, input.Button1} {
				tap(b)
			}
			romtest.Advance(t, m, 0, 600)
			romtest.CheckPixels(t, m, 20, 3, func(n int) byte { return pair[0][project.Tiles.Tiles[33][n]] })
		})
	}
	t.Run("budget", func(t *testing.T) {
		loud := tidewatchTrace(t, rom, "-URZZZ")
		quiet := tidewatchTrace(t, rom, "DURZZZ")
		hits := 0
		for n, state := range loud[1:] {
			for i, life := range state.life {
				if life < loud[n].life[i] {
					hits++
				}
			}
		}
		last := loud[len(loud)-1]
		if hits != 11 || last.coins != 5 || last.health != 2 || last.life != [5]byte{} {
			t.Fatalf("incomplete storm: %d hits, final %+v", hits, last)
		}
		if !slices.Equal(loud, quiet) {
			t.Fatal("hiding effects changed hit timing, targets or rewards")
		}
	})
}

type pierFrame struct {
	coins, health, tower, buying, finished, remaining byte
	life                                              [5]byte
}

// Each letter is a press and release. A ready VBlank per update measures
// work without idle polling. The machine tests use the real NTSC clock.
func tidewatchTrace(t *testing.T, rom []byte, keys string) []pierFrame {
	t.Helper()
	return tracePier(t, rom, keys, nil)
}

func tracePier(t *testing.T, rom []byte, keys string, onFrame func(pierFrame, z80.Memory)) []pierFrame {
	t.Helper()
	trace, _ := tracePierSound(t, rom, keys, onFrame)
	return trace
}

func tracePierSound(t *testing.T, rom []byte, keys string, onFrame func(pierFrame, z80.Memory)) ([]pierFrame, [][]byte) {
	t.Helper()
	b := &romtest.TraceBus{Controls: bytes.Repeat([]byte{0xff}, max(1200, 900+len(keys)*20))}
	buttons := map[rune]byte{'-': 0xff, 'D': 0xfd, 'L': 0xfb, 'R': 0xf7, 'U': 0xfe, 'Z': 0xef, 'X': 0xdf}
	for k, c := range keys {
		// An equals sign extends the preceding press through the next tap.
		if c == '=' && k > 0 {
			start := 50 + k*20 - 12
			for i := range 20 {
				b.Controls[start+i] = b.Controls[start-1]
			}
			continue
		}
		button, ok := buttons[c]
		if !ok {
			t.Fatalf("unknown key %q", c)
		}
		for i := range 8 {
			b.Controls[50+k*20+i] = button
		}
	}
	cpu := b.Machine(t, rom)
	var start, peak, last, peakWrite uint64
	var writes int
	var trace []pierFrame
	// Game globals in game.go declaration order, two bytes each. Compare coins,
	// beacon and all five life counters on every frame.
	for steps := 0; steps < 5000000; steps++ {
		frame, before := len(b.Writes), b.VideoWrites
		ticks := cpu.Step().TotalTStates
		if frame == len(b.Writes) {
			if before != b.VideoWrites {
				last = ticks - start
			}
			continue
		}
		// Like voyage, exclude full map transfers with the display blanked.
		if frame >= 40 && before < 32*24*2 {
			peak = max(peak, ticks-start)
			peakWrite = max(peakWrite, last)
			writes = max(writes, before)
			if ticks-start >= 59736 || last >= 15960 {
				t.Fatalf("update %d: %d T-states, final video write %d (%d bytes)", frame, ticks-start, last, before)
			}
			state := pierFrame{
				coins: cpu.Memory.Read(0xc000), health: cpu.Memory.Read(0xc002),
				tower: cpu.Memory.Read(0xc004), buying: cpu.Memory.Read(0xc00c), finished: cpu.Memory.Read(0xc010), remaining: cpu.Memory.Read(0xc02a),
			}
			for i := range state.life {
				state.life[i] = cpu.Memory.Read(0xc01c + 2*uint16(i))
			}
			if onFrame != nil {
				onFrame(state, cpu.Memory)
			}
			trace = append(trace, state)
		}
		start, last = ticks, 0
		if frame == len(b.Controls)-50 {
			t.Logf("%s, peak %d T-states, %d data writes, last at %d, final %+v", keys, peak, writes, peakWrite, trace[len(trace)-1])
			return trace, b.Writes
		}
	}
	t.Fatal("pier trace timed out")
	return nil, nil
}

// A map-only edit changes the cartridge's path without replacing its Go rules.
func TestTidewatchRoute(t *testing.T) {
	root := t.TempDir()
	source := "starter"
	if err := os.CopyFS(root, os.DirFS(source)); err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, romtest.ManifestName)
	p, err := rombuild.ReadProject(manifest)
	if err != nil {
		t.Fatal(err)
	}
	pair, err := p.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	run := func() *emulator.Machine {
		t.Helper()
		data, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(manifest, data, 0644); err != nil {
			t.Fatal(err)
		}
		m, err := emulator.NewROMMachine(emulator.DefaultConfig(), romtest.Build(t, manifest))
		if err != nil {
			t.Fatal(err)
		}
		romtest.Advance(t, m, 0, 100)
		return m
	}
	expect := func(m *emulator.Machine, col int, text string) {
		t.Helper()
		for i, c := range text {
			glyph := strings.IndexRune(" 0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ?", c)
			romtest.CheckPixels(t, m, 20, col+i, func(n int) byte { return pair[0][p.Tiles.Tiles[glyph][n]] })
		}
	}
	p.Environment[14][25].Properties = 0
	gap := run()
	expect(gap, 3, "PAINT CELL")
	expect(gap, 16, "X25  Y14")
	p.Environment[13][24].Properties = tilemap.Solid
	p.Environment[14][25].Properties = tilemap.Solid
	fork := run()
	expect(fork, 3, "ERASE CELL")
	expect(fork, 16, "X25  Y14")
	p.Environment[14][25].Properties = 0
	m := run()
	for _, b := range []input.Button{input.ButtonRight, input.ButtonRight, input.Button1} {
		romtest.Advance(t, m, b, 8)
		romtest.Advance(t, m, 0, 12)
	}
	// Unopposed leader climbs at X=192 while the original path still runs east.
	romtest.Advance(t, m, 0, 352)
	pixels := m.CompletedFrame().Pixels
	found := false
	for y := 104; y < 112; y++ {
		for x := 192; x < 200; x++ {
			pos := 3 * (y*256 + x)
			if [3]byte(pixels[pos:pos+3]) == [3]byte{255, 0, 0} {
				found = true
			}
		}
	}
	if !found {
		t.Fatal("leader did not take the new bend")
	}
	romtest.Advance(t, m, 0, 320)
	expect(m, 3, "OUT  RETRY")
	for _, b := range []input.Button{input.Button1, input.ButtonRight, input.Button1, input.Button1, input.Button1} {
		romtest.Advance(t, m, b, 8)
		romtest.Advance(t, m, 0, 12)
	}
	romtest.Advance(t, m, 0, 600)
	expect(m, 3, "WIN  RETRY")
}
