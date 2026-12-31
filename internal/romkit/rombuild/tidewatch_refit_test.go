package rombuild_test

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestTidewatchRefit(t *testing.T) {
	rom := buildCopiedWorkspace(t, filepath.Join(filepath.Dir(mode4Example), "tidewatch", "starter"))
	for _, tc := range []struct {
		name, keys string
		charge     byte
	}{
		{"Bolt", "ZZ", 6}, {"Mortar", "ZRZ", 6}, {"Frost", "ZRRZ", 4}, {"Coil", "ZRRRZ", 5}, {"Flare", "ZLLZ", 4}, {"Drum", "ZLZ", 2},
	} {
		for _, other := range []string{"", "R"} {
			t.Run(tc.name+other, func(t *testing.T) {
				keys := "LRD" + tc.keys + "LU" + other + "ZURZRZUZXX"
				frames := tidewatchTrace(t, rom, keys)
				// Buy, try the competing branch, finish the chosen one,
				// try a third rank and undo. Inspect the purse after each tap.
				check := func(prefix string, want byte) {
					t.Helper()
					// Trace starts ten frames before the first key.
					if got := frames[10+20*len(prefix)-2].coins; got != want {
						t.Fatalf("%s: %d coins, want %d", prefix, got, want)
					}
				}
				bought := "LRD" + tc.keys
				first := bought + "LU" + other + "Z"
				locked := first + "URZ"
				full := locked + "RZ"
				check("LRD", 11)
				check(bought, 11-tc.charge)
				check(first, 10-tc.charge)
				check(locked, 10-tc.charge)
				check(full, 8-tc.charge)
				check(full+"UZ", 8-tc.charge)
				check(keys, 11)
			})
		}
	}
	for _, tc := range []struct {
		name, keys    string
		coins, hearts byte
	}{
		{"Pierce", "LRDZZLUZRZ", 9, 2},
		{"Skewer", "LRDZZLUZUZRZ", 7, 2},
		{"Chisel", "LRRDZZLURZLZLZZ", 4, 2},
		{"Breach", "LRRDZZLURZUZLZLZZ", 2, 2},
		{"Wide", "LRDZRZLUZRZ", 9, 2},
		{"Aftershock", "LRDZRZLUZUZRZ", 7, 2},
		{"Ember", "LRDZRZLURZRZ", 9, 2},
		{"Trail", "LRDZRZLURZUZRZ", 7, 2},
		{"Deep", "LLLLLLDZRRZLUZRZ", 7, 2},
		{"Freeze", "LLLLLLDZRRZLUZUZRZ", 5, 2},
		{"Mist", "LRDZRRZLURZRZ", 9, 0},
		{"Front", "LRDZRRZLURZUZRZ", 9, 2},
		{"Relay", "LRDZRRRZLUZRZ", 10, 2},
		{"Fork", "LRDZRRRZLUZUZRZ", 8, 2},
		{"Charge", "LRRRRRRDZRRRZLURZRZ", 7, 2},
		{"Surge", "LRRRRRRDZRRRZLURZUZRZ", 5, 2},
		{"Searchlight", "LRRRRRDLZLLZLLUZRRZ", 8, 2},
		{"Mark", "LRRRRRDLZLLZLLUZUZRRZ", 6, 2},
		{"Sky", "LRRRRDZLLZLURZLZLZZ", 6, 2},
		{"Grounding", "LRRRRDZLLZLURZUZLZLZZ", 4, 2},
		{"Cadence", "LRDZZLLZLZLLUZRRZ", 7, 2},
		{"Double", "LRDZZLLZLZLLUZUZRRZ", 5, 2},
		{"Ward", "LLLLLDZZLLZLZLLURZRRZ", 4, 2},
		{"Echo", "LLLLLDZZLLZLZLLURZUZRRZ", 2, 2},
		{"ArmorLine", "LRDZZLURZUZRZ", 6, 1},
		{"LineArmor", "LRRDZZLUZUZRZ", 2, 0},
		{"Breach without Drum", "LRRDZZLURZUZRZ", 4, 2},
		// Five sprites after the split, a slowing patch and the supporting Drum.
		{"Cold front with escorts", "LRRRDZRRZLURZUZLZLZZ", 8, 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trace := tidewatchTrace(t, rom, tc.keys)
			last := trace[len(trace)-1]
			if last.finished == 0 || last.coins != tc.coins || last.health != tc.hearts || (last.health != 0 && last.remaining != 0) {
				t.Fatalf("unexpected result %+v", last)
			}
		})
	}
	// Three coins spent on Frost upgrades, two on a Drum and one on
	// Cadence. The last coin cannot buy Double Time.
	poor := tidewatchTrace(t, rom, "LDZRRZLUZUZLZLZLLUZUZ")
	if poor[len(poor)-1].coins != 1 {
		t.Fatal("overspent on Drum")
	}
	// After a loss retry, leave refit and then leave scouting.
	retry := "LRRDZZLUZUZRZ" + strings.Repeat("-", 38) + "Z"
	trace := tidewatchTrace(t, rom, retry+"DU")
	for i, want := range []byte{11, 3, 6} {
		frame := trace[10+20*(len(retry)+i)-2]
		if frame.coins != want || frame.health != 2 || frame.finished != 0 {
			t.Fatalf("retry %d: %+v", i, frame)
		}
	}
}
