package tiles

import (
	"fmt"
	"image"
	"strconv"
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
		e.panned = false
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
			e.panned = true
			return
		}
		if delta, captured := e.canvasPan.Update(e.Events, l.panel.Viewport, c); captured {
			e.panned = true
			e.pixelOffset = l.panel.Content(l.content.Bounds.Size(), e.pixelOffset.Sub(delta)).Offset
			return
		}
	}
	if c.In(l.inspector) {
		e.inspect(nil, l, clicked, right)
		return
	}
	if clicked && e.sheet != nil && !e.showRoom {
		for i, r := range l.previewButtons(len(e.previewLayout) > 0) {
			if c.In(r) {
				e.sheet.sprite = i == 1
				return
			}
		}
	}
	if clicked && len(e.previewLayout) > 0 {
		if c.In(l.viewButton(0)) {
			e.showRoom = false
			return
		}
		if c.In(l.viewButton(1)) {
			e.showRoom = true
			return
		}
	}
	if e.showRoom {
		if !updateRoomScroll(e.Events, l.panel, e.previewLayout, &e.roomZoom, &e.previewOffset, &e.roomScroll, c, clicked, e.Events.MouseHeld()) && clicked {
			e.clickRoomPreview(c)
		}
		return
	}
	if x, y, zoom := e.Events.CanvasWheelAt(c, l.panel.Viewport); zoom != 0 {
		e.zoomAt(l, c, wheelStep(zoom))
	} else if x != 0 || y != 0 {
		e.pixelOffset = ui.ScrollCanvas(l.content.Offset, l.content.Limit, x, y)
		if e.pixelOffset != l.content.Offset {
			e.panned = true
		}
	}
	if cell, ok := l.cell(c); ok && (clicked || right) && (e.region().occupied(cell) || e.canGrow()) {
		if right && (e.selecting() || !e.art.selection.Empty()) && e.region().occupied(cell) {
			if !cell.In(e.art.selection) {
				step := 1
				if e.tool == "select_tiles" || e.selecting() && e.tileSelection {
					step = 8
				}
				pos := cell.Div(step).Mul(step)
				e.art.selection = box(pos.X, pos.Y, step, step)
				e.art.mask = nil
				e.art.step = step
			}
			e.browser.popup = box(min(c.X, e.size.X-170), min(c.Y, e.size.Y-100), 166, 32)
			e.browser.menu = "clipboard"
			return
		}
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
	if len(e.previewLayout) > 0 {
		panel.Header.Max.X = l.viewButton(0).Min.X - 4
	}
	preview := e.sheet != nil && !e.showRoom
	buttons := l.previewButtons(len(e.previewLayout) > 0)
	if preview {
		panel.Header.Max.X = buttons[0].Min.X - ui.ButtonMargin
	}
	project := e.project
	project.Palette = e.palette()
	title := fmt.Sprintf("%d × %d tiles · %d×", a.columns, a.bounds().Dy()/8, l.pixelSize)
	full := e.activeSet().Name + " · " + title
	if text.Advance(full, &text.GoTextFace{Source: e.face, Size: ui.DropdownFontSize}) <= float64(panel.Header.Dx()) {
		title = full
	} else if preview {
		title = ui.ShortLabel(&text.GoTextFace{Source: e.face, Size: ui.DropdownFontSize}, title, panel.Header.Dx())
	}
	if ui.Hovered(s, panel.Header) {
		ui.Hint(s, panel.Header, e.sheetTitleHint(full))
	}
	status := e.tool
	if e.tool == "line" || e.tool == "wand" {
		unit := "pixels"
		if e.tileSelection {
			unit = "tiles"
		}
		status += " · " + unit
	}
	if e.tool == "select_tiles" {
		status = "Select tiles"
	} else if e.tool == "select" {
		status = "Select pixels"
	}

	if !a.selection.Empty() {
		tool := status
		if e.art.mask != nil {
			unit := "px"
			if a.step == 8 {
				unit = "tiles"
			}
			status += fmt.Sprintf(" · %d %s", len(e.art.mask), unit)
		} else if a.step == 8 {
			status += fmt.Sprintf(" · %d × %d tiles", a.selection.Dx()/8, a.selection.Dy()/8)
		} else {
			status += fmt.Sprintf(" · %d × %d px", a.selection.Dx(), a.selection.Dy())
		}
		status += " · Enter fills · Delete erases · Esc deselects"
		if text.Advance(status, &text.GoTextFace{Source: e.face, Size: ui.DropdownFontSize}) > float64(panel.Status.Dx()) {
			status = strings.TrimPrefix(status, tool+" · ")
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
	if preview {
		for i, id := range []string{"background", "sprite"} {
			e.button(s, buttons[i], sheetLabel(id), e.sheet.sprite == (i == 1))
			ui.Hint(s, buttons[i], sheetHint(id))
		}
	}
	if len(e.previewLayout) > 0 {
		for i, id := range []string{"open", "room"} {
			r := l.viewButton(i)
			e.button(s, r, sheetLabel(id), e.showRoom == (i == 1))
			ui.Hint(s, r, sheetHint(id))
		}
	}
	if e.showRoom {
		drawRoom(s, l.panel, e.previewLayout, project, e.previewOffset, e.roomPreviewZoom(l.panel.Viewport))
		return
	}
	theme.DrawCanvasScrollbars(s, l.content)
	z := l.pixelSize
	origin := l.content.Bounds.Min.Add(l.inset.Mul(z))
	end := origin.Add(a.bounds().Size().Mul(z))
	if e.sheet != nil {
		rect(v, l.content.Bounds, theme.Control)
		tilepreview.Grid(v, l.content.Bounds.Min, z*8, l.content.Bounds.Dx()/(8*z), l.content.Bounds.Dy()/(8*z), false, theme.Border)
	}
	sprite := e.spritePreview()
	if sprite {
		tilepreview.Checkerboard(v, image.Rectangle{Min: origin, Max: end}, max(4, min(8, z*2)))
	}
	for i, slot := range a.slots {
		p := origin.Add(image.Pt(i%a.columns, i/a.columns).Mul(z * 8))
		if box(p.X, p.Y, z*8, z*8).Overlaps(l.panel.Viewport) {
			pal := project.Palette
			if e.sheet != nil {
				pal = e.sheetPalette(i)
			}
			tilepreview.Draw(v, p, z, e.paintTiles()[slot], pal, sprite)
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
	if !e.gridHidden && l.pixelGridAvailable() {
		tilepreview.Grid(v, origin, z, a.bounds().Dx(), a.bounds().Dy(), false, theme.Border)
	}
	if !e.edgesHidden {
		tilepreview.Grid(v, origin, z*8, a.columns, a.bounds().Dy()/8, true, theme.Focus)
	}
	if r := a.selection; !r.Empty() {
		step := max(1, a.step)
		selected := func(p image.Point) bool { q := p.Mul(step); return q.In(r) && a.occupied(q) && e.selectedPixel(q) }
		visible := v.Bounds().Sub(origin)
		visible.Min = visible.Min.Div(z)
		visible.Max = visible.Max.Div(z).Add(image.Pt(1, 1))
		region := r.Intersect(visible)
		for y := region.Min.Y / step; y < (region.Max.Y+step-1)/step; y++ {
			for x := region.Min.X / step; x < (region.Max.X+step-1)/step; x++ {
				ui.DrawSelectedCell(v, origin, z*step, image.Pt(x, y), selected)
			}
		}
	}
	if hover {
		tip := e.tipBounds(cell)
		theme.DrawCanvasHover(v, origin.Add(tip.Min.Mul(z)), tip.Dx()*z)
	}
}

func (e *editor) sheetTitleHint(title string) string {
	if e.sheet == nil {
		return title
	}
	// Blank cells are saved. Trailing padding has no cell in the sheet.
	count := len(e.sheet.layout.Cells)
	hint := tileLabels["save_one_tile"]
	if count != 1 {
		hint = strings.ReplaceAll(tileLabels["save_all_tiles"], "{count}", strconv.Itoa(count))
	}
	title = hint + " · " + title
	if len(e.sheet.layout.Groups) == 0 {
		return title
	}
	groups := e.sheet.layout.Groups
	var names []string
	for _, group := range groups[:min(6, len(groups))] {
		names = append(names, group.Name)
	}
	title += " · " + strings.Join(names, ", ")
	if more := len(groups) - len(names); more > 0 {
		title += fmt.Sprintf(" and %d more", more)
	}
	return title
}
