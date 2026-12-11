package smsengine

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func (w *workspace) actorPan() *image.Point {
	if w.tab == entitiesTab {
		return &w.actors.entityPan
	}
	return &w.actors.spritePan
}

func (w *workspace) actorPanRadius(canvas image.Rectangle, zoom int) image.Point {
	// Sprites author signed 8-bit offsets. Animated previews can also subtract
	// a signed sprite origin, extending the range around the viewport anchor.
	span := image.Pt(272, 272)
	if w.tab == entitiesTab || w.actors.animationMode {
		span = image.Pt(528, 528)
	}
	if w.tab == entitiesTab {
		if entity := w.actors.selectedDefinition(); entity != nil {
			box := entity.Hitbox
			span.X = max(span.X, 2*(box.X+box.Width))
			span.Y = max(span.Y, 2*(box.Y+box.Height))
		}
	}
	overflow := span.Mul(zoom).Sub(canvas.Size())
	return image.Pt(max(0, overflow.X/2), max(0, overflow.Y/2))
}

func (w *workspace) actorViewport(canvas image.Rectangle, zoom int) (image.Point, [2]ui.Scrollbar) {
	radius := w.actorPanRadius(canvas, zoom)
	offset := ui.ScrollCanvas(w.actorPan().Add(radius), radius.Mul(2), 0, 0)
	origin := canvas.Min.Add(canvas.Size().Div(2)).Add(radius).Sub(offset)
	return origin, ui.CanvasBars(canvas, radius.Mul(2), offset)
}

func (w *workspace) updateActorPan(canvas image.Rectangle, zoom int, cursor image.Point, clicked, pressed bool, x, y float64) bool {
	radius := w.actorPanRadius(canvas, zoom)
	limit := radius.Mul(2)
	pan := w.actorPan()
	offset := ui.ScrollCanvas(pan.Add(radius), limit, x, y)
	captured := w.actors.canvasScroll.Update(ui.CanvasBars(canvas, limit, offset), &offset, cursor, clicked, pressed)
	*pan = offset.Sub(radius)
	return captured
}

func drawActorScrollbars(screen *ebiten.Image, bars [2]ui.Scrollbar) {
	for _, bar := range bars {
		theme.DrawScrollbar(screen, bar)
	}
}
