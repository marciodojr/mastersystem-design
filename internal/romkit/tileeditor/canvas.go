package tileeditor

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func (l editorLayout) cell(c image.Point) (image.Point, bool) {
	return c.Sub(l.content.Bounds.Min).Div(l.pixelSize), c.In(l.content.Bounds) && c.In(l.panel.Viewport)
}

func (e *editor) zoomAt(l editorLayout, anchor image.Point, delta int) {
	if delta == 0 {
		e.zoomStep = 0
		e.pixelOffset = image.Point{}
		e.zoomShift = image.Point{}
		return
	}
	e.zoomStep = min(160, max(1, l.pixelSize+delta*max(1, l.pixelSize/8)))
	pos := anchor.Sub(l.content.Bounds.Min).Mul(e.zoomStep).Div(l.pixelSize)
	size := e.region().bounds().Size().Mul(e.zoomStep)
	desired := anchor.Sub(pos)
	next := l.panel.Content(size, l.panel.Viewport.Min.Sub(desired))
	e.pixelOffset = next.Offset
	e.zoomShift = clampZoomShift(desired.Sub(next.Bounds.Min), l.panel.Viewport.Size().Sub(size))
}

// On axes without scroll range, keep the hovered pixel anchored within the
// spare space around the centered artwork.
func clampZoomShift(shift, space image.Point) image.Point {
	clamp := func(delta, spare int) int {
		spare = max(0, spare)
		return min(spare-spare/2, max(-spare/2, delta))
	}
	return image.Pt(clamp(shift.X, space.X), clamp(shift.Y, space.Y))
}

func (e *editor) pixelInput(l editorLayout, clicked bool) {
	c := e.cursor
	right := inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonRight)
	if !e.showRoom {
		e.pixelOffset = l.content.Offset
		if e.pixelScroll.Update(l.content.Bars, &e.pixelOffset, c, clicked, ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)) {
			return
		}
		if delta, captured := e.canvasPan.Update(l.panel.Viewport, c); captured {
			e.pixelOffset = l.panel.Content(l.content.Bounds.Size(), e.pixelOffset.Sub(delta)).Offset
			return
		}
	}
	if c.In(l.inspector) {
		e.inspect(nil, l, clicked, right)
		return
	}
	if len(e.previewLayout) > 0 {
		for i := range 2 {
			if clicked && c.In(l.viewButton(i)) {
				e.showRoom = viewsOps[i].id == "room"
				return
			}
		}
		if e.showRoom {
			if !updateRoomScroll(l.panel, e.previewLayout, &e.roomZoom, &e.previewOffset, &e.roomScroll, c, clicked, mouseHeld()) && clicked {
				e.clickRoomPreview(c)
			}
			return
		}
	}
	_, wheel := ebiten.Wheel()
	if c.In(l.panel.Viewport) && wheel != 0 {
		e.zoomAt(l, c, wheelStep(wheel))
	}
	if cell, ok := l.cell(c); ok && (clicked || right) {
		e.startStroke(cell, right)
	}
}

func wheelStep(v float64) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

func (e *editor) caption(s *ebiten.Image, r image.Rectangle, label string) {
	theme.DrawCaption(s, e.face, r, label)
}

func (e *editor) drawTileCanvas(s *ebiten.Image, l editorLayout) {
	a := e.region()
	panel := l.panel
	if len(e.previewLayout) > 0 {
		panel.Header.Max.X = l.viewButton(0).Min.X - 4
	}
	project := e.project
	project.Palette = e.palette()
	title := fmt.Sprintf("#%d  $%03X    %d × %d px    %d×    %s", e.tileID(e.selectedTile), e.tileID(e.selectedTile), a.bounds().Dx(), a.bounds().Dy(), l.pixelSize, e.project.SetForSlot(e.selectedTile).Name)
	status := e.tool
	if !a.selection.Empty() {
		status += fmt.Sprintf("   %d × %d", a.selection.Dx(), a.selection.Dy())
	}
	cell, hover := l.cell(e.cursor)
	hover = hover && !e.pixelScroll.Dragging()
	if hover {
		status += fmt.Sprintf("     Pixel %d,%d    Tile %d,%d    Index %X", cell.X, cell.Y, cell.X/8, cell.Y/8, *a.pixel(project.Tiles, cell))
	}
	if e.showRoom && len(e.previewLayout) > 0 {
		title = fmt.Sprintf("Room   %d×    Slot %d", e.roomPreviewZoom(l.panel.Viewport), e.selectedTile+1)
		status = ""
	}
	v := theme.DrawCanvas(s, e.face, panel, title, status)
	e.canvasPan.Cursor(s, panel.Viewport)
	if e.gesture.Active() {
		ui.CaptureCursor(ebiten.CursorShapePointer)
	}
	if len(e.previewLayout) > 0 {
		for i, c := range viewsOps {
			e.button(s, l.viewButton(i), c.label, e.showRoom == (c.id == "room"))
		}
		if e.showRoom {
			drawRoom(s, l.panel, e.previewLayout, project, e.previewOffset, e.roomPreviewZoom(l.panel.Viewport))
			return
		}
	}
	theme.DrawCanvasScrollbars(s, l.content)
	z := l.pixelSize
	for i, slot := range a.slots {
		p := l.content.Bounds.Min.Add(image.Pt(i%a.columns, i/a.columns).Mul(z * 8))
		if box(p.X, p.Y, z*8, z*8).Overlaps(l.panel.Viewport) {
			tilepreview.Draw(v, p, z, project.Tiles[slot], project.Palette, false)
		}
	}
	if !e.gridHidden && z >= 5 {
		tilepreview.Grid(v, l.content.Bounds.Min, z, a.bounds().Dx(), a.bounds().Dy(), false, theme.Border)
	}
	if !e.edgesHidden {
		tilepreview.Grid(v, l.content.Bounds.Min, z*8, a.columns, len(a.slots)/a.columns, true, theme.Focus)
	}
	if r := a.selection; !r.Empty() {
		border(v, image.Rectangle{Min: r.Min.Mul(z), Max: r.Max.Mul(z)}.Add(l.content.Bounds.Min), 2, theme.Caution)
	}
	if hover {
		theme.DrawCanvasHover(v, l.content.Bounds.Min.Add(cell.Mul(z)), z)
	}
}
