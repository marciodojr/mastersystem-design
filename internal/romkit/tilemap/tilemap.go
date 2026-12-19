// Package tilemap encodes a single visible Mode 4 background.
package tilemap

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const (
	Rows         = 24
	Columns      = 32
	Size         = Rows * Columns * 2
	PatternLimit = 448

	horizontalFlag = 1 << 9
	verticalFlag   = 1 << 10
	paletteFlag    = 1 << 11
	priorityFlag   = 1 << 12
)

type Transform = tile.Transform

const (
	Identity         = tile.Identity
	FlipHorizontal   = tile.FlipHorizontal
	FlipVertical     = tile.FlipVertical
	Rotate90         = tile.Rotate90
	Rotate180        = tile.Rotate180
	Rotate270        = tile.Rotate270
	FlipDiagonal     = tile.FlipDiagonal
	FlipAntidiagonal = tile.FlipAntidiagonal
)

var orientations = tile.Orientations()

// Cell references a pattern by slot in memory or by ID in a saved project.
type Cell struct {
	Tile      int
	TileID    tile.TileID
	Transform Transform
	Palette   uint8
	Priority  bool
}

type cellFields struct {
	TileID    tile.TileID `json:"tileId"`
	Transform Transform   `json:"transform,omitempty"`
	Palette   uint8       `json:"palette,omitempty"`
	Priority  bool        `json:"priority,omitempty"`
}

func (cell Cell) MarshalJSON() ([]byte, error) {
	if cell.TileID == 0 || cell.Tile != 0 {
		return nil, fmt.Errorf("save tilemap cells with a positive tileId instead of a slot")
	}
	return json.Marshal(cellFields{cell.TileID, cell.Transform, cell.Palette, cell.Priority})
}

func (cell *Cell) UnmarshalJSON(data []byte) error {
	var fields cellFields
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&fields); err != nil {
		return fmt.Errorf("expected a tilemap cell with a tileId: %w", err)
	}
	if fields.TileID == 0 {
		return fmt.Errorf("tilemap cell requires a positive tileId")
	}
	*cell = Cell{TileID: fields.TileID, Transform: fields.Transform, Palette: fields.Palette, Priority: fields.Priority}
	return nil
}

// Encode returns the name table and any new patterns to append to the tile export.
func Encode(rows [][]Cell, tiles []tile.Tile) ([]byte, []tile.Tile, error) {
	return encode(rows, tiles, nil, false)
}

// rotationMatch preserves the original exact/180° lookup for existing
// projects. Optimized sheets can also share quarter-turns with diagonals.
func rotationMatch(patterns map[tile.Tile]int, target tile.Tile, optimize bool) (int, uint16, bool) {
	if optimize {
		index, flip, found := tile.MatchFlips(patterns, target)
		return index, hardwareFlags(flip), found
	}
	if index, ok := patterns[target]; ok {
		return index, 0, true
	}
	index, ok := patterns[Rotate180.Apply(target)]
	return index, horizontalFlag | verticalFlag, ok
}

func hardwareFlags(t Transform) uint16 {
	switch t {
	case FlipHorizontal:
		return horizontalFlag
	case FlipVertical:
		return verticalFlag
	case Rotate180:
		return horizontalFlag | verticalFlag
	}
	return 0
}

func encode(rows [][]Cell, tiles []tile.Tile, optimized map[int]bool, plan bool) ([]byte, []tile.Tile, error) {
	if len(rows) != Rows {
		return nil, nil, fmt.Errorf("tilemap must have %d rows", Rows)
	}
	data := make([]byte, 0, Size)
	limit := len(tiles)
	if !plan {
		limit = min(limit, PatternLimit)
	}
	patterns := make(map[tile.Tile]int)
	for i, pattern := range tiles[:limit] {
		if _, exists := patterns[pattern]; !exists {
			patterns[pattern] = i
		}
	}
	var generated []tile.Tile
	for row, cells := range rows {
		if len(cells) != Columns {
			return nil, nil, fmt.Errorf("tilemap row %d must have %d columns", row, Columns)
		}
		for column, cell := range cells {
			if cell.TileID != 0 {
				return nil, nil, fmt.Errorf("tilemap cell (%d, %d) has unresolved tile ID %d", row, column, cell.TileID)
			}
			index := cell.Tile
			if index < 0 || index >= limit {
				return nil, nil, fmt.Errorf("tilemap cell (%d, %d) references tile %d, outside range [0, %d)", row, column, index, limit)
			}
			var flags uint16
			switch cell.Transform {
			case Identity, FlipHorizontal, FlipVertical, Rotate180:
				flags = hardwareFlags(cell.Transform)
			case Rotate90, Rotate270, FlipDiagonal, FlipAntidiagonal:
				base := Rotate90
				if cell.Transform == FlipDiagonal || cell.Transform == FlipAntidiagonal {
					base = FlipDiagonal
				}
				pattern := base.Apply(tiles[index])
				if cell.Transform != base {
					flags = horizontalFlag | verticalFlag
				}
				if existing, extra, ok := rotationMatch(patterns, pattern, optimized[index]); ok {
					index = existing
					flags ^= extra
				} else {
					index = len(tiles) + len(generated)
					if !plan && index >= PatternLimit {
						return nil, nil, fmt.Errorf("tilemap cell (%d, %d) needs a generated pattern but all %d background slots are occupied", row, column, PatternLimit)
					}
					patterns[pattern] = index
					generated = append(generated, pattern)
				}
			default:
				return nil, nil, fmt.Errorf("tilemap cell (%d, %d) has unknown transform %q", row, column, cell.Transform)
			}
			if cell.Palette > 1 {
				return nil, nil, fmt.Errorf("tilemap cell (%d, %d) has palette %d, want 0 or 1", row, column, cell.Palette)
			}
			if cell.Palette == 1 {
				flags |= paletteFlag
			}
			if cell.Priority {
				flags |= priorityFlag
			}
			if !plan {
				data = binary.LittleEndian.AppendUint16(data, uint16(index)|flags)
			}
		}
	}
	return data, generated, nil
}

// Validate checks the size, pattern numbers, and supported attribute bits in an exported map.
func Validate(data []byte) error {
	if len(data) != Size {
		return fmt.Errorf("tilemap must contain exactly %d bytes", Size)
	}
	for i := 0; i < len(data); i += 2 {
		word := binary.LittleEndian.Uint16(data[i:])
		if word&^uint16(horizontalFlag|verticalFlag|paletteFlag|priorityFlag) >= PatternLimit {
			return fmt.Errorf("tilemap cell (%d, %d) has invalid name-table word %#04x", i/2/Columns, i/2%Columns, word)
		}
	}
	return nil
}

// UsesPalette1 reports whether the encoded map references the second CRAM bank.
func UsesPalette1(data []byte) bool {
	for i := 1; i < len(data); i += 2 {
		if data[i]&(paletteFlag>>8) != 0 {
			return true
		}
	}
	return false
}
