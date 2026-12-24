package sprites

import (
	"fmt"
	"image"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func (w Editor) EditLibrary(action string) {
	editor := w.State
	sprite := editor.SelectedSprite()
	switch action {
	case "create", "copy":
		if action == "create" && !w.Source.Groups && editor.Pattern < 0 {
			return
		}
		id := actorview.NextID("sprite", func(id string) bool { _, ok := editor.Library.Sprite(id); return ok })
		newSprite := actor.Sprite{ID: id, Name: "New sprite", Parts: []actor.Part{{Tile: editor.Pattern}}}
		if action == "create" && w.Source.Groups {
			parts, err := w.Source.resolve(w.Graphics())
			if err != nil {
				w.Warn(err)
				return
			}
			newSprite, err = (actor.Sprite{ID: id, Name: w.Source.Name()}).Stamp(parts, image.Point{})
			if err != nil {
				w.Warn(err)
				return
			}
		}
		if action == "copy" && sprite != nil {
			newSprite = *sprite
			newSprite.ID = id
			newSprite.Name += " copy"
			newSprite.Parts = slices.Clone(sprite.Parts)
		}
		editor.Library.Sprites = append(editor.Library.Sprites, newSprite)
		editor.Sprite = len(editor.Library.Sprites) - 1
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

		editor.Part = -1
		editor.Changed()
	}
}

func (w Editor) Click(point image.Point, layout actorview.Layout) bool {
	editor := w.State
	action := layout.ActionAt(point)
	switch action {
	case "groups", "tiles":
		w.Source.GroupSearch.Field.Blur()
		w.Source.Picker().Browser.Dragging = false
		w.Source.Groups = action == "groups"
		editor.MovePose = false
	case "snap":
		editor.Snap = !editor.Snap
	case "move_pose":
		editor.MovePose = !editor.MovePose
	case "fit":
		editor.Fit = true
		editor.SpritePan = image.Point{}
	case "edit":
		editor.Fit = false
		editor.SpritePan = image.Point{}
		editor.Zoom = min(ui.ZoomSteps, max(1, layout.Canvas.Viewport.Dy()/32))
	default:
		return false
	}
	return true
}

func (w Editor) Render(screen, canvas *ebiten.Image, layout actorview.Layout) {
	e := w.State
	sprite := e.SelectedSprite()
	graphics := w.Graphics()
	palette := w.Palette(graphics)

	board := w.board(layout.Canvas)
	w.drawBoard(canvas, board, graphics, palette)
	if !e.Fit {
		theme.DrawCanvasScrollbars(screen, board.content)
	}
	for i, b := range layout.View.Controls {
		r := layout.ControlBounds(i)
		switch b.Action {
		case "snap", "move_pose":
			on := b.Action == "snap" && e.Snap || b.Action == "move_pose" && e.MovePose
			theme.DrawActionFormat(screen, w.Face.Source, r, ui.IconOnly, b.Label, b.Icon, ui.SelectionState(on, ui.Hovered(screen, r)))
			ui.Hint(screen, r, b.Hint)
		case "fit", "edit":
			w.DrawControl(screen, r, b.Label, b.Hint, (b.Action == "fit") == e.Fit, true)
		}
	}
	source := fmt.Sprintf("Tile %d", e.Pattern)
	if layout.Groups {
		source = w.Source.Name()
	} else if e.Pattern < 0 {
		source = "Tiles"
	}
	details := ""
	if sprite != nil {
		details = actorview.Count(len(sprite.Parts), "part")
	}
	screen = w.InspectorScreen(screen, layout, [3]string{source, details})
	r := layout.Panels[0].Content
	if !r.Empty() {
		// Draw last so the set menu covers the controls beneath it.
		defer w.drawSource(screen, layout, graphics, palette)
	}
	for i, button := range layout.View.Controls {
		if button.Action == "groups" || button.Action == "tiles" {
			w.DrawControl(screen, layout.ControlBounds(i), button.Label, button.Hint, (button.Action == "groups") == layout.Groups, true)
		}
	}
	r = layout.Panels[1].Content
	if r.Empty() || sprite == nil {
		return
	}
	unique := make(map[int]bool)
	for _, part := range sprite.Parts {
		unique[part.Tile] = true
	}
	theme.DrawCaption(screen, w.Face.Source, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+22), fmt.Sprintf("%s · %s · %d bytes", details, actorview.Count(len(unique), "pattern"), len(unique)*32))
	for index, value := range palette {
		x, y := float32(r.Min.X+index*12), float32(r.Min.Y+28)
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
	Source *Source
	actorview.Host
}

func (w Editor) FinishField(field, value string) bool {
	e := w.State
	if field == "sprite name" && value != "" && e.SelectedSprite() != nil {
		if sprite := e.SelectedSprite(); sprite.Name != value {
			sprite.Name = value
			e.Changed()
		}
		return true
	}
	return false
}
