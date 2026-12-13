package edit

import (
	"image"
	"slices"
	"testing"
)

func TestCaptureAndHandoff(t *testing.T) {
	var g Gesture
	var points []int
	var commits []bool
	begin := func(x int) {
		g.Begin(image.Pt(x, 0), func(p image.Point) { points = append(points, p.X) }, func(commit bool) {
			if g.Active() {
				t.Fatal("ended gesture still owns input")
			}
			commits = append(commits, commit)
		})
	}
	begin(1)
	g.Route(true, true, image.Pt(2, 0), true)
	g.Route(true, true, image.Pt(3, 0), false)
	g.Route(true, false, image.Point{}, false)
	g.Cancel()
	begin(4)
	g.Route(false, true, image.Pt(5, 0), true)
	g.Route(true, true, image.Pt(6, 0), true)
	begin(7)
	begin(8)
	g.Release()
	if !slices.Equal(points, []int{1, 2, 4, 7, 8}) || !slices.Equal(commits, []bool{true, false, false, true}) {
		t.Fatalf("points %v, commits %v", points, commits)
	}
}
