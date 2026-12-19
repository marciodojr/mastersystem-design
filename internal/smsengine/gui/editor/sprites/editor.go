package sprites

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func (w Editor) Handle(cursor image.Point, layout actorview.Layout, clicked bool) {
	editor := w.State
	graphics, _ := w.Graphics()
	if clicked && w.Click(cursor, layout, len(graphics.Tiles)) {
		return
	}
	sprite := editor.SelectedSprite()
	if sprite == nil || !cursor.In(layout.Canvas.Viewport) {
		return
	}
	center, _ := w.Viewport(layout.Canvas, editor.Zoom)
	point := spritePoint(cursor, center, editor.Zoom)
	if clicked {
		if editor.Origin {
			x, y := actorPosition(point, editor.Snap)
			sprite.OriginX, sprite.OriginY = x, y
			editor.Changed()
			return
		}
		editor.Part = -1
		for i, part := range sprite.Parts {
			if point.In(image.Rect(part.X, part.Y, part.X+8, part.Y+8)) {
				editor.Part = i
			}
		}
		if editor.Part < 0 {
			if len(sprite.Parts) >= 64 {
				return
			}
			x, y := actorPosition(point, editor.Snap)
			sprite.Parts = append(sprite.Parts, actor.Part{Tile: editor.Pattern, X: x, Y: y})
			editor.Part = len(sprite.Parts) - 1
			editor.Changed()
		}
		editor.Dragging = true
		part := sprite.Parts[editor.Part]
		editor.Grab = point.Sub(image.Pt(part.X, part.Y))
	}
	if editor.Dragging && editor.Part >= 0 {
		part := &sprite.Parts[editor.Part]
		x, y := actorPosition(point.Sub(editor.Grab), editor.Snap)
		if part.X != x || part.Y != y {
			part.X, part.Y = x, y
			editor.Changed()
		}
	}
	if editor.Part >= 0 && len(sprite.Parts) > 1 && (w.Events.Pressed("sprite.delete_part") || w.Events.Right.Clicked) {
		sprite.Parts = slices.Delete(sprite.Parts, editor.Part, editor.Part+1)
		editor.Part = -1
		editor.Changed()
	}
}

func actorPosition(point image.Point, snap bool) (int, int) {
	if snap {
		point = image.Pt(point.X&^7, point.Y&^7)
	}
	return min(max(point.X, -128), 127), min(max(point.Y, -128), 127)
}

func spritePoint(cursor, origin image.Point, zoom int) image.Point {
	delta := cursor.Sub(origin)
	x, y := delta.X, delta.Y
	if x < 0 {
		x -= zoom - 1
	}
	if y < 0 {
		y -= zoom - 1
	}
	return image.Pt(x/zoom, y/zoom)
}

func (w Editor) EditLibrary(action string) {
	editor := w.State
	sprite := editor.SelectedSprite()
	switch action {
	case "create", "copy":
		id := actorview.NextID("sprite", func(id string) bool { _, ok := editor.Library.Sprite(id); return ok })
		newSprite := actor.Sprite{ID: id, Name: "New sprite", Parts: []actor.Part{{Tile: editor.Pattern}}}
		if action == "copy" && sprite != nil {
			newSprite = *sprite
			newSprite.ID = id
			newSprite.Name += " copy"
			newSprite.Parts = slices.Clone(sprite.Parts)
		}
		editor.Library.Sprites = append(editor.Library.Sprites, newSprite)
		editor.Sprite = len(editor.Library.Sprites) - 1
		editor.ListOffset = max(0, editor.Sprite-w.ListHeight+1)
		editor.Part = -1
		editor.Changed()
	case "rename":
		if sprite != nil {
			editor.Field = "sprite name"
			editor.Input = sprite.Name
		}
	case "delete":
		if sprite == nil {
			return
		}
		if err := editor.Library.RemoveSprite(sprite.ID); err != nil {
			w.Warn(err)
			return
		}
		editor.Sprite = max(0, min(editor.Sprite, len(editor.Library.Sprites)-1))
		editor.ListOffset = min(editor.ListOffset, editor.Sprite)
		editor.Part = -1
		editor.Changed()
	}
}

func spritePatternGrid(layout actorview.Layout) image.Rectangle {
	origin := layout.Right.Min.Add(image.Pt(ui.PanelPadding, 72))
	return image.Rectangle{Min: origin, Max: origin.Add(image.Pt(12*16, 4*16))}
}

func (w Editor) Click(point image.Point, layout actorview.Layout, count int) bool {
	editor := w.State
	switch layout.ActionAt(point) {
	case "snap":
		editor.Snap = !editor.Snap
	case "set_origin":
		editor.Origin = !editor.Origin
	case "previous":
		editor.Page = max(0, editor.Page-1)
	case "next":
		if (editor.Page+1)*48 < count {
			editor.Page++
		}
	case "":
		if !point.In(spritePatternGrid(layout)) {
			return false
		}
		cell := point.Sub(spritePatternGrid(layout).Min).Div(16)
		index := editor.Page*48 + cell.Y*12 + cell.X
		// The sheet has four rows of twelve 16-pixel thumbnails.
		if cell.Y < 4 && index < count {
			editor.Pattern = index
		}
	case "offset":
		if sprite := editor.SelectedSprite(); sprite != nil && editor.Part >= 0 {
			part := sprite.Parts[editor.Part]
			editor.Field = "part offset"
			editor.Input = fmt.Sprintf("%d %d", part.X, part.Y)
		}
	case "origin":
		if sprite := editor.SelectedSprite(); sprite != nil {
			editor.Field = "sprite origin"
			editor.Input = fmt.Sprintf("%d %d", sprite.OriginX, sprite.OriginY)
		}
	default:
		return false
	}
	return true
}

func (w Editor) Render(screen, canvas *ebiten.Image, layout actorview.Layout) {
	e := w.State
	sprite := e.SelectedSprite()
	graphics, _ := w.Graphics()
	palette := w.Palette(graphics)

	center, content := w.Viewport(layout.Canvas, e.Zoom)
	defer theme.DrawCanvasScrollbars(screen, content)
	if !e.HideGrid {
		actorview.DrawGrid(canvas, layout.Canvas.Viewport, center, e.Zoom)
	}
	if sprite != nil {
		w.State.DrawSpriteComposition(canvas, center, e.Zoom, *sprite, graphics, palette, e.Part)
		bounds := sprite.Bounds()
		unique := make(map[int]bool)
		for _, part := range sprite.Parts {
			unique[part.Tile] = true
		}
		w.Label(screen, fmt.Sprintf("%d × %d · %d parts", bounds.Dx(), bounds.Dy(), len(sprite.Parts)), layout.Right.Min.X+ui.PanelPadding, layout.Right.Min.Y+324, theme.Text)
		w.Label(screen, fmt.Sprintf("%d patterns · %d bytes", len(unique), len(unique)*32), layout.Right.Min.X+ui.PanelPadding, layout.Right.Min.Y+349, theme.SecondaryText)
	}
	r := layout.Right
	w.Label(screen, layout.View.Inspector, r.Min.X+ui.PanelPadding, r.Min.Y+ui.PanelPadding, theme.Text)
	for i := e.Page * 48; i < min(len(graphics.Tiles), (e.Page+1)*48); i++ {
		slot := i - e.Page*48
		at := spritePatternGrid(layout).Min.Add(image.Pt(slot%12*16, slot/12*16))
		cell := image.Rectangle{Min: at, Max: at.Add(image.Pt(16, 16))}
		ui.Pointer(screen, cell)
		if ui.Hovered(screen, cell) {
			ui.Hint(screen, cell, fmt.Sprintf("Choose pattern #%d for the sprite", i))
		}
		tilepreview.Draw(screen, at, 2, graphics.Tiles[i], palette, true)
		if i == e.Pattern {
			vector.StrokeRect(screen, float32(at.X), float32(at.Y), 16, 16, 1, theme.Text, false)
		}
	}
	if e.Pattern < len(graphics.Tiles) {
		tilepreview.Draw(screen, r.Min.Add(image.Pt(ui.PanelPadding, 144)), 6, graphics.Tiles[e.Pattern], palette, true)
		w.Label(screen, fmt.Sprintf("Tile %d", e.Pattern), r.Min.X+64, r.Min.Y+156, theme.SecondaryText)
	}
	for i, button := range layout.View.Controls {
		label := button.Label
		selected := false
		switch button.Action {
		case "snap":
			selected = e.Snap
		case "set_origin":
			selected = e.Origin
		case "origin":
			if sprite != nil {
				label += fmt.Sprintf(" %d, %d", sprite.OriginX, sprite.OriginY)
			}
		case "offset":
			if sprite != nil && e.Part >= 0 && e.Part < len(sprite.Parts) {
				part := sprite.Parts[e.Part]
				label += fmt.Sprintf(" %d, %d", part.X, part.Y)
			}
		}
		w.Button(screen, layout.ControlBounds(i), label, selected)
		ui.Hint(screen, layout.ControlBounds(i), button.Hint)
	}
	for index, value := range palette {
		x, y := float32(r.Min.X+ui.PanelPadding+index*12), float32(r.Min.Y+378)
		if index == 0 {
			vector.StrokeRect(screen, x, y, 11, 14, 1, theme.SecondaryText, false)
			vector.StrokeLine(screen, x, y+14, x+11, y, 1, theme.SecondaryText, false)
			continue
		}
		vector.FillRect(screen, x, y, 11, 14, tilepreview.Color(value), false)
	}

}

var theme = ui.DefaultTheme()

type Editor struct {
	actorview.Host
}

func (w Editor) FinishField(field, value string) bool {
	e := w.State
	if field == "sprite name" && value != "" && e.SelectedSprite() != nil {
		e.SelectedSprite().Name = value
		e.Changed()
		return true
	}
	fields := strings.Fields(value)
	if (field == "sprite origin" || field == "part offset") && len(fields) == 2 && e.SelectedSprite() != nil {
		x, xerr := strconv.ParseInt(fields[0], 10, 8)
		y, yerr := strconv.ParseInt(fields[1], 10, 8)
		if xerr == nil && yerr == nil {
			sprite := e.SelectedSprite()
			if field == "sprite origin" {
				sprite.OriginX, sprite.OriginY = int(x), int(y)
			} else {
				sprite.Parts[e.Part].X, sprite.Parts[e.Part].Y = int(x), int(y)
			}
			e.Changed()
			return true
		}
	}

	return false
}
