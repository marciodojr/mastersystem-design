package tileeditor

import (
	"image"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// A rectangle stores the actual filtered project slots in visual row order.
// Disjoint browser selections never participate in pixel addressing.
type artwork struct {
	slots     []int
	columns   int
	selection image.Rectangle
}

func (e *editor) region() artwork {
	if len(e.art.slots) > 0 {
		return e.art
	}
	return artwork{[]int{e.selectedTile}, 1, e.art.selection}
}

func (a artwork) bounds() image.Rectangle { return box(0, 0, a.columns*8, len(a.slots)/a.columns*8) }

func (a artwork) area() image.Rectangle {
	if !a.selection.Empty() {
		return a.selection
	}
	return a.bounds()
}

func (a artwork) pixel(tiles []tile.Tile, p image.Point) *byte {
	slot := a.slots[p.Y/8*a.columns+p.X/8]
	return &tiles[slot][p.Y%8*8+p.X%8]
}

func (e *editor) resetArt() {
	e.art = artwork{}
	e.browser.extra = nil
	e.pixelOffset = image.Point{}
	e.zoomShift = image.Point{}
	e.gesture.Release()
	e.browser.reveal = true
}

type patch struct {
	size image.Point
	data []byte
}

func (e *editor) capture(area image.Rectangle) patch {
	a := e.region()
	result := patch{area.Size(), make([]byte, area.Dx()*area.Dy())}
	for i := range result.data {
		result.data[i] = *a.pixel(e.project.Tiles, area.Min.Add(image.Pt(i%area.Dx(), i/area.Dx())))
	}
	return result
}

func (e *editor) applyPixels(action string) {
	a := e.region()
	r := a.area()
	if len(a.slots) == 1 && r == a.bounds() {
		transform := tileTransforms[action]
		if transform != tilemap.Identity {
			pattern := &e.project.Tiles[a.slots[0]]
			if result := transform.Apply(*pattern); result != *pattern {
				*pattern = result
				e.markDirty()
			}
			return
		}
	}
	if action == "copy" {
		e.clip = e.capture(r)
		return
	}
	if action == "paste" {
		if len(e.clip.data) == 0 {
			return
		}
		if e.clip.size.X > r.Dx() || e.clip.size.Y > r.Dy() {
			e.report("Paste needs a larger selection.", true)
			return
		}
		r.Max = r.Min.Add(e.clip.size)
	}
	if (action == "rotate_left" || action == "rotate_right") && r.Dx() != r.Dy() {
		e.report("Select a square to rotate without overwriting adjacent pixels.", true)
		return
	}
	src := e.capture(r)
	w, h := r.Dx(), r.Dy()
	changed := false
	for i, v := range src.data {
		x, y := i%w, i/w
		switch action {
		case "clear":
			v = 0
		case "paste":
			v = e.clip.data[i]
		case "flip_horizontal":
			v = src.data[y*w+w-1-x]
		case "flip_vertical":
			v = src.data[(h-1-y)*w+x]
		case "rotate_left":
			v = src.data[x*w+w-1-y]
		case "rotate_right":
			v = src.data[(h-1-x)*w+y]
		case "shift":
			v = src.data[y*w+(x+w-1)%w]
		}
		if v != src.data[i] {
			*a.pixel(e.project.Tiles, r.Min.Add(image.Pt(x, y))) = v
			changed = true
		}
	}
	if changed {
		e.markDirty()
	}
}

func (e *editor) transformTile(t tilemap.Transform) {
	switch t {
	case tilemap.FlipHorizontal:
		e.applyPixels("flip_horizontal")
	case tilemap.FlipVertical:
		e.applyPixels("flip_vertical")
	case tilemap.Rotate270:
		e.applyPixels("rotate_left")
	case tilemap.Rotate90:
		e.applyPixels("rotate_right")
	}
}

// GridLine visits the cells between two grid positions, including both endpoints.
func GridLine(from, to image.Point, put func(image.Point)) {
	d := to.Sub(from)
	n := max(1, d.X, -d.X, d.Y, -d.Y)
	for i := 0; i <= n; i++ {
		put(from.Add(d.Mul(i).Div(n)))
	}
}

type stroke struct {
	right, dirty bool
	origin       image.Point
	ink          byte
	before       []tile.Tile
	revision     uint64
	prior        image.Rectangle
}

func (e *editor) startStroke(p image.Point, right bool) {
	e.cancelStroke()
	a := e.region()
	if e.tool == "pick" {
		v := *a.pixel(e.project.Tiles, p)
		if right {
			e.secondary = v
		} else {
			e.selectedColor = v
		}
		return
	}
	s := stroke{right: right, dirty: e.dirty, origin: p, ink: e.selectedColor, before: slices.Clone(e.project.Tiles), revision: e.editRevision, prior: e.art.selection}
	if right {
		s.ink = e.secondary
	}
	if e.tool == "erase" {
		s.ink = 0
	}
	e.stroke = s
	e.lastCell = p
	e.gesture.Begin(p, e.dragStroke, func(committed bool) {
		if !committed {
			copy(e.project.Tiles, e.stroke.before)
			e.dirty = e.stroke.dirty
			e.editRevision = e.stroke.revision
			e.art.selection = e.stroke.prior
		} else if e.editRevision != e.stroke.revision {
			e.changes.Commit(e.project, e.editRevision)
		}
		e.stroke = stroke{}
	})
}

func (e *editor) cancelStroke() { e.gesture.Cancel() }

func (e *editor) dragStroke(p image.Point) {
	a := e.region()
	s := &e.stroke
	r := image.Rect(s.origin.X, s.origin.Y, p.X, p.Y)
	r.Max = r.Max.Add(image.Pt(1, 1))
	if e.tool == "select" {
		e.art.selection = r
		return
	}
	area := a.area()
	changed := false
	put := func(q image.Point) {
		if q.In(area) {
			v := a.pixel(e.project.Tiles, q)
			if *v != s.ink {
				*v = s.ink
				changed = true
			}
		}
	}
	switch e.tool {
	case "fill":
		if !p.In(area) {
			return
		}
		old := *a.pixel(e.project.Tiles, p)
		if old == s.ink {
			return
		}
		queue := []image.Point{p}
		put(p)
		for len(queue) > 0 {
			q := queue[0]
			queue = queue[1:]
			for _, d := range [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				n := q.Add(d)
				if n.In(area) && *a.pixel(e.project.Tiles, n) == old {
					put(n)
					queue = append(queue, n)
				}
			}
		}
	case "line", "rect", "solid":
		copy(e.project.Tiles, s.before)
		e.dirty = s.dirty
		e.editRevision = s.revision
		if e.tool == "line" {
			GridLine(s.origin, p, put)
		} else {
			for y := r.Min.Y; y < r.Max.Y; y++ {
				for x := r.Min.X; x < r.Max.X; x++ {
					if e.tool == "solid" || x == r.Min.X || x == r.Max.X-1 || y == r.Min.Y || y == r.Max.Y-1 {
						put(image.Pt(x, y))
					}
				}
			}
		}
	default:
		GridLine(e.lastCell, p, put)
	}
	if changed && e.editRevision == s.revision {
		e.markDirty()
	}
	e.lastCell = p
}
