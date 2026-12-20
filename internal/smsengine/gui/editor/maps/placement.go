package maps

import (
	"errors"
	"fmt"
	"image"

	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/project"
)

// Check the transformed footprint without building a placement draft on every frame.
func (r *Room) placementHint(at image.Point) string {
	if r.group.set == 0 || (r.Tool != PaintTiles && r.Tool != PaintScenery) || r.Placement.Active() {
		return ""
	}
	size := r.groupSize()
	stamp := tilemap.Stamp{Size: size}
	if stamp.Fits(at) {
		return ""
	}
	if !stamp.Fits(image.Point{}) {
		return fmt.Sprintf("%d × %d tiles exceed the %d × %d room. Choose a smaller group.", size.X, size.Y, tilemap.Columns, tilemap.Rows)
	}
	if size == image.Pt(tilemap.Columns, tilemap.Rows) {
		return "This fills the room. Place it at the top-left cell (0, 0)."
	}
	return fmt.Sprintf("The %d × %d group crosses the room edge. Move it inside.", size.X, size.Y)
}

// Capture the brush on press. Defer the undo entry until release so canceling
// leaves both stacks and the saved revision intact.
func (w *Editor) beginPlacement(at image.Point) {
	r := &w.Room
	r.Placement.Cancel()
	if reason := r.placementHint(at); reason != "" {
		if w.Warn != nil {
			w.Warn(errors.New(reason))
		}
		return
	}
	p := w.Graphics()
	c := r.group
	stamp, draft, err := tilemap.SheetStamp(p, c.set, c.region, r.Transform, r.brushPalette(), r.Priority, r.skipBlanks)
	if err != nil {
		if w.Warn != nil {
			w.Warn(err)
		}
		return
	}
	var cfg project.Config
	if w.BrushConfig != nil {
		cfg, err = w.BrushConfig(draft)
		if err != nil {
			if w.Warn != nil {
				w.Warn(err)
			}
			return
		}
	}
	if len(draft.Tiles) > len(p.Tiles) {
		r.strokeProject = &draft
	}
	changed := false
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
			changed = true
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
		if changed && w.BrushConfig != nil {
			r.brushStatus = w.previewBrush(&cfg, draft)
			changed = false
		}
	}, func(commit bool) {
		r.strokeProject = nil
		if before := r.History.Pending(); before != nil {
			if commit && w.CommitBrush != nil {
				if err := w.CommitBrush(draft); err != nil {
					commit = false
					w.Warn(placementError(err))
				}
			}
			if !commit {
				r.Layers = before.Layers
				r.Dirty, r.Redraw = dirty, true
			}
		}
		r.brushStatus = ""
		r.History.Finish(commit)
	})
}

func placementError(err error) error {
	if errors.Is(err, tilemap.ErrPaletteConflict) {
		return fmt.Errorf("Palette conflict. Try another slot. %w", err)
	}
	return err
}

// Reuse the stroke's project snapshot. Recount only when a pointer sample
// changed the room, after all intermediate group stamps have been applied.
func (w *Editor) previewBrush(cfg *project.Config, draft tile.Project) string {
	if err := w.SaveRooms(cfg, draft); err != nil {
		return err.Error()
	}
	usage, err := cfg.BackgroundUsage()
	if err != nil {
		return placementError(err).Error()
	}
	if excess := usage.Slots - cfg.PatternLimit(); excess > 0 {
		return fmt.Sprintf("Over by %d patterns · release cancels", excess)
	}
	r := &w.Room
	before := r.History.Pending().Layers
	changed := 0
	for y, row := range r.Visual {
		for x, c := range row {
			if c != before.Visual[y][x] || !sameScenery(r.Scenery[y][x], before.Scenery[y][x]) {
				changed++
			}
		}
	}
	return fmt.Sprintf("%d changed · %d/%d patterns", changed, usage.Slots, cfg.PatternLimit())
}

func sameScenery(a, b *tilemap.Cell) bool { return a == b || a != nil && b != nil && *a == *b }

func (r *Room) BrushStatus() string { return r.brushStatus }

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
	if inside {
		p = w.Room.placementOrigin(cursor)
	}
	if !pressed {
		g.Route(w.mapFocused(), true, p, inside)
	}
	g.Route(w.mapFocused(), pressed, p, inside)
	return true
}
