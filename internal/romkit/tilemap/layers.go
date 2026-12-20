package tilemap

import (
	"errors"
	"fmt"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Properties is the static environmental bitset for one cell.
type Properties uint16

const (
	Solid Properties = 1 << iota
	OneWay
	Hazard
	DeathZone
	Ladder
	Water
	Slippery
	Slow
	ConveyorLeft
	ConveyorRight
	Bounce
	Destructible
	validProperties = (Destructible << 1) - 1
)

// EnvironmentCell stores gameplay properties independently of artwork.
type EnvironmentCell struct {
	Properties Properties `json:"properties,omitempty"`
}

// Placement is an editable entity record. The game owns its runtime state.
type Placement struct {
	DefinitionID string `json:"definition"`
	ID           string `json:"id"`
	Type         Object `json:"type"`
	Row          int    `json:"row"`
	Column       int    `json:"column"`
}

// Layers are the editable data for a single Mode 4 screen.
type Layers struct {
	Visual      [][]Cell
	Scenery     [][]*Cell
	Environment [][]EnvironmentCell
	Placements  []Placement
}

func newGrid[T any]() [][]T {
	grid := make([][]T, Rows)
	for row := range grid {
		grid[row] = make([]T, Columns)
	}
	return grid
}

func NewLayers() Layers {
	return Layers{Visual: newGrid[Cell](), Scenery: newGrid[*Cell](), Environment: newGrid[EnvironmentCell]()}
}

func validateGrid[T any](grid [][]T, name string) error {
	if len(grid) != Rows {
		return fmt.Errorf("%s must have %d rows", name, Rows)
	}
	for row, cells := range grid {
		if len(cells) != Columns {
			return fmt.Errorf("%s row %d must have %d columns", name, row, Columns)
		}
	}
	return nil
}

// LoadLayers copies the authored layers without changing their input slices.
func LoadLayers(visual [][]Cell, scenery [][]*Cell, environment [][]EnvironmentCell, placements []Placement) (Layers, error) {
	if err := validateGrid(visual, "tilemap"); err != nil {
		return Layers{}, err
	}
	if scenery != nil {
		if err := validateGrid(scenery, "scenery"); err != nil {
			return Layers{}, err
		}
	}
	if environment != nil {
		if err := validateGrid(environment, "environment"); err != nil {
			return Layers{}, err
		}
	}
	layers := NewLayers()
	layers.Placements = slices.Clone(placements)
	for row, cells := range visual {
		for column, cell := range cells {
			var env EnvironmentCell
			if environment != nil {
				env = environment[row][column]
			}
			if env.Properties&^validProperties != 0 || env.Properties&ConveyorLeft != 0 && env.Properties&ConveyorRight != 0 {
				return Layers{}, fmt.Errorf("environment cell (%d, %d) has invalid property bits", row, column)
			}
			if scenery != nil && scenery[row][column] != nil {
				copy := *scenery[row][column]
				layers.Scenery[row][column] = &copy
			}
			layers.Visual[row][column] = cell
			layers.Environment[row][column] = env
		}
	}
	if err := layers.ValidatePlacements(); err != nil {
		return Layers{}, err
	}
	return layers, nil
}

func (layers Layers) ValidatePlacements() error {
	ids := make(map[string]bool)
	pickups := make(map[int]bool)
	spawn := false
	for _, entry := range layers.Placements {
		if entry.ID == "" || ids[entry.ID] {
			return fmt.Errorf("missing or duplicate entity ID %q", entry.ID)
		}
		ids[entry.ID] = true
		if entry.Row < 0 || entry.Row >= Rows || entry.Column < 0 || entry.Column >= Columns {
			return fmt.Errorf("entity %q is outside the room at (%d, %d)", entry.ID, entry.Row, entry.Column)
		}
		if layers.Environment[entry.Row][entry.Column].Properties&Solid != 0 {
			return fmt.Errorf("entity %q cannot occupy solid cell (%d, %d)", entry.ID, entry.Row, entry.Column)
		}
		index := entry.Row*Columns + entry.Column
		switch entry.Type {
		case Spawn:
			if spawn {
				return fmt.Errorf("room can have only one player spawn")
			}
			spawn = true
		case Pickup:
			if pickups[index] {
				return fmt.Errorf("cell (%d, %d) has more than one pickup", entry.Row, entry.Column)
			}
			pickups[index] = true
		default:
			return fmt.Errorf("entity %q has unknown type %q", entry.ID, entry.Type)
		}
	}
	return nil
}

func artwork(cell Cell, tiles []tile.Tile) (tile.Tile, error) {
	if cell.TileID != 0 {
		return tile.Tile{}, fmt.Errorf("has unresolved tile ID %d", cell.TileID)
	}
	limit := len(tiles)
	if cell.Tile < 0 || cell.Tile >= limit {
		return tile.Tile{}, fmt.Errorf("references tile %d, outside range [0, %d)", cell.Tile, limit)
	}
	if cell.Palette > 1 {
		return tile.Tile{}, fmt.Errorf("has palette %d, want 0 or 1", cell.Palette)
	}
	for _, transform := range orientations {
		if transform == cell.Transform {
			return transform.Apply(tiles[cell.Tile]), nil
		}
	}
	return tile.Tile{}, fmt.Errorf("has unknown transform %q", cell.Transform)
}

// ErrPaletteConflict means neither bank can represent a flattened cell.
var ErrPaletteConflict = errors.New("visual and scenery colors cannot share one SMS palette bank")

// Composite returns the pattern and palette of the flattened background cell.
func Composite(base Cell, scenery *Cell, tiles []tile.Tile, palettes tile.PalettePair) (tile.Tile, uint8, error) {
	background, err := artwork(base, tiles)
	if err != nil || scenery == nil {
		return background, base.Palette, err
	}
	foreground, err := artwork(*scenery, tiles)
	if err != nil {
		return tile.Tile{}, 0, fmt.Errorf("scenery %w", err)
	}
	// Prefer an exact index in either bank before looking for an equivalent
	// nonzero color in a different position of the generated pattern.
	for _, allowMatch := range [...]bool{false, true} {
		for _, bank := range [...]uint8{scenery.Palette, base.Palette} {
			if pattern, ok := compositeInBank(background, foreground, base.Palette, scenery.Palette, bank, palettes, allowMatch); ok {
				return pattern, bank, nil
			}
		}
	}
	return tile.Tile{}, 0, ErrPaletteConflict
}

func compositeInBank(base, overlay tile.Tile, baseBank, overlayBank, bank uint8, palettes tile.PalettePair, allowMatch bool) (tile.Tile, bool) {
	var result tile.Tile
	for i, color := range overlay {
		sourceBank := overlayBank
		if color == 0 {
			color, sourceBank = base[i], baseBank
		}
		if sourceBank != bank && palettes[sourceBank][color] != palettes[bank][color] {
			value := palettes[sourceBank][color]
			if !allowMatch || color == 0 {
				return tile.Tile{}, false
			}
			match := slices.Index(palettes[bank][1:], value)
			if match < 0 {
				return tile.Tile{}, false
			}
			color = byte(match + 1)
		}
		result[i] = color
	}
	return result, true
}

// EncodeBackground flattens authored artwork within the Mode 4 pattern budget.
func (layers Layers) EncodeBackground(tiles []tile.Tile, palettes tile.PalettePair) ([]byte, []tile.Tile, error) {
	return layers.EncodeSharedBackground(tiles, len(tiles), palettes)
}

// EncodeSharedBackground reuses patterns generated for earlier rooms, while
// restricting authored cell references to the original tile library.
func (layers Layers) EncodeSharedBackground(tiles []tile.Tile, authored int, palettes tile.PalettePair) ([]byte, []tile.Tile, error) {
	return layers.encodeBackground(tiles, authored, palettes, nil, false)
}

// EncodeProjectBackground enables additional flip reuse only for patterns
// owned by sets that explicitly opted in. Extra slots may belong to prior rooms.
func (layers Layers) EncodeProjectBackground(project tile.Project, palettes tile.PalettePair) ([]byte, []tile.Tile, error) {
	return layers.projectBackground(project, palettes, false)
}

// PlanBackground runs the same transforms and compositing as export without
// emitting name-table words. Drafts can exceed the hardware pattern budget.
func (layers Layers) PlanBackground(project tile.Project, palettes tile.PalettePair) ([]tile.Tile, error) {
	_, extra, err := layers.projectBackground(project, palettes, true)
	return extra, err
}

func (layers Layers) projectBackground(project tile.Project, palettes tile.PalettePair, plan bool) ([]byte, []tile.Tile, error) {
	if project.Catalog == nil {
		return layers.encodeBackground(project.Tiles, len(project.Tiles), palettes, nil, plan)
	}
	sets := make(map[tile.SetID]bool)
	for _, sheet := range project.Catalog.Sheets {
		sets[sheet.Set] = sheet.Optimize
	}
	var optimized map[int]bool
	if len(sets) > 0 {
		optimized = make(map[int]bool)
		for slot, entry := range project.Catalog.Slots {
			if sets[entry.Set] {
				optimized[slot] = true
			}
		}
	}
	return layers.encodeBackground(project.Tiles, len(project.Catalog.Slots), palettes, optimized, plan)
}

func (layers Layers) encodeBackground(tiles []tile.Tile, authored int, palettes tile.PalettePair, optimized map[int]bool, plan bool) ([]byte, []tile.Tile, error) {
	if authored < 0 || authored > len(tiles) {
		return nil, nil, fmt.Errorf("invalid authored pattern count %d", authored)
	}
	rows := newGrid[Cell]()
	patterns := make(map[tile.Tile]int)
	limit := len(tiles)
	if !plan {
		limit = min(limit, PatternLimit)
		authored = min(authored, limit)
	}
	for i, pattern := range tiles[:limit] {
		if _, ok := patterns[pattern]; !ok {
			patterns[pattern] = i
		}
	}
	var generated []tile.Tile
	for row, cells := range layers.Visual {
		for column, base := range cells {
			scenery := layers.Scenery[row][column]
			if scenery == nil {
				if _, err := artwork(base, tiles[:authored]); err != nil {
					return nil, nil, fmt.Errorf("tilemap cell (%d, %d) %w", row, column, err)
				}
				rows[row][column] = base
				continue
			}
			pattern, palette, err := Composite(base, scenery, tiles[:authored], palettes)
			if err != nil {
				return nil, nil, fmt.Errorf("tilemap cell (%d, %d): %w", row, column, err)
			}
			index, transform, ok := tile.MatchFlips(patterns, pattern)
			if !ok {
				index = len(tiles) + len(generated)
				if !plan && index >= PatternLimit {
					return nil, nil, fmt.Errorf("tilemap cell (%d, %d) needs a composite pattern but all %d background slots are occupied", row, column, PatternLimit)
				}
				patterns[pattern] = index
				generated = append(generated, pattern)
			}
			rows[row][column] = Cell{Tile: index, Transform: transform, Palette: palette, Priority: base.Priority || scenery.Priority}
		}
	}
	allTiles := tiles
	if len(generated) != 0 {
		allTiles = append(append([]tile.Tile(nil), tiles...), generated...)
	}
	data, rotated, err := encode(rows, allTiles, optimized, plan)
	if err != nil {
		return nil, nil, err
	}
	return data, append(generated, rotated...), nil
}
