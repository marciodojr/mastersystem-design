package tilemap

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// ResolveTileIDs replaces saved identities with slots for painting and encoding.
func (layers Layers) ResolveTileIDs(project tile.Project) error {
	if project.Catalog == nil {
		return fmt.Errorf("tilemap requires a tile catalog")
	}
	slots := make(map[tile.TileID]int, len(project.Catalog.Slots))
	for slot, entry := range project.Catalog.Slots {
		slots[entry.ID] = slot
	}
	return layers.visitPatterns(func(cell *Cell) error {
		if cell.TileID == 0 || cell.Tile != 0 {
			return fmt.Errorf("expected a saved tileId")
		}
		slot, found := slots[cell.TileID]
		if !found {
			return fmt.Errorf("unknown tile ID %d", cell.TileID)
		}
		if slot >= len(project.Tiles) || slot >= PatternLimit && !project.Catalog.Slots[slot].SheetOnly {
			return fmt.Errorf("tile ID %d resolves to slot %d outside the background pattern range", cell.TileID, slot)
		}
		cell.Tile, cell.TileID = slot, 0
		return nil
	})
}

// WithTileIDs copies the artwork layers for saving while retaining the
// in-memory slots used by editor selection and painting.
func (layers Layers) WithTileIDs(project tile.Project) (Layers, error) {
	if project.Catalog == nil {
		return Layers{}, fmt.Errorf("saving a map requires a tile catalog")
	}
	saved := layers
	saved.Visual = newGrid[Cell]()
	saved.Scenery = newGrid[*Cell]()
	for row, cells := range layers.Visual {
		copy(saved.Visual[row], cells)
		for column, cell := range layers.Scenery[row] {
			if cell != nil {
				entry := *cell
				saved.Scenery[row][column] = &entry
			}
		}
	}
	limit := min(len(project.Catalog.Slots), len(project.Tiles))
	if err := saved.visitPatterns(func(cell *Cell) error {
		if cell.TileID != 0 {
			return fmt.Errorf("cannot save unresolved tile ID %d", cell.TileID)
		}
		if cell.Tile < 0 || cell.Tile >= limit || cell.Tile >= PatternLimit && !project.Catalog.Slots[cell.Tile].SheetOnly {
			return fmt.Errorf("references tile %d, outside range [0, %d)", cell.Tile, limit)
		}
		cell.Tile, cell.TileID = 0, project.Catalog.Slots[cell.Tile].ID
		return nil
	}); err != nil {
		return Layers{}, err
	}
	return saved, nil
}

func (layers Layers) visitPatterns(visit func(*Cell) error) error {
	for row, cells := range layers.Visual {
		for column := range cells {
			if err := visit(&cells[column]); err != nil {
				return fmt.Errorf("tilemap cell (%d, %d): %w", row, column, err)
			}
			if scenery := layers.Scenery[row][column]; scenery != nil {
				if err := visit(scenery); err != nil {
					return fmt.Errorf("scenery cell (%d, %d): %w", row, column, err)
				}
			}
		}
	}
	return nil
}
