package tidewatch_test

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/emulator"
	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/romtest"
)

func TestTidewatchNetCast(t *testing.T) {
	root := t.TempDir()
	src := "."
	if err := os.CopyFS(root, os.DirFS(filepath.Join(src, "starter"))); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(filepath.Join(src, "checkpoints", "05-items.json"))
	if err != nil {
		t.Fatal(err)
	}
	manifest := filepath.Join(root, romtest.ManifestName)
	if err := os.WriteFile(manifest, data, 0644); err != nil {
		t.Fatal(err)
	}
	rom := romtest.Build(t, manifest)
	keys := "LRDZZRZZZZXZ" + strings.Repeat("-", 14) + "Z" + strings.Repeat("=", 11)
	var slots [2]byte
	var last byte
	var still, longest int
	_, writes := tracePierSound(t, rom, keys, func(f pierFrame, m z80.Memory) {
		slots = [2]byte{m.Read(0xc038), m.Read(0xc03a)}
		// Follow the last walker. The front two die in the net.
		d := m.Read(0xc01a)
		if d == last && f.life[4] != 0 {
			still++
		} else {
			still = 1
		}
		longest = max(longest, still)
		last = d
	})
	// Barnacles normally spend two ticks on a pixel.
	if longest != 144+2 {
		t.Fatalf("last walker spent %d ticks on one pixel", longest)
	}
	if slots != [2]byte{0, 1} {
		t.Fatalf("held Net left supplies %v", slots)
	}
	// Skip initialization and locate the noise onset independently of menu
	// redraw time. One press lasts longer than the effect and the full hold.
	first := slices.IndexFunc(writes, func(p []byte) bool { return bytes.Equal(p, []byte{0xe4, 0xf8}) })
	if first < 0 || first+144 > len(writes) {
		t.Fatal("missing Net cast")
	}
	want := map[int][]byte{0: {0xe4, 0xf8}, 6: {0xe6, 0xf6}, 15: {0xe6, 0xfc}, 27: {0x9f, 0xbf, 0xdf, 0xff}}
	// The Net has exclusive use of the PSG during its hold. Ordinary shots
	// resume afterwards, but a held button must never cast the second Net.
	for frame, w := range writes[first : first+144] {
		if !bytes.Equal(w, want[frame]) {
			t.Fatalf("cast frame %d: PSG %x, want %x", frame, w, want[frame])
		}
	}
	if slices.ContainsFunc(writes[first+144:], func(p []byte) bool { return bytes.Equal(p, writes[first]) }) {
		t.Fatal("held button cast the second Net")
	}
}

func TestTidewatchPack(t *testing.T) {
	rom := romtest.BuildCopy(t, "starter")
	// Start on Skitters (LD) or Barnacles (LRD), buy the bend Bolt and
	// open the pack. Each dash in a timing window is 20 released frames.
	const skitter = "LDZZR"
	const barnacle = "LRDZZR"
	cast := barnacle + "ZZXZ" + strings.Repeat("-", 14) + "Z"
	result := strings.Repeat("-", 32)
	// Order matches the HUD. Market's three rows start at Net (1),
	// Lens (7) and Purse (13). Zero is an empty socket.
	type slots [5]byte
	for _, tc := range []struct {
		name, keys          string
		coins, hp, finished byte
		pack                slots
	}{
		{"cancel", "LDRRZXRX", 11, 2, 0, slots{}},
		{"third supply", "LDRRZZZZRZZ", 7, 2, 0, slots{1, 1}},
		{"no tower", "LDRRDZZ", 11, 2, 0, slots{}},
		{"too expensive", skitter + "ZZZZDZZ", 1, 2, 0, slots{1, 1}},
		{"replace charm", skitter + "UZZRZZX", 1, 2, 0, slots{4: 14}},
		{"replace fitting", skitter + "DZZRZZX", 1, 2, 0, slots{2: 8}},
		{"no duplicate", skitter + "DZZZZX", 3, 2, 0, slots{2: 7}},
		{"move to Drum", "LDZZLLZLZRDZZZRZX", 1, 2, 0, slots{3: 7}},
		{"sale drops fitting", skitter + "DZZXX", 9, 2, 0, slots{}},
		{"hold start", barnacle + "ZZXZ=====", 7, 1, 1, slots{1}},
		{"bare Bolt", "LRDZZZ", 9, 1, 1, slots{}},
		{"early Net", barnacle + "ZZXZZ", 7, 1, 1, slots{}},
		{"Net", cast, 8, 2, 1, slots{}},
		{"second Net after expiry", barnacle + "ZZZZXZ" + strings.Repeat("-", 14) + "Z-------X", 6, 2, 1, slots{}},
		{"full beacon", "LDZZRRZZXZZ", 7, 2, 1, slots{2}},
		{"Oil in X", "LDRRZZRZZXZ" + strings.Repeat("-", 23) + "X", 7, 0, 1, slots{1}},
		{"Flare pot", "LRRRRRDZZRRRZZXZ" + strings.Repeat("-", 11) + "Z", 5, 2, 1, slots{}},
		{"no Inkling", skitter + "RRZZXZZ", 7, 2, 1, slots{3}},
		{"Mine", barnacle + "RRRZZXZZ", 8, 2, 1, slots{}},
		{"Horn breaks link", "LLDZZRLLZZXZZ", 5, 2, 1, slots{}},
		{"no cast", skitter + "LLZZXZZ", 7, 2, 1, slots{5}},
		{"before jam", "LLLLLDZZRLZZXZZ", 4, 1, 1, slots{6}},
		{"Spare fuse", "LLLLLDZZRLZZXZ" + strings.Repeat("-", 12) + "Z", 5, 2, 1, slots{}},
		{"Lens", barnacle + "DZZXZ", 7, 1, 1, slots{2: 7}},
		{"Spring", barnacle + "DRZZXZ", 8, 2, 1, slots{2: 8}},
		{"Copper wire", barnacle + "DLLZZXZ", 8, 2, 1, slots{2: 11}},
		{"Salt tip", "LRRRRRRDZZRDLZZXZ", 5, 2, 1, slots{2: 12}},
		{"Purse", skitter + "UZZXZ", 8, 2, 1, slots{4: 13}},
		{"Anchor", barnacle + "URZZXZ", 7, 2, 1, slots{4: 14}},
		{"Shell", "LDRURURRZZXZ", 9, 0, 1, slots{4: 15}},
		{"ordinary sale", "LDZZZ" + result + "RZZ", 16, 2, 0, slots{}},
		{"Medal", skitter + "URRRZZXZ" + result + "RZZ", 15, 2, 0, slots{4: 16}},
		{"Chart", skitter + "ULLZZXZ" + result + "R", 9, 2, 0, slots{4: 17}},
		{"Frost with Net Lens and Purse", "LRDZRRZRZZDZZDZZXZ" + strings.Repeat("-", 15) + "Z", 6, 2, 1, slots{2: 7, 4: 13}},
		{"retry", cast + result + "Z", 11, 2, 0, slots{}},
		{"next", cast + result + "R", 10, 2, 0, slots{}},
		// Carry an unused Net and a Lens. Cast in wave two and retry.
		// The same two items and seven coins should return exactly once.
		{"carry", skitter + "ZZDZZXZ" + result + "R", 7, 2, 0, slots{1, 0, 7}},
		{"retry second wave", skitter + "ZZDZZXZ" + result + "RRZZ" + strings.Repeat("-", 40) + "Z", 7, 2, 0, slots{1, 0, 7}},
		{"Broodpod Cold Front Drum and Compass", "LRRRDZRRZLURZUZLZLZRDRRZZXZ", 6, 2, 1, slots{2: 9}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var inventory slots
			frames := tracePier(t, rom, tc.keys, func(_ pierFrame, m z80.Memory) {
				for i := range inventory {
					inventory[i] = m.Read(0xc038 + 2*uint16(i))
				}
			})
			last := frames[len(frames)-1]
			if last.coins != tc.coins || last.health != tc.hp || last.finished != tc.finished || inventory != tc.pack {
				t.Fatalf("got %+v, pack %v; want %d coins, %d hearts, finished %d, pack %v", last, inventory, tc.coins, tc.hp, tc.finished, tc.pack)
			}
			switch tc.name {
			case "Oil in X":
				if !slices.ContainsFunc(frames[1:], func(f pierFrame) bool { return f.health == 2 && f.remaining == 3 }) {
					t.Fatal("Oil did not repair the first leak")
				}
			case "Shell":
				if !slices.ContainsFunc(frames, func(f pierFrame) bool { return f.health == 1 && f.remaining == 4 }) {
					t.Fatal("Crab should leave one heart before the escorts arrive")
				}
			case "retry":
				if last.tower != 3 {
					t.Fatal("retry kept a purchased tower")
				}
			case "next":
				if last.tower != 1 {
					t.Fatal("continuing lost the bend Bolt")
				}
			}
		})
	}
}

// Check the shots themselves. Lens, Hook and Lantern can all end on the
// same balance and health even though their timing is quite different.
func TestTidewatchAim(t *testing.T) {
	rom := romtest.BuildCopy(t, "starter")
	for _, tc := range []struct {
		name, offer   string
		first, reload byte
	}{
		{"plain", "", 124, 40},
		{"Lens", "D", 108, 40},
		{"Spring", "DR", 124, 34},
		{"Compass", "DRR", 124, 40},
		{"Hook", "DRRR", 116, 40}, // 124 minus one cell
		{"Lantern", "UL", 124, 35},
	} {
		t.Run(tc.name, func(t *testing.T) {
			keys := "LRDZZ"
			if tc.offer != "" {
				keys += "R" + tc.offer + "ZZX"
			}
			var prev, delay byte
			var shots, pulls int
			tracePier(t, rom, keys+"Z", func(f pierFrame, m z80.Memory) {
				d, cooldown := m.Read(0xc012), m.Read(0xc02c)
				if d < prev {
					pulls++
				}
				if cooldown > delay {
					shots++
					if shots == 1 && (d != tc.first || cooldown != tc.reload) {
						t.Fatalf("first shot at %d, reload %d", d, cooldown)
					}
					if shots == 2 {
						want := [2]byte{0, 2}
						if tc.name == "Compass" {
							want = [2]byte{1, 1}
						}
						if [2]byte(f.life[:2]) != want {
							t.Fatalf("second shot left %v, want %v", f.life, want)
						}
					}
				}
				prev, delay = d, cooldown
			})
			if shots < 2 || pulls > 1 || (pulls == 1) != (tc.name == "Hook") {
				t.Fatalf("%d shots, %d pulls", shots, pulls)
			}
		})
	}
}

// Chart replaces the row hints with two real wave names. At the end
// of the scouting list those are the boss and then the first group.
func TestTidewatchChart(t *testing.T) {
	src := "starter"
	p, err := rombuild.ReadProject(filepath.Join(src, romtest.ManifestName))
	if err != nil {
		t.Fatal(err)
	}
	pair, err := p.Palettes.Resolve()
	if err != nil {
		t.Fatal(err)
	}
	m, err := emulator.NewROMMachine(emulator.DefaultConfig(), romtest.BuildCopy(t, src))
	if err != nil {
		t.Fatal(err)
	}
	romtest.Advance(t, m, 0, 100)
	for _, button := range []input.Button{
		input.ButtonLeft, input.ButtonLeft, input.ButtonDown, // Conductor
		input.ButtonRight, input.ButtonRight, // pack
		input.ButtonUp, input.ButtonLeft, input.ButtonLeft, input.Button1, input.Button1,
	} {
		romtest.Advance(t, m, button, 8)
		romtest.Advance(t, m, 0, 12)
	}
	for i, c := range "NEXT TWO CRAB AND 4 4 SKITTERS" {
		glyph := strings.IndexRune(" 0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ?", c)
		romtest.CheckPixels(t, m, 22, i+1, func(n int) byte { return pair[0][p.Tiles.Tiles[glyph][n]] })
	}
}
