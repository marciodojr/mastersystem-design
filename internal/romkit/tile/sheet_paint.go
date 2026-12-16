package tile

import (
	"fmt"
	"image"
)

// addCell reserves an independent identity. Never renumber existing slots.
// Defer allocation for sheets already using storage or beyond the slot budget.
func (p *Project) addCell(s *Sheet, pattern Tile, bank byte, limit int) (SheetCell, error) {
	c := SheetCell{Palette: bank}
	if len(s.Stored) > 0 || len(p.Tiles) >= limit {
		id, err := p.store(s, pattern)
		if err == nil {
			s.Stored[len(s.Stored)-1].SheetOnly = true
		}
		c.TileID = id
		return c, err
	}
	if err := p.AddTiles(s.Set, []Tile{pattern}); err != nil {
		return c, err
	}
	slot := &p.Catalog.Slots[len(p.Tiles)-1]
	slot.SheetOnly = true
	c.TileID = slot.ID
	return c, nil
}

// DetachCell gives a single occurrence a private copy in display orientation.
// Existing map cells, sprites and other occurrences retain their original IDs.
func (p Project) DetachCell(set SetID, index, limit int) (Project, error) {
	next := p.Clone()
	s, ok := next.SheetFor(set)
	if !ok || index < 0 || index >= len(s.Cells) {
		return Project{}, fmt.Errorf("select a sheet cell to detach")
	}
	old := s.Cells[index]
	stored, ok := next.patterns(s)[old.TileID]
	if !ok {
		return Project{}, fmt.Errorf("missing sheet tile %d", old.TileID)
	}
	pattern := old.Transform.Apply(*stored)
	c, err := next.addCell(&s, pattern, old.Palette, limit)
	if err != nil {
		return Project{}, err
	}
	s.Cells[index] = c
	next.replaceSheet(s)
	return next, next.Validate()
}

// PaintSheet applies a single gesture, including marks outside the saved
// rectangle. Outside coordinates are pixels relative to its original top left.
func (p Project) PaintSheet(set SetID, pixels []Tile, outside map[image.Point]byte, bank byte, limit int) (Project, error) {
	next, err := p.EditSheet(set, pixels, true)
	if err != nil || len(outside) == 0 {
		return next, err
	}
	s, _ := next.SheetFor(set)
	bounds := image.Rect(0, 0, s.Columns, s.Rows)
	marks := map[image.Point]Tile{}
	for pt, ink := range outside {
		if ink == 0 {
			continue
		}
		pos := image.Pt(pt.X>>3, pt.Y>>3)
		if pos.In(image.Rect(0, 0, s.Columns, s.Rows)) && pos.Y*s.Columns+pos.X < len(s.Cells) {
			return Project{}, fmt.Errorf("expected a pixel outside the saved sheet")
		}
		bounds = bounds.Union(image.Rectangle{Min: pos, Max: pos.Add(image.Pt(1, 1))})
		if bounds.Dx() > 65536/bounds.Dy() {
			return Project{}, fmt.Errorf("sheet exceeds 65536 cells")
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
			cells[i], err = next.addCell(&s, marks[pos], bank, limit)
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

// FillSheet keeps existing identities when the result is exact. If a link
// would leak ink outside the selection, detach only changed occurrences of
// that link. Independent cells in the same operation still edit in place.
func (p Project) FillSheet(set SetID, pixels []Tile, limit int) (Project, error) {
	next, err := p.EditSheet(set, pixels, true)
	if err != nil {
		return Project{}, err
	}
	actual, err := next.SheetPixels(set)
	if err != nil {
		return Project{}, err
	}
	s, _ := next.SheetFor(set)
	split := map[TileID]bool{}
	for i, t := range actual {
		if t != pixels[i] {
			split[s.Cells[i].TileID] = true
		}
	}
	if len(split) == 0 {
		return next, nil
	}
	before, err := p.SheetPixels(set)
	if err != nil {
		return Project{}, err
	}
	next = p.Clone()
	s, _ = next.SheetFor(set)
	for i, c := range s.Cells {
		if !split[c.TileID] || pixels[i] == before[i] {
			continue
		}
		s.Cells[i], err = next.addCell(&s, pixels[i], c.Palette, limit)
		if err != nil {
			return Project{}, err
		}
	}
	next.replaceSheet(s)
	return next.EditSheet(set, pixels, true)
}
