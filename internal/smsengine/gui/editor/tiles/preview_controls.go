package tiles

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

// Generator and Library share preview gestures, but own their artwork and fit rules.
type previewNavigation struct {
	previewZoom   int
	previewOffset image.Point
	previewScroll ui.CanvasScroll
	pan           ui.CanvasPan
}

func (p *previewNavigation) zoomAt(panel ui.CanvasPanel, c ui.CanvasContent, pixels, cursor image.Point, delta int) {
	if !cursor.In(panel.Viewport) {
		cursor = panel.Viewport.Min.Add(panel.Viewport.Size().Div(2))
	}
	// A fitted sheet can be smaller than native size. Anchor against the
	// displayed bounds so the first zoom still points at the same tile.
	z := max(1, min(128, c.Bounds.Dx()/pixels.X+delta))
	pos := cursor.Sub(c.Bounds.Min)
	pt := image.Pt(pos.X*pixels.X*z/c.Bounds.Dx(), pos.Y*pixels.Y*z/c.Bounds.Dy())
	origin := panel.Content(pixels.Mul(z), image.Point{}).Bounds.Min
	p.previewZoom, p.previewOffset = z, origin.Add(pt).Sub(cursor)
}

func (p *previewNavigation) dragCanvas(e *editor, panel ui.CanvasPanel, c ui.CanvasContent, clicked bool) bool {
	held := e.Events.Left.Down
	if p.previewScroll.Update(c.Bars, &p.previewOffset, e.cursor, clicked, held) {
		return true
	}
	if delta, ok := p.pan.Update(e.Events, panel.Viewport, e.cursor); ok {
		p.previewOffset = ui.ScrollCanvas(c.Offset.Sub(delta), c.Limit, 0, 0)
		return true
	}
	return false
}

type expansionStack struct {
	closed [3]*bool
	scroll int
	drag   ui.CanvasScroll
}

type expansionLayout struct {
	clip   image.Rectangle
	panels [3]ui.Expansion
	bar    ui.Scrollbar
}

func (g *expansionStack) layout(r image.Rectangle, heights [3]int, compact, shrinkLast int) expansionLayout {
	const gap = ui.PanelButtonGap
	l := expansionLayout{clip: r.Inset(ui.PanelPadding)}
	if r.Dy() < 360 {
		l.clip.Min.Y -= 6
		l.clip.Max.Y += 6
	}
	total := -gap
	for i, height := range heights {
		if height == 0 {
			continue
		}
		total += gap
		closed := i == compact
		if g.closed[i] != nil {
			closed = *g.closed[i]
		}
		heights[i] = ui.ExpansionHeight(height, closed)
		total += heights[i]
	}
	if shrinkLast > 0 && heights[2] > ui.PanelHeaderHeight {
		shrink := min(shrinkLast, max(0, total-l.clip.Dy()))
		heights[2] -= shrink
		total -= shrink
	}
	limit := max(0, total-l.clip.Dy())
	g.scroll = max(0, min(g.scroll, limit))
	if limit > 0 {
		l.clip.Max.X -= 6
		l.bar = ui.LayoutScrollbar(box(l.clip.Max.X+2, l.clip.Min.Y, 6, l.clip.Dy()), true, l.clip.Dy(), limit, g.scroll)
	}
	y := l.clip.Min.Y - g.scroll
	for i, height := range heights {
		if height == 0 {
			continue
		}
		l.panels[i] = ui.LayoutExpansion(box(l.clip.Min.X, y, l.clip.Dx(), height))
		y += height + gap
	}
	return l
}

func (e *editor) stackInput(s *ebiten.Image, bounds image.Rectangle, g *expansionStack, a expansionLayout, click bool) (*ebiten.Image, bool) {
	in := e.cursor.In(bounds)
	if s == nil {
		offset := image.Pt(0, g.scroll)
		if g.drag.Update([2]ui.Scrollbar{{}, a.bar}, &offset, e.cursor, click, e.Events.Left.Down) {
			g.scroll = offset.Y
			return nil, true
		}
		if in && e.Events.WheelY != 0 {
			g.scroll -= int(e.Events.WheelY * 38)
			return nil, true
		}
	} else {
		theme.DrawScrollbar(s, a.bar)
		s = s.SubImage(a.clip).(*ebiten.Image)
	}
	return s, false
}
