package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// DrawSelectedCell tints one cell and dashes only exposed edges.
func DrawSelectedCell(v *ebiten.Image, origin image.Point, size int, p image.Point, selected func(image.Point) bool) {
	drawSelectedCell(v, origin, size, p, selected, true)
}

// DrawSelectedCellOutline keeps the selection visible without tinting a color preview.
func DrawSelectedCellOutline(v *ebiten.Image, origin image.Point, size int, p image.Point, selected func(image.Point) bool) {
	drawSelectedCell(v, origin, size, p, selected, false)
}

func drawSelectedCell(v *ebiten.Image, origin image.Point, size int, p image.Point, selected func(image.Point) bool, tint bool) {
	if !selected(p) {
		return
	}
	at := origin.Add(p.Mul(size))
	box := image.Rectangle{Min: at, Max: at.Add(image.Pt(size, size))}
	if !box.Overlaps(v.Bounds()) {
		return
	}
	if tint {
		FillRect(v, box, color.NRGBA{82, 199, 247, 75})
	}
	for _, dir := range [...]image.Point{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if selected(p.Add(dir)) {
			continue
		}
		a := at
		if dir.X > 0 {
			a.X += size - 1
		}
		if dir.Y > 0 {
			a.Y += size - 1
		}
		step := image.Pt(1, 0)
		if dir.X != 0 {
			step = image.Pt(0, 1)
		}
		for i := 0; i < size; i += 8 {
			start, end := a.Add(step.Mul(i)), a.Add(step.Mul(min(i+5, size)))
			vector.StrokeLine(v, float32(start.X), float32(start.Y), float32(end.X), float32(end.Y), 2, color.RGBA{114, 222, 255, 255}, false)
		}
	}
}
