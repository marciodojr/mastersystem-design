package tile

import "fmt"

// SheetFor returns the saved drawing independently of browser order.
func (p Project) SheetFor(set SetID) (Sheet, bool) {
	if p.Catalog != nil {
		for _, s := range p.Catalog.Sheets {
			if s.Set == set {
				return s, true
			}
		}
	}
	return Sheet{}, false
}

// SheetPixels expands each occurrence into its displayed orientation.
func (p Project) SheetPixels(set SetID) ([]Tile, error) {
	s, ok := p.SheetFor(set)
	if !ok {
		return nil, fmt.Errorf("no sheet for set %d", set)
	}
	slots := p.patterns(s)
	pixels := make([]Tile, len(s.Cells))
	for i, c := range s.Cells {
		slot, ok := slots[c.TileID]
		if !ok {
			return nil, fmt.Errorf("missing sheet tile %d", c.TileID)
		}
		pixels[i] = c.Transform.Apply(*slot)
	}
	return pixels, nil
}

// EditSheet plans a stroke in display order without mutating the live project.
// A local change only redirects sheet references. Existing slots may be in use
// by rooms, sprites or game code even if they occur just once in this sheet.
func (p Project) EditSheet(set SetID, pixels []Tile, shared bool) (Project, error) {
	before, err := p.SheetPixels(set)
	if err != nil {
		return Project{}, err
	}
	if len(before) != len(pixels) {
		return Project{}, fmt.Errorf("sheet dimensions changed")
	}
	next := p.Clone()
	s, _ := next.SheetFor(set)
	slots := next.patterns(s)
	original := p.patterns(s)
	if shared {
		// Transform a numbered tile to map visible positions back to stored pixels.
		var addresses Tile
		for i := range addresses {
			addresses[i] = byte(i)
		}
		for i, c := range s.Cells {
			if before[i] == pixels[i] {
				continue
			}
			indices := c.Transform.Apply(addresses)
			slot := slots[c.TileID]
			for j, v := range pixels[i] {
				if v == before[i][j] {
					continue
				}
				k := indices[j]
				stored := &slot[k]
				if *stored != original[c.TileID][k] && *stored != v {
					return Project{}, fmt.Errorf("conflicting colors on tile %d, pixel %d. Detach a cell first", c.TileID, k)
				}
				*stored = v
			}
		}
	} else {
		matches := make(map[Tile]SheetCell)
		index := func(id TileID, pixels Tile) {
			for _, t := range Orientations() {
				if t != Identity && !s.Optimize {
					break
				}
				pattern := t.Apply(pixels)
				if _, ok := matches[pattern]; !ok {
					matches[pattern] = SheetCell{TileID: id, Transform: t}
				}
			}
		}
		for i, slot := range next.Catalog.Slots {
			if slot.Set == set {
				index(slot.ID, next.Tiles[i])
			}
		}
		for _, entry := range s.Stored {
			index(entry.ID, entry.Pixels)
		}
		deferred := len(s.Stored) > 0
		for i, pattern := range pixels {
			if pattern == before[i] {
				continue
			}
			match, ok := matches[pattern]
			if !ok {
				if deferred {
					id, err := next.store(&s, pattern)
					if err != nil {
						return Project{}, err
					}
					index(id, pattern)
				} else if err := next.AddTiles(set, []Tile{pattern}); err != nil {
					return Project{}, err
				} else {
					index(next.Catalog.Slots[len(next.Tiles)-1].ID, pattern)
				}
				match = matches[pattern]
			}
			s.Cells[i].TileID, s.Cells[i].Transform = match.TileID, match.Transform
		}
	}
	next.replaceSheet(s)
	if err := next.Validate(); err != nil {
		return Project{}, err
	}
	return next, nil
}

// WithSheetPalette changes the color slot of individual sheet occurrences.
// Other uses of a shared pattern, including existing map cells, are independent.
func (p Project) WithSheetPalette(set SetID, cells []int, slot byte) (Project, error) {
	if slot > 1 || len(cells) == 0 {
		return Project{}, fmt.Errorf("expected selected cells and palette slot 0 or 1")
	}
	next := p.Clone()
	s, ok := next.SheetFor(set)
	if !ok {
		return Project{}, fmt.Errorf("unknown sheet %d", set)
	}
	for _, i := range cells {
		if i < 0 || i >= len(s.Cells) {
			return Project{}, fmt.Errorf("invalid sheet cell %d", i)
		}
		s.Cells[i].Palette = slot
	}
	return next, next.Validate()
}
