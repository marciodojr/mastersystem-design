// Package tilemap encodes a single visible Mode 4 background.
package tilemap

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"slices"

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

type Transform string

const (
	Identity         Transform = ""
	FlipHorizontal   Transform = "flip-horizontal"
	FlipVertical     Transform = "flip-vertical"
	Rotate90         Transform = "rotate-90"
	Rotate180        Transform = "rotate-180"
	Rotate270        Transform = "rotate-270"
	FlipDiagonal     Transform = "flip-diagonal"
	FlipAntidiagonal Transform = "flip-antidiagonal"
)

// Orientations are ordered by clockwise quarter turns, first without a
// reflection and then with a horizontal reflection applied before rotation.
var orientations = []Transform{
	Identity, Rotate90, Rotate180, Rotate270,
	FlipHorizontal, FlipAntidiagonal, FlipVertical, FlipDiagonal,
}

// Then applies next to the already transformed tile.
func (transform Transform) Then(next Transform) Transform {
	current := slices.Index(orientations, transform)
	operation := slices.Index(orientations, next)
	turns := current % 4
	if operation >= 4 {
		turns = -turns
	}
	reflection := (current ^ operation) & 4
	rotation := (operation%4 + turns + 4) % 4
	return orientations[reflection+rotation]
}

// Cell references a pattern by slot in memory or by ID in a saved workspace.
type Cell struct {
	Tile        int
	TileID      tile.TileID
	Transform   Transform
	Palette     uint8
	Priority    bool
	Solid       bool
	Object      Object
	PickupFront bool
}

type cellFields struct {
	Tile        *int         `json:"tile,omitempty"`
	TileID      *tile.TileID `json:"tileId,omitempty"`
	Transform   Transform    `json:"transform,omitempty"`
	Palette     uint8        `json:"palette,omitempty"`
	Priority    bool         `json:"priority,omitempty"`
	Solid       bool         `json:"solid,omitempty"`
	Object      Object       `json:"object,omitempty"`
	PickupFront bool         `json:"pickupFront,omitempty"`
}

func (cell Cell) MarshalJSON() ([]byte, error) {
	if cell.TileID == 0 && cell.Transform == Identity && cell.Palette == 0 && !cell.Priority && !cell.Solid && cell.Object == NoObject && !cell.PickupFront {
		return json.Marshal(cell.Tile)
	}
	fields := cellFields{
		Transform: cell.Transform, Palette: cell.Palette, Priority: cell.Priority,
		Solid: cell.Solid, Object: cell.Object, PickupFront: cell.PickupFront,
	}
	if cell.TileID != 0 {
		fields.TileID = &cell.TileID
	} else {
		fields.Tile = &cell.Tile
	}
	return json.Marshal(fields)
}

func (cell *Cell) UnmarshalJSON(data []byte) error {
	data = bytes.TrimSpace(data)
	if len(data) > 0 && data[0] == '{' {
		var fields cellFields
		decoder := json.NewDecoder(bytes.NewReader(data))
		decoder.DisallowUnknownFields()
		if err := decoder.Decode(&fields); err != nil {
			return err
		}
		if (fields.Tile == nil) == (fields.TileID == nil) {
			return fmt.Errorf("tilemap cell requires exactly one of tile or tileId")
		}
		if fields.TileID != nil && *fields.TileID == 0 {
			return fmt.Errorf("tilemap cell requires a positive tile ID")
		}
		*cell = Cell{Transform: fields.Transform, Palette: fields.Palette, Priority: fields.Priority, Solid: fields.Solid, Object: fields.Object, PickupFront: fields.PickupFront}
		if fields.TileID != nil {
			cell.TileID = *fields.TileID
		} else {
			cell.Tile = *fields.Tile
		}
		return nil
	}
	var index *int
	if err := json.Unmarshal(data, &index); err != nil {
		return err
	}
	if index == nil {
		return fmt.Errorf("tilemap cell requires a tile index")
	}
	*cell = Cell{Tile: *index}
	return nil
}

// Apply returns the pattern as drawn with the transform.
func (transform Transform) Apply(pattern tile.Tile) tile.Tile {
	if transform == Identity {
		return pattern
	}
	const edge = tile.Side - 1
	var result tile.Tile
	for y := range tile.Side {
		for x := range tile.Side {
			sx, sy := x, y
			switch transform {
			case FlipHorizontal:
				sx = edge - x
			case FlipVertical:
				sy = edge - y
			case Rotate90:
				sx, sy = y, edge-x
			case Rotate180:
				sx, sy = edge-x, edge-y
			case Rotate270:
				sx, sy = edge-y, x
			case FlipDiagonal:
				sx, sy = y, x
			case FlipAntidiagonal:
				sx, sy = edge-y, edge-x
			}
			result[y*tile.Side+x] = pattern[sy*tile.Side+sx]
		}
	}
	return result
}

// Encode returns the name table and any new patterns to append to the tile export.
func Encode(rows [][]Cell, tiles []tile.Tile) ([]byte, []tile.Tile, error) {
	if len(rows) != Rows {
		return nil, nil, fmt.Errorf("tilemap must have %d rows", Rows)
	}
	data := make([]byte, 0, Size)
	limit := min(len(tiles), PatternLimit)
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
			if err := validateObject(cell.Solid, EntityCell{cell.Object, cell.PickupFront}); err != nil {
				return nil, nil, fmt.Errorf("tilemap cell (%d, %d): %w", row, column, err)
			}
			if cell.TileID != 0 {
				return nil, nil, fmt.Errorf("tilemap cell (%d, %d) has unresolved tile ID %d", row, column, cell.TileID)
			}
			index := cell.Tile
			if index < 0 || index >= limit {
				return nil, nil, fmt.Errorf("tilemap cell (%d, %d) references tile %d, outside range [0, %d)", row, column, index, limit)
			}
			var flags uint16
			switch cell.Transform {
			case Identity:
			case FlipHorizontal:
				flags = horizontalFlag
			case FlipVertical:
				flags = verticalFlag
			case Rotate180:
				flags = horizontalFlag | verticalFlag
			case Rotate90, Rotate270, FlipDiagonal, FlipAntidiagonal:
				base := Rotate90
				if cell.Transform == FlipDiagonal || cell.Transform == FlipAntidiagonal {
					base = FlipDiagonal
				}
				pattern := base.Apply(tiles[index])
				if cell.Transform != base {
					flags = horizontalFlag | verticalFlag
				}
				if existing, ok := patterns[pattern]; ok {
					index = existing
				} else if existing, ok := patterns[Rotate180.Apply(pattern)]; ok {
					index = existing
					flags ^= horizontalFlag | verticalFlag
				} else {
					index = len(tiles) + len(generated)
					if index >= PatternLimit {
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
			data = binary.LittleEndian.AppendUint16(data, uint16(index)|flags)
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

// Palette1 resolves an optional alternate palette against the primary palette.
func Palette1(primary [tile.Colors]byte, colors []int) ([tile.Colors]byte, error) {
	if colors == nil {
		return primary, nil
	}
	if len(colors) != tile.Colors {
		return primary, fmt.Errorf("tilemapPalette must have %d colors", tile.Colors)
	}
	for i, value := range colors {
		if value < 0 || value > 0x3f {
			return primary, fmt.Errorf("tilemapPalette color %d is outside 0–63", i)
		}
		primary[i] = byte(value)
	}
	return primary, nil
}
