package editor

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/tiles"
)

// The pending selection is in original pixels. Only Use crop changes the recipe.
type cropSelection struct {
	rect     image.Rectangle
	origin   image.Point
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

func (w *workspace) updateCrop(in interaction.Input, l importLayout) {
	a := w.importer
	c := a.cropping
	full := a.original.Bounds()
	view := sourceBounds(l.grid, full.Size())
	if step := importStep(in); step != 0 {
		c.focus = (c.focus + step + len(cropTools)) % len(cropTools)
		return
	}
	action := ""
	switch {
	case in.Pressed("cancel"):
		action = "cancelCrop"
	case c.dragging:
		end := projectCrop(in.Cursor, view, full)
		if end.X != c.origin.X && end.Y != c.origin.Y {
			c.rect = image.Rect(c.origin.X, c.origin.Y, end.X, end.Y)
		}
		c.dragging = in.Left.Down
		return
	case in.Left.Clicked && in.Cursor.In(view):
		c.origin = projectCrop(in.Cursor, view, full)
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
	full := a.original.Bounds()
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
	a.setSize(size)
	a.resetGrid()
	a.tool = "pencil"
	a.focus = "grid"
	w.previewImport()
}

func (w *workspace) drawCrop(screen *ebiten.Image, l importLayout) {
	a := w.importer
	c := a.cropping
	for i, id := range cropTools {
		r := l.controls[id]
		label := id
		if id == "cancelCrop" {
			label = "cancel"
		}
		theme.DrawCenteredButton(screen, w.Face.Source, r, tiles.ImportLabel(label), ui.SelectionState(id == "useCrop", w.Events.Cursor.In(r)), 1)
		if i == c.focus {
			importBorder(screen, r)
		}
	}
	title := fmt.Sprintf("Crop   ·   %d × %d px   ·   X %d   Y %d", c.rect.Dx(), c.rect.Dy(), c.rect.Min.X, c.rect.Min.Y)
	view := theme.DrawCanvas(screen, w.Face.Source, l.panel, title, "Drag to select   ·   Enter to crop   ·   Esc to cancel")
	full := a.original.Bounds()
	b := sourceBounds(l.grid, full.Size())
	a.drawSource(view, l.grid, a.original)
	ui.CursorTarget(view, b, ebiten.CursorShapeCrosshair)
	r := image.Rectangle{Min: projectCrop(c.rect.Min, full, b), Max: projectCrop(c.rect.Max, full, b)}
	for _, shade := range []image.Rectangle{
		image.Rect(b.Min.X, b.Min.Y, b.Max.X, r.Min.Y), image.Rect(b.Min.X, r.Max.Y, b.Max.X, b.Max.Y),
		image.Rect(b.Min.X, r.Min.Y, r.Min.X, r.Max.Y), image.Rect(r.Max.X, r.Min.Y, b.Max.X, r.Max.Y)} {
		ui.FillRect(view, shade, color.NRGBA{0, 0, 0, 170})
	}
	importBorder(screen, r)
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
