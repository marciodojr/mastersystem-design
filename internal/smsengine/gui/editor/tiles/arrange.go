package tiles

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/tilepreview"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func (e *editor) beginArrangement(id tile.SetID) {
	if _, ok := e.project.SheetFor(id); ok {
		e.report("This set already has a sheet. Choose Sheet above the canvas.", true)
		return
	}
	s := &tile.Sheet{Set: id, Optimize: true}
	var bank byte
	if e.colors.bank {
		bank = 1
	}
	for _, slot := range e.project.Catalog.Slots {
		if slot.Set == id {
			s.Cells = append(s.Cells, tile.SheetCell{TileID: slot.ID, Palette: bank})
		}
	}
	if len(s.Cells) == 0 {
		return
	}
	e.arrangement = s
	e.arrangeColumns(min(8, len(s.Cells)))
}

func (e *editor) endArrangement() {
	e.arrangement = nil
	if e.arrangementImage != nil {
		e.arrangementImage.Dispose()
		e.arrangementImage = nil
	}
}

func (e *editor) arrangeColumns(n int) {
	s := e.arrangement
	n = max(1, min(n, len(s.Cells)))
	if s.Columns == n {
		return
	}
	if e.arrangementImage != nil {
		e.arrangementImage.Dispose()
		e.arrangementImage = nil
	}
	s.Columns = n
	s.Rows = (len(s.Cells) + s.Columns - 1) / s.Columns
	s.Padding = s.Rows*s.Columns - len(s.Cells)
}

func (e *editor) arrangeControls() (ui.Dialog, ui.StepSlider) {
	d := ui.LayoutDialog(e.size, 560, 302)
	r := d.Body
	return d, ui.StepSlider{Bounds: box(r.Min.X+178, r.Min.Y+3, r.Dx()-193, 24), Steps: len(e.arrangement.Cells)}
}

func (e *editor) arrangeInput() {
	d, slider := e.arrangeControls()
	s := e.arrangement
	switch d.Action(e.Events, e.cursor, e.Events.Left.Clicked) {
	case ui.DialogCancel:
		e.endArrangement()
	case ui.DialogConfirm:
		next := e.project.Clone()
		next.Catalog.Sheets = append(next.Catalog.Sheets, *s)
		if err := next.Validate(); err != nil {
			e.report(err.Error(), true)
			return
		}
		e.endArrangement()
		e.project = next
		e.openSheet(s.Set)
		e.markDirty()
	default:
		if e.Events.Left.Down && e.cursor.In(slider.Bounds) {
			e.arrangeColumns(1 + slider.StepAt(e.cursor.X))
		}
		if e.Events.Pressed("tile.navigate.left") {
			e.arrangeColumns(s.Columns - 1)
		}
		if e.Events.Pressed("tile.navigate.right") {
			e.arrangeColumns(s.Columns + 1)
		}
	}
}

func (e *editor) drawArrangement(screen *ebiten.Image) {
	d, slider := e.arrangeControls()
	s := e.arrangement
	theme.DrawDialog(screen, e.face, d, setsOps[setsOps.index("arrange_sheet")].label, sheetLabel("create"))
	e.caption(screen, box(d.Body.Min.X, d.Body.Min.Y, 170, 28), fmt.Sprintf("%d columns × %d rows", s.Columns, s.Rows))
	theme.DrawStepSlider(screen, slider, s.Columns-1)
	b := d.Body
	b.Min.Y += 36
	rect(screen, b, theme.Canvas)
	size := image.Pt(s.Columns, s.Rows).Mul(8)
	scale := min(float64(b.Dx())/float64(size.X), float64(b.Dy())/float64(size.Y))
	if scale >= 1 {
		scale = float64(int(scale))
	}
	if e.arrangementImage == nil {
		img := image.NewRGBA(image.Rectangle{Max: size})
		slots := e.project.AppendSetSlots(nil, s.Set, len(e.project.Tiles))
		var colors [tile.Colors]color.RGBA
		for i, c := range e.palette() {
			colors[i] = tilepreview.Color(c)
		}
		for i, slot := range slots {
			tilepreview.Raster(img, image.Pt(i%s.Columns, i/s.Columns).Mul(8), e.project.Tiles[slot], colors, false)
		}
		e.arrangementImage = ebiten.NewImageFromImage(img)
	}
	op := ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64(b.Min.X)+(float64(b.Dx())-float64(size.X)*scale)/2, float64(b.Min.Y)+(float64(b.Dy())-float64(size.Y)*scale)/2)
	screen.DrawImage(e.arrangementImage, &op)
}
