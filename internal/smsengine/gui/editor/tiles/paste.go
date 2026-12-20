package tiles

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// The destination supplies only the origin. Read from the clipboard snapshot
// even when the pasted shape overlaps the original selection.
func (e *editor) pastePixels() {
	clip := e.clip
	if len(clip.data) == 0 || e.art.selection.Empty() {
		return
	}
	origin := e.art.selection.Min
	a := e.region()
	// Only a sheet owns extra cells. Loose artwork must fit before any write.
	if e.sheet == nil && !a.occupied(origin.Add(clip.size).Sub(image.Pt(1, 1))) {
		return
	}
	pixels := e.paintTiles()
	var outside map[image.Point]byte
	changed := false
	for i, ink := range clip.data {
		if !clip.includes(i) {
			continue
		}
		p := origin.Add(image.Pt(i%clip.size.X, i/clip.size.X))
		if !a.occupied(p) {
			if outside == nil {
				outside = make(map[image.Point]byte)
			}
			outside[p] = ink
			continue
		}
		dst := a.pixel(pixels, p)
		if *dst != ink {
			*dst = ink
			changed = true
		}
	}
	if e.sheet == nil && changed {
		e.markDirty()
	} else if changed || len(outside) > 0 {
		var bank byte
		if e.colors.bank {
			bank = 1
		}
		next, err := e.project.PasteSheet(e.sheet.layout.Set, pixels, outside, bank)
		e.reviewSheet(next, err)
		if err != nil {
			return
		}
	} else {
		e.report(tileLabels["paste_unchanged"], false)
	}
	e.selectPatch(origin, clip)
}

// Keep the pasted shape selected so another edit follows its gaps.
func (e *editor) selectPatch(origin image.Point, clip patch) {
	step := 1
	if clip.step == tile.Side && origin.X%tile.Side == 0 && origin.Y%tile.Side == 0 {
		step = tile.Side
	}
	e.art.selectionSource = selectionSource{}
	e.art.selection = image.Rectangle{Min: origin, Max: origin.Add(clip.size)}
	e.art.step = step
	e.art.mask = nil
	if clip.mask != nil {
		e.art.mask = make(map[image.Point]bool)
		for y := 0; y < clip.size.Y; y += step {
			for x := 0; x < clip.size.X; x += step {
				if clip.includes(y*clip.size.X + x) {
					e.art.mask[origin.Add(image.Pt(x, y)).Div(step)] = true
				}
			}
		}
	}
}
