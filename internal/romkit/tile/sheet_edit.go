package tile

import (
	"fmt"
	"slices"
)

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

// EditSheet commits exactly the displayed pixels. A position that already
// owns its ID keeps it, including references from Maps and sprites. Older
// sheets may share IDs. Give only the edited occurrences private storage.
func (p Project) EditSheet(set SetID, pixels []Tile) (Project, error) {
	before, err := p.SheetPixels(set)
	if err != nil {
		return Project{}, err
	}
	if len(before) != len(pixels) {
		return Project{}, fmt.Errorf("sheet dimensions changed")
	}
	next := p.Clone()
	s, _ := next.SheetFor(set)
	counts := s.occurrences()
	// Reserve space before taking pointers into Stored.
	splits := 0
	for i, c := range s.Cells {
		if counts[c.TileID] > 1 && before[i] != pixels[i] {
			splits++
		}
	}
	s.Stored = slices.Grow(s.Stored, splits)
	patterns := next.patterns(s)
	for i, c := range s.Cells {
		if before[i] == pixels[i] {
			continue
		}
		// Undo the display transform before writing to the pattern. Reflections
		// and half turns are their own inverse.
		inverse := c.Transform
		switch inverse {
		case Rotate90:
			inverse = Rotate270
		case Rotate270:
			inverse = Rotate90
		}
		pattern := inverse.Apply(pixels[i])
		if counts[c.TileID] == 1 {
			*patterns[c.TileID] = pattern
			continue
		}
		id, err := next.storeArtwork(&s, pattern)
		if err != nil {
			return Project{}, err
		}
		s.Cells[i].TileID = id
	}
	next.replaceSheet(s)
	return next, next.Validate()
}

func (s Sheet) occurrences() map[TileID]int {
	counts := make(map[TileID]int)
	for _, c := range s.Cells {
		counts[c.TileID]++
	}
	return counts
}

// PatternUsage describes the sheet alone. The ROM builder also accounts for
// pinned slots, other rooms, sprite references and generated composites.
type PatternUsage struct {
	Cells   int `json:"cells"`
	Unique  int `json:"unique"`
	Flipped int `json:"flipped"`
}

func (p Project) SheetUsage(set SetID) (PatternUsage, error) {
	pixels, err := p.SheetPixels(set)
	if err != nil {
		return PatternUsage{}, err
	}
	usage := PatternUsage{Cells: len(pixels)}
	index := make(map[Tile]int)
	for _, pattern := range pixels {
		if _, flip, ok := MatchFlips(index, pattern); !ok {
			index[pattern] = len(index)
		} else if flip != Identity {
			usage.Flipped++
		}
	}
	usage.Unique = len(index)
	return usage, nil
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
