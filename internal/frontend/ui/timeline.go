package ui

import (
	"image"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

// DrawTickRuler samples integer ticks at a readable spacing. Tracks supply
// their own block content, units and current position.
func (theme Theme) DrawTickRuler(screen *ebiten.Image, source *text.GoTextFaceSource, r image.Rectangle, v interaction.Timeline) {
	step := 1
	for step*v.Scale < 48 {
		step *= 2
	}
	for tick := v.Tick(r.Min.X) / step * step; v.X(tick) < r.Max.X; tick += step {
		x := v.X(tick)
		FillRect(screen, image.Rect(x, r.Max.Y-10, x+1, r.Max.Y), theme.SecondaryText)
		if x+32 < r.Max.X {
			theme.DrawCaption(screen, source, image.Rect(x+4, r.Min.Y, x+52, r.Max.Y), strconv.Itoa(tick))
		}
	}
}
func (theme Theme) DrawPlayhead(screen *ebiten.Image, v interaction.Timeline, top, tick int) {
	x := v.X(tick)
	FillRect(screen, image.Rect(x, top, x+2, v.Track.Max.Y), theme.Warning)
}
func (theme Theme) DrawTimelineBlock(screen *ebiten.Image, r image.Rectangle, selected, current bool) {
	fill := theme.Control
	if selected {
		fill = theme.Accent
	}
	FillRect(screen, r, fill)
	edge := image.Rect(r.Max.X-min(4, r.Dx()), r.Min.Y, r.Max.X, r.Max.Y)
	FillRect(screen, edge, theme.Border)
	if current {
		FillRect(screen, image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+2), theme.Focus)
	}
	if r.Dx() >= 12 {
		CursorTarget(screen, edge, ebiten.CursorShapeEWResize)
	}
}
