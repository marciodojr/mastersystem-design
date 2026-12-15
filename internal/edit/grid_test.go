package edit

import (
	"image"
	"reflect"
	"testing"
)

func TestGridSelection(t *testing.T) {
	for _, step := range []int{1, 8} {
		a, b := image.Pt(3, 4).Mul(step), image.Pt(1, 2).Mul(step)
		r := GridRectangle(a, b, step)
		if r != image.Rect(1, 2, 4, 5) || r != GridRectangle(b, a, step) {
			t.Fatal("reverse drag", step, r)
		}
		old := GridSelection(nil, r, false)
		cut := GridRectangle(image.Pt(2, 3).Mul(step), image.Pt(2, 3).Mul(step), step)
		toggled := GridSelection(old, cut, true)
		if len(old) != 9 || len(toggled) != 8 || toggled[image.Pt(2, 3)] || !reflect.DeepEqual(old, GridSelection(toggled, cut, true)) {
			t.Fatal("toggle", step)
		}
		if len(GridSelection(old, cut, false)) != 1 {
			t.Fatal("replacement", step)
		}
	}
}
