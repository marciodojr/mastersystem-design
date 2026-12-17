package projectassets

import (
	"fmt"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// BindSets captures the current pair once, when graphics enter the project.
// Later changes to the game slots leave existing drawings alone.
func (p Palettes) BindSets(g *tile.Project) {
	if g.Catalog == nil || len(p.Slots) != 2 {
		return
	}
	for i := range g.Catalog.Sets {
		set := &g.Catalog.Sets[i]
		if set.PaletteIDs == [2]PaletteID{} {
			set.PaletteIDs = [2]PaletteID(p.Slots)
		}
	}
}

func (p Palettes) ArtworkPair(set tile.TileSet) (tile.PalettePair, error) {
	var pair tile.PalettePair
	for slot, id := range set.PaletteIDs {
		i := p.Index(id)
		if i < 0 {
			return pair, fmt.Errorf("%s palette %d references missing asset %d", set.Name, slot, id)
		}
		pair[slot] = p.Assets[i].Colors
	}
	return pair, nil
}

func (p Palettes) ValidateSets(g tile.Project) error {
	if g.Catalog != nil {
		for _, set := range g.Catalog.Sets {
			if _, err := p.ArtworkPair(set); err != nil {
				return err
			}
		}
	}
	return nil
}

// WithArtwork works on a private catalog so a failed import allocates nothing.
// A color in another position cannot preserve indexed artwork.
func (p Palettes) WithArtwork(name string, pair tile.PalettePair) (Palettes, [2]PaletteID, error) {
	var ids [2]PaletteID
	if _, err := p.Resolve(); err != nil {
		return p, ids, err
	}
	next := p.Clone()
	for slot, colors := range pair {
		for _, a := range next.Assets {
			if a.Colors == colors {
				ids[slot] = a.ID
				if a.ID == p.Slots[slot] {
					break
				}
			}
		}
		if ids[slot] != 0 {
			continue
		}
		base := fmt.Sprintf("%s · %d", strings.TrimSpace(name), slot)
		candidate := base
		for n := 2; next.hasName(candidate); n++ {
			candidate = fmt.Sprintf("%s (%d)", base, n)
		}
		id, err := next.Add(candidate, colors)
		if err != nil {
			return p, [2]PaletteID{}, err
		}
		ids[slot] = id
	}
	return next, ids, nil
}

func (p Palettes) hasName(name string) bool {
	for _, a := range p.Assets {
		if strings.EqualFold(a.Name, name) {
			return true
		}
	}
	return false
}
