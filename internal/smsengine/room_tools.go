package smsengine

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type toolControl struct{ ID, Label, Icon string }
type toolSection struct {
	ID, Label string
	Height    int
	Collapsed bool
	Controls  []toolControl
}

type toolBox struct {
	*toolSection
	header, body image.Rectangle
}

func (r *roomEditor) toolHeight(s *toolSection) int {
	h := inspectorControl + inspectorGap
	if r.sectionToggles[s.ID] == s.Collapsed {
		if s.ID == "instance" && r.selectedEntity == "" {
			h += 32
		} else {
			h += s.Height
		}
	}
	return h
}

func (l mapLayout) section(id string) toolBox {
	for _, s := range l.tools {
		if s.ID == id {
			return s
		}
	}
	return toolBox{}
}

func (s toolBox) control(i int) image.Rectangle {
	if s.body.Empty() {
		return image.Rectangle{}
	}
	h := inspectorControl
	if s.Controls[i].Icon != "" {
		h = ui.ToolbarButtonHeight
	}
	if s.ID == "properties" {
		h = 44
	}
	y := s.body.Max.Y - h
	if s.ID == "definitions" {
		y = s.body.Min.Y + 36
	}
	switch s.ID {
	case "tile_transforms":
		return inspectorCell(s.body, s.body.Min.Y+4, 28, i, len(s.Controls))
	case "clipboard":
		return inspectorCell(s.body, s.body.Max.Y-104+i/3*54, 50, i%3, 3)
	case "attributes":
		if s.Controls[i].ID == "apply" {
			return inspectorCell(s.body, y, h, 0, 1)
		}
		return image.Rectangle{}
	}
	return inspectorCell(s.body, y, h, i, len(s.Controls))
}

func (l mapLayout) toolButton(section, action string) image.Rectangle {
	s := l.section(section)
	if s.toolSection != nil {
		for i, c := range s.Controls {
			if c.ID == action {
				return s.control(i)
			}
		}
	}
	return image.Rectangle{}
}

func (w *workspace) toolButtons(screen *ebiten.Image, s toolBox, active string, enabled bool) {
	for i, c := range s.Controls {
		box := s.control(i)
		available := enabled
		if s.ID == "clipboard" && c.ID == "paste" {
			available = !w.room.region.clipboard.bounds.Empty()
			if w.room.region.pending {
				active = "paste"
			}
		}
		if c.Icon == "" {
			w.inspectorButton(screen, box, c.Label, c.ID == active, available)
			continue
		}
		state := workspaceButtonState(c.ID == active, w.inspectorCursor().In(box))
		if !available {
			state = ui.ButtonDisabled
		}
		theme.DrawIconButton(screen, w.face.Source, box, c.Label, state, func(x, y float32, tint color.Color) { drawMapActionIcon(screen, c.Icon, x, y, tint) })
	}
}

func drawMapActionIcon(v *ebiten.Image, id string, x, y float32, c color.Color) {
	line := func(a, b, d, e float32) { vector.StrokeLine(v, x+a, y+b, x+d, y+e, 2, c, true) }
	switch id {
	case "cut":
		line(-6, -6, 5, 5)
		line(6, -6, -5, 5)
		for _, dx := range []float32{-4, 4} {
			vector.StrokeCircle(v, x+dx, y+5, 2, 1.5, c, true)
		}
	case "copy", "duplicate":
		vector.StrokeRect(v, x-6, y-6, 9, 9, 1.5, c, false)
		vector.StrokeRect(v, x-3, y-3, 9, 9, 1.5, c, false)
		if id == "duplicate" {
			line(-1, 1, 4, 1)
			line(1, -1, 1, 4)
		}
	case "paste":
		vector.StrokeRect(v, x-5, y-5, 10, 12, 1.5, c, false)
		line(-2, -6, 2, -6)
		line(-3, 0, 3, 0)
		line(-3, 3, 2, 3)
	case "paint":
		line(-5, 5, 4, -4)
		line(-3, 6, 6, -3)
		line(-6, 6, -5, 4)
	case "erase":
		line(-6, 2, 1, -5)
		line(1, -5, 6, 0)
		line(6, 0, 0, 6)
		line(-6, 2, -2, 6)
		line(-2, 6, 6, 6)
	case "inspect":
		vector.StrokeCircle(v, x-1, y-1, 4, 2, c, true)
		line(2, 2, 6, 6)
	case "place":
		line(-6, 0, 6, 0)
		line(0, -6, 0, 6)
	case "move":
		line(-6, 0, 6, 0)
		line(0, -6, 0, 6)
		for _, a := range []float32{-1, 1} {
			line(6*a, 0, 3*a, 3)
			line(6*a, 0, 3*a, -3)
		}
	case "remove":
		line(-5, -5, 5, 5)
		line(-5, 5, 5, -5)
	}
}

func (w *workspace) toolLabel(screen *ebiten.Image, box image.Rectangle, y int, label string) {
	ui.DrawButtonLabel(screen, w.face.Source, w.short(label, box.Dx()-6), box.Min.Add(image.Pt(3, y)), theme.Text)
}

func (w *workspace) drawToolSections(screen *ebiten.Image, l mapLayout, graphics tile.Project) {
	for _, s := range l.tools {
		marker := "−  "
		if s.body.Empty() {
			marker = "+  "
		}
		ui.FillRect(screen, s.header, theme.Control)
		ui.Pointer(screen, s.header)
		w.label(screen, marker+s.Label, s.header.Min.X+6, s.header.Min.Y+4, theme.Text)
		if s.body.Empty() || !s.body.Overlaps(l.clip) {
			continue
		}
		switch w.room.tool.layer() {
		case 1:
			w.drawEnvironmentSection(screen, s)
		case 2:
			w.drawEntitySection(screen, s, graphics, l)
		case 3:
			w.drawRegionSection(screen, s)
		}
	}
}

func (w *workspace) clickToolSection(cursor image.Point, l mapLayout) bool {
	for _, s := range l.tools {
		if cursor.In(s.header) {
			w.room.toggleSection(s.ID)
			return true
		}
		if !cursor.In(s.body) {
			continue
		}
		if w.room.tool == selectCells && w.clickRegionField(s, cursor) {
			return true
		}
		if s.ID == "definitions" && cursor.In(l.entityBrowser()) {
			w.pickEntity(cursor, l)
			return true
		}
		for i, c := range s.Controls {
			if cursor.In(s.control(i)) {
				switch w.room.tool.layer() {
				case 1:
					w.environmentAction(s.ID, c.ID)
				case 2:
					w.entityAction(s.ID, c.ID)
				case 3:
					w.regionAction(s.ID, c.ID)
				}
				return true
			}
		}
		return true
	}
	return false
}
