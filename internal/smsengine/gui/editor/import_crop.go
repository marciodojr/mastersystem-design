package editor

import (
	"fmt"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

// The pending selection is in original pixels. Only Use crop changes the recipe.
type cropSelection struct {
	zoom     int
	offset   image.Point
	rect     image.Rectangle
	origin   image.Point
	edge     image.Point // -1 for minimum, +1 for maximum on each captured axis
	start    image.Rectangle
	dragging bool
	focus    int
}

func sourceBounds(view image.Rectangle, size image.Point) image.Rectangle {
	fit := fitArtwork(size, view.Size())
	p := view.Min.Add(view.Size().Sub(fit).Div(2))
	return image.Rectangle{Min: p, Max: p.Add(fit)}
}

// Project endpoints, including the exclusive right and bottom edges.
func projectCrop(p image.Point, from, to image.Rectangle) image.Point {
	axis := func(n, dest, src int) int {
		return int((int64(max(0, min(n, src)))*int64(dest) + int64(src)/2) / int64(src))
	}
	p = p.Sub(from.Min)
	return to.Min.Add(image.Pt(axis(p.X, to.Dx(), from.Dx()), axis(p.Y, to.Dy(), from.Dy())))
}

func (c *cropSelection) bounds(full, view image.Rectangle) image.Rectangle {
	return image.Rectangle{Min: projectCrop(c.rect.Min, full, view), Max: projectCrop(c.rect.Max, full, view)}
}

// Use screen pixels for the grab area, even for very large source images.
func cropEdge(r image.Rectangle, p image.Point) image.Point {
	const radius = 6
	if !p.In(r.Inset(-radius)) {
		return image.Point{}
	}
	side := func(n, low, high int) int {
		if n < low+radius && n-low <= high-n {
			return -1
		}
		if n >= high-radius {
			return 1
		}
		return 0
	}
	return image.Pt(side(p.X, r.Min.X, r.Max.X), side(p.Y, r.Min.Y, r.Max.Y))
}

func cropCursor(edge image.Point) ebiten.CursorShapeType {
	switch {
	case edge == (image.Point{}):
		return ebiten.CursorShapeCrosshair
	case edge.Y == 0:
		return ebiten.CursorShapeEWResize
	case edge.X == 0:
		return ebiten.CursorShapeNSResize
	case edge.X == edge.Y:
		return ebiten.CursorShapeNWSEResize
	default:
		return ebiten.CursorShapeNESWResize
	}
}

func (c *cropSelection) dragTo(end image.Point, view, full image.Rectangle) {
	if c.edge == (image.Point{}) {
		from, to := projectCrop(c.origin, view, full), projectCrop(end, view, full)
		if to.X != from.X && to.Y != from.Y {
			c.rect = image.Rect(from.X, from.Y, to.X, to.Y)
		}
		return
	}
	// Keep the grab offset and pin the opposite edge, even past the image.
	resize := func(edge, delta, low, high, first, last int) (int, int) {
		switch edge {
		case -1:
			low = max(first, min(low+delta, high-1))
		case 1:
			high = min(last, max(high+delta, low+1))
		}
		return low, high
	}
	d := end.Sub(c.origin)
	d.X = int(math.Round(float64(d.X) * float64(full.Dx()) / float64(view.Dx())))
	d.Y = int(math.Round(float64(d.Y) * float64(full.Dy()) / float64(view.Dy())))
	r := c.start
	r.Min.X, r.Max.X = resize(c.edge.X, d.X, r.Min.X, r.Max.X, full.Min.X, full.Max.X)
	r.Min.Y, r.Max.Y = resize(c.edge.Y, d.Y, r.Min.Y, r.Max.Y, full.Min.Y, full.Max.Y)
	c.rect = r
}

func (c *cropSelection) content(panel ui.CanvasPanel, size image.Point) ui.CanvasContent {
	fit := fitArtwork(size, panel.Viewport.Size())
	return panel.Content(fit.Mul(max(1, c.zoom)), c.offset)
}

func (w *workspace) updateCrop(in interaction.Input, l importLayout) {
	a := w.importer
	c := a.cropping
	full := a.sampledSource.Bounds()
	content := c.content(l.panel, full.Size())
	view := content.Bounds
	if !c.dragging {
		x, y, zoom := in.CanvasWheelAt(in.Cursor, l.grid)
		if zoom != 0 {
			old := max(1, c.zoom)
			c.zoom = ui.ZoomByWheel(old, zoom)
			anchor := in.Cursor.Sub(view.Min).Mul(c.zoom).Div(old)
			c.offset = ui.ScrollCanvas(l.grid.Min.Add(anchor).Sub(in.Cursor), c.content(l.panel, full.Size()).Limit, 0, 0)
			return
		}
		if x != 0 || y != 0 {
			c.offset = ui.ScrollCanvas(content.Offset, content.Limit, x, y)
			return
		}
	}
	edge := cropEdge(c.bounds(full, view), in.Cursor)
	if step := importStep(in); !c.dragging && step != 0 {
		c.focus = (c.focus + step + len(cropTools)) % len(cropTools)
		return
	}
	action := ""
	switch {
	case in.Pressed("cancel"):
		action = "cancelCrop"
	case c.dragging:
		c.dragTo(in.Cursor, view, full)
		c.dragging = in.Left.Down
		return
	case in.Left.Clicked && in.Cursor.In(l.grid) && (in.Cursor.In(view) || edge != (image.Point{})):
		c.start, c.edge = c.rect, edge
		c.origin = in.Cursor
		c.dragging = true
		c.focus = 2
		return
	case in.Left.Clicked:
		for _, id := range cropTools {
			if in.Cursor.In(l.controls[id]) {
				action = id
			}
		}
	case importActivate(in):
		action = cropTools[c.focus]
	default:
		nav := in
		nav.Shift = false
		d := importDirection(nav)
		r := c.rect.Add(d)
		if in.Shift {
			r.Min = c.rect.Min
		}
		if !r.Empty() && r.In(full) {
			c.rect = r
		}
	}
	switch action {
	case "full":
		c.rect = full
		c.zoom = 0
		c.offset = image.Point{}
		c.focus = 2
	case "cancelCrop":
		a.cropping = nil
	case "useCrop":
		a.cropping = nil
		w.commitCrop(c.rect)
	}
}

func (w *workspace) commitCrop(rect image.Rectangle) {
	a := w.importer
	if a.crop == rect {
		return
	}
	full := a.sampledSource.Bounds()
	if a.native {
		a.setSize(a.resized)
	}
	if a.crop == full {
		a.uncroppedSize = image.Pt(a.number("columns"), a.number("rows"))
		if a.uncroppedSize.X < 1 || a.uncroppedSize.Y < 1 || a.uncroppedSize.X > 65536 || a.uncroppedSize.Y > 65536 {
			a.uncroppedSize = fitArtwork(full.Size(), roomSize)
		}
	}
	size := a.uncroppedSize
	if rect != full {
		size = image.Pt(scaledTiles(size.X, full.Dx(), rect.Dx()), scaledTiles(size.Y, full.Dy(), rect.Dy()))
		if a.lockRatio {
			size = fitArtwork(rect.Size(), size)
		}
	}
	a.crop = rect
	if a.native {
		a.resized = size
		size = rect.Size().Add(image.Pt(7, 7)).Div(8)
	}
	a.setSize(size)
	a.resetGrid()
	a.tool = "pencil"
	a.focus = "grid"
	if a.showOriginal {
		a.focus = "original"
	}
	w.previewImport()
}

func (w *workspace) drawCrop(screen *ebiten.Image, l importLayout) {
	a := w.importer
	c := a.cropping
	title := fmt.Sprintf("Crop   ·   %d × %d px   ·   X %d   Y %d", c.rect.Dx(), c.rect.Dy(), c.rect.Min.X, c.rect.Min.Y)
	view := theme.DrawCanvas(screen, w.Face.Source, l.panel, title, "Drag to select   ·   Enter to crop   ·   Esc to cancel")
	full := a.sampledSource.Bounds()
	b := c.content(l.panel, full.Size()).Bounds
	a.drawSource(view, b, a.sampledSource)
	r := c.bounds(full, b)
	edge := cropEdge(r, w.Events.Cursor)
	if c.dragging {
		ui.CaptureCursor(cropCursor(c.edge))
	} else if edge != (image.Point{}) || w.Events.Cursor.In(b) {
		ui.CursorTarget(view, l.grid, cropCursor(edge))
	}
	for _, shade := range []image.Rectangle{
		image.Rect(b.Min.X, b.Min.Y, b.Max.X, r.Min.Y), image.Rect(b.Min.X, r.Max.Y, b.Max.X, b.Max.Y),
		image.Rect(b.Min.X, r.Min.Y, r.Min.X, r.Max.Y), image.Rect(r.Max.X, r.Min.Y, b.Max.X, r.Max.Y)} {
		ui.FillRect(view, shade, color.NRGBA{0, 0, 0, 170})
	}
	importBorder(view, r)
	mid := r.Min.Add(r.Size().Div(2))
	for _, x := range []int{r.Min.X, mid.X, r.Max.X} {
		for _, y := range []int{r.Min.Y, mid.Y, r.Max.Y} {
			if x == mid.X && y == mid.Y {
				continue
			}
			grip := image.Rect(x-4, y-4, x+4, y+4)
			ui.FillRect(view, grip, theme.Canvas)
			ui.FillRect(view, grip.Inset(1), theme.Focus)
		}
	}
	x, y := l.inspector.Min.X+14, l.inspector.Min.Y+14
	w.Label(screen, tiles.ImportLabel("crop"), x, y, theme.Text)
	for i, id := range []string{"cropDrag", "cropArea", "", "cropMove", "cropResize", "", "cropReset", "cropFile"} {
		if id == "" {
			continue
		}
		line := tiles.ImportLabel(id)
		w.importText(screen, image.Pt(x, y+40+i*23), line, theme.SecondaryText)
	}
}
