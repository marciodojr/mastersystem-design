package interaction

import "image"

// CanvasWheel separates zoom from scrolling. The configured gestures select zoom
// or horizontal scrolling. An ordinary wheel pans.
func (in Input) CanvasWheel() (scrollX, scrollY, zoom float64) {
	x, y := in.WheelX, in.WheelY
	switch {
	case in.Held("canvas.zoom"):
		return 0, 0, y
	case in.Held("canvas.horizontal_scroll"):
		return x + y, 0, 0
	default:
		return x, y, 0
	}
}

// CanvasWheelAt routes wheel input only to the hovered canvas, outside drags.
// The cursor and viewport must be in the same local coordinate space.
func (in Input) CanvasWheelAt(cursor image.Point, viewport image.Rectangle) (x, y, zoom float64) {
	if !cursor.In(viewport) || in.MouseHeld() || in.Middle.Down {
		return 0, 0, 0
	}
	return in.CanvasWheel()
}

// CanvasPan keeps a drag captured until its initiating button is released,
// even if the pan key is released first or the pointer leaves the viewport.
type CanvasPan struct {
	active bool
	middle bool
	last   image.Point
}

// Update returns the displacement of the artwork in logical pixels.
func (pan *CanvasPan) Update(in Input, viewport image.Rectangle, cursor image.Point) (image.Point, bool) {
	if pan.active {
		if (pan.middle && !in.Middle.Down) || (!pan.middle && !in.Left.Down) {
			pan.active = false
			return image.Point{}, true
		}
		delta := cursor.Sub(pan.last)
		pan.last = cursor
		return delta, true
	}
	if !cursor.In(viewport) {
		return image.Point{}, false
	}
	switch {
	case in.Middle.Clicked:
		pan.middle = true
	case in.Held("canvas.pan") && in.Left.Clicked:
		pan.middle = false
	default:
		return image.Point{}, false
	}
	pan.active = true
	pan.last = cursor
	return image.Point{}, true
}

func (pan CanvasPan) Active() bool { return pan.active }
