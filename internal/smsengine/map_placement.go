package smsengine

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// Capture the brush on press. Defer the undo entry until release so canceling
// leaves both stacks and the saved revision intact.
func (r *roomEditor) beginPlacement(at image.Point) {
	r.placement.Cancel()
	brush := tilemap.Cell{Tile: r.selected, Transform: r.transform, Palette: r.palette, Priority: r.priority}
	scenery := r.tool == paintScenery
	dirty := r.dirty

	r.placement.Begin(at, func(p image.Point) {
		base := &r.Visual[p.Y][p.X]
		overlay := &r.Scenery[p.Y][p.X]
		if (scenery && *overlay != nil && **overlay == brush) || (!scenery && *base == brush) {
			return
		}
		if r.history.Pending() == nil {
			r.history.Begin(r.snapshot())
		}
		if scenery {
			cell := brush
			*overlay = &cell
		} else {
			*base = brush
		}
		r.markDirty()
	}, func(commit bool) {
		if before := r.history.Pending(); !commit && before != nil {
			r.Layers = before.layers
			r.dirty, r.redraw = dirty, true
		}
		r.history.Finish(commit)
	})
}

func (w *workspace) routePlacement(cursor image.Point, clicked, pressed bool) bool {
	g := &w.room.placement
	if !g.Active() {
		return false
	}
	if clicked {
		// A new press implies the previous button was released.
		g.Release()
		return false
	}
	p, inside := w.room.cellAt(cursor)
	g.Route(w.mapFocused(), pressed, p, inside)
	return true
}
