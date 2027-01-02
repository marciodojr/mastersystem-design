package tiles

import (
	"fmt"
	"image"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

type sheetGuides struct {
	gridHidden, edgesHidden bool
}

func (g sheetGuides) draw(view *ebiten.Image, l editorLayout, origin, pixels image.Point) {
	if !g.gridHidden && l.pixelGridAvailable() {
		tilepreview.Grid(view, origin, l.pixelSize, pixels.X, pixels.Y, false, theme.Border)
	}
	if !g.edgesHidden && l.tileBoundariesAvailable() {
		tilepreview.Grid(view, origin, l.pixelSize*8, pixels.X/8, pixels.Y/8, true, theme.Focus)
	}
}

func (l editorLayout) cell(c image.Point) (image.Point, bool) {
	if l.pixelSize < 1 {
		return image.Point{}, false
	}
	return c.Sub(l.content.Bounds.Min).Div(l.pixelSize).Sub(l.inset), c.In(l.content.Bounds) && c.In(l.panel.Viewport)
}

// Keep the original ratio across zoom steps. Rescaling the rounded position
// from the previous frame moves the artwork on each round trip.
type zoomAnchor struct {
	cursor, position image.Point
	scale            int
}

func (z *zoomAnchor) positionAt(cursor, position image.Point, from, to int) image.Point {
	// Moving the pointer, panning or hitting a scroll limit can change the anchor.
	if z.scale == 0 || z.cursor != cursor || z.position.Mul(from).Div(z.scale) != position {
		*z = zoomAnchor{cursor: cursor, position: position, scale: from}
	}
	return z.position.Mul(to).Div(z.scale)
}

const maxCanvasZoom = 160

func (e *editor) zoomAt(l editorLayout, anchor image.Point, delta int) {
	e.endGroupZoom()
	if delta == 0 {
		e.zoomAnchor = zoomAnchor{}
		e.zoomStep = 0
		e.pixelOffset = image.Point{}
		e.panned = false
		e.zoomShift = image.Point{}
		return
	}
	e.zoomStep = min(maxCanvasZoom, max(1, l.pixelSize+delta*max(1, l.pixelSize/8)))
	pos := e.zoomAnchor.positionAt(anchor, anchor.Sub(l.content.Bounds.Min), l.pixelSize, e.zoomStep)
	size := e.region().bounds().Size().Add(l.inset.Mul(2)).Mul(e.zoomStep)
	desired := anchor.Sub(pos)
	e.positionCanvas(l, size, desired)
}

func (e *editor) positionCanvas(l editorLayout, size, desired image.Point) {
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
	e.pixelOffset = l.content.Offset
	if e.pixelScroll.Update(l.content.Bars, &e.pixelOffset, c, clicked, e.Events.Left.Down) {
		e.endGroupZoom()
		e.panned = true
		return
	}
	if delta, captured := e.canvasPan.Update(e.Events, l.panel.Viewport, c); captured {
		e.endGroupZoom()
		e.panned = true
		e.pixelOffset = l.panel.Content(l.content.Bounds.Size(), e.pixelOffset.Sub(delta)).Offset
		return
	}
	if c.In(l.inspector) {
		e.inspect(nil, l, clicked, right)
		return
	}
	if clicked && e.sheet != nil {
		for i, r := range l.previewButtons() {
			if c.In(r) {
				e.sheet.sprite = i == 1
				return
			}
		}
	}
	if x, y, zoom := e.Events.CanvasWheelAt(c, l.panel.Viewport); zoom != 0 {
		e.zoomAt(l, c, wheelStep(zoom))
	} else if x != 0 || y != 0 {
		e.pixelOffset = ui.ScrollCanvas(l.content.Offset, l.content.Limit, x, y)
		if e.pixelOffset != l.content.Offset {
			e.endGroupZoom()
			e.panned = true
		}
	}
	if cell, ok := l.cell(c); ok && (clicked || right) && (e.region().occupied(cell) || e.canGrow()) {
		if right && (e.selecting() || !e.art.selection.Empty()) && e.region().occupied(cell) {
			if !cell.In(e.art.selection) {
				step := 1
				if e.tool == "select_tiles" {
					step = 8
				}
				pos := cell.Div(step).Mul(step)
				e.art.selectionSource = selectionSource{}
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

type slotMarkerMode uint8

const (
	slotMarkerHidden slotMarkerMode = iota
	slotMarkerCompact
	slotMarkerNumbered
)

func (e *editor) slotMarkers(zoom int) slotMarkerMode {
	if e.sheet == nil || !e.colors.overlay || e.spritePreview() || e.sheet.palettePreview != nil {
		return slotMarkerHidden
	}
	if zoom < 3 {
		return slotMarkerCompact
	}
	return slotMarkerNumbered
}

// Keep dimensions and zoom visible when the sheet name does not fit.
func (e *editor) sheetHeader(header image.Rectangle, name string, columns, rows int, zoom float64, extra string) (string, string) {
	details := fmt.Sprintf("%d × %d tiles · %.3g×", columns, rows, zoom)
	full := name + " · " + details + extra
	face := &text.GoTextFace{Source: e.face, Size: ui.DropdownFontSize}
	if text.Advance(full, face) <= float64(header.Dx()) {
		return full, full
	}
	return ui.ShortLabel(face, details+extra, header.Dx()), full
}

func (e *editor) drawTileCanvas(s *ebiten.Image, l editorLayout) {
	a := e.region()
	panel := l.panel
	preview := e.sheet != nil
	buttons := l.previewButtons()
	if preview {
		panel.Header.Max.X = buttons[0].Min.X - ui.ButtonMargin
	}
	project := e.project
	project.Palette = e.palette()
	title, full := e.sheetHeader(panel.Header, e.activeSet().Name, a.columns, a.bounds().Dy()/8, float64(l.pixelSize), "")
	if ui.Hovered(s, panel.Header) {
		ui.Hint(s, panel.Header, e.sheetTitleHint(full))
	}
	status := e.tool
	if e.tool == "wand" {
		status += " · pixels"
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
	var chip image.Rectangle
	var inkColor byte
	cell, hover := l.cell(e.cursor)
	hover = hover && (a.occupied(cell) || e.canGrow()) && !e.pixelScroll.Dragging()
	comparing := e.sheet != nil && e.sheet.palettePreview != nil
	if comparing {
		status = interaction.ConfirmationHelp("Palette preview · {confirm} to apply · {cancel} to cancel")
		hover = false
	} else if e.pixelScroll.Dragging() {
		status = l.scrollStatus(a.bounds().Size(), e.pixelScroll.DraggingHorizontal())
	} else if e.canvasPan.Active() {
		status = tileLabels["panning"]
		if hover {
			status += fmt.Sprintf(" · Tile (%d,%d)", cell.X>>3, cell.Y>>3)
		}
		hover = false
	} else if hover && !a.occupied(cell) {
		status += fmt.Sprintf("     Grow sheet · Tile %d,%d", cell.X>>3, cell.Y>>3)
	} else if hover {
		if e.sheet != nil && e.usesInkBrush() && !e.spritePreview() && !e.gesture.Active() && cell.In(a.area()) && e.selectedPixel(cell) {
			i := cell.Y/8*a.columns + cell.X/8
			result, color, ok := e.brushFeedback(cell)
			if ok {
				inkColor = color
				chip = box(panel.Status.Min.X, panel.Status.Min.Y+(panel.Status.Dy()-16)/2, 16, 16)
				panel.Status.Min.X += 22
			}
			index := *a.pixel(e.paintTiles(), cell)
			palette := e.slotLabel(int(e.sheet.layout.Cells[i].Palette))
			if e.tool == "pencil" {
				status = e.pencilStatus(cell, index, result, palette, panel.Status.Dx())
			} else {
				status = fmt.Sprintf("Tile (%d,%d) · Index %X · %s · %s", cell.X/8, cell.Y/8, index, result, palette)
			}
		} else if e.sheet != nil && a.selection.Empty() {
			slot := int(e.sheet.layout.Cells[cell.Y/8*a.columns+cell.X/8].Palette)
			if e.spritePreview() {
				slot = 1
			}
			status = fmt.Sprintf("Tile (%d, %d) · %s · Index %X · Pixel %d,%d", cell.X/8, cell.Y/8, e.slotLabel(slot), *a.pixel(e.paintTiles(), cell), cell.X, cell.Y)
		}
	}
	v := theme.DrawCanvas(s, e.face, panel, title, status)
	if !chip.Empty() {
		tilepreview.DrawInk(s, chip, inkColor, false)
		border(s, chip, 1, theme.Text)
	}
	e.canvasPan.Cursor(s, panel.Viewport)
	if e.gesture.Active() {
		ui.CaptureCursor(ebiten.CursorShapePointer)
	}
	if preview {
		for i, id := range []string{"background", "sprite"} {
			e.button(s, buttons[i], sheetLabel(id), e.sheet.sprite == (i == 1))
			ui.Hint(s, buttons[i], sheetHint(id))
			ui.PlaceHintAbove(s, buttons[i], buttons[i])
		}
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
	markers := e.slotMarkers(z)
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
			if markers != slotMarkerHidden {
				bank := e.sheet.layout.Cells[i].Palette
				tint := theme.Focus
				if bank == 1 {
					tint = theme.Caution
				}
				rect(v, box(p.X+1, p.Y+1, 5, 5), theme.Canvas)
				rect(v, box(p.X+2, p.Y+2, 3, 3), tint)
				if markers == slotMarkerNumbered {
					rect(v, box(p.X+1, p.Y+1, 15, 18), theme.Canvas)
					e.caption(v, box(p.X+2, p.Y+1, 14, 18), fmt.Sprint(bank))
					rect(v, box(p.X+1, p.Y+17, 15, 2), tint)
				}
			}
		}
	}
	if d := e.sheet; d != nil && d.layout.Padding > 0 {
		pos := end.Sub(image.Pt(d.layout.Padding*8*z, 8*z))
		rect(v, image.Rectangle{Min: pos, Max: end}, theme.Panel)
	}
	for pt, ink := range e.stroke.outside {
		pos := origin.Add(pt.Mul(z))
		rect(v, box(pos.X, pos.Y, z, z), tilepreview.Color(e.bank(e.stroke.bank == 1)[ink]))
	}
	e.sheetGuides.draw(v, l, origin, a.bounds().Size())
	if r := a.selection; !r.Empty() {
		drawCell := ui.DrawSelectedCell
		if comparing {
			drawCell = ui.DrawSelectedCellOutline
		}
		step := max(1, a.step)
		selected := func(p image.Point) bool { q := p.Mul(step); return q.In(r) && a.occupied(q) && e.selectedPixel(q) }
		visible := v.Bounds().Sub(origin)
		visible.Min = visible.Min.Div(z)
		visible.Max = visible.Max.Div(z).Add(image.Pt(1, 1))
		region := r.Intersect(visible)
		for y := region.Min.Y / step; y < (region.Max.Y+step-1)/step; y++ {
			for x := region.Min.X / step; x < (region.Max.X+step-1)/step; x++ {
				drawCell(v, origin, z*step, image.Pt(x, y), selected)
			}
		}
	}
	if hover {
		if e.sheet != nil && l.tileBoundariesAvailable() && a.occupied(cell) {
			border(v, box(origin.X+cell.X/8*8*z, origin.Y+cell.Y/8*8*z, 8*z, 8*z), 1, theme.Caution)
		}
		tip := e.tipBounds(cell)
		theme.DrawCanvasHover(v, origin.Add(tip.Min.Mul(z)), tip.Dx()*z)
	}
}

func (e *editor) pencilStatus(cell image.Point, index byte, ink, palette string, width int) string {
	face := &text.GoTextFace{Source: e.face, Size: ui.DropdownFontSize}
	label := fmt.Sprintf(tileLabels["pencil_status"], cell.X/8, cell.Y/8, cell.X, cell.Y, index, ink, palette)
	if text.Advance(label, face) <= float64(width) {
		return label
	}
	compact := fmt.Sprintf(tileLabels["pencil_status_compact"], cell.X/8, cell.Y/8, cell.X, cell.Y, index, ink, palette)
	return ui.ShortLabel(face, compact, width)
}

func (l editorLayout) scrollStatus(pixels image.Point, horizontal bool) string {
	visible := l.panel.Viewport.Intersect(l.content.Bounds)
	first, _ := l.cell(visible.Min)
	// Max is exclusive. Include a partially visible tile but not the next one.
	last, _ := l.cell(visible.Max.Sub(image.Pt(1, 1)))
	start, end, extent := first.Y, last.Y, pixels.Y
	unit := "row"
	if horizontal {
		start, end, extent = first.X, last.X, pixels.X
		unit = "column"
	}
	lo, hi := max(0, start>>3), min(extent/8-1, end>>3)
	if visible.Empty() || lo > hi {
		return tileLabels["no_"+unit+"s"]
	}
	if lo == hi {
		return strings.ReplaceAll(tileLabels["visible_"+unit], "{index}", strconv.Itoa(lo))
	}
	return strings.NewReplacer("{first}", strconv.Itoa(lo), "{last}", strconv.Itoa(hi)).Replace(tileLabels["visible_"+unit+"s"])
}

func (e *editor) sheetTitleHint(title string) string {
	if e.sheet == nil {
		return title
	}
	// Blank cells are saved. Trailing padding has no cell in the sheet.
	count := len(e.sheet.layout.Cells)
	hint := tileLabels["save_one_tile"]
	if padding := e.sheet.layout.Padding; padding > 0 {
		if count != 1 {
			hint = fmt.Sprintf(tileLabels["saved_tiles_with_blanks"], count)
		}
		suffix := tileLabels["padding_one"]
		if padding != 1 {
			suffix = fmt.Sprintf(tileLabels["padding_many"], padding)
		}
		hint += " · " + suffix
	} else if count != 1 {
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

// Describe the primary ink at the pointer, but reject the entire tip if an
// adjacent selected cell cannot represent it. No stroke or history is created.
func (e *editor) brushFeedback(pt image.Point) (string, byte, bool) {
	i := pt.Y/8*e.art.columns + pt.X/8
	pair := e.artworkPair(e.activeSet())
	current := e.sheet.layout.Cells[i].Palette
	ink := e.selectedColor
	slot, index, ok := pair.BrushInk(e.sheet.pixels[i], current, byte(e.inkSlot()), ink)
	if !ok {
		return fmt.Sprintf("Ink %X unavailable", ink), 0, false
	}
	tip := e.tipBounds(pt).Intersect(e.art.area())
	for y := tip.Min.Y; y < tip.Max.Y; y++ {
		for x := tip.Min.X; x < tip.Max.X; x++ {
			j := y/8*e.art.columns + x/8
			q := image.Pt(x, y)
			if j == i || !e.art.occupied(q) || !e.selectedPixel(q) {
				continue
			}
			if _, _, canPaint := pair.BrushInk(e.sheet.pixels[j], e.sheet.layout.Cells[j].Palette, byte(e.inkSlot()), ink); !canPaint {
				return fmt.Sprintf("Ink %X unavailable at (%d,%d)", ink, x/8, y/8), 0, false
			}
		}
	}
	label := fmt.Sprintf("Ink %X matches", ink)
	if slot != current {
		label = fmt.Sprintf("Ink %X uses slot %d", ink, slot)
	} else if index != ink {
		label = fmt.Sprintf("Ink %X → %X", ink, index)
	}
	return label, pair[slot][index], true
}
