package sprites

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/actor"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/actorview"
)

func (w Editor) EditLibrary(action string) {
	editor := w.State
	sprite := editor.SelectedSprite()
	switch action {
	case "create", "copy":
		if action == "create" && !w.Source.Groups {
			if err := w.TileAvailability(); err != nil {
				w.Warn(err)
				return
			}
		}
		id := actorview.NextID("sprite", func(id string) bool {
			_, local := editor.Library.Sprite(id)
			_, saved := editor.Saved.Sprite(id)
			// A deleted frame source can still be selected in the animation browser.
			return local || saved || id == editor.FrameSourceID
		})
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
		editor.Part, editor.PartMask = -1, 0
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

		editor.Part, editor.PartMask = -1, 0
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
		w.SelectTool(false)
	case "snap":
		editor.Snap = !editor.Snap
	case "move_pose":
		w.SelectTool(false)
		editor.MovePose = !editor.MovePose
	case "select_parts":
		w.SelectTool(!editor.SelectParts)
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
		case "snap", "move_pose", "select_parts":
			on := b.Action == "snap" && e.Snap || b.Action == "move_pose" && e.MovePose
			if b.Action == "select_parts" {
				on = e.SelectParts
				b.Hint = interaction.Shortcut("sprite.select_parts").Hint(strings.ReplaceAll(b.Hint, "{toggle}", toggleSelection.Label()))
			}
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
	summary := "Colors"
	if sprite != nil {
		summary = actorview.Count(len(sprite.Parts), "part")
		if layout.Right.Dx() >= 320 {
			summary += " · Colors"
		}
	}
	screen = w.InspectorScreen(screen, layout, [3]string{source, summary})
	if details := layout.Panels[1]; details.Body.Empty() && sprite != nil {
		ui.Hint(screen, details.Header, "Expand "+layout.View.Sections[1]+" · Pattern cost and preview colors")
	}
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
	cost := image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+22)
	theme.DrawCaption(screen, w.Face.Source, cost, PatternSummary(*sprite, graphics.Tiles))
	ui.Hint(screen, cost, "32 bytes per distinct sprite pattern · Other sprites share the screen limit")
	label := image.Rect(r.Min.X, r.Min.Y+24, r.Min.X+68, r.Max.Y)
	theme.DrawCaption(screen, w.Face.Source, label, "Preview")
	ui.Hint(screen, label, "Preview colors · Choose a palette in the top toolbar")
	step := min(12, (r.Max.X-label.Max.X)/len(palette))
	for index, value := range palette {
		swatch := image.Rect(0, 0, step-1, 14).Add(image.Pt(label.Max.X+index*step, r.Min.Y+28))
		x, y := float32(swatch.Min.X), float32(swatch.Min.Y)
		if index == 0 {
			ui.Hint(screen, swatch, "Ink 0 · transparent")
			vector.StrokeRect(screen, x, y, float32(swatch.Dx()), 14, 1, theme.SecondaryText, false)
			vector.StrokeLine(screen, x, y+14, x+float32(swatch.Dx()), y, 1, theme.SecondaryText, false)
			continue
		}
		ui.Hint(screen, swatch, fmt.Sprintf("Ink %X · SMS color %d · preview only", index, value))
		vector.FillRect(screen, x, y, float32(swatch.Dx()), 14, tilepreview.Color(value), false)
	}

}

var theme = ui.DefaultTheme()

// PatternSummary counts the same low-bank slots as the actor encoder.
// High project slots can reuse one of those patterns.
func PatternSummary(sprite actor.Sprite, tiles []tile.Tile) string {
	var used [256]bool
	n := 0
	for _, part := range sprite.Parts {
		slot, ok := actor.SpriteSlot(tiles, part.Tile)
		if !ok {
			return fmt.Sprintf("Tile %d needs a sprite slot", part.Tile)
		}
		if !used[slot] {
			used[slot] = true
			n++
		}
	}
	return fmt.Sprintf("%s · %s · %d bytes", actorview.Count(len(sprite.Parts), "part"), actorview.Count(n, "pattern"), n*32)
}

type Editor struct {
	Source      *Source
	PreviewOpen bool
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
