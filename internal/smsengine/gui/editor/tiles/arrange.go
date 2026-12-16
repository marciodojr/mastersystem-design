package tiles

import (
	"fmt"
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func (e *editor) endArrangement() {
	e.sheetName = ""
	e.arrangement = nil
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
	return d, ui.StepSlider{Bounds: box(r.Min.X+178, r.Min.Y+3, r.Dx()-193, 24), Steps: steps}
}

// A new sheet has no active tile to inherit from.
func (e *editor) arrangementSlot() byte {
	if e.arrangement.Set != 0 && e.colors.bank {
		return 1
	}
	return 0
}

func (e *editor) arrangeInput() {
	d, slider := e.arrangeControls()
	s := e.arrangement
	switch d.Action(e.Events, e.cursor, e.Events.Left.Clicked) {
	case ui.DialogCancel:
		e.endArrangement()
	case ui.DialogConfirm:
		next := e.project.Clone()
		id, err := next.SizeSheet(s.Set, e.sheetName, s.Columns, s.Rows, e.arrangementSlot())
		if err != nil {
			e.report(err.Error(), true)
			return
		}
		s.Set = id
		if err := next.Validate(); err != nil {
			e.report(err.Error(), true)
			return
		}
		e.endArrangement()
		e.project = next
		e.openSheet(s.Set)
		e.markDirty()
	default:
		rows := e.rowSlider(slider)
		x, y := s.Columns, s.Rows
		if e.Events.Left.Down {
			if e.cursor.In(slider.Bounds) {
				x = 1 + slider.StepAt(e.cursor.X)
			}
			if e.cursor.In(rows.Bounds) {
				y = 1 + rows.StepAt(e.cursor.X)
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
		if x >= 1 && y >= 1 && x <= 65536/y && (x != s.Columns || y != s.Rows) {
			s.Columns, s.Rows = x, y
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
	return slider
}

func (e *editor) drawArrangement(screen *ebiten.Image) {
	d, slider := e.arrangeControls()
	s := e.arrangement
	title, button := "new_sheet", sheetLabel("create")
	if s.Set != 0 {
		title = "resize_sheet"
		button = sheetLabel("applySize")
	}
	theme.DrawDialog(screen, e.face, d, setsOps[setsOps.index(title)].label, button)
	e.caption(screen, box(d.Body.Min.X, d.Body.Min.Y, 170, 28), fmt.Sprintf("%d columns", s.Columns))
	e.caption(screen, box(d.Body.Min.X, d.Body.Min.Y+32, 170, 28), fmt.Sprintf("%d rows", s.Rows))
	theme.DrawStepSlider(screen, e.rowSlider(slider), s.Rows-1)
	ui.Hint(screen, e.rowSlider(slider).Bounds, "Adjust the number of tile rows")
	theme.DrawStepSlider(screen, slider, s.Columns-1)
	ui.Hint(screen, slider.Bounds, "Adjust the number of tile columns")
	b := d.Body
	b.Min.Y += 68
	rect(screen, b, theme.Canvas)
	size := image.Pt(s.Columns, s.Rows).Mul(8)
	if e.arrangementImage == nil {
		img := image.NewRGBA(image.Rectangle{Max: size})
		colors := tilepreview.Colors(tile.PalettePair{e.mapBank(0), e.mapBank(1)})
		original, _ := e.project.SheetFor(s.Set)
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
