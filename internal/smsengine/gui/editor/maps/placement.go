package maps

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// Capture the brush on press. Defer the undo entry until release so canceling
// leaves both stacks and the saved revision intact.
func (r *Room) beginPlacement(at image.Point) {
	r.Placement.Cancel()
	brush := tilemap.Cell{Tile: r.Selected, Transform: r.Transform, Palette: r.palette, Priority: r.Priority}
	scenery := r.Tool == PaintScenery
	dirty := r.Dirty

	r.Placement.Begin(at, func(p image.Point) {
		base := &r.Visual[p.Y][p.X]
		overlay := &r.Scenery[p.Y][p.X]
		if (scenery && *overlay != nil && **overlay == brush) || (!scenery && *base == brush) {
			return
		}
		if r.History.Pending() == nil {
			r.History.Begin(r.Snapshot())
		}
		if scenery {
			cell := brush
			*overlay = &cell
		} else {
			*base = brush
		}
		r.MarkDirty()
	}, func(commit bool) {
		if before := r.History.Pending(); !commit && before != nil {
			r.Layers = before.Layers
			r.Dirty, r.Redraw = dirty, true
		}
		r.History.Finish(commit)
	})
}

func (w *Editor) routePlacement(cursor image.Point, clicked, pressed bool) bool {
	g := &w.Room.Placement
	if !g.Active() {
		return false
	}
	if clicked {
		// A new press implies the previous button was released.
		g.Release()
		return false
	}
	p, inside := w.Room.CellAt(cursor)
	g.Route(w.mapFocused(), pressed, p, inside)
	return true
}
