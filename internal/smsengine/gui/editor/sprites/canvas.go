package sprites

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"math/bits"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

const (
	radius        = actor.CanvasRadius
	overviewSize  = 64
	overviewInset = 12
	overviewFrame = 4
)

// PanRadius leaves enough room to move even the top-right pixel out from
// under the overview. The extra space is not a placement target.
func PanRadius(view image.Rectangle, zoom int) image.Point {
	margin := tile.Side * zoom
	vertical := margin
	if 2*radius*zoom > min(view.Dx(), view.Dy()) {
		vertical = max(vertical, overviewSize+overviewInset+overviewFrame)
	}
	return image.Pt(max(0, radius*zoom+margin-view.Dx()/2), max(0, radius*zoom+vertical-view.Dy()/2))
}

var half = image.Pt(radius, radius)

// cell is the displayed width of eight pixels. Fit can be smaller than 1×.
// All hit tests, drawing and previews use the same projection.
type board struct {
	view, bounds, overview image.Rectangle
	cell                   int
	content                ui.CanvasContent
}

func (w Editor) board(panel ui.CanvasPanel) board {
	v := panel.Viewport
	b := board{view: v}
	center := v.Min.Add(v.Size().Div(2))
	if w.State.Fit {
		b.cell = max(1, min((v.Dx()-96)/32, (v.Dy()-40)/32))
	} else {
		center, b.content = w.Viewport(panel, w.State.Zoom)
		b.cell = max(1, w.State.Zoom) * tile.Side
		if b.cell*32 > min(v.Dx(), v.Dy()) {
			top := v.Min.Add(image.Pt(v.Dx()-overviewSize-overviewInset, overviewInset))
			b.overview = image.Rectangle{Min: top, Max: top.Add(image.Pt(overviewSize, overviewSize))}
		}
	}
	r := half.Mul(b.cell).Div(tile.Side)
	b.bounds = image.Rectangle{Min: center.Sub(r), Max: center.Add(r)}
	return b
}

func (b board) screen(p image.Point) image.Point {
	return b.bounds.Min.Add(p.Add(half).Mul(b.cell).Div(tile.Side))
}

func (b board) point(cursor image.Point) image.Point {
	// Invert the integer pixel edges used by DrawScaled, including at
	// subpixel zoom where not every source pixel has a screen pixel.
	d := cursor.Sub(b.bounds.Min)
	coord := func(n int) int { return int(math.Floor(float64((n+1)*tile.Side-1)/float64(b.cell))) - radius }
	return image.Pt(coord(d.X), coord(d.Y))
}

// The frame also covers artwork. Keep previews and drag releases out of it
// even though only the inner map can recenter the view.
func (b board) hitsOverview(cursor image.Point) bool {
	return !b.overview.Empty() && cursor.In(b.overview.Inset(-overviewFrame))
}

func (w Editor) Navigate(cursor image.Point, l actorview.Layout) bool {
	b := w.board(l.Canvas)
	e := w.State
	if e.CanvasPan.Active() || e.CanvasScroll.Dragging() {
		return false
	}
	if b.hitsOverview(cursor) {
		if w.Events.Left.Clicked && cursor.In(b.overview) {
			e.SpritePan = cursor.Sub(b.overview.Min).Mul(4).Sub(half).Mul(e.Zoom)
			_, content := w.Viewport(l.Canvas, e.Zoom)
			e.SpritePan = content.Offset.Sub(content.Limit.Div(2))
		}
		return true
	}
	if e.Fit && cursor.In(b.view) {
		_, _, wheel := w.Events.CanvasWheelAt(cursor, b.view)
		if wheel > 0 {
			e.Fit = false
			e.Zoom = min(ui.ZoomSteps, b.cell/tile.Side+1)
			e.SpritePan = b.screen(image.Point{}).Add(b.point(cursor).Mul(e.Zoom)).Sub(cursor)
		}
		return wheel != 0 || w.Events.Held("canvas.pan") && w.Events.Left.Clicked
	}
	return false
}

func partAt(sprite *actor.Sprite, point image.Point) int {
	for i := len(sprite.Parts) - 1; i >= 0; i-- {
		at := sprite.Offset(sprite.Parts[i])
		if point.In(image.Rectangle{Min: at, Max: at.Add(image.Pt(tile.Side, tile.Side))}) {
			return i
		}
	}
	return -1
}

type placement struct {
	pose    actor.Sprite
	mask    uint64
	invalid []actor.Part
}

// Snap the anchor before matching cells. Without Snap, the pixel under the
// pointer is the anchor even when it falls inside another part.
func (w Editor) placement(s actor.Sprite, point image.Point) (placement, error) {
	if w.State.Snap {
		point.X &= ^7
		point.Y &= ^7
	}
	parts := w.Source.parts
	if w.Source.Groups {
		if err := w.Source.Availability(); err != nil {
			return placement{}, err
		}
	} else {
		if err := w.TileAvailability(); err != nil {
			return placement{}, err
		}
		parts = []actor.Part{{Tile: w.State.Pattern}}
	}
	next, mask, err := s.Place(parts, point)
	if err == nil {
		return placement{pose: next, mask: mask}, nil
	}
	ghost := slices.Clone(parts)
	for i := range ghost {
		ghost[i].X += point.X
		ghost[i].Y += point.Y
	}
	return placement{invalid: ghost}, err
}

func (w Editor) painting() bool {
	e := w.State
	if e.MovePose || e.SelectParts {
		return false
	}
	if w.Source.Groups {
		return w.Source.Active()
	}
	return e.Pattern >= 0
}

func (w Editor) movement(s actor.Sprite, point image.Point) (actor.Sprite, image.Point, error) {
	e := w.State
	delta := point.Sub(e.Grab)
	if e.Snap {
		delta = image.Pt(int(math.Round(float64(delta.X)/8))*8, int(math.Round(float64(delta.Y)/8))*8)
	}
	if e.SelectParts {
		next, err := s.MoveParts(e.PartMask, delta)
		return next, delta, err
	}
	index := e.Part
	if e.MovePose {
		index = -1
	}
	next, err := s.Move(index, delta)
	return next, delta, err
}

// A drag only previews a translation until release. Leaving the viewport,
// cancellation and focus loss never have to undo intermediate project writes.
func (w Editor) Handle(cursor image.Point, layout actorview.Layout, clicked bool) {
	e := w.State
	s := e.SelectedSprite()
	if clicked && w.Click(cursor, layout) {
		return
	}
	if s == nil {
		return
	}
	b := w.board(layout.Canvas)
	p := b.point(cursor)
	in := w.Events
	if e.Dragging {
		if in.CancelGesture(toggleSelection) || in.Right.Clicked {
			e.Dragging = false
			return
		}
		// Once the pointer has moved, returning to the starting pixel
		// cancels the move without turning the drag into an overwrite.
		if p != e.Grab {
			e.PaintClick = false
		}
		if in.Left.Down {
			return
		}
		e.Dragging = false
		if !cursor.In(b.view) || b.hitsOverview(cursor) {
			return
		}
		if e.BoxDrag {
			_, mask := w.boxSelection(s, p)
			w.setSelection(mask)
			return
		}
		if e.Part < 0 || e.PaintClick {
			w.place(s, p, layout.Canvas)
			return
		}
		next, delta, err := w.movement(*s, p)
		if err != nil {
			w.Warn(err)
			return
		}
		if delta != (image.Point{}) {
			*s = next
			e.Changed()
		}
		return
	}
	if !cursor.In(b.view) || b.hitsOverview(cursor) {
		return
	}
	if clicked {
		e.BoxDrag, e.PaintClick = false, false
		if !e.MovePose && !e.SelectParts && !w.painting() {
			w.SelectTool(true)
		}
		if e.SelectParts && w.beginSelection(s, p) {
			return
		}
		if i := partAt(s, p); i >= 0 {
			e.Part, e.Grab, e.Dragging = i, p, true
			e.PaintClick = w.painting()
		} else if !e.MovePose {
			if w.Source.Groups {
				w.place(s, p, layout.Canvas)
			} else if _, err := w.placement(*s, p); err != nil {
				w.Warn(err)
			} else {
				// An empty tile press can be dragged before committing on release.
				e.Part, e.Dragging = -1, true
			}
		}
		return
	}
	if in.Pressed("sprite.delete_part") {
		if e.SelectParts {
			w.deleteParts(s, e.PartMask)
		} else if e.Part >= 0 {
			w.deleteParts(s, 1<<e.Part)
		}
	}
}

func (w Editor) place(s *actor.Sprite, p image.Point, panel ui.CanvasPanel) {
	paint, err := w.placement(*s, p)
	if err != nil {
		w.Warn(err)
		return
	}
	// An identical stamp still completes selection. Ignore the coordinate
	// rebase of a legacy pose when checking for an actual artwork change.
	if !slices.EqualFunc(s.Parts, paint.pose.Parts, func(a, b actor.Part) bool { return a.Tile == b.Tile }) {
		*s = paint.pose
		w.State.Changed()
	}
	if w.Source.Groups {
		w.editPlaced(panel, paint.mask, false)
	} else {
		w.State.Part = bits.TrailingZeros64(paint.mask)
	}
}

func (w Editor) CanvasStatus(panel ui.CanvasPanel, fallback string) string {
	e := w.State
	s := e.SelectedSprite()
	b := w.board(panel)
	if e.Field != "" {
		return "Enter to confirm · Esc to cancel " + e.Field
	}
	if s == nil || !w.Cursor.In(b.view) || b.hitsOverview(w.Cursor) || e.CanvasPan.Active() || e.CanvasScroll.Dragging() {
		return fallback
	}
	point := b.point(w.Cursor)
	i := partAt(s, point)
	if e.Dragging && e.BoxDrag {
		_, mask := w.boxSelection(s, point)
		return actorview.Count(bits.OnesCount64(mask), "part") + " · Release to select · Esc cancels"
	}
	if e.SelectParts && !e.Dragging && i < 0 {
		return w.SelectionStatus()
	}
	shown := *s
	if e.Dragging && e.Part < 0 {
		paint, err := w.placement(*s, point)
		if err != nil {
			return err.Error()
		}
		shown, i = paint.pose, bits.TrailingZeros64(paint.mask)
	} else if e.Dragging {
		next, delta, err := w.movement(*s, point)
		if err != nil {
			return err.Error()
		}
		if e.MovePose {
			return fmt.Sprintf("Pose shift (%d, %d)  ·  Sprite origin (0, 0)", delta.X, delta.Y)
		}
		shown, i = next, e.Part
	}
	offset := "—"
	if i >= 0 {
		at := shown.Offset(shown.Parts[i])
		offset = fmt.Sprintf("(%d, %d)", at.X, at.Y)
	} else if e.MovePose {
		return "Move pose · Drag any part  ·  Sprite origin (0, 0)"
	}
	return "Part offset " + offset + "  ·  Sprite origin (0, 0)"
}

func outline(dst *ebiten.Image, r image.Rectangle, c color.Color) {
	vector.StrokeRect(dst, float32(r.Min.X)+.5, float32(r.Min.Y)+.5, float32(r.Dx()-1), float32(r.Dy()-1), 1, c, false)
}

func (w Editor) showPlacement(b board) bool {
	e := w.State
	return !w.PreviewOpen && w.painting() && e.Field == "" && !w.Source.Picker().Filter.Open &&
		!e.CanvasPan.Active() && !e.CanvasScroll.Dragging() && !w.Events.Held("canvas.pan") &&
		w.Cursor.In(b.view) && !b.hitsOverview(w.Cursor)
}

func (w Editor) placementHint(pose actor.Sprite, replaced int) string {
	if !w.Source.Groups {
		if replaced > 0 {
			return fmt.Sprintf("Replace with tile %d · Drag to move", w.State.Pattern)
		}
		return fmt.Sprintf("Add tile %d · 1 part", w.State.Pattern)
	}
	action := "Stamp " + w.Source.Name()
	if replaced > 0 {
		action = "Replace " + actorview.Count(replaced, "part")
	}
	peak := actor.PeakParts(pose.Parts)
	hint := fmt.Sprintf("%s · bottom left · %d parts total · peak %d per scanline", action, len(pose.Parts), peak)
	if peak > 8 {
		hint += " · exceeds 8 per scanline"
	}
	return hint
}

func (w Editor) drawBoard(dst *ebiten.Image, b board, graphics tile.Project, palette [tile.Colors]byte) {
	e := w.State
	dst.Fill(theme.Background)
	ui.FillRect(dst, b.bounds, theme.Canvas)
	center := b.screen(image.Point{})
	for n := -radius; n < radius; n += tile.Side {
		if e.HideGrid && n != 0 {
			continue
		}
		at := b.screen(image.Pt(n, n))
		c := theme.Panel
		if n == 0 {
			c = theme.Accent
		}
		ui.FillRect(dst, image.Rect(at.X, b.bounds.Min.Y, at.X+1, b.bounds.Max.Y), c)
		ui.FillRect(dst, image.Rect(b.bounds.Min.X, at.Y, b.bounds.Max.X, at.Y+1), c)
	}
	outline(dst, b.bounds, theme.Focus)
	if e.Fit {
		label := func(x, y int, s string) { theme.DrawCaption(dst, w.Face.Source, image.Rect(x, y-10, x+48, y+10), s) }
		label(b.bounds.Min.X-44, center.Y, "−128")
		label(b.bounds.Max.X+6, center.Y, "+127")
		label(center.X-18, b.bounds.Min.Y-10, "−128")
		label(center.X-18, b.bounds.Max.Y+10, "+127")
		label(b.bounds.Max.X+6, center.Y-19, "X →")
		label(center.X+22, b.bounds.Max.Y+10, "Y ↓")
	}
	draw := func(p actor.Part, at image.Point, edge color.Color) {
		if p.Tile >= 0 && p.Tile < len(graphics.Tiles) {
			e.SpritePattern(graphics, p.Tile, palette).DrawScaled(dst, b.bounds.Min, at.Add(half), b.cell, tile.Side)
		}
		if edge != nil {
			r := b.screen(at)
			outline(dst, image.Rectangle{Min: r, Max: r.Add(image.Pt(b.cell, b.cell))}, edge)
		}
	}
	var pose actor.Sprite
	if s := e.SelectedSprite(); s != nil {
		pose = *s
		point := b.point(w.Cursor)
		var trial []actor.Part
		var painted uint64
		var err error
		if e.Dragging && !e.BoxDrag && !e.PaintClick && e.Part >= 0 {
			var delta image.Point
			pose, delta, err = w.movement(*s, point)
			if err != nil {
				for i, p := range s.Parts {
					if e.MovePose || i == e.Part || e.PartMask&(1<<i) != 0 {
						at := s.Offset(p).Add(delta)
						trial = append(trial, actor.Part{Tile: p.Tile, X: at.X, Y: at.Y})
					}
				}
			}
		} else if w.showPlacement(b) {
			var paint placement
			paint, err = w.placement(*s, point)
			if err != nil {
				trial = paint.invalid
			} else {
				// Draw the proposed pose once, so transparent pixels in the
				// replacement reveal the layer below, not the previous tile.
				pose, painted = paint.pose, paint.mask
				replaced := bits.OnesCount64(painted) - (len(pose.Parts) - len(s.Parts))
				ui.Hint(dst, b.view, w.placementHint(pose, replaced))
			}
		}
		for i, p := range pose.Parts {
			var edge color.Color
			if painted&(1<<i) != 0 {
				edge = theme.Focus
			} else if i == e.Part || e.MovePose && e.Dragging {
				edge = theme.Text
			}
			draw(p, pose.Offset(p), edge)
		}
		if e.SelectParts {
			w.drawSelection(dst, b, pose, point)
		}
		if err != nil {
			ui.Hint(dst, b.view, err.Error())
			for _, p := range trial {
				draw(p, image.Pt(p.X, p.Y), theme.Warning)
			}
		}
	}
	ui.FillRect(dst, image.Rect(-6, 0, 7, 1).Add(center), theme.Warning)
	ui.FillRect(dst, image.Rect(0, -6, 1, 7).Add(center), theme.Warning)
	if r := b.overview; !r.Empty() {
		ui.FillRect(dst, r.Inset(-overviewFrame), theme.Control)
		ui.FillRect(dst, r, theme.Canvas)
		outline(dst, r, theme.Focus)
		mid := r.Min.Add(r.Size().Div(2))
		ui.FillRect(dst, image.Rect(0, -32, 1, 32).Add(mid), theme.Accent)
		ui.FillRect(dst, image.Rect(-32, 0, 32, 1).Add(mid), theme.Accent)
		for _, p := range pose.Parts {
			at := pose.Offset(p).Add(half).Div(4).Add(r.Min)
			ui.FillRect(dst, image.Rect(0, 0, 2, 2).Add(at), theme.Text)
		}
		v := b.view.Intersect(b.bounds).Sub(b.bounds.Min)
		outline(dst, image.Rectangle{Min: v.Min.Div(4 * e.Zoom), Max: v.Max.Div(4 * e.Zoom)}.Add(r.Min), theme.Warning)
		ui.Pointer(dst, r)
		ui.Hint(dst, r, "Click to center the view here")
	}
}
