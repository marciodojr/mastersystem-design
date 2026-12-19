package rombuild

import (
	"fmt"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// PatternPlan describes a project-only change. The exported order is computed
// independently, so compaction never merges editable identities.
type PatternPlan struct {
	Project     Manifest                     `json:"-"`
	AddedSheets int                          `json:"addedSheets"`
	Before      []tile.TileID                `json:"before"`
	After       []tile.TileID                `json:"after"`
	Fixed       int                          `json:"fixedPrefix"`
	Unused      []tile.TileID                `json:"cleanupCandidates"`
	Exported    []int                        `json:"exportSlots"`
	Usage       BackgroundUsage              `json:"usage"`
	Sheets      map[string]tile.PatternUsage `json:"sheets"`
}

func (m Manifest) PlanPatterns(allocate string, order, cleanup bool) (PatternPlan, error) {
	var plan PatternPlan
	g, _, err := m.Graphics()
	if err != nil {
		return plan, err
	}
	if g.Catalog == nil {
		return plan, fmt.Errorf("project needs graphics")
	}
	if err = m.ValidateArtwork(); err != nil {
		return plan, err
	}
	g = g.Clone()
	previous := len(g.Catalog.Sheets)
	if err = g.EnsureSheets(); err != nil {
		return plan, err
	}
	plan.AddedSheets = len(g.Catalog.Sheets) - previous
	plan.Sheets = make(map[string]tile.PatternUsage)
	for _, set := range g.Catalog.Sets {
		if _, ok := g.SheetFor(set.ID); !ok {
			continue
		}
		u, err := g.SheetUsage(set.ID)
		if err != nil {
			return plan, err
		}
		plan.Sheets[set.Name] = u
	}
	for _, slot := range g.Catalog.Slots {
		plan.Before = append(plan.Before, slot.ID)
	}
	if allocate != "" {
		i := slices.IndexFunc(g.Catalog.Sets, func(s tile.TileSet) bool { return strings.EqualFold(s.Name, allocate) })
		if i < 0 {
			return plan, fmt.Errorf("unknown set %q", allocate)
		}
		s, _ := g.SheetFor(g.Catalog.Sets[i].ID)
		if err := g.AllocateSheet(s.Set, s.Cells); err != nil {
			return plan, err
		}
	}
	slots := g.Catalog.Slots
	plan.Fixed = m.fixedSlots(slots)
	// Room previews also refer to slot numbers. Keep those positions stable.
	for _, row := range m.TileLayout {
		for _, slot := range row {
			if slot < 0 || slot >= len(plan.Before) {
				return plan, fmt.Errorf("unknown preview slot %d", slot)
			}
			plan.Fixed = max(plan.Fixed, slot+1)
		}
	}
	used := map[tile.TileID]bool{}
	for _, room := range append([]Room{m.primaryRoom()}, m.Rooms...) {
		for _, row := range room.Tilemap {
			for _, c := range row {
				used[c.TileID] = true
			}
		}
		for _, row := range room.Scenery {
			for _, c := range row {
				if c != nil {
					used[c.TileID] = true
				}
			}
		}
	}
	available := map[tile.TileID]int{}
	for i, s := range slots {
		if i >= plan.Fixed {
			available[s.ID] = i
		}
	}
	indices := make([]int, 0, len(slots))
	for i := range plan.Fixed {
		indices = append(indices, i)
	}
	for _, set := range g.Catalog.Sets {
		sheet, _ := g.SheetFor(set.ID)
		for _, c := range sheet.Cells {
			used[c.TileID] = true
			if i, ok := available[c.TileID]; order && ok {
				indices = append(indices, i)
				delete(available, c.TileID)
			}
		}
	}
	for i, s := range slots {
		if _, ok := available[s.ID]; !ok {
			continue
		}
		if !used[s.ID] {
			plan.Unused = append(plan.Unused, s.ID)
			if cleanup {
				continue
			}
		}
		indices = append(indices, i)
	}
	old := g.Tiles
	g.Tiles = make([]tile.Tile, len(indices))
	g.Catalog.Slots = make([]tile.TileSlot, len(indices))
	for dst, src := range indices {
		g.Tiles[dst] = old[src]
		g.Catalog.Slots[dst] = slots[src]
		plan.After = append(plan.After, slots[src].ID)
	}
	if err = m.SetGraphics(g); err != nil {
		return plan, err
	}
	// A report must remain available when a drawing exceeds the budget.
	validate := m.ValidateArtwork
	if allocate != "" || order || cleanup {
		validate = m.ValidateWorkspace
	}
	if err = validate(); err != nil {
		return plan, err
	}
	plan.Usage, err = m.BackgroundUsage()
	if err != nil {
		return plan, err
	}
	mapping := m.compactSheetPatterns(&g)
	for i := range indices {
		n := i
		if mapping != nil {
			n = mapping[i].slot
		}
		plan.Exported = append(plan.Exported, n)
	}
	plan.Project = m
	return plan, nil
}
