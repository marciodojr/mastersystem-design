package rombuild

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type exportedPattern struct {
	slot int
	flip tile.Transform
}

// compactSheetPatterns builds a private export view. Existing slots can be
// addressed numerically from game code. Keep the entire prefix through the
// last fixed or sprite slot, including any gaps, at its original indices.
func (m Manifest) compactSheetPatterns(g *tile.Project) []exportedPattern {
	if g.Catalog == nil {
		return nil
	}
	slots := g.Catalog.Slots
	fixed := m.fixedSlots(slots)
	if fixed >= len(slots) {
		return nil
	}
	lookup := make(map[tile.Tile]int)
	mapping := make([]exportedPattern, len(slots))
	catalog := *g.Catalog
	catalog.Slots = make([]tile.TileSlot, 0, len(slots))
	patterns := make([]tile.Tile, 0, len(slots))
	for i, pattern := range g.Tiles {
		if i >= fixed {
			if slot, flip, found := tile.MatchFlips(lookup, pattern); found {
				mapping[i] = exportedPattern{slot, flip}
				continue
			}
		}
		mapping[i].slot = len(patterns)
		if _, ok := lookup[pattern]; !ok {
			lookup[pattern] = len(patterns)
		}
		patterns = append(patterns, pattern)
		catalog.Slots = append(catalog.Slots, slots[i])
	}
	g.Tiles, g.Catalog = patterns, &catalog
	return mapping
}

func remapSheetLayers(l tilemap.Layers, mapping []exportedPattern) {
	apply := func(c *tilemap.Cell) {
		if c == nil {
			return
		}
		ref := mapping[c.Tile]
		c.Tile = ref.slot
		c.Transform = ref.flip.Then(c.Transform)
	}
	for y, row := range l.Visual {
		for x := range row {
			apply(&row[x])
			apply(l.Scenery[y][x])
		}
	}
}

func (m Manifest) fixedSlots(slots []tile.TileSlot) int {
	fixed := len(slots)
	for fixed > 1 && slots[fixed-1].SheetOnly {
		fixed--
	}
	if fixed == len(slots) {
		return fixed
	}
	if m.ActorLibrary != nil {
		for _, sprite := range m.ActorLibrary.Sprites {
			for _, part := range sprite.Parts {
				fixed = max(fixed, part.Tile+1)
			}
		}
	}
	return fixed
}
