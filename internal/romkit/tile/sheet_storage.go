package tile

import (
	"fmt"
	"slices"
	"strings"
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
	s.Stored = append(s.Stored, StoredPattern{ID: id, Pixels: t})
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
	if len(s.Stored) == 0 {
		s.Stored = nil
	}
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
	if count > maxArtworkSlots-len(p.Tiles) {
		return fmt.Errorf("selection exceeds %d artwork positions", maxArtworkSlots)
	}
	s.Stored = slices.DeleteFunc(s.Stored, func(t StoredPattern) bool {
		if !need[t.ID] {
			return false
		}
		p.Tiles = append(p.Tiles, t.Pixels)
		p.Catalog.Slots = append(p.Catalog.Slots, TileSlot{ID: t.ID, Set: id, SheetOnly: true})
		return true
	})
	p.replaceSheet(s)
	return nil
}

// NewSheet creates a full-screen drawing with the first unused numbered name.
func (p *Project) NewSheet() (SetID, error) {
	return p.SizeSheet(0, p.NextSheetName(), 32, 24, 0)
}

// NextSheetName previews the same name for generated and blank drawings.
func (p Project) NextSheetName() string {
	p.EnsureCatalog()
	used := make(map[string]bool, len(p.Catalog.Sets))
	for _, set := range p.Catalog.Sets {
		used[strings.ToLower(strings.TrimSpace(set.Name))] = true
	}
	for i := 1; ; i++ {
		name := fmt.Sprintf("Tile set %02d", i)
		if !used[strings.ToLower(name)] {
			return name
		}
	}
}

// SizeSheet creates a blank sheet for set zero or preserves the top-left overlap.
func (p *Project) SizeSheet(id SetID, name string, cols, rows int, bank byte) (SetID, error) {
	if !ValidSheetSize(cols, rows) {
		return 0, fmt.Errorf("sheet needs 1 to %d cells", MaxSheetCells)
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
	cells := make([]SheetCell, cols*rows)
	for i := range cells {
		x, y := i%cols, i/cols
		j := y*s.Columns + x
		if x < s.Columns && j < len(s.Cells) {
			cells[i] = s.Cells[j]
			continue
		}
		blank, err := p.addCell(&s, Tile{}, bank)
		if err != nil {
			return 0, err
		}
		cells[i] = blank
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

// PlacementDraft resolves the selected positions to independent editor IDs.
// Previously placed positions already have a unique ID, so another placement
// of the same group follows subsequent edits without claiming another slot.
// The caller can discard the draft on cancel or validation failure.
func (p Project) PlacementDraft(id SetID, positions []int) (Project, error) {
	s, ok := p.SheetFor(id)
	if !ok {
		return Project{}, fmt.Errorf("unknown sheet")
	}
	counts := s.occurrences()
	needsDraft := len(s.Stored) > 0
	for _, i := range positions {
		if i < 0 || i >= len(s.Cells) {
			return Project{}, fmt.Errorf("invalid source position %d", i)
		}
		if counts[s.Cells[i].TileID] > 1 {
			needsDraft = true
		}
	}
	if !needsDraft {
		return p, nil
	}
	next := p.Clone()
	s, _ = next.SheetFor(id)
	patterns := next.patterns(s)
	selected := make([]SheetCell, 0, len(positions))
	for _, i := range positions {
		c := &s.Cells[i]
		if counts[c.TileID] > 1 {
			// Keep the original identity for the remaining occurrence. Copy in
			// storage orientation so existing flip and placement transforms compose.
			pattern, found := patterns[c.TileID]
			if !found {
				return Project{}, fmt.Errorf("unknown pattern %d", c.TileID)
			}
			newID, err := next.storeArtwork(&s, *pattern)
			if err != nil {
				return Project{}, err
			}
			counts[c.TileID]--
			c.TileID = newID
		}
		selected = append(selected, *c)
	}
	next.replaceSheet(s)
	if err := next.AllocateSheet(id, selected); err != nil {
		return Project{}, err
	}
	return next, next.Validate()
}
