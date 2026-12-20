package edit

import (
	"image"
	"maps"
	"testing"
)

func TestSelectionShapeAndEdge(t *testing.T) {
	from, to := image.Pt(23, 1), image.Pt(0, 22)
	cells := SelectionShape("line", from, to, 8, nil)
	if len(cells) != 3 || !cells[image.Pt(2, 0)] || !cells[image.Pt(1, 1)] || !cells[image.Pt(0, 2)] {
		t.Fatal(cells)
	}
	contains := func(p image.Point) bool { return p.In(image.Rect(0, 0, 7, 7)) && p != image.Pt(3, 3) }
	if !SelectionEdge(image.Pt(2, 3), contains) || !SelectionEdge(image.Pt(0, 3), contains) || SelectionEdge(image.Pt(1, 1), contains) {
		t.Fatal("expected borders around both outer edge and hole")
	}
}

func TestWandOnlySelectsConnectedPixels(t *testing.T) {
	// Cross the vertical seam. The last dot touches the stripe diagonally in a third tile.
	stripe := map[image.Point]bool{image.Pt(7, 7): true, image.Pt(8, 7): true, image.Pt(9, 7): true}
	dot := image.Pt(10, 8)
	matches := func(p image.Point) bool { return stripe[p] || p == dot }
	for _, step := range []int{1, 8} {
		got := SelectionShape("wand", image.Pt(7, 7), dot, step, matches)
		if !maps.Equal(got, stripe) {
			t.Fatalf("step %d: %v", step, got)
		}
		island := SelectionShape("wand", dot, dot, step, matches)
		if len(island) != 1 || !island[dot] {
			t.Fatal(island)
		}
		ToggleCells(got, island)
		if len(got) != 4 || !got[dot] || len(island) != 1 {
			t.Fatal(got, island)
		}
		ToggleCells(got, island)
		if !maps.Equal(got, stripe) {
			t.Fatal(got)
		}
	}
}
