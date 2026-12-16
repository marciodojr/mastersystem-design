package edit

import "image"

var neighbors = [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

// SelectionEdge reports the one-pixel inner border, including borders of holes.
func SelectionEdge(p image.Point, contains func(image.Point) bool) bool {
	for _, d := range neighbors {
		if !contains(p.Add(d)) {
			return true
		}
	}
	return false
}

// SelectionShape works in displayed pixels. A tile wand expands each touched
// pixel to its tile only after tracing the four-connected ink region.
func SelectionShape(shape string, start, end image.Point, step int, matches func(image.Point) bool) map[image.Point]bool {
	cells := map[image.Point]bool{}
	switch shape {
	case "line":
		GridLine(start.Div(step), end.Div(step), func(p image.Point) { cells[p] = true })
	case "wand":
		seen := map[image.Point]bool{start: true}
		queue := []image.Point{start}
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			cells[p.Div(step)] = true
			for _, d := range neighbors {
				n := p.Add(d)
				if !seen[n] && matches(n) {
					seen[n] = true
					queue = append(queue, n)
				}
			}
		}

	default:
		return GridSelection(nil, GridRectangle(start, end, step), false)
	}
	return cells
}

// ToggleCells combines a fresh gesture with the unchanged selection at press.
func ToggleCells(cells, prior map[image.Point]bool) {
	for p := range prior {
		if cells[p] {
			delete(cells, p)
		} else {
			cells[p] = true
		}
	}
}
