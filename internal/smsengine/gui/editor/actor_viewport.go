package editor

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/sprites"
)

func (w *workspace) actorPan() *image.Point {
	if w.Tab == shell.EntitiesTab {
		return &w.actors.EntityPan
	}
	if w.actors.AnimationMode {
		return &w.actors.AnimationPan
	}
	return &w.actors.SpritePan
}

func (w *workspace) actorPanRadius(canvas image.Rectangle, zoom int) image.Point {
	if w.Tab == shell.SpritesTab && !w.actors.AnimationMode {
		return sprites.PanRadius(canvas, zoom)
	}
	span := image.Pt(528, 528)
	if w.Tab == shell.EntitiesTab {
		if entity := w.actors.SelectedDefinition(); entity != nil {
			box := entity.Hitbox
			span.X = max(span.X, 2*(box.X+box.Width))
			span.Y = max(span.Y, 2*(box.Y+box.Height))
		}
	}
	overflow := span.Mul(zoom).Sub(canvas.Size())
	return image.Pt(max(0, overflow.X/2), max(0, overflow.Y/2))
}

// The actor origin is the midpoint of a signed coordinate space.
func (w *workspace) actorViewport(panel ui.CanvasPanel, zoom int) (image.Point, ui.CanvasContent) {
	radius := w.actorPanRadius(panel.Viewport, zoom)
	size := panel.Viewport.Size().Add(radius.Mul(2))
	content := panel.Content(size, w.actorPan().Add(radius))
	return content.Bounds.Min.Add(size.Div(2)), content
}

func (w *workspace) updateActorPan(panel ui.CanvasPanel, zoom int, cursor image.Point, clicked, pressed bool, x, y float64) bool {
	_, content := w.actorViewport(panel, zoom)
	offset := ui.ScrollCanvas(content.Offset, content.Limit, x, y)
	captured := w.actors.CanvasScroll.Update(content.Bars, &offset, cursor, clicked, pressed)
	if !captured {
		if delta, dragging := w.actors.CanvasPan.Update(w.Events, panel.Viewport, cursor); dragging {
			offset = ui.ScrollCanvas(content.Offset.Sub(delta), content.Limit, 0, 0)
			captured = true
		}
	}
	*w.actorPan() = offset.Sub(content.Limit.Div(2))
	return captured
}
