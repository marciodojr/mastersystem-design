package gallery

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine"
)

type buttonCatalog struct {
	groups   []ui.ButtonGroup
	index    int
	offset   image.Point
	dragAxis int
	grab     int
}

type catalogLayout struct {
	previous, next, viewport, horizontal, vertical image.Rectangle
}

func catalogBounds(center image.Rectangle) catalogLayout {
	nav := ui.Toolbar{Bounds: image.Rect(center.Min.X, center.Min.Y+32, center.Max.X, center.Min.Y+68)}
	return catalogLayout{
		previous:   nav.Button(0),
		next:       nav.Button(center.Dx() - ui.ToolbarButtonWidth),
		viewport:   image.Rect(center.Min.X, center.Min.Y+76, center.Max.X-12, center.Max.Y-12),
		horizontal: image.Rect(center.Min.X, center.Max.Y-8, center.Max.X-12, center.Max.Y),
		vertical:   image.Rect(center.Max.X-8, center.Min.Y+76, center.Max.X, center.Max.Y-12),
	}
}

func (catalog *buttonCatalog) current() (ui.ButtonGroup, image.Rectangle) {
	if len(catalog.groups) == 0 {
		return ui.ButtonGroup{}, image.Rectangle{}
	}
	group := catalog.groups[catalog.index]
	var extent image.Rectangle
	for _, sample := range group.Samples {
		extent = extent.Union(sample.Bounds)
	}
	return group, extent
}

func (catalog *buttonCatalog) scrollbars(l catalogLayout, extent image.Rectangle) [2]ui.Scrollbar {
	return [2]ui.Scrollbar{
		ui.LayoutScrollbar(l.horizontal, false, l.viewport.Dx(), max(0, extent.Dx()-l.viewport.Dx()), catalog.offset.X),
		ui.LayoutScrollbar(l.vertical, true, l.viewport.Dy(), max(0, extent.Dy()-l.viewport.Dy()), catalog.offset.Y),
	}
}

func (catalog *buttonCatalog) clamp(l catalogLayout, extent image.Rectangle) {
	catalog.offset.X = min(max(0, catalog.offset.X), max(0, extent.Dx()-l.viewport.Dx()))
	catalog.offset.Y = min(max(0, catalog.offset.Y), max(0, extent.Dy()-l.viewport.Dy()))
}

func (g *gallery) updateCatalog(center image.Rectangle, clicked, pressed bool) {
	catalog := &g.catalog
	if len(catalog.groups) == 0 {
		return
	}
	l := catalogBounds(center)
	group, extent := catalog.current()
	if clicked {
		switch {
		case g.cursor.In(l.previous) && catalog.index > 0:
			catalog.index--
			catalog.offset = image.Point{}
			return
		case g.cursor.In(l.next) && catalog.index+1 < len(catalog.groups):
			catalog.index++
			catalog.offset = image.Point{}
			return
		case g.cursor.In(l.viewport):
			position := g.cursor.Sub(l.viewport.Min).Add(extent.Min).Add(catalog.offset)
			for _, sample := range group.Samples {
				if position.In(sample.Bounds) {
					g.status = group.Name + " · " + sample.Label
					break
				}
			}
		}
	}
	bars := catalog.scrollbars(l, extent)
	if clicked {
		for index, bar := range bars {
			if !bar.Thumb.Empty() && g.cursor.In(bar.Track) {
				catalog.dragAxis, catalog.grab = index+1, bar.Grab(g.cursor)
			}
		}
	}
	if !pressed {
		catalog.dragAxis = 0
	}
	switch catalog.dragAxis {
	case 1:
		catalog.offset.X = bars[0].OffsetAt(g.cursor, catalog.grab)
	case 2:
		catalog.offset.Y = bars[1].OffsetAt(g.cursor, catalog.grab)
	}
	if g.cursor.In(l.viewport) {
		x, y := ebiten.Wheel()
		if ebiten.IsKeyPressed(ebiten.KeyShift) {
			x, y = x+y, 0
		}
		catalog.offset = catalog.offset.Sub(image.Pt(int(x*32), int(y*32)))
	}
	catalog.clamp(l, extent)
}

func (g *gallery) drawCatalog(screen *ebiten.Image, center image.Rectangle) {
	g.label(screen, "Button Catalog", center.Min, 20)
	if !g.catalogLoaded {
		g.catalogLoaded = true
		groups, err := smsengine.ButtonCatalog()
		if err != nil {
			g.status = err.Error()
			return
		}
		g.catalog.groups = groups
	}
	catalog := &g.catalog
	group, extent := catalog.current()
	l := catalogBounds(center)
	catalog.clamp(l, extent)
	for index, bounds := range []image.Rectangle{l.previous, l.next} {
		state := ui.ButtonDefault
		if index == 0 && catalog.index == 0 || index == 1 && catalog.index+1 >= len(catalog.groups) {
			state = ui.ButtonDisabled
		}
		g.theme.DrawCenteredButton(screen, g.face, bounds, [...]string{"Previous", "Next"}[index], state, 1)
	}
	title := image.Rect(l.previous.Max.X+ui.ButtonMargin, l.previous.Min.Y, l.next.Min.X-ui.ButtonMargin, l.previous.Max.Y)
	g.label(screen.SubImage(title).(*ebiten.Image), group.Name, title.Min.Add(image.Pt(4, 9)), 14)
	clipped := screen.SubImage(l.viewport).(*ebiten.Image)
	origin := l.viewport.Min.Sub(extent.Min).Sub(catalog.offset)
	for _, sample := range group.Samples {
		bounds := sample.Bounds.Add(origin)
		if bounds.Overlaps(l.viewport) {
			options := &ebiten.DrawImageOptions{}
			options.GeoM.Translate(float64(bounds.Min.X), float64(bounds.Min.Y))
			clipped.DrawImage(sample.Image, options)
		}
	}
	for _, bar := range catalog.scrollbars(l, extent) {
		g.theme.DrawScrollbar(screen, bar)
	}
}
