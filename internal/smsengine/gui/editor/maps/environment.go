package maps

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/edit"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type EnvironmentBrush struct {
	Operation, Shape, Opacity string
	Start, last               image.Point
	Dragging                  bool
	visibilityChosen          bool
}

func (w *Editor) environmentAction(section, id string) {
	r := &w.Room
	switch section {
	case "environment_brush":
		r.Env.Operation = id
	case "properties":
		r.Env.Operation = "paint"
	case "brush_settings":
		r.Env.Shape = id
	case "overlay":
		r.Env.Opacity = id
	case "cell_inspector":
		if r.hasInspected {
			p := &r.Environment[r.inspected.Y][r.inspected.X].Properties
			if *p != 0 {
				r.RecordEdit()
				*p = 0
			}
		}
	}
}

func drawSolid(v *ebiten.Image, b image.Rectangle, opacity string) {
	alpha := uint8(160)
	switch opacity {
	case "low":
		alpha = 85
	case "high":
		alpha = 235
	}
	tint := color.NRGBA{240, 75, 65, alpha / 3}
	ui.FillRect(v, b, tint)
	tint.A = alpha
	x, y, size := float32(b.Min.X), float32(b.Min.Y), float32(b.Dx())
	for d := float32(0); d < size; d += 9 {
		vector.StrokeLine(v, x+d, y, x, y+d, 1.4, tint, true)
		if d > 0 {
			vector.StrokeLine(v, x+size-d, y+size, x+size, y+size-d, 1.4, tint, true)
		}
	}
	vector.StrokeRect(v, x+.5, y+.5, size-1, size-1, 1, tint, false)
}

func (w *Editor) drawEnvironmentSection(screen *ebiten.Image, s toolBox) {
	r := &w.Room
	b := s.Body
	switch s.ID {
	case "environment_brush":
		drawSolid(screen, image.Rect(2, 6, 50, 54).Add(b.Min), "high")
		b.Min.X += 56
		w.toolLabel(screen, b, 8, "Solid · "+r.Env.Operation)
		w.toolLabel(screen, b, 30, "Blocks player movement")
		w.toolButtons(screen, s, r.Env.Operation, true)
	case "properties":
		box := s.Control(0)
		theme.DrawToolbarButton(screen, w.Face.Source, box, ui.IconOnly, s.Controls[0].Label, ui.ButtonSelected, func(x, y float32, _ color.Color) {
			drawSolid(screen, image.Rect(-12, -12, 12, 12).Add(image.Pt(int(x), int(y))), "high")
		})
	case "brush_settings":
		w.toolButtons(screen, s, r.Env.Shape, true)
	case "overlay":
		w.toolButtons(screen, s, r.Env.Opacity, true)
	case "cell_inspector":
		if !r.hasInspected {
			w.toolLabel(screen, b, 7, "Click a map cell to inspect it.")
		} else {
			p := r.inspected
			w.toolLabel(screen, b, 6, fmt.Sprintf("X %d   Y %d     Tile %d", p.X, p.Y, r.Visual[p.Y][p.X].Tile))
			flags := r.Environment[p.Y][p.X].Properties
			names := propertyNames(flags)
			w.toolLabel(screen, b, 30, fmt.Sprintf("0x%04X   %s", flags, strings.Join(names, ", ")))
		}
		w.toolButtons(screen, s, "", r.hasInspected && r.Environment[r.inspected.Y][r.inspected.X].Properties != 0)
	}
}

func (r *Room) Footprint(end image.Point, visit func(image.Point)) {
	a := r.Env.Start
	switch r.Env.Shape {
	case "rectangle":
		if !r.Env.Dragging {
			a = end
		}
		for y := min(a.Y, end.Y); y <= max(a.Y, end.Y); y++ {
			for x := min(a.X, end.X); x <= max(a.X, end.X); x++ {
				visit(image.Pt(x, y))
			}
		}
	case "line":
		if !r.Env.Dragging {
			a = end
		}
		edit.GridLine(a, end, visit)
	case "fill":
		var seen [tilemap.Rows][tilemap.Columns]bool
		source := r.Environment[end.Y][end.X].Properties & tilemap.Solid
		queue := make([]image.Point, 1, tilemap.Rows*tilemap.Columns)
		queue[0] = end
		seen[end.Y][end.X] = true
		for len(queue) > 0 {
			p := queue[0]
			queue = queue[1:]
			visit(p)
			for _, delta := range [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				q := p.Add(delta)
				if q.In(image.Rect(0, 0, tilemap.Columns, tilemap.Rows)) && !seen[q.Y][q.X] && r.Environment[q.Y][q.X].Properties&tilemap.Solid == source {
					seen[q.Y][q.X] = true
					queue = append(queue, q)
				}
			}
		}
	default:
		visit(end)
	}
}

func (w *Editor) ApplyEnvironment(p image.Point) {
	r := &w.Room
	flags := &r.Environment[p.Y][p.X].Properties
	next := *flags &^ tilemap.Solid
	if r.Env.Operation != "erase" {
		next |= tilemap.Solid
		for _, entry := range r.Placements {
			if p.X == entry.Column && p.Y == entry.Row {
				w.Warn(fmt.Errorf("cannot paint Solid over an entity"))
				return
			}
		}
	}
	if next != *flags {
		r.recordStroke()
		*flags = next
	}
}

func (w *Editor) environmentPointer(cursor image.Point, clicked, pressed bool) {
	r := &w.Room
	e := &r.Env
	p, ok := r.CellAt(cursor)
	if clicked && ok {
		r.inspected, r.hasInspected = p, true
		e.Start, e.last = p, p
		if e.Shape == "fill" {
			r.Footprint(p, w.ApplyEnvironment)
			return
		}
		e.Dragging = true
	}
	if !e.Dragging {
		return
	}
	if ok {
		if e.Shape == "cell" && pressed {
			edit.GridLine(e.last, p, w.ApplyEnvironment)
			e.last = p
		}
		if !pressed && e.Shape != "cell" {
			r.Footprint(p, w.ApplyEnvironment)
		}
	}
	if !pressed {
		e.Dragging = false
	}
}

func propertyNames(flags tilemap.Properties) []string {
	names := []string{}
	for i, label := range []string{"Solid", "One-way", "Hazard", "Death", "Ladder", "Water", "Slippery", "Slow", "Left", "Right", "Bounce", "Destructible"} {
		if flags&(1<<i) != 0 {
			names = append(names, label)
		}
	}
	if flags == 0 {
		names = append(names, "None")
	}
	return names
}
