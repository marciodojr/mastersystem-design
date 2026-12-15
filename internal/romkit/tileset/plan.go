package tileset

import (
	"fmt"
	"image"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type Placement struct {
	Room  string `json:"room"`
	Layer string `json:"layer"`
	X     int    `json:"x"`
	Y     int    `json:"y"`
}

type Change struct {
	X      int           `json:"x"`
	Y      int           `json:"y"`
	Before *tilemap.Cell `json:"before"`
	After  tilemap.Cell  `json:"after"`
}

type Plan struct {
	Manifest  rombuild.Manifest        `json:"-"`
	Name      string                   `json:"name"`
	SetID     tile.SetID               `json:"setId"`
	Added     int                      `json:"addedPatterns"`
	Reused    int                      `json:"reusedPatterns"`
	Placement *Placement               `json:"placement,omitempty"`
	Changes   []Change                 `json:"changes"`
	Budget    rombuild.BackgroundUsage `json:"budget"`
}

// PlanImport works on a private graphics copy and copies the selected room
// before editing. Existing names can only be reused for the same artwork.
func PlanImport(m rombuild.Manifest, s Set, where *Placement) (Plan, error) {
	plan := Plan{Name: s.Name, Placement: where, Changes: []Change{}}
	if err := s.validate(); err != nil {
		return Plan{}, err
	}
	p, pair, err := m.Graphics()
	if err != nil {
		return Plan{}, err
	}
	if p.Catalog == nil {
		return Plan{}, fmt.Errorf("project needs editable tiles and palettes")
	}
	slot := s.Cells[0].Palette
	if pair[slot] != s.Palette {
		return Plan{}, fmt.Errorf("palette conflict in slot %d: project %v, sheet %v", slot, pair[slot], s.Palette)
	}
	p = p.Clone()
	sheet, created, err := s.install(&p)
	if err != nil {
		return Plan{}, err
	}
	plan.SetID = sheet.Set
	if created {
		plan.Added = len(s.Patterns)
	}
	// Count occurrences that share patterns, ignoring unused set members.
	plan.Reused = len(sheet.Cells)
	if created {
		seen := make(map[tile.TileID]bool)
		for _, cell := range sheet.Cells {
			if !seen[cell.TileID] {
				plan.Reused--
				seen[cell.TileID] = true
			}
		}
	}
	m.Tiles = &tile.Patterns{Tiles: p.Tiles, Catalog: p.Catalog}
	return plan.validate(m, sheet)
}

// PlanRegion previews a rectangular part of a saved sheet without reinstalling
// its patterns or treating the selection as a new set.
func PlanRegion(m rombuild.Manifest, id tile.SetID, region image.Rectangle, where Placement) (Plan, error) {
	p, _, err := m.Graphics()
	if err != nil {
		return Plan{}, err
	}
	s, ok := p.SheetFor(id)
	if !ok || region.Empty() || !region.In(image.Rect(0, 0, s.Columns, s.Rows)) {
		return Plan{}, fmt.Errorf("invalid sheet selection")
	}
	block := tile.Sheet{Set: id, Columns: region.Dx(), Rows: region.Dy()}
	for y := region.Min.Y; y < region.Max.Y; y++ {
		start := y*s.Columns + region.Min.X
		end := start + region.Dx()
		if start < len(s.Cells) {
			block.Cells = append(block.Cells, s.Cells[start:min(end, len(s.Cells))]...)
		}
	}
	if len(block.Cells) == 0 {
		return Plan{}, fmt.Errorf("selection has no tiles")
	}
	plan := Plan{SetID: id, Placement: &where, Reused: len(block.Cells)}
	return plan.validate(m, block)
}

func (plan Plan) validate(m rombuild.Manifest, sheet tile.Sheet) (Plan, error) {
	var err error
	if plan.Placement != nil {
		plan.Changes, err = place(&m, sheet, *plan.Placement)
		if err != nil {
			return Plan{}, err
		}
	}
	if len(m.Tiles.Tiles) > tilemap.PatternLimit {
		return Plan{}, fmt.Errorf("%d editable patterns exceed the %d background slots", len(m.Tiles.Tiles), tilemap.PatternLimit)
	}
	if err = m.ValidateWorkspace(); err != nil {
		return Plan{}, err
	}
	plan.Budget, err = m.BackgroundUsage()
	if err != nil {
		return Plan{}, err
	}
	plan.Manifest = m
	return plan, nil
}

func (s Set) install(p *tile.Project) (tile.Sheet, bool, error) {
	for _, set := range p.Catalog.Sets {
		if !strings.EqualFold(set.Name, s.Name) {
			continue
		}
		for _, sheet := range p.Catalog.Sheets {
			if sheet.Set != set.ID || sheet.Rows != s.Rows || sheet.Padding != s.Padding || sheet.Columns != s.Columns || sheet.Optimize != s.Optimize || set.PreviewPaletteIDs != s.Previews {
				continue
			}
			ids := map[tile.TileID]tile.Tile{}
			for i, entry := range p.Catalog.Slots {
				if entry.Set == set.ID {
					ids[entry.ID] = p.Tiles[i]
				}
			}
			same := len(ids) == len(s.Patterns)
			for i, c := range sheet.Cells {
				other := s.Cells[i]
				if c.Palette != other.Palette || c.Transform != other.Transform || ids[c.TileID] != s.Patterns[other.Pattern] {
					same = false
					break
				}
			}
			if same {
				return sheet, false, nil
			}
		}
		return tile.Sheet{}, false, fmt.Errorf("set %q already exists with different artwork or layout; use a new name", s.Name)
	}
	first := len(p.Tiles)
	if err := p.CreateSet(s.Name); err != nil {
		return tile.Sheet{}, false, err
	}
	set := &p.Catalog.Sets[len(p.Catalog.Sets)-1]
	set.PreviewPaletteIDs = s.Previews
	set.LibraryID = s.LibraryID
	p.Tiles[first] = s.Patterns[0]
	if err := p.AddTiles(set.ID, s.Patterns[1:]); err != nil {
		return tile.Sheet{}, false, err
	}
	sheet := tile.Sheet{Set: set.ID, Columns: s.Columns, Rows: s.Rows, Padding: s.Padding, Optimize: s.Optimize}
	for _, c := range s.Cells {
		sheet.Cells = append(sheet.Cells, tile.SheetCell{TileID: p.Catalog.Slots[first+c.Pattern].ID, Transform: c.Transform, Palette: c.Palette})
	}
	p.Catalog.Sheets = append(p.Catalog.Sheets, sheet)
	return sheet, true, nil
}

func place(m *rombuild.Manifest, sheet tile.Sheet, w Placement) ([]Change, error) {
	if w.X < 0 || w.Y < 0 || w.X > tilemap.Columns-sheet.Columns || w.Y > tilemap.Rows-sheet.Rows {
		return nil, fmt.Errorf("placement outside 32 × 24 room")
	}
	if w.Layer != "base" && w.Layer != "scenery" {
		return nil, fmt.Errorf("layer must be base or scenery")
	}
	if m.Tilemap == nil {
		return nil, fmt.Errorf("project has no map")
	}
	visual, scenery := *m.Tilemap, m.Scenery
	room := -1
	if w.Room != m.RoomID {
		room = slices.IndexFunc(m.Rooms, func(r rombuild.Room) bool { return r.ID == w.Room })
		if room < 0 {
			return nil, fmt.Errorf("unknown room %q", w.Room)
		}
		visual, scenery = m.Rooms[room].Tilemap, m.Rooms[room].Scenery
	}
	layers, err := tilemap.LoadLayers(visual, scenery, nil, nil)
	if err != nil {
		return nil, err
	}
	changes := []Change{}
	for i, c := range sheet.Cells {
		x, y := w.X+i%sheet.Columns, w.Y+i/sheet.Columns
		old := layers.Scenery[y][x]
		if w.Layer == "base" {
			base := layers.Visual[y][x]
			old = &base
		}
		next := tilemap.Cell{TileID: c.TileID, Palette: c.Palette, Transform: c.Transform}
		if old != nil {
			next.Priority = old.Priority
			if *old == next {
				continue
			}
		}
		changes = append(changes, Change{x, y, old, next})
		if w.Layer == "base" {
			layers.Visual[y][x] = next
		} else {
			layers.Scenery[y][x] = &next
		}
	}
	if w.Layer == "base" {
		visual = layers.Visual
	} else {
		scenery = layers.Scenery
	}
	if room < 0 {
		m.Tilemap = &visual
		m.Scenery = scenery
	} else {
		m.Rooms = slices.Clone(m.Rooms)
		m.Rooms[room].Tilemap = visual
		m.Rooms[room].Scenery = scenery
	}
	return changes, nil
}
