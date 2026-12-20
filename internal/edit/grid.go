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

// GridRectangle returns the cells touched by both pixel endpoints and
// everything between them, regardless of drag direction.
func GridRectangle(anchor, cursor image.Point, step int) image.Rectangle {
	a, b := anchor.Div(step), cursor.Div(step)
	r := image.Rect(a.X, a.Y, b.X, b.Y)
	r.Max = r.Max.Add(image.Pt(1, 1))
	return r
}

// GridSelection derives each preview from the selection at pointer down.
// Moving a corner back over prior cells never leaves a trail.
func GridSelection(prior map[image.Point]bool, region image.Rectangle, toggle bool) map[image.Point]bool {
	result := make(map[image.Point]bool)
	if toggle {
		for p := range prior {
			result[p] = true
		}
	}
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			p := image.Pt(x, y)
			if result[p] {
				delete(result, p)
			} else {
				result[p] = true
			}
		}
	}
	return result
}

// StampOrigin centers even spans on grid lines and odd spans on cells.
// Only a span covering the entire axis has a single possible origin.
func StampOrigin(pos image.Point, cell int, size, limit image.Point) image.Point {
	axis := func(pixel, tiles, limit int) int {
		if tiles == limit {
			return 0
		}
		// Even spans center on a grid line. Round before subtracting the
		// half-width so a negative origin still fails the room bounds check.
		if tiles%2 == 0 {
			pixel += cell / 2
		}
		return pixel/cell - tiles/2
	}
	return image.Pt(axis(pos.X, size.X, limit.X), axis(pos.Y, size.Y, limit.Y))
}
