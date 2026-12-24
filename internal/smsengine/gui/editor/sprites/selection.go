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

func (w Editor) SelectionStatus() string {
	if n := bits.OnesCount64(w.State.PartMask); n > 0 {
		return actorview.Count(n, "part") + " selected · Drag to move · Esc clears"
	}
	return "Drag a box · " + toggleSelection.Label() + "+click toggles parts"
}

// EditPlaced consumes a successful group stamp once. Keep the edit viewport
// for an existing pose. Reveal a new pose even if the last one was panned away.
func (w Editor) EditPlaced(panel ui.CanvasPanel, first int) {
	e := w.State
	s := e.SelectedSprite()
	w.SelectTool(true)
	e.Part = first
	e.PartMask = 0
	var area image.Rectangle
	for i := first; i < len(s.Parts); i++ {
		e.PartMask |= 1 << i
		area = area.Union(image.Rect(0, 0, tile.Side, tile.Side).Add(s.Offset(s.Parts[i])))
	}
	if e.Fit || first == 0 {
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

func (w Editor) deleteSelection(s *actor.Sprite) {
	e := w.State
	n := bits.OnesCount64(e.PartMask)
	if n == 0 {
		return
	}
	if n >= len(s.Parts) {
		w.Warn(fmt.Errorf("a sprite needs at least one part"))
		return
	}
	kept := make([]actor.Part, 0, len(s.Parts)-n)
	for i, p := range s.Parts {
		if e.PartMask&(1<<i) == 0 {
			kept = append(kept, p)
		}
	}
	s.Parts = kept
	w.setSelection(0)
	e.Changed()
}
