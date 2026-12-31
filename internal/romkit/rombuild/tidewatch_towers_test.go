package rombuild_test

import (
	"path/filepath"
	"testing"
)

func TestTidewatchTowers(t *testing.T) {
	const (
		straight = 0
		bend     = 1
		none     = 3
	)
	rom := buildCopiedWorkspace(t, filepath.Join(filepath.Dir(mode4Example), "tidewatch", "starter"))
	for _, tc := range []struct {
		name, keys                           string
		coins, beacon, pad, buying, finished byte
	}{
		{"Bolt", "RZZZ", 4, 2, bend, 0, 1},
		{"Mortar", "ZRZZ", 4, 2, straight, 0, 1},
		{"Frost", "RZRRZZ", 5, 1, bend, 0, 1},
		{"Coil", "RZRRRZZ", 5, 2, bend, 0, 1},
		{"Flare", "UURZLLZZ", 4, 2, bend, 0, 1},
		{"Blind Bolt", "UURZZZ", 0, 0, bend, 0, 1},
		{"Drum", "ZLZLZRRZZ", 4, 2, bend, 0, 1},
		{"Drum in storm", "UZLZLZRRZZ", 5, 2, bend, 0, 1},
		{"Drum alone", "ZLZZ", 4, 0, none, 0, 1},
		{"Flare in storm", "URZLLZZ", 6, 1, bend, 0, 1},
		{"No coins", "ZLZLZZ", 4, 2, none, 1, 0},
		{"Split budget", "ZLZLZZX", 4, 2, none, 0, 0},
		{"Cancel", "ZRX", 6, 2, none, 0, 0},
		{"Cancel sale", "ZZLLZX", 0, 2, straight, 0, 0},
		{"Refund", "ZZLLZZ", 6, 2, none, 0, 0},
		{"One Drum", "ZLZLZLZ", 4, 2, none, 1, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			trace := tidewatchTrace(t, rom, tc.keys)
			last := trace[len(trace)-1]
			if last.coins != tc.coins || last.health != tc.beacon || last.tower != tc.pad || last.buying != tc.buying || last.finished != tc.finished {
				t.Errorf("got %+v, expected %+v", last, tc)
			}
		})
	}
}
