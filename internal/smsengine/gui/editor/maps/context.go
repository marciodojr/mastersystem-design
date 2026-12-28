package maps

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/mapui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

func (w *Editor) capturing() bool {
	r := &w.Room
	return r.Placement.Active() || r.Env.Dragging || r.selectionAnchor != nil || r.selectionDragging || r.Scroll.Dragging() || r.Pan.Active() || r.inspectorDrag || r.Browser.Dragging
}

func (w *Editor) canChangeTool() bool {
	return w.Room.Visual != nil && !w.capturing() && !w.Rooms.Browser.Resizing && !w.Rooms.Browser.Scroll.Dragging()
}

// Select and Inspect temporarily own the canvas. Keep the layer and its
// brush separate so either mode can switch directly to the other.
func (r *Room) activeTool() RoomTool {
	if r.Tool == SelectCells || r.Tool == InspectCells {
		return r.railTool
	}
	return r.Tool
}

func (r *Room) resetTargets() {
	layer := r.activeTool().Layer()
	r.Region.NoVisual = layer != 0
	r.Region.Environment = layer == 1
	r.Region.Entities = layer == 2
	r.Region.geometry = layer != 0
	r.InspectorScroll[SelectCells.Layer()] = 0
}

func (r *Room) toggleMode(mode RoomTool) {
	brush := r.activeTool()
	r.ClearSelection()
	r.MoveEntity, r.Entities.mode = false, ""
	r.pin = nil
	if r.Tool == mode {
		r.Tool = brush
		return
	}
	r.railTool, r.Tool = brush, mode
	if mode == SelectCells {
		r.resetTargets()
	} else {
		r.SelectedEntity = ""
		r.InspectorScroll[InspectCells.Layer()] = 0
	}
}

func (w *Editor) cancelSelection() {
	r := &w.Room
	switch {
	case r.selectionDragging:
		r.Selection = r.selectionOriginal
		r.selectionDragging = false
		r.selectionBefore, r.selectionOriginal = nil, nil
	case r.Region.Pending || r.selectionAnchor != nil:
		r.CancelSelectionMove()
	case len(r.Selection) > 0:
		r.ClearSelection()
	default:
		w.ExecuteMap(mapui.Selection)
	}
}

type targets struct {
	visual, scenery, environment, entities bool
}

func (r *Room) targets() targets {
	return targets{!r.Region.NoVisual, !r.Region.NoVisual && r.SelectionScenery, r.Region.Environment, r.Region.Entities}
}

func (t targets) String() string {
	var names []string
	if t.scenery {
		names = append(names, "Scenery")
	} else if t.visual {
		names = append(names, "Base")
	}
	if t.environment {
		names = append(names, "Environment")
	}
	if t.entities {
		names = append(names, "Entities")
	}
	return strings.Join(names, " + ")
}

func (r *Room) pasteProblem() string {
	clip := &r.Region.Clipboard
	if !clip.Bounds.Empty() && clip.targets != r.targets() {
		return "Paste requires " + clip.targets.String()
	}
	return ""
}

func (r *Room) selectionSummary() string {
	quantity := func(n int, noun string) string {
		if n != 1 {
			noun += "s"
		}
		return fmt.Sprintf("%d %s", n, noun)
	}
	var parts []string
	if !r.Region.NoVisual || r.Region.Environment {
		parts = append(parts, quantity(r.SelectionCount(), "cell"))
	}
	if r.Region.Environment {
		solid := 0
		for p := range r.Selection {
			if r.Environment[p.Y][p.X].Properties&tilemap.Solid != 0 {
				solid++
			}
		}
		parts = append(parts, fmt.Sprintf("%d solid", solid))
	}
	if r.Region.Entities {
		count := 0
		for _, p := range r.Placements {
			if r.Selection[image.Pt(p.Column, p.Row)] {
				count++
			}
		}
		parts = append(parts, quantity(count, "placement"))
	}
	return strings.Join(parts, " · ")
}

func brushSeparators() [3]int {
	first := len(Toolbar.Controls)
	return [3]int{first, first + 2, first + 4}
}

// Reserve the same positions in every layer, even with the brush hidden.
func mapToolbarButton(bar ui.EditorToolbar, i int) image.Rectangle {
	count := len(Toolbar.Controls) + 4 + len(Inspector.BrushControls)
	offset := -12
	for _, boundary := range brushSeparators() {
		if i >= boundary {
			offset += 8
		}
	}
	return bar.CenteredButton(i, count).Add(image.Pt(offset, 0))
}

func (w *Editor) drawContextToolbar(screen *ebiten.Image, l Layout) {
	r := &w.Room
	layer := r.activeTool().Layer()
	for _, button := range [...]struct {
		id, action, icon, verb string
		mode                   RoomTool
		targets                [3]string
	}{
		{"selection", mapui.Selection, "rectangle", "Select", SelectCells, [3]string{"artwork", "environment cells", "placements"}},
		{"inspect", mapui.Inspect, "inspect", "Inspect", InspectCells, [3]string{"artwork", "environment properties", "placements"}},
	} {
		b := Toolbar.ControlBounds(l.Toolbar, button.id)
		active := r.Tool == button.mode
		state := ui.SelectionState(active, w.DrawCursor(screen).In(b))
		if !w.Module.Commands.Enabled(button.action) {
			state = ui.ButtonDisabled
		}
		hint := button.verb + " " + button.targets[layer]
		if active {
			hint = "Exit " + button.verb
		}
		theme.DrawToolbarButton(screen, w.Face.Source, b, ui.IconOnly, interaction.Shortcut(button.action).Hint(hint), state, func(x, y float32, tint color.Color) {
			drawMapActionIcon(screen, button.icon, x, y, tint)
		})
	}
	if r.Visual == nil || r.Tool.Layer() != 0 {
		return
	}
	enabled := r.group.set != 0
	w.drawBrushChoices(screen, l, enabled)
	for i, c := range Inspector.BrushControls {
		w.transformControl(screen, l.TransformButton(i), c, brushTransformActive(r.Transform, c.Action), enabled)
	}
	for _, i := range brushSeparators() {
		b := mapToolbarButton(l.Toolbar, i)
		ui.FillRect(screen, image.Rect(-6, 7, -5, 29).Add(b.Min), theme.Border)
	}
}

func (w *Editor) updateBrushToolbar(p image.Point, l Layout) bool {
	r := &w.Room
	for i, target := range Inspector.PaintTargets {
		if p.In(l.PaintTarget(i)) {
			r.Tool, r.paintSceneryMode = target.Tool, target.Tool == PaintScenery
			return true
		}
	}
	if r.group.set == 0 {
		return false
	}
	for i := range 2 {
		if p.In(l.PriorityButton(i)) {
			r.Priority = i == 1
			return true
		}
	}
	for i, c := range Inspector.BrushControls {
		if p.In(l.TransformButton(i)) {
			if c.Action == len(RoomTransforms) {
				r.resetGroupAppearance()
			} else {
				r.Transform = r.Transform.Then(RoomTransforms[c.Action])
			}
			r.Redraw = true
			return true
		}
	}
	return false
}
