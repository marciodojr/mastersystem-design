package maps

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
	panel ui.Expansion
	Body  image.Rectangle
}

func (r *Room) toolHeight(s *toolSection) int {
	height := s.Height
	if (s.ID == "layers" || s.ID == "tile_transforms") && r.Region.NoVisual {
		height = 36
	}
	if s.ID == "instance" && r.SelectedEntity == "" {
		height = 32
	}
	return ui.ExpansionHeight(height, r.SectionToggles[s.ID] != s.Collapsed)
}

func (l Layout) Section(id string) toolBox {
	for _, s := range l.Tools {
		if s.ID == id {
			return s
		}
	}
	return toolBox{}
}

func (s toolBox) Control(i int) image.Rectangle {
	if s.Body.Empty() {
		return image.Rectangle{}
	}
	h := InspectorControl
	if s.Controls[i].Icon != "" {
		h = ui.IconOnlyButtonSize
	}
	if s.ID == "properties" {
		h = 44
	}
	y := s.Body.Max.Y - h
	if s.ID == "definitions" {
		y = s.Body.Min.Y + 36
	}
	switch s.ID {
	case "tile_transforms":
		return inspectorCell(s.Body, s.Body.Min.Y+4, 28, i, len(s.Controls))
	case "clipboard":
		return iconRow(s.Body, s.Body.Max.Y-ui.IconOnlyButtonSize, i, len(s.Controls))
	case "attributes":
		if s.Controls[i].ID == "apply" {
			return inspectorCell(s.Body, y, h, 0, 1)
		}
		return image.Rectangle{}
	}
	return inspectorCell(s.Body, y, h, i, len(s.Controls))
}

func (l Layout) ToolButton(section, action string) image.Rectangle {
	s := l.Section(section)
	if s.toolSection != nil {
		for i, c := range s.Controls {
			if c.ID == action {
				return s.Control(i)
			}
		}
	}
	return image.Rectangle{}
}

func (w *Editor) toolButtons(screen *ebiten.Image, s toolBox, active string, enabled bool) {
	for i, c := range s.Controls {
		box := s.Control(i)
		available := enabled
		if s.ID == "clipboard" && c.ID == "paste" {
			available = !w.Room.Region.Clipboard.Bounds.Empty() && w.Room.pasteProblem() == ""
			if reason := w.Room.pasteProblem(); reason != "" {
				c.Label = reason
			}
			if w.Room.Region.Pending {
				active = "paste"
			}
		}
		if c.Icon == "" {
			w.inspectorButton(screen, box, c.ID, c.Label, c.ID == active, available)
			ui.Hint(screen, box, s.Label+" · "+c.Label)
			continue
		}
		state := ui.SelectionState(c.ID == active, w.inspectorCursor().In(box))
		if !available {
			state = ui.ButtonDisabled
		}
		theme.DrawToolbarButton(screen, w.Face.Source, box, ui.IconOnly, c.Label, state, func(x, y float32, tint color.Color) { drawMapActionIcon(screen, c.Icon, x, y, tint) })
		ui.Hint(screen, box, s.Label+" · "+c.Label)
	}
}

func drawMapActionIcon(v *ebiten.Image, id string, x, y float32, c color.Color) {
	line := func(a, b, d, e float32) { vector.StrokeLine(v, x+a, y+b, x+d, y+e, 2, c, true) }
	switch id {
	case "visual", "environment", "entities":
		tool := PaintTiles
		if id == "environment" {
			tool = PaintSolid
		} else if id == "entities" {
			tool = PlaceSpawn
		}
		drawRoomToolIcon(v, tool, x, y, c)
	case "base", "scenery":
		for _, dy := range []float32{-4, 4} {
			for _, sign := range []float32{-1, 1} {
				line(-8, dy, 0, dy+3*sign)
				line(0, dy+3*sign, 8, dy)
			}
			if (id == "base") == (dy > 0) {
				line(-5, dy, 5, dy)
			}
		}
	case "clear", "none":
		vector.StrokeCircle(v, x, y, 7, 1.7, c, true)
		line(-5, 5, 5, -5)
	case "cell":
		vector.StrokeRect(v, x-7, y-7, 14, 14, 1.5, c, true)
		vector.FillRect(v, x-3, y-3, 6, 6, c, true)
	case "rectangle", "geometry", "hitboxes":
		ui.DrawSelectionIcon(v, "Sel", x, y, c)
	case "tiles", "all":
		for _, dx := range []float32{-7, 1} {
			for _, dy := range []float32{-7, 1} {
				vector.StrokeRect(v, x+dx, y+dy, 6, 6, 1.5, c, true)
			}
		}
	case "line":
		line(-7, 7, 7, -7)
	case "fill":
		line(-7, 1, 0, -6)
		line(0, -6, 6, 0)
		line(6, 0, -1, 7)
		line(-1, 7, -7, 1)
		line(-7, 1, 5, 1)
		vector.FillCircle(v, x+7, y+5, 2, c, true)
	case "skip":
		vector.StrokeRect(v, x-7, y-7, 14, 14, 1.5, c, true)
		line(-8, 8, 8, -8)
	case "low", "medium", "high":
		n := 1
		if id == "medium" {
			n = 2
		} else if id == "high" {
			n = 3
		}
		for i := range n {
			dx := float32(i*5 - 5)
			line(dx, 6, dx, 1-float32(i*4))
		}
	case "player":
		vector.StrokeCircle(v, x, y-4, 3, 2, c, true)
		line(-6, 7, -5, 2)
		line(-5, 2, 5, 2)
		line(5, 2, 6, 7)
	case "pickup":
		line(-7, -1, 0, -7)
		line(0, -7, 7, -1)
		line(7, -1, 0, 7)
		line(0, 7, -7, -1)
		line(-7, -1, 7, -1)
	case "preview":
		line(-8, 0, -3, -5)
		line(-3, -5, 3, -5)
		line(3, -5, 8, 0)
		line(-8, 0, -3, 5)
		line(-3, 5, 3, 5)
		line(3, 5, 8, 0)
		vector.FillCircle(v, x, y, 3, c, true)
	case "names":
		vector.StrokeRect(v, x-8, y-5, 16, 10, 1.5, c, true)
		line(-5, 0, -3, 0)
		line(-1, 0, 5, 0)
	case "palette0", "palette1":
		for i := range 2 {
			left := x - 9 + float32(i*10)
			if (i == 0) == (id == "palette0") {
				vector.FillRect(v, left, y-7, 7, 14, c, false)
			} else {
				vector.StrokeRect(v, left, y-7, 7, 14, 1.5, c, true)
			}
		}
	case "normal", "highPriority":
		d := float32(1)
		if id == "highPriority" {
			d = -1
		}
		line(0, -7*d, 0, 7*d)
		line(-5, 2*d, 0, 7*d)
		line(5, 2*d, 0, 7*d)
	case "keep":
		line(-6, 0, 6, 0)
	case "apply":
		line(-7, 0, -2, 5)
		line(-2, 5, 7, -6)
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

func (w *Editor) toolLabel(screen *ebiten.Image, box image.Rectangle, y int, label string) {
	ui.DrawButtonLabel(screen, w.Face.Source, w.Short(label, box.Dx()-6), box.Min.Add(image.Pt(3, y)), theme.Text)
}

func (w *Editor) drawToolSections(screen *ebiten.Image, l Layout, graphics tile.Project) {
	for _, s := range l.Tools {
		label := s.Label
		if s.ID == "region" {
			label += " · " + w.Room.targets().String()
		}
		if s.ID == "inspection" {
			label += " · " + w.Room.inspectionLayer()
		}
		theme.DrawExpansion(screen, w.Face.Source, s.panel, label)
		if s.Body.Empty() || !s.Body.Overlaps(l.Clip) {
			continue
		}
		switch w.Room.Tool.Layer() {
		case 1:
			w.drawEnvironmentSection(screen, s)
		case 2:
			w.drawEntitySection(screen, s, graphics, l)
		case 3:
			w.drawRegionSection(screen, s)
		case 4:
			w.drawInspection(screen, s.Body, graphics)
		}
	}
}

func (w *Editor) clickToolSection(cursor image.Point, l Layout) bool {
	for _, s := range l.Tools {
		if cursor.In(s.panel.Header) {
			w.Room.ToggleSection(s.ID)
			return true
		}
		if !cursor.In(s.Body) {
			continue
		}
		if w.Room.Tool == SelectCells && w.ClickRegionField(s, cursor) {
			return true
		}
		if s.ID == "definitions" && cursor.In(l.entityBrowser()) {
			w.PickEntity(cursor, l)
			return true
		}
		for i, c := range s.Controls {
			if cursor.In(s.Control(i)) {
				switch w.Room.Tool.Layer() {
				case 1:
					w.environmentAction(s.ID, c.ID)
				case 2:
					w.EntityAction(s.ID, c.ID)
				case 3:
					w.RegionAction(s.ID, c.ID)
				}
				return true
			}
		}
		return true
	}
	return false
}
