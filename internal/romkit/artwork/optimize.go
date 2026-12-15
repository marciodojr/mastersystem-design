package artwork

import "github.com/marciodojr/mastersystem-design/internal/romkit/tile"

// Usage measures an isolated sheet placed once, without other room artwork.
// A set-only import stores just the editable patterns until cells are placed.
type Usage struct {
	SourceCells   int `json:"sourceCells"`
	ExactPatterns int `json:"exactPatterns"`
	Editable      int `json:"editable"`
	Generated     int `json:"generated"`
	Slots         int `json:"slots"`
	PatternBytes  int `json:"patternBytes"`
	ExactBytes    int `json:"exactBytes"`
	SavedBytes    int `json:"savedBytes"`
}

type patternIndex struct {
	optimize bool
	exact    map[tile.Tile]bool
	matches  map[tile.Tile]Cell
	stored   map[tile.Tile]int
}

func newPatternIndex(optimize bool) patternIndex {
	return patternIndex{
		optimize: optimize,
		exact:    make(map[tile.Tile]bool),
		matches:  make(map[tile.Tile]Cell),
		stored:   make(map[tile.Tile]int),
	}
}

// First appearance fixes the representative. Prefer hardware flips on
// symmetric tiles, then try the four orientations that swap the axes.
func (p patternIndex) lookup(pattern tile.Tile, next int) (Cell, bool) {
	if !p.exact[pattern] {
		p.exact[pattern] = true
		if p.optimize {
			if _, _, ok := tile.MatchFlips(p.stored, pattern); !ok {
				p.stored[pattern] = len(p.stored)
			}
		}
	}
	if cell, ok := p.matches[pattern]; ok {
		return cell, false
	}
	cell := Cell{Pattern: next}
	p.matches[pattern] = cell
	if p.optimize {
		for _, t := range [...]tile.Transform{tile.FlipHorizontal, tile.FlipVertical, tile.Rotate180, tile.Rotate90, tile.Rotate270, tile.FlipDiagonal, tile.FlipAntidiagonal} {
			oriented := t.Apply(pattern)
			if _, exists := p.matches[oriented]; !exists {
				p.matches[oriented] = Cell{Pattern: next, Transform: t}
			}
		}
	}
	return cell, true
}

func (p patternIndex) usage(cells, editable int) Usage {
	exact, slots := len(p.exact), len(p.stored)
	if !p.optimize {
		slots = editable
	}
	return Usage{
		SourceCells: cells, ExactPatterns: exact, Editable: editable,
		Generated: slots - editable, Slots: slots,
		PatternBytes: slots * 32, ExactBytes: exact * 32, SavedBytes: (exact - slots) * 32,
	}
}
