package ui

import (
	"image"
	"math"
)

// Surface maps a logical editor canvas to its destination in the window.
type Surface struct {
	Origin, Size image.Point
	Scale        float64
}

// FitSurface centers a fixed-size editor horizontally and scales it down to
// fit the available bounds. The editor keeps its native scale when it fits.
func FitSurface(bounds image.Rectangle, size image.Point) Surface {
	scale := min(float64(bounds.Dx())/float64(size.X), float64(bounds.Dy())/float64(size.Y), 1)
	width := int(float64(size.X) * scale)
	origin := bounds.Min.Add(image.Pt((bounds.Dx()-width)/2, 0))
	return Surface{Origin: origin, Size: size, Scale: scale}
}

// Local converts a window position to editor coordinates. Floor keeps points
// outside the top and left edges outside the logical canvas.
func (surface Surface) Local(point image.Point) image.Point {
	point = point.Sub(surface.Origin)
	return image.Pt(
		int(math.Floor(float64(point.X)/surface.Scale)),
		int(math.Floor(float64(point.Y)/surface.Scale)),
	)
}
