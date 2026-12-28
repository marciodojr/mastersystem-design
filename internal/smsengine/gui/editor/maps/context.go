package maps

import (
	"fmt"
	"image"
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

// Select owns canvas input. The highlighted rail tool identifies its default
// target, and is restored when Select is toggled off.
func (r *Room) activeTool() RoomTool {
	if r.Tool == SelectCells {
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

func (w *Editor) toggleSelection() {
	r := &w.Room
	r.ClearSelection()
	r.MoveEntity, r.Entities.mode = false, ""
	if r.Tool == SelectCells {
		r.Tool = r.railTool
		return
	}
	r.railTool, r.Tool = r.Tool, SelectCells
	r.resetTargets()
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

// Reserve the same positions in every layer, even with the brush hidden.
func mapToolbarButton(bar ui.EditorToolbar, i int) image.Rectangle {
	const count = 13
	offset := -12
	for _, boundary := range [...]int{4, 6, 8} {
		if i >= boundary {
			offset += 8
		}
	}
	return bar.CenteredButton(i, count).Add(image.Pt(offset, 0))
}

func (w *Editor) drawContextToolbar(screen *ebiten.Image, l Layout) {
	r := &w.Room
	b := Toolbar.ControlBounds(l.Toolbar, "selection")
	state := ui.SelectionState(r.Tool == SelectCells, w.DrawCursor(screen).In(b))
	if !w.Module.Commands.Enabled(mapui.Selection) {
		state = ui.ButtonDisabled
	}
	hint := [...]string{"Select artwork", "Select environment cells", "Select placements"}[r.activeTool().Layer()]
	if r.Tool == SelectCells {
		hint = "Exit Select"
	}
	theme.DrawActionFormat(screen, w.Face.Source, b, ui.IconOnly, interaction.Shortcut(mapui.Selection).Hint(hint), "Sel", state)
	if r.Visual == nil || r.Tool.Layer() != 0 {
		return
	}
	enabled := r.group.set != 0
	w.drawBrushChoices(screen, l, enabled)
	for i, c := range Inspector.BrushControls {
		w.transformControl(screen, l.TransformButton(i), c, brushTransformActive(r.Transform, c.Action), enabled)
	}
	for _, i := range [...]int{4, 6, 8} {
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
