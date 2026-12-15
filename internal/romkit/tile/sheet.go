package tile

import (
	"fmt"
	"slices"
)

// Sheet preserves the original artwork independently of hardware slot order.
// Cells are in row-major order and refer only to patterns in this set.
type Sheet struct {
	Optimize bool        `json:"optimize,omitempty"`
	Set      SetID       `json:"set"`
	Columns  int         `json:"columns"`
	Rows     int         `json:"rows"`
	Padding  int         `json:"padding,omitempty"` // Empty trailing cells, never pattern references.
	Cells    []SheetCell `json:"cells"`
}

type SheetCell struct {
	TileID    TileID    `json:"tileId"`
	Transform Transform `json:"transform,omitempty"`
	Palette   byte      `json:"palette"`
}

func (s Sheet) clone() Sheet { s.Cells = slices.Clone(s.Cells); return s }

func (catalog *Catalog) validateSheets(ids map[TileID]SetID) error {
	seen := make(map[SetID]bool)
	for _, s := range catalog.Sheets {
		if s.Set == 0 || seen[s.Set] || s.Columns <= 0 || s.Rows <= 0 || s.Columns > 65536/s.Rows || s.Padding < 0 || s.Padding >= s.Columns || len(s.Cells) != s.Rows*s.Columns-s.Padding {
			return fmt.Errorf("invalid or duplicate sheet for set %d", s.Set)
		}
		seen[s.Set] = true
		for i, c := range s.Cells {
			if ids[c.TileID] != s.Set {
				return fmt.Errorf("sheet for set %d needs tile ID %d at cell %d", s.Set, c.TileID, i)
			}
			if c.Palette > 1 || !slices.Contains(orientations[:], c.Transform) {
				return fmt.Errorf("invalid palette or transform at sheet cell %d in set %d", i, s.Set)
			}
		}
	}
	return nil
}
