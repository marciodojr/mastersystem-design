package tile

import (
	"fmt"
	"slices"
)

func (p Project) patterns(s Sheet) map[TileID]*Tile {
	m := make(map[TileID]*Tile)
	for i, slot := range p.Catalog.Slots {
		if slot.Set == s.Set {
			m[slot.ID] = &p.Tiles[i]
		}
	}
	for i, item := range s.Stored {
		m[item.ID] = &s.Stored[i].Pixels
	}
	return m
}

func (p *Project) store(s *Sheet, t Tile) (TileID, error) {
	id := p.Catalog.NextID
	if id == ^TileID(0) {
		return 0, fmt.Errorf("tile identity range exhausted")
	}
	p.Catalog.NextID++
	s.Stored = append(s.Stored, StoredPattern{id, t})
	return id, nil
}

// StoreSet reserves identities for sheet patterns without allocating slots.
func (p *Project) StoreSet(set TileSet, patterns []Tile) (Sheet, error) {
	p.EnsureCatalog()
	if TileID(len(patterns)) > ^TileID(0)-p.Catalog.NextID {
		return Sheet{}, fmt.Errorf("tile identity range exhausted")
	}
	if err := p.appendSet(set, nil); err != nil {
		return Sheet{}, err
	}
	s := Sheet{Set: p.Catalog.Sets[len(p.Catalog.Sets)-1].ID}
	for _, pattern := range patterns {
		p.store(&s, pattern)
	}
	return s, nil
}

func (p *Project) replaceSheet(s Sheet) {
	used := map[TileID]bool{}
	for _, c := range s.Cells {
		used[c.TileID] = true
	}
	s.Stored = slices.DeleteFunc(s.Stored, func(t StoredPattern) bool { return !used[t.ID] })
	for i, old := range p.Catalog.Sheets {
		if old.Set == s.Set {
			p.Catalog.Sheets[i] = s
			return
		}
	}
	p.Catalog.Sheets = append(p.Catalog.Sheets, s)
}

// AllocateSheet moves only requested identities into the placement draft.
func (p *Project) AllocateSheet(id SetID, cells []SheetCell) error {
	s, ok := p.SheetFor(id)
	if !ok {
		return fmt.Errorf("unknown sheet")
	}
	need := map[TileID]bool{}
	for _, c := range cells {
		need[c.TileID] = true
	}
	count := 0
	for _, t := range s.Stored {
		if need[t.ID] {
			count++
		}
	}
	if count > MaxTiles-len(p.Tiles) {
		return fmt.Errorf("selection needs %d additional slots. Select fewer tiles", count)
	}
	s.Stored = slices.DeleteFunc(s.Stored, func(t StoredPattern) bool {
		if !need[t.ID] {
			return false
		}
		p.Tiles = append(p.Tiles, t.Pixels)
		p.Catalog.Slots = append(p.Catalog.Slots, TileSlot{ID: t.ID, Set: id})
		return true
	})
	p.replaceSheet(s)
	return nil
}

// SizeSheet creates a blank sheet for set zero or preserves the top-left overlap.
func (p *Project) SizeSheet(id SetID, name string, cols, rows int, bank byte) (SetID, error) {
	if cols < 1 || rows < 1 || cols > 65536/rows {
		return 0, fmt.Errorf("sheet needs 1 to 65536 cells")
	}
	s, ok := p.SheetFor(id)
	if id == 0 {
		var err error
		s, err = p.StoreSet(TileSet{Name: name}, nil)
		if err != nil {
			return 0, err
		}
		s.Optimize = true
	} else if !ok {
		return 0, fmt.Errorf("unknown sheet")
	}
	if err := ValidateGroups(s.Groups, cols, rows, 0); err != nil {
		return 0, err
	}
	var blank TileID
	for k, v := range p.patterns(s) {
		if *v == (Tile{}) && (blank == 0 || k < blank) {
			blank = k
		}
	}
	cells := make([]SheetCell, cols*rows)
	for i := range cells {
		x, y := i%cols, i/cols
		j := y*s.Columns + x
		if x < s.Columns && j < len(s.Cells) {
			cells[i] = s.Cells[j]
			continue
		}
		if blank == 0 {
			var err error
			blank, err = p.store(&s, Tile{})
			if err != nil {
				return 0, err
			}
		}
		cells[i] = SheetCell{TileID: blank, Palette: bank}
	}
	s.Cells, s.Columns, s.Rows, s.Padding = cells, cols, rows, 0
	p.replaceSheet(s)
	return s.Set, p.Validate()
}

// RemoveStoredSet only handles sheets with no slots to remap.
func (p *Project) RemoveStoredSet(id SetID) error {
	s, ok := p.SheetFor(id)
	if !ok || len(s.Stored) == 0 || len(p.AppendSetSlots(nil, id, len(p.Tiles))) > 0 {
		return fmt.Errorf("set needs slot remapping")
	}
	c := p.Catalog
	c.LastSetID = max(c.LastSetID, id)
	c.Sets = slices.DeleteFunc(c.Sets, func(set TileSet) bool { return set.ID == id })
	c.Sheets = slices.DeleteFunc(c.Sheets, func(s Sheet) bool { return s.Set == id })
	return nil
}
