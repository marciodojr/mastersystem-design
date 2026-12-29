package entities

import (
	"fmt"
	"image"
	"math"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func (w Editor) box() actor.Hitbox {
	if drag := w.State.HitDrag; drag != nil {
		return drag.Box
	}
	return w.State.SelectedDefinition().Hitbox
}

func (w Editor) boxBounds(l actorview.Layout) (image.Rectangle, image.Rectangle) {
	z := w.State.EntityPreviewZoom()
	origin, _ := w.Viewport(l.Canvas, z)
	b := w.box()
	r := image.Rect(b.X*z, b.Y*z, (b.X+b.Width)*z, (b.Y+b.Height)*z).Add(origin)
	// Include the two-pixel outline in the move target. Leave at least one
	// interior pixel free for moving a tiny box at the lowest zoom.
	corner := r.Max
	corner.X = max(corner.X, r.Min.X+6)
	corner.Y = max(corner.Y, r.Min.Y+6)
	return r.Inset(-2), image.Rect(-5, -5, 6, 6).Add(corner)
}

func (w Editor) Captions(l actorview.Layout) (title, status, hint string) {
	e := w.State
	d := e.SelectedDefinition()
	if d == nil {
		return l.View.Title, l.View.Status, ""
	}
	z := e.EntityPreviewZoom()
	hint = d.Name + " · " + e.GraphicName(*d)
	width := l.Canvas.Header.Dx()
	if _, ok := w.animation(); ok {
		width -= 104
	}
	title = fmt.Sprintf("%s · %d×", w.Short(hint, width-52), z)
	b := w.box()
	status = fmt.Sprintf("Hitbox (%d, %d) · %d × %d px", b.X, b.Y, b.Width, b.Height)
	if e.HitDrag == nil && w.Cursor.In(l.Canvas.Viewport) {
		origin, _ := w.Viewport(l.Canvas, z)
		delta := w.Cursor.Sub(origin)
		pixel := func(n int) int { return int(math.Floor(float64(n) / float64(z))) }
		status += fmt.Sprintf(" · Pixel %d, %d", pixel(delta.X), pixel(delta.Y))
	} else if e.EditHitbox && !l.CompactEntity() {
		status += " · Drag to move or resize"
	}
	return
}

func (w Editor) Render(screen, canvas *ebiten.Image, l actorview.Layout) {
	w.tools(screen, l, w.Cursor)
	e := w.State
	d := e.SelectedDefinition()
	w.inspector(screen, l, d)
	if d == nil {
		r := l.NewEntityButton()
		theme.DrawCaption(canvas, w.Face.Source, image.Rect(-59, -36, 148, -6).Add(r.Min), "Create your first entity")
		theme.DrawActionFormat(canvas, w.Face.Source, r, ui.IconOnly, "New entity", "New", ui.SelectionState(false, ui.Hovered(canvas, r)))
		ui.Hint(canvas, r, "New entity")
		return
	}
	if a, ok := w.animation(); ok {
		i := a.IndexAt(e.EntityTicks)
		r := l.Canvas.Header
		r.Min.X = r.Max.X - 100
		theme.DrawCaption(screen, w.Face.Source, r, fmt.Sprintf("%d / %d · %d t", i+1, len(a.Frames), a.Frames[i].Ticks))
	}
	z := e.EntityPreviewZoom()
	origin, content := w.Viewport(l.Canvas, z)
	theme.DrawCanvasScrollbars(screen, content)
	if !e.EntityGridHidden {
		actorview.DrawGrid(canvas, l.Canvas.Viewport, origin, z)
		r := l.Canvas.Viewport
		ui.FillRect(canvas, image.Rect(origin.X, r.Min.Y, origin.X+1, r.Max.Y), theme.Accent)
		ui.FillRect(canvas, image.Rect(r.Min.X, origin.Y, r.Max.X, origin.Y+1), theme.Accent)
	}
	if sp, ok := e.Library.Graphic(*d, e.EntityTicks); ok {
		g := w.Graphics()
		palette := w.Palette(g)
		for _, p := range sp.Parts {
			at := origin.Add(image.Pt(p.X-sp.OriginX, p.Y-sp.OriginY).Mul(z))
			if p.Tile >= 0 && p.Tile < len(g.Tiles) {
				e.SpritePattern(g, p.Tile, palette).Draw(canvas, at, z)
			}
		}
	}
	r, handle := w.boxBounds(l)
	vector.StrokeRect(canvas, float32(r.Min.X)+1, float32(r.Min.Y)+1, float32(r.Dx()-2), float32(r.Dy()-2), 2, theme.Caution, false)
	ui.FillRect(canvas, image.Rect(-6, -1, 7, 1).Add(origin), theme.Text)
	ui.FillRect(canvas, image.Rect(-1, -6, 1, 7).Add(origin), theme.Text)
	if e.EditHitbox {
		ui.FillRect(canvas, handle, theme.Canvas)
		ui.FillRect(canvas, handle.Inset(1), theme.Caution)
		ui.Hint(canvas, r, "Drag to move the hitbox · Esc cancels")
		ui.Hint(canvas, handle, "Drag to resize · Esc cancels")
		if w.Cursor.In(handle) {
			ui.CursorTarget(canvas, handle, ebiten.CursorShapeNWSEResize)
		} else {
			ui.CursorTarget(canvas, r, ebiten.CursorShapeMove)
		}
	}
	w.drawPicker(screen, l)
}

func choices(r image.Rectangle) (image.Rectangle, image.Rectangle) {
	left, right := r, r
	left.Max.X = r.Min.X + r.Dx()/2 - 2
	right.Min.X = left.Max.X + 4
	return left, right
}

func (w Editor) inspector(screen *ebiten.Image, l actorview.Layout, d *actor.Definition) {
	theme.DrawScrollbar(screen, l.Bar)
	s := screen.SubImage(l.Clip).(*ebiten.Image)
	face := w.Face.Source
	caption := func(r image.Rectangle, text string) { theme.DrawCaption(s, face, r, text) }
	for i, p := range l.Panels {
		if p.Header.Empty() {
			continue
		}
		theme.DrawExpansion(s, face, p, l.View.Sections[i])
		if d == nil {
			caption(p.Content, "No entity selected")
			return
		}
		r := p.Header
		switch i {
		case 0:
			r.Min.X = r.Max.X - 120
			caption(r, "ID · "+w.Short(d.ID, 76))
			ui.Hint(s, r, "Definition ID · "+d.ID)
		case 1:
			r.Min.X = r.Max.X - 54
			caption(r, "Pixels")
		case 3:
			r.Min.X = r.Max.X - 108
			caption(r, actorview.Count(len(l.Uses), "placement"))
			if p.Content.Empty() {
				continue
			}
			if len(l.Uses) == 0 {
				caption(p.Content, "No placements")
			}
			for j, use := range l.Uses {
				row := p.Content
				row.Min.Y += j * actorview.UseRowHeight
				row.Max.Y = row.Min.Y + actorview.UseRowHeight
				if !row.Overlaps(l.Clip) {
					continue
				}
				col := row
				col.Max.X = row.Min.X + (row.Dx()-70)/2
				caption(col, w.Short(use.Room, col.Dx()))
				caption(col.Add(image.Pt(col.Dx(), 0)), w.Short(use.RoomID, col.Dx()))
				col.Min.X, col.Max.X = row.Max.X-70, row.Max.X
				caption(col, fmt.Sprintf("(%d, %d)", use.Column, use.Row))
				ui.Hint(s, row, fmt.Sprintf("%s · %s · %s · column %d, row %d", use.Room, use.RoomID, use.ID, use.Column, use.Row))
			}
		}
	}
	if d == nil {
		return
	}
	for i, c := range l.View.Controls {
		r := l.ControlBounds(i)
		if r.Empty() || c.Action == "save_entity" {
			continue
		}
		label := r
		switch c.Action {
		case "x", "y", "width", "height":
			label.Min.Y -= 20
			label.Max.Y = r.Min.Y
		default:
			label.Min.X = l.Panels[0].Header.Min.X + ui.PanelButtonGap
			label.Max.X = r.Min.X - 2
			if c.Action == "value" && l.CompactEntity() {
				label.Min.X = r.Min.X - 44
			}
		}
		caption(label, c.Label)
		if !r.Overlaps(l.Clip) {
			continue
		}
		switch c.Action {
		case "kind", "effect":
			a, b := choices(r)
			if c.Action == "kind" {
				locked := len(l.Uses) > 0
				hint := c.Hint
				if locked {
					hint = "In use · Remove or reassign placements in Map to change Kind"
					x, y := float32(label.Min.X+38), float32(label.Min.Y+label.Dy()/2)
					vector.StrokeRect(s, x+2, y-6, 6, 5, 1, theme.SecondaryText, false)
					vector.StrokeRect(s, x, y-1, 10, 7, 1, theme.SecondaryText, false)
					ui.Hint(s, label, hint)
				}
				w.DrawControl(s, a, "Player", hint, d.Kind == actor.Player, !locked || d.Kind == actor.Player)
				w.DrawControl(s, b, "Pickup", hint, d.Kind == actor.Pickup, !locked || d.Kind == actor.Pickup)
			} else {
				w.DrawControl(s, a, "Score", c.Hint, d.Pickup.Effect == actor.Score, true)
				w.DrawControl(s, b, "Coin", c.Hint, d.Pickup.Effect == actor.Coin, true)
			}
		case "graphic":
			theme.DrawDropdown(s, face, ui.NewDropdown(r), "", w.State.GraphicPicker.Open)
			r.Max.X -= 30
			w.drawChoice(s, r, w.State.SelectedGraphicChoice(*d), w.Graphics())
		default:
			var field interaction.TextInput
			value := strconv.Itoa(number(c.Action, d, w.box()))
			if w.State.Field == "entity "+c.Action {
				field, value = w.State.InputField, w.State.Input
			}
			theme.DrawTextInput(s, face, r, field, value, "", true)
			ui.Hint(s, r, c.Hint+" · Enter to apply")
		}
	}
}
