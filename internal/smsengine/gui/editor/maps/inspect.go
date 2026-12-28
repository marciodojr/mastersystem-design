package maps

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (r *Room) inspectionLayer() string {
	return [...]string{"Visual", "Environment", "Entities"}[r.activeTool().Layer()]
}

// Pin only the coordinates. Read the current layers on every draw, even
// after undo or a change to the shared artwork.
func (r *Room) pinInspection(p image.Point) {
	if r.pin != nil && *r.pin == p {
		r.pin = nil
		return
	}
	r.pin = &p
	if r.activeTool() == PaintSolid {
		// Keep the existing Cell inspector useful when returning to the brush.
		r.inspected, r.hasInspected = p, true
	}
}

func (r *Room) inspectionCell(cursor image.Point) (image.Point, bool) {
	if r.pin != nil {
		return *r.pin, true
	}
	return r.CellAt(cursor)
}

func (w *Editor) drawInspection(v *ebiten.Image, b image.Rectangle, g tile.Project) {
	r := &w.Room
	p, ok := r.inspectionCell(w.inspectorCursor())
	if !ok {
		w.toolLabel(v, b, 8, "Hover over a map cell.")
		w.toolLabel(v, b, 34, "Click to pin its details.")
		w.toolLabel(v, b, 60, "Press Esc to return to editing.")
		return
	}
	help := "Click to pin  ·  Esc to exit"
	title := fmt.Sprintf("X %d    Y %d", p.X, p.Y)
	if r.pin != nil {
		title += "    ·    Pinned"
		help = "Right-click to unpin  ·  Esc to exit"
	}
	w.toolLabel(v, b, 6, title)
	theme.DrawCaption(v, w.Face.Source, image.Rect(b.Min.X+3, b.Max.Y-28, b.Max.X, b.Max.Y), help)
	b.Min.Y += 34
	switch r.activeTool().Layer() {
	case 0:
		pair := r.MapPalettes(g)
		for i, cell := range []*tilemap.Cell{&r.Visual[p.Y][p.X], r.Scenery[p.Y][p.X]} {
			name := [...]string{"Base", "Scenery"}[i]
			if cell == nil {
				w.toolLabel(v, b, 10, name+" · empty")
				continue
			}
			thumb := b.Min.Add(image.Pt(3, 1))
			ui.FillRect(v, image.Rectangle{Min: thumb, Max: thumb.Add(image.Pt(40, 40))}, theme.Background)
			if cell.Tile >= 0 && cell.Tile < len(g.Tiles) && int(cell.Palette) < len(pair) {
				tilepreview.Draw(v, thumb, 5, cell.Transform.Apply(g.Tiles[cell.Tile]), pair[cell.Palette], i == 1)
			}
			label := b
			label.Min.X += 51
			line := fmt.Sprintf("%s · Tile %d", name, cell.Tile)
			if cell.Transform != tile.Identity {
				line += " · " + strings.ReplaceAll(string(cell.Transform), "-", " ")
			}
			w.toolLabel(v, label, 0, line)
			w.toolLabel(v, label, 22, fmt.Sprintf("Palette %d · Priority %d", cell.Palette, priorityValue(cell.Priority)))
			b.Min.Y += 54
		}
	case 1:
		flags := r.Environment[p.Y][p.X].Properties
		w.toolLabel(v, b, 0, fmt.Sprintf("Properties · 0x%04X", flags))
		names := propertyNames(flags)
		for i := 0; i < len(names); i += 3 {
			w.toolLabel(v, b, 22+20*(i/3), strings.Join(names[i:min(i+3, len(names))], " · "))
		}
	case 2:
		// A spawn and a pickup can share an anchor. Show both without
		// selecting an instance or borrowing the placement brush.
		found := false
		for _, entry := range r.Placements {
			if entry.Column != p.X || entry.Row != p.Y {
				continue
			}
			found = true
			d, ok := w.Actors.Library.Entity(entry.DefinitionID)
			name := entry.DefinitionID
			label := b
			if ok {
				name = d.Name
				w.entityThumb(v, g, d, image.Rect(3, 0, 47, 44).Add(b.Min))
				label.Min.X += 51
			}
			w.toolLabel(v, label, 0, name+" · "+string(entry.Type))
			w.toolLabel(v, label, 22, entry.ID)
			b.Min.Y += 54
		}
		if !found {
			w.toolLabel(v, b, 0, "No entity at this cell.")
		}
	}
}
