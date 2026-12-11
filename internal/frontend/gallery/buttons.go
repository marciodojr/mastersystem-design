package gallery

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine"
)

const buttonCatalogTop = 334

type catalogButton struct {
	group  string
	sample ui.ButtonSample
	bounds image.Rectangle
}

type catalogHeading struct {
	name     string
	position image.Point
}

type buttonCatalog struct {
	groups         []ui.ButtonGroup
	buttons        []catalogButton
	headings       []catalogHeading
	width          int
	extent, offset image.Point
	dragAxis, grab int
}

func (c *buttonCatalog) reflow(width int) {
	if c.width == width {
		return
	}
	c.width = width
	c.buttons = c.buttons[:0]
	c.headings = c.headings[:0]
	y := buttonCatalogTop + 36
	c.extent.X = width
	for _, group := range c.groups {
		c.headings = append(c.headings, catalogHeading{group.Name, image.Pt(0, y)})
		y += 26
		x, height := 0, 0
		for _, sample := range group.Samples {
			size := sample.Bounds.Size()
			if x > 0 && x+size.X > width {
				y += height + ui.ButtonMargin
				x, height = 0, 0
			}
			origin := image.Pt(x, y)
			c.buttons = append(c.buttons, catalogButton{group.Name, sample, image.Rectangle{Min: origin, Max: origin.Add(size)}})
			c.extent.X = max(c.extent.X, x+size.X)
			x += size.X + ui.ButtonMargin
			height = max(height, size.Y)
		}
		y += height + 18
	}
	c.extent.Y = y
}

func (c *buttonCatalog) clamp(viewport image.Rectangle) {
	c.offset.X = min(max(0, c.offset.X), max(0, c.extent.X-viewport.Dx()))
	c.offset.Y = min(max(0, c.offset.Y), max(0, c.extent.Y-viewport.Dy()))
}

func catalogViewport(center image.Rectangle) image.Rectangle {
	center.Max = center.Max.Sub(image.Pt(12, 12))
	return center
}

func (c *buttonCatalog) scrollbars(center, view image.Rectangle) [2]ui.Scrollbar {
	return [2]ui.Scrollbar{
		ui.LayoutScrollbar(image.Rect(view.Min.X, center.Max.Y-8, view.Max.X, center.Max.Y), false, view.Dx(), max(0, c.extent.X-view.Dx()), c.offset.X),
		ui.LayoutScrollbar(image.Rect(center.Max.X-8, view.Min.Y, center.Max.X, view.Max.Y), true, view.Dy(), max(0, c.extent.Y-view.Dy()), c.offset.Y),
	}
}

func (g *gallery) updateCatalog(center image.Rectangle, clicked, pressed bool) {
	c := &g.catalog
	view := catalogViewport(center)
	c.reflow(view.Dx())
	c.clamp(view)
	bars := c.scrollbars(center, view)
	if clicked {
		for i, bar := range bars {
			if !bar.Thumb.Empty() && g.cursor.In(bar.Track) {
				c.dragAxis, c.grab = i+1, bar.Grab(g.cursor)
			}
		}
		if g.cursor.In(view) {
			position := g.cursor.Sub(view.Min).Add(c.offset)
			for _, button := range c.buttons {
				if position.In(button.bounds) {
					g.status = button.group + " · " + button.sample.Label
					break
				}
			}
		}
	}
	if !pressed {
		c.dragAxis = 0
	}
	switch c.dragAxis {
	case 1:
		c.offset.X = bars[0].OffsetAt(g.cursor, c.grab)
	case 2:
		c.offset.Y = bars[1].OffsetAt(g.cursor, c.grab)
	}
	if g.cursor.In(view) {
		x, y := ebiten.Wheel()
		if ebiten.IsKeyPressed(ebiten.KeyShift) {
			x, y = x+y, 0
		}
		c.offset = c.offset.Sub(image.Pt(int(x*32), int(y*32)))
	}
	c.clamp(view)
}

func (g *gallery) drawCatalog(screen *ebiten.Image, view image.Rectangle) {
	c := &g.catalog
	if !g.catalogLoaded {
		g.catalogLoaded = true
		groups, err := smsengine.ButtonCatalog()
		if err != nil {
			g.status = err.Error()
		}
		c.groups = groups
		c.width = 0
	}
	c.reflow(view.Dx())
	origin := view.Min.Sub(c.offset)
	g.label(screen, "Button Catalog", origin.Add(image.Pt(0, buttonCatalogTop)), ui.HeadingFontSize)
	for _, heading := range c.headings {
		g.label(screen, heading.name, origin.Add(heading.position), ui.CompactFontSize)
	}
	for _, button := range c.buttons {
		bounds := button.bounds.Add(origin)
		if bounds.Overlaps(view) {
			options := &ebiten.DrawImageOptions{}
			options.GeoM.Translate(float64(bounds.Min.X), float64(bounds.Min.Y))
			screen.DrawImage(button.sample.Image, options)
		}
	}
}
