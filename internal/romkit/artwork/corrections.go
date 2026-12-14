package artwork

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Correction addresses a displayed sheet pixel after conversion. Shared
// changes affect all occurrences of its representative in this sheet.
type Correction struct {
	Pixel
	Scope string `json:"scope"`
}

func (r *Result) correct() error {
	if len(r.Recipe.Corrections) == 0 {
		return nil
	}
	var addresses tile.Tile
	for i := range addresses {
		addresses[i] = byte(i)
	}
	local, shared := map[int]byte{}, map[int]byte{}
	cols := r.Recipe.Columns
	for _, edit := range r.Recipe.Corrections {
		x, y := edit.X, edit.Y
		if x < 0 || x >= cols*8 || y < 0 || y >= r.Recipe.Rows*8 || edit.Index >= tile.Colors {
			return fmt.Errorf("invalid correction at (%d,%d)", x, y)
		}
		pos := y/8*cols + x/8
		pixel := y%8*8 + x%8
		changes, key := local, pos*64+pixel
		switch edit.Scope {
		case "local":
		case "shared":
			c := r.Cells[pos]
			changes, key = shared, c.Pattern*64+int(c.Transform.Apply(addresses)[pixel])
		default:
			return fmt.Errorf("correction at (%d,%d) needs local or shared scope", x, y)
		}
		if value, ok := changes[key]; ok && value != edit.Index {
			return fmt.Errorf("conflicting %s corrections at (%d,%d)", edit.Scope, x, y)
		}
		changes[key] = edit.Index
	}
	for key, value := range shared {
		r.Patterns[key/64][key%64] = value
	}
	index := newPatternIndex(r.Recipe.Optimize)
	var patterns []tile.Tile
	for i, c := range r.Cells {
		pattern := c.Transform.Apply(r.Patterns[c.Pattern])
		for j := range pattern {
			if v, ok := local[i*64+j]; ok {
				pattern[j] = v
			}
		}
		cell, added := index.lookup(pattern, len(patterns))
		if added {
			if len(patterns) >= tile.MaxTiles {
				return fmt.Errorf("corrections exceed %d editable patterns", tile.MaxTiles)
			}
			patterns = append(patterns, pattern)
		}
		cell.Palette = c.Palette
		r.Cells[i] = cell
	}
	r.Patterns = patterns
	r.Usage = index.usage(len(r.Cells), len(patterns))
	return nil
}
