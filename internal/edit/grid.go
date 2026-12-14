package edit

import "image"

// GridLine visits the cells between two grid positions, including both endpoints.
func GridLine(from, to image.Point, put func(image.Point)) {
	d := to.Sub(from)
	n := max(1, d.X, -d.X, d.Y, -d.Y)
	for i := 0; i <= n; i++ {
		put(from.Add(d.Mul(i).Div(n)))
	}
}
