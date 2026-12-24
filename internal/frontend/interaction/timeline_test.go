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
