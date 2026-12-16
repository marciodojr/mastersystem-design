package maps

import (
	"fmt"
	"image"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// Capture the brush on press. Defer the undo entry until release so canceling
// leaves both stacks and the saved revision intact.
func (w *Editor) beginPlacement(at image.Point) {
	r := &w.Room
	r.Placement.Cancel()
	p, _ := w.Graphics()
	c := r.group
	stamp, draft, err := tilemap.SheetStamp(p, c.set, c.region, r.Transform, r.brushPalette(), r.Priority, r.skipBlanks)
	if err == nil && !stamp.Fits(at) {
		err = fmt.Errorf("the whole group must fit inside the room")
	}
	if err != nil {
		if w.Warn != nil {
			w.Warn(err)
		}
		return
	}
	if len(draft.Tiles) > len(p.Tiles) {
		r.strokeProject = &draft
	}
	scenery := r.Tool == PaintScenery
	dirty := r.Dirty
	paint := func(offset image.Point) {
		anchor := at.Add(image.Pt(offset.X*stamp.Size.X, offset.Y*stamp.Size.Y))
		if stamp.Fits(anchor) {
			r.strokeAnchor = anchor
		}
		if stamp.Paint(r.Layers, anchor, scenery, func() {
			if r.History.Pending() == nil {
				r.History.Begin(r.Snapshot())
			}
		}) {
			r.MarkDirty()
		}
	}
	var last image.Point
	started := false
	r.Placement.Begin(at, func(pt image.Point) {
		d := pt.Sub(at)
		next := image.Pt(d.X/stamp.Size.X, d.Y/stamp.Size.Y)
		if !started {
			paint(next)
			started = true
		} else if next != last {
			edit.GridLine(last, next, paint)
			last = next
		}
	}, func(commit bool) {
		r.strokeProject = nil
		if before := r.History.Pending(); before != nil {
			if commit && w.CommitBrush != nil {
				if err := w.CommitBrush(draft); err != nil {
					commit = false
					w.Warn(err)
				}
			}
			if !commit {
				r.Layers = before.Layers
				r.Dirty, r.Redraw = dirty, true
			}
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
	if !pressed {
		g.Route(w.mapFocused(), true, p, inside)
	}
	g.Route(w.mapFocused(), pressed, p, inside)
	return true
}
