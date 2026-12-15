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
	slots := make(map[TileID]int)
	for i, slot := range p.Catalog.Slots {
		if slot.Set == set {
			slots[slot.ID] = i
		}
	}
	pixels := make([]Tile, len(s.Cells))
	for i, c := range s.Cells {
		slot, ok := slots[c.TileID]
		if !ok {
			return nil, fmt.Errorf("missing sheet tile %d", c.TileID)
		}
		pixels[i] = c.Transform.Apply(p.Tiles[slot])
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
	slots := make(map[TileID]int)
	for i, slot := range next.Catalog.Slots {
		if slot.Set == set {
			slots[slot.ID] = i
		}
	}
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
				stored := &next.Tiles[slot][k]
				if *stored != p.Tiles[slot][k] && *stored != v {
					return Project{}, fmt.Errorf("conflicting colors on tile %d, pixel %d. Retry locally", c.TileID, k)
				}
				*stored = v
			}
		}
	} else {
		matches := make(map[Tile]SheetCell)
		index := func(slot int) {
			for _, t := range Orientations() {
				if t != Identity && !s.Optimize {
					break
				}
				pattern := t.Apply(next.Tiles[slot])
				if _, ok := matches[pattern]; !ok {
					matches[pattern] = SheetCell{TileID: next.Catalog.Slots[slot].ID, Transform: t}
				}
			}
		}
		for i, slot := range next.Catalog.Slots {
			if slot.Set == set {
				index(i)
			}
		}
		for i, pattern := range pixels {
			if pattern == before[i] {
				continue
			}
			match, ok := matches[pattern]
			if !ok {
				if err := next.AddTiles(set, []Tile{pattern}); err != nil {
					return Project{}, err
				}
				index(len(next.Tiles) - 1)
				match = matches[pattern]
			}
			s.Cells[i].TileID, s.Cells[i].Transform = match.TileID, match.Transform
		}
	}
	if err := next.Validate(); err != nil {
		return Project{}, err
	}
	return next, nil
}
