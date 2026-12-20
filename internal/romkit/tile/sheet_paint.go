package tile

import (
	"fmt"
	"image"
)

// New artwork does not claim hardware slots. Placement assigns stable
// editor references, and export decides which patterns share a ROM slot.
func (p *Project) storeArtwork(s *Sheet, pattern Tile) (TileID, error) {
	id, err := p.store(s, pattern)
	if err == nil {
		s.Stored[len(s.Stored)-1].SheetOnly = true
	}
	return id, err
}

func (p *Project) addCell(s *Sheet, pattern Tile, bank byte) (SheetCell, error) {
	id, err := p.storeArtwork(s, pattern)
	return SheetCell{TileID: id, Palette: bank}, err
}

// PaintSheet applies a single gesture, including marks outside the saved
// rectangle. Outside coordinates are pixels relative to its original top left.
func (p Project) PaintSheet(set SetID, pixels []Tile, outside map[image.Point]byte, bank byte) (Project, error) {
	return p.writeSheet(set, pixels, outside, bank, false)
}

// PasteSheet includes selected zero pixels in the extent of pasted artwork.
// Unselected gaps have no entry in outside.
func (p Project) PasteSheet(set SetID, pixels []Tile, outside map[image.Point]byte, bank byte) (Project, error) {
	return p.writeSheet(set, pixels, outside, bank, true)
}

func (p Project) writeSheet(set SetID, pixels []Tile, outside map[image.Point]byte, bank byte, includeZero bool) (Project, error) {
	next, err := p.EditSheet(set, pixels)
	if err != nil || len(outside) == 0 {
		return next, err
	}
	s, _ := next.SheetFor(set)
	bounds := image.Rect(0, 0, s.Columns, s.Rows)
	marks := map[image.Point]Tile{}
	for pt, ink := range outside {
		if ink == 0 && !includeZero {
			continue
		}
		pos := image.Pt(pt.X>>3, pt.Y>>3)
		if pos.In(image.Rect(0, 0, s.Columns, s.Rows)) && pos.Y*s.Columns+pos.X < len(s.Cells) {
			return Project{}, fmt.Errorf("expected a pixel outside the saved sheet")
		}
		bounds = bounds.Union(image.Rectangle{Min: pos, Max: pos.Add(image.Pt(1, 1))})
		if !ValidSheetSize(bounds.Dx(), bounds.Dy()) {
			return Project{}, fmt.Errorf("sheet exceeds %d cells", MaxSheetCells)
		}
		pattern := marks[pos]
		pattern[(pt.Y&7)*8+(pt.X&7)] = ink
		marks[pos] = pattern
	}
	if len(marks) == 0 {
		return next, nil
	}
	cells := make([]SheetCell, bounds.Dx()*bounds.Dy())
	for i := range cells {
		pos := bounds.Min.Add(image.Pt(i%bounds.Dx(), i/bounds.Dx()))
		j := pos.Y*s.Columns + pos.X
		if pos.X >= 0 && pos.X < s.Columns && pos.Y >= 0 && j < len(s.Cells) {
			cells[i] = s.Cells[j]
		} else {
			cells[i], err = next.addCell(&s, marks[pos], bank)
			if err != nil {
				return Project{}, err
			}
		}
	}
	for i := range s.Groups {
		s.Groups[i].X -= bounds.Min.X
		s.Groups[i].Y -= bounds.Min.Y
	}
	s.Columns, s.Rows, s.Cells, s.Padding = bounds.Dx(), bounds.Dy(), cells, 0
	next.replaceSheet(s)
	return next, next.Validate()
}
