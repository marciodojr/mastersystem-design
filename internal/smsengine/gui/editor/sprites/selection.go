package sprites

import (
	"fmt"
	"image"
	"math/bits"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

const toggleSelection interaction.Gesture = "sprite.toggle_selection"

func (w Editor) SelectTool(on bool) {
	e := w.State
	e.SelectParts = on
	if !on {
		e.PartMask = 0
		return
	}
	e.MovePose = false
	if w.Source.Active() {
		w.Source.choose(w.Graphics(), -1)
	}
	if e.PartMask == 0 && e.Part >= 0 {
		e.PartMask = 1 << e.Part
	}
}

// ClearPick leaves filters, zoom and the edited pose alone. With no brush
// a canvas drag can select artwork immediately, including a previous stamp.
func (w Editor) ClearPick() {
	w.State.Pattern = -1
	w.setSelection(0)
	w.SelectTool(true)
}

func (w Editor) SelectionStatus() string {
	if n := bits.OnesCount64(w.State.PartMask); n > 0 {
		return actorview.Count(n, "part") + " selected · Drag to move · " + interaction.Shortcut("sprite.delete_part").Primary() + " removes · Esc clears"
	}
	return "Drag a box · " + toggleSelection.Label() + "+click toggles parts"
}

// EditCreated reveals the whole new sprite even if the previous one was panned.
func (w Editor) EditCreated(panel ui.CanvasPanel) {
	w.editPlaced(panel, 1<<len(w.State.SelectedSprite().Parts)-1, true)
}

// A stamp can replace existing parts and append others. Its selection need
// not be contiguous. Preserve the viewport when editing an existing pose.
func (w Editor) editPlaced(panel ui.CanvasPanel, mask uint64, created bool) {
	e := w.State
	s := e.SelectedSprite()
	w.SelectTool(true)
	w.setSelection(mask)
	var area image.Rectangle
	for i := range s.Parts {
		if mask&(1<<i) == 0 {
			continue
		}
		area = area.Union(image.Rect(0, 0, tile.Side, tile.Side).Add(s.Offset(s.Parts[i])))
	}
	if e.Fit || created {
		v := panel.Viewport
		if e.Fit {
			e.Fit = false
			e.Zoom = min(ui.ZoomSteps, v.Dy()/32)
		}
		e.Zoom = max(1, min(e.Zoom, (v.Dx()-2*overviewSize)/area.Dx(), (v.Dy()-16)/area.Dy()))
		e.SpritePan = area.Min.Add(area.Size().Div(2)).Mul(e.Zoom)
	}
}

func (w Editor) setSelection(mask uint64) {
	e := w.State
	e.PartMask = mask
	e.Part = -1
	if mask != 0 {
		e.Part = bits.TrailingZeros64(mask)
	}
}

func (w Editor) beginSelection(s *actor.Sprite, point image.Point) bool {
	e := w.State
	i := partAt(s, point)
	toggle := w.Events.Held(toggleSelection)
	if i >= 0 && !toggle {
		if e.PartMask&(1<<i) == 0 {
			w.setSelection(1 << i)
		}
		return false // Start a translation using the clicked part as the handle.
	}
	e.Grab, e.ToggleBox, e.BoxDrag, e.Dragging = point, toggle, true, true
	return true
}

// A plain click on empty space does nothing. A toggle click targets only
// the topmost part. A dragged box includes every intersecting footprint.
func (w Editor) boxSelection(s *actor.Sprite, point image.Point) (image.Rectangle, uint64) {
	e := w.State
	box := image.Rect(e.Grab.X, e.Grab.Y, point.X, point.Y)
	box.Max = box.Max.Add(image.Pt(1, 1))
	var mask uint64
	if point == e.Grab {
		i := partAt(s, point)
		if i < 0 {
			return box, e.PartMask
		}
		mask = 1 << i
	} else {
		for i, p := range s.Parts {
			if image.Rect(0, 0, tile.Side, tile.Side).Add(s.Offset(p)).Overlaps(box) {
				mask |= 1 << i
			}
		}
	}
	if e.ToggleBox {
		mask ^= e.PartMask
	}
	return box, mask
}

func (w Editor) drawSelection(dst *ebiten.Image, b board, pose actor.Sprite, point image.Point) {
	e := w.State
	mask := e.PartMask
	if e.Dragging && e.BoxDrag {
		box, next := w.boxSelection(&pose, point)
		mask = next
		outline(dst, image.Rectangle{Min: b.screen(box.Min), Max: b.screen(box.Max)}, theme.Text)
	}
	for i, p := range pose.Parts {
		if mask&(1<<i) != 0 {
			at := b.screen(pose.Offset(p))
			r := image.Rectangle{Min: at, Max: at.Add(image.Pt(b.cell, b.cell))}
			outline(dst, r, theme.Focus)
			if b.cell >= 12 {
				outline(dst, r.Inset(1), theme.Focus)
			}
		}
	}
}

func (w Editor) deleteParts(s *actor.Sprite, mask uint64) {
	e := w.State
	n := bits.OnesCount64(mask)
	if n == 0 {
		return
	}
	if n >= len(s.Parts) {
		w.Warn(fmt.Errorf("a sprite needs at least one part"))
		return
	}
	kept := make([]actor.Part, 0, len(s.Parts)-n)
	for i, p := range s.Parts {
		if mask&(1<<i) == 0 {
			kept = append(kept, p)
		}
	}
	s.Parts = kept
	w.setSelection(0)
	e.Changed()
}
