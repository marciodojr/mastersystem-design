package edit

import (
	"image"
	"testing"
)

func TestSelectionShapeAndEdge(t *testing.T) {
	from, to := image.Pt(23, 1), image.Pt(0, 22)
	cells := SelectionShape("line", from, to, 8, nil)
	if len(cells) != 3 || !cells[image.Pt(2, 0)] || !cells[image.Pt(1, 1)] || !cells[image.Pt(0, 2)] {
		t.Fatal(cells)
	}
	// A connected ink path crosses one tile edge. The diagonal pixel below is isolated.
	matches := func(p image.Point) bool { return p.In(image.Rect(7, 7, 10, 8)) || p == image.Pt(10, 8) }
	wand := SelectionShape("wand", image.Pt(7, 7), image.Point{}, 8, matches)
	if len(wand) != 2 || !wand[image.Point{}] || !wand[image.Pt(1, 0)] {
		t.Fatal(wand)
	}
	ToggleCells(cells, wand)
	if !cells[image.Pt(1, 1)] || len(cells) != 5 || len(wand) != 2 {
		t.Fatal(cells, wand)
	}
	ToggleCells(cells, wand)
	if len(cells) != 3 {
		t.Fatal(cells)
	}
	contains := func(p image.Point) bool { return p.In(image.Rect(0, 0, 7, 7)) && p != image.Pt(3, 3) }
	if !SelectionEdge(image.Pt(2, 3), contains) || !SelectionEdge(image.Pt(0, 3), contains) || SelectionEdge(image.Pt(1, 1), contains) {
		t.Fatal("expected borders around both outer edge and hole")
	}
}
