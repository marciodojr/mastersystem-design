package interaction

import (
	"image"
	"slices"
	"testing"
)

func TestTimeline(t *testing.T) {
	v := Timeline{image.Rect(10, 0, 100, 40), 10, 30, []int{0, 8, 20, 28}}
	if v.Hit(59) != 0 || v.Hit(60) != 1 || v.Insert(119) != 1 || v.Insert(120) != 2 || v.Block(1).Dx() != 120 || v.Tick(60) != 8 || v.Reveal(2) != 190 {
		t.Fatal(v)
	}
	var s Selection
	s.Pick(3, false, false)
	s.Pick(1, false, true)
	s.Pick(2, true, false)
	if !slices.Equal(s.Items, []int{1, 3}) {
		t.Fatal(s)
	}
}

func TestTimelineDrop(t *testing.T) {
	v := Timeline{image.Rect(10, 0, 200, 40), 10, 30, []int{0, 8, 20, 21}}
	for _, tc := range []struct {
		x, index int
		replace  bool
	}{
		{10, 0, true}, {39, 0, true}, {40, 1, false}, {60, 1, false}, {79, 1, false},
		{80, 1, true}, {160, 2, false}, {185, 2, true}, {189, 3, false}, {193, 3, false},
	} {
		if i, replace := v.Drop(tc.x); i != tc.index || replace != tc.replace {
			t.Errorf("x=%d: got %d, %v", tc.x, i, replace)
		}
	}
}
