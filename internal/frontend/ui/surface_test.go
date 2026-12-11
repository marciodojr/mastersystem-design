package ui

import (
	"image"
	"testing"
)

func TestFitSurfaceMapsWindowCoordinates(t *testing.T) {
	editor := image.Pt(1000, 720)
	for _, test := range []struct {
		name   string
		bounds image.Rectangle
		origin image.Point
		scale  float64
	}{
		{"native", image.Rect(0, 50, 1160, 790), image.Pt(80, 50), 1},
		{"height limited", image.Rect(0, 50, 780, 590), image.Pt(15, 50), 0.75},
		{"width limited", image.Rect(10, 60, 510, 680), image.Pt(10, 60), 0.5},
	} {
		t.Run(test.name, func(t *testing.T) {
			surface := FitSurface(test.bounds, editor)
			if surface.Origin != test.origin || surface.Size != editor || surface.Scale != test.scale {
				t.Fatalf("unexpected surface: %+v", surface)
			}
			midpoint := surface.Origin.Add(image.Pt(int(500*test.scale), int(360*test.scale)))
			if got := surface.Local(midpoint); got != image.Pt(500, 360) {
				t.Fatalf("window midpoint mapped to %v", got)
			}
			if got := surface.Local(surface.Origin.Sub(image.Pt(1, 1))); got.X >= 0 || got.Y >= 0 {
				t.Fatalf("position above and left mapped inside the surface: %v", got)
			}
		})
	}
}
