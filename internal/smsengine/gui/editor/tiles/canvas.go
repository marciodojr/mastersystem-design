package tiles

import (
	"fmt"
	"image"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

func (l editorLayout) cell(c image.Point) (image.Point, bool) {
	return c.Sub(l.content.Bounds.Min).Div(l.pixelSize).Sub(l.inset), c.In(l.content.Bounds) && c.In(l.panel.Viewport)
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
	size := e.region().bounds().Size().Add(l.inset.Mul(2)).Mul(e.zoomStep)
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
	right := e.Events.Right.Clicked
	if !e.showRoom {
		e.pixelOffset = l.content.Offset
		if e.pixelScroll.Update(l.content.Bars, &e.pixelOffset, c, clicked, e.Events.Left.Down) {
			return
		}
		if delta, captured := e.canvasPan.Update(e.Events, l.panel.Viewport, c); captured {
			e.pixelOffset = l.panel.Content(l.content.Bounds.Size(), e.pixelOffset.Sub(delta)).Offset
			return
		}
	}
	if c.In(l.inspector) {
		e.inspect(nil, l, clicked, right)
		return
	}
	if clicked && c.In(l.viewButton(-1)) {
		if e.sheet != nil {
			e.showRoom = false
			return
		}
		if e.openSheet(e.activeSet().ID) {
			return
		}
	}
	if len(e.previewLayout) > 0 || e.sheet != nil {
		for i := range 2 {
			if clicked && c.In(l.viewButton(i)) {
				if i == 1 && len(e.previewLayout) == 0 {
					return
				}
				if i == 0 && e.sheet != nil {
					if len(e.browserSlots()) == 0 {
						e.report("Place cells on Map to allocate patterns.", false)
						return
					}
					e.selectFilteredTile()
					e.resetArt()
					e.zoomStep = 0
				}
				e.showRoom = viewsOps[i].id == "room"
				return
			}
		}
		if e.showRoom {
			if !updateRoomScroll(e.Events, l.panel, e.previewLayout, &e.roomZoom, &e.previewOffset, &e.roomScroll, c, clicked, e.Events.MouseHeld()) && clicked {
				e.clickRoomPreview(c)
			}
			return
		}
	}
	wheel := e.Events.WheelY
	if c.In(l.panel.Viewport) && wheel != 0 {
		e.zoomAt(l, c, wheelStep(wheel))
	}
	if cell, ok := l.cell(c); ok && (clicked || right) && (e.region().occupied(cell) || e.canGrow()) {
		if e.sheet != nil && e.region().occupied(cell) {
			e.locateCell(cell.Y/8*e.art.columns + cell.X/8)
		}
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
	sheet, hasSheet := e.project.SheetFor(e.activeSet().ID)
	if hasSheet {
		panel.Header.Max.X = l.viewButton(-1).Min.X - 4
	} else if len(e.previewLayout) > 0 {
		panel.Header.Max.X = l.viewButton(0).Min.X - 4
	}
	project := e.project
	project.Palette = e.palette()
	title := fmt.Sprintf("#%d  $%03X    %d × %d px    %d×", e.tileID(e.selectedTile), e.tileID(e.selectedTile), a.bounds().Dx(), a.bounds().Dy(), l.pixelSize)
	if e.sheet != nil {
		title = fmt.Sprintf("%d × %d tiles · %d×", a.columns, a.bounds().Dy()/8, l.pixelSize)
	} else if !e.showRoom {
		// Keep the zoom and tile ID legible when the sheet controls take up the header.
		full := title + "    " + e.activeSet().Name
		if text.Advance(full, &text.GoTextFace{Source: e.face, Size: ui.DropdownFontSize}) <= float64(panel.Header.Dx()) {
			title = full
		} else {
			ui.Hint(s, panel.Header, full)
		}
	}
	status := e.tool

	if !a.selection.Empty() {
		status += fmt.Sprintf("   %d × %d px", a.selection.Dx(), a.selection.Dy())
		if e.sheet != nil && e.sheet.mask != nil {
			status += fmt.Sprintf(" · %d cells selected", len(e.sheet.mask))
		} else if e.sheet != nil && a.selection.Min.Mod(image.Rect(0, 0, 8, 8)) == (image.Point{}) && a.selection.Max.Mod(image.Rect(0, 0, 8, 8)) == (image.Point{}) {
			status += fmt.Sprintf(" · %d × %d cells", a.selection.Dx()/8, a.selection.Dy()/8)
		}
	}
	cell, hover := l.cell(e.cursor)
	hover = hover && (a.occupied(cell) || e.canGrow()) && !e.pixelScroll.Dragging()
	if hover && !a.occupied(cell) {
		status += fmt.Sprintf("     Grow sheet · Tile %d,%d", cell.X>>3, cell.Y>>3)
	} else if hover {
		status += fmt.Sprintf("     Pixel %d,%d    Tile %d,%d    Index %X", cell.X, cell.Y, cell.X/8, cell.Y/8, *a.pixel(e.paintTiles(), cell))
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
	if hasSheet {
		e.button(s, l.viewButton(-1), sheetLabel("open"), e.sheet != nil && !e.showRoom)
		if ui.Hovered(s, l.viewButton(-1)) {
			hint := sheetHint("open")
			if len(sheet.Groups) > 0 {
				var names []string
				for _, g := range sheet.Groups[:min(6, len(sheet.Groups))] {
					names = append(names, g.Name)
				}
				hint += " · " + strings.Join(names, ", ")
				if more := len(sheet.Groups) - len(names); more > 0 {
					hint += fmt.Sprintf(" and %d more", more)
				}
			}
			ui.Hint(s, l.viewButton(-1), hint)
		}
	}
	if len(e.previewLayout) > 0 || hasSheet {
		for i, c := range viewsOps {
			if i == 0 && hasSheet {
				e.button(s, l.viewButton(i), sheetLabel("patterns"), e.sheet == nil && !e.showRoom)
				ui.Hint(s, l.viewButton(i), sheetHint("patterns"))
				continue
			}
			if i == 1 && len(e.previewLayout) == 0 {
				continue
			}
			e.button(s, l.viewButton(i), c.label, e.showRoom == (c.id == "room"))
			ui.Hint(s, l.viewButton(i), c.hint)
		}
		if e.showRoom {
			drawRoom(s, l.panel, e.previewLayout, project, e.previewOffset, e.roomPreviewZoom(l.panel.Viewport))
			return
		}
	}
	theme.DrawCanvasScrollbars(s, l.content)
	z := l.pixelSize
	origin := l.content.Bounds.Min.Add(l.inset.Mul(z))
	end := origin.Add(a.bounds().Size().Mul(z))
	if e.sheet != nil {
		tilepreview.Grid(v, l.content.Bounds.Min, z*8, l.content.Bounds.Dx()/(8*z), l.content.Bounds.Dy()/(8*z), false, theme.Border)
	}
	for i, slot := range a.slots {
		p := origin.Add(image.Pt(i%a.columns, i/a.columns).Mul(z * 8))
		if box(p.X, p.Y, z*8, z*8).Overlaps(l.panel.Viewport) {
			pal := project.Palette
			if e.sheet != nil {
				pal = e.bank(e.sheet.layout.Cells[i].Palette == 1)
			}
			tilepreview.Draw(v, p, z, e.paintTiles()[slot], pal, false)
		}
	}
	if d := e.sheet; d != nil && d.layout.Padding > 0 {
		pos := end.Sub(image.Pt(d.layout.Padding*8*z, 8*z))
		rect(v, image.Rectangle{Min: pos, Max: end}, theme.Panel)
	}
	for pt, ink := range e.stroke.outside {
		pos := origin.Add(pt.Mul(z))
		rect(v, box(pos.X, pos.Y, z, z), tilepreview.Color(e.palette()[ink]))
	}
	if !e.gridHidden && z >= 5 {
		tilepreview.Grid(v, origin, z, a.bounds().Dx(), a.bounds().Dy(), false, theme.Border)
	}
	if !e.edgesHidden {
		tilepreview.Grid(v, origin, z*8, a.columns, a.bounds().Dy()/8, true, theme.Focus)
	}
	if d := e.sheet; d != nil && a.selection.Empty() {
		for i, c := range d.layout.Cells {
			if c.TileID != d.layout.Cells[d.active].TileID {
				continue
			}
			pos := origin.Add(image.Pt(i%a.columns, i/a.columns).Mul(8 * z))
			border(v, box(pos.X, pos.Y, z*8, z*8), 2, theme.Caution)
		}
	}
	if r := a.selection; !r.Empty() {
		if e.sheet != nil && r.Min.Div(8).Mul(8) == r.Min && r.Max.Div(8).Mul(8) == r.Max {
			selected := func(p image.Point) bool { q := p.Mul(8); return q.In(r) && a.occupied(q) && e.selectedPixel(q) }
			for y := r.Min.Y / 8; y < r.Max.Y/8; y++ {
				for x := r.Min.X / 8; x < r.Max.X/8; x++ {
					ui.DrawSelectedCell(v, origin, z*8, image.Pt(x, y), selected)
				}
			}
		} else {
			border(v, image.Rectangle{Min: r.Min.Mul(z), Max: r.Max.Mul(z)}.Add(origin), 2, theme.Caution)
		}
	}
	if hover {
		theme.DrawCanvasHover(v, origin.Add(cell.Mul(z)), z)
	}
}
