package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Keep the pressed axis and its range stable even when an arrow key
// previously extended the track beyond the default 64 steps.
type resizeDrag struct {
	rows  bool
	steps int
}

func (e *editor) endArrangement() {
	e.resizeDrag = resizeDrag{}
	e.arrangement = nil
	e.resizeRejected = false
	e.resizeAtLimit = false
	if e.arrangementImage != nil {
		e.arrangementImage.Dispose()
		e.arrangementImage = nil
	}
}

func (e *editor) arrangeControls() (ui.Dialog, ui.StepSlider) {
	d := ui.LayoutDialog(e.size, 560, 302)
	r := d.Body
	original, _ := e.project.SheetFor(e.arrangement.Set)
	steps := max(64, original.Columns, e.arrangement.Columns)
	if !e.resizeDrag.rows {
		steps = max(steps, e.resizeDrag.steps)
	}
	return d, ui.StepSlider{Bounds: box(r.Min.X+178, r.Min.Y+3, r.Dx()-193, 24), Steps: steps}
}

func (e *editor) arrangementSlot() byte {
	if e.colors.bank {
		return 1
	}
	return 0
}

func (e *editor) arrangeInput() {
	if !e.Events.Left.Down || e.Events.Left.Clicked {
		e.resizeDrag = resizeDrag{}
	}
	d, slider := e.arrangeControls()
	s := e.arrangement
	switch d.Action(e.Events, e.cursor, e.Events.Left.Clicked) {
	case ui.DialogCancel:
		original, ok := e.project.SheetFor(s.Set)
		if e.resizeRejected || (ok && !sameSheetSize(original, *s)) {
			e.report(tileLabels["resize_cancelled"], false)
		}
		e.endArrangement()
	case ui.DialogConfirm:
		if original, ok := e.project.SheetFor(s.Set); ok && sameSheetSize(original, *s) {
			if e.resizeRejected {
				e.report(tileLabels["resize_unchanged"], false)
			}
			e.endArrangement()
			return
		}
		next := e.project.Clone()
		_, err := next.SizeSheet(s.Set, "", s.Columns, s.Rows, e.arrangementSlot())
		if err != nil {
			e.resizeRejected = tile.ValidateGroups(s.Groups, s.Columns, s.Rows, 0) != nil
			e.report(err.Error(), true)
			return
		}
		e.endArrangement()
		e.commitSheetWithStatus(next, fmt.Sprintf("Resized tile set to %d × %d tiles.", s.Columns, s.Rows))
	default:
		rows := e.rowSlider(slider)
		x, y := s.Columns, s.Rows
		if e.Events.Left.Clicked {
			switch {
			case e.cursor.In(slider.Bounds):
				e.resizeDrag = resizeDrag{steps: slider.Steps}
			case e.cursor.In(rows.Bounds):
				e.resizeDrag = resizeDrag{rows: true, steps: rows.Steps}
			}
		}
		if e.resizeDrag.steps > 0 {
			if e.resizeDrag.rows {
				y = 1 + rows.StepAt(e.cursor.X)
			} else {
				x = 1 + slider.StepAt(e.cursor.X)
			}
		}
		if e.Events.Pressed("tile.navigate.left") {
			x--
		}
		if e.Events.Pressed("tile.navigate.right") {
			x++
		}
		if e.Events.Pressed("tile.navigate.up") {
			y--
		}
		if e.Events.Pressed("tile.navigate.down") {
			y++
		}
		if x < 1 || y < 1 {
			return
		}
		if !tile.ValidSheetSize(x, y) {
			e.resizeAtLimit = true
			return
		}
		if x != s.Columns || y != s.Rows {
			e.resizeAtLimit = false
			s.Columns, s.Rows = x, y
			if e.resizeRejected {
				if err := tile.ValidateGroups(s.Groups, x, y, 0); err != nil {
					if e.status != err.Error() {
						e.report(err.Error(), true)
					}
				} else if e.failed {
					e.report(tileLabels["resize_fits"], false)
				}
			}
			if e.arrangementImage != nil {
				e.arrangementImage.Dispose()
				e.arrangementImage = nil
			}
		}
	}
}

func (e *editor) rowSlider(slider ui.StepSlider) ui.StepSlider {
	slider.Bounds = slider.Bounds.Add(image.Pt(0, 32))
	original, _ := e.project.SheetFor(e.arrangement.Set)
	slider.Steps = max(64, original.Rows, e.arrangement.Rows)
	if e.resizeDrag.rows {
		slider.Steps = max(slider.Steps, e.resizeDrag.steps)
	}
	return slider
}

func sameSheetSize(original, draft tile.Sheet) bool {
	return original.Columns == draft.Columns && original.Rows == draft.Rows
}

func resizeDimension(n int, label string) string {
	if n == 1 {
		return tileLabels[label+"_one"]
	}
	return fmt.Sprintf(tileLabels[label], n)
}

func (e *editor) drawArrangement(screen *ebiten.Image) {
	d, slider := e.arrangeControls()
	s := e.arrangement
	theme.DrawDialog(screen, e.face, d, setsOps[setsOps.index("resize_sheet")].label, sheetLabel("applySize"))
	e.caption(screen, box(d.Body.Min.X, d.Body.Min.Y, 170, 28), resizeDimension(s.Columns, "resize_columns"))
	e.caption(screen, box(d.Body.Min.X, d.Body.Min.Y+32, 170, 28), resizeDimension(s.Rows, "resize_rows"))
	rows := e.rowSlider(slider)
	if e.resizeDrag.steps > 0 {
		ui.CaptureCursor(ebiten.CursorShapeEWResize)
	}
	theme.DrawStepSlider(screen, rows, s.Rows-1)
	theme.DrawStepSlider(screen, slider, s.Columns-1)
	if ui.Hovered(screen, slider.Bounds) {
		ui.Hint(screen, slider.Bounds, fmt.Sprintf(tileLabels["resize_columns_hint"], interaction.Shortcut("tile.navigate.left").Primary(), interaction.Shortcut("tile.navigate.right").Primary()))
		ui.PlaceHintAbove(screen, slider.Bounds, d.Bounds)
	}
	if ui.Hovered(screen, rows.Bounds) {
		ui.Hint(screen, rows.Bounds, fmt.Sprintf(tileLabels["resize_rows_hint"], interaction.Shortcut("tile.navigate.up").Primary(), interaction.Shortcut("tile.navigate.down").Primary()))
		ui.PlaceHintAbove(screen, rows.Bounds, d.Bounds)
	}
	b := d.Body
	b.Min.Y += 68
	original, _ := e.project.SheetFor(s.Set)
	if ui.Hovered(screen, d.Confirm) {
		hint := tileLabels["resize_close_hint"]
		if !sameSheetSize(original, *s) {
			hint = fmt.Sprintf(tileLabels["resize_apply_hint"], s.Columns, s.Rows, interaction.Shortcut("confirm").Primary())
		}
		ui.Hint(screen, d.Confirm, hint)
	}
	if e.resizeAtLimit {
		ui.DrawButtonLabel(screen, e.face, fmt.Sprintf(tileLabels["resize_limit"], tile.MaxSheetCells), b.Min, theme.Warning)
		b.Min.Y += 22
	}
	if removed := removedCells(original, image.Rect(0, 0, s.Columns, s.Rows)); removed > 0 {
		ui.DrawButtonLabel(screen, e.face, fmt.Sprintf(tileLabels["resize_removal"], tileCountLabel(removed)), b.Min, theme.Warning)
		b.Min.Y += 22
	}
	rect(screen, b, theme.Canvas)
	size := image.Pt(s.Columns, s.Rows).Mul(8)
	if e.arrangementImage == nil {
		img := image.NewRGBA(image.Rectangle{Max: size})
		colors := tilepreview.Colors(e.artworkPair(e.activeSet()))
		pixels, _ := e.project.SheetPixels(s.Set)
		for i := range s.Columns * s.Rows {
			x, y := i%s.Columns, i/s.Columns
			slot := e.arrangementSlot()
			var pattern tile.Tile
			if j := y*original.Columns + x; x < original.Columns && j < len(pixels) {
				pattern = pixels[j]
				slot = original.Cells[j].Palette
			}
			tilepreview.Raster(img, image.Pt(x, y).Mul(8), pattern, colors[slot], false)
		}
		e.arrangementImage = ebiten.NewImageFromImage(img)
	}
	drawFittedSheet(screen, b, e.arrangementImage)
}

func drawFittedSheet(screen *ebiten.Image, b image.Rectangle, sheet *ebiten.Image) {
	size := sheet.Bounds().Size()
	scale := min(float64(b.Dx())/float64(size.X), float64(b.Dy())/float64(size.Y))
	if scale >= 1 {
		scale = float64(int(scale))
	}
	op := ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(b.Min.X)+(float64(b.Dx())-float64(size.X)*scale)/2, float64(b.Min.Y)+(float64(b.Dy())-float64(size.Y)*scale)/2)
	screen.DrawImage(sheet, &op)
}
