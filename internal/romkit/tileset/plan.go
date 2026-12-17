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
	Stored    int                      `json:"storedPatterns,omitempty"`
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
	colors, used := s.Palettes()
	if where != nil {
		for _, cell := range s.Cells {
			bank := cell.Palette
			for _, ink := range s.Patterns[cell.Pattern] {
				if pair[bank][ink] != colors[bank][ink] {
					return Plan{}, fmt.Errorf("palette conflict in slot %d at index %X", bank, ink)
				}
			}
		}
	}
	p = p.Clone()
	budget, err := m.BackgroundUsage()
	if err != nil {
		return Plan{}, err
	}
	sheet, created, err := s.install(&p, p.HasMovableTail() || len(s.Patterns) > budget.Remaining || len(p.Tiles)+len(s.Patterns) > tilemap.PatternLimit)
	if err != nil {
		return Plan{}, err
	}
	if !created {
		for _, set := range p.Catalog.Sets {
			if set.ID != sheet.Set {
				continue
			}
			saved, err := m.Palettes.ArtworkPair(set)
			if err != nil {
				return Plan{}, err
			}
			for slot, required := range used {
				if (required || s.OtherPalette != nil) && saved[slot] != colors[slot] {
					return Plan{}, fmt.Errorf("palette conflict in slot %d for %s", slot, s.Name)
				}
			}
		}
	} else {
		ids := [2]tile.PaletteID(m.Palettes.Slots)
		if s.LibraryID == "" {
			for slot, required := range used {
				if required && pair[slot] != colors[slot] {
					return Plan{}, fmt.Errorf("palette conflict in slot %d", slot)
				}
			}
		} else {
			next, local, err := m.Palettes.WithArtwork(s.Name, colors)
			if err != nil {
				return Plan{}, err
			}
			ids = local
			m.Palettes = &next
		}
		for i, set := range p.Catalog.Sets {
			if set.ID == sheet.Set {
				p.Catalog.Sets[i].PaletteIDs = ids
			}
		}
	}
	plan.SetID = sheet.Set
	plan.Stored = len(sheet.Stored)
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
	var positions []int
	if where != nil {
		for i := range sheet.Cells {
			positions = append(positions, i)
		}
	}
	return plan.validate(m, sheet, positions)
}

// PlanRegion previews a rectangular part of a saved sheet without reinstalling
// its patterns or treating the selection as a new set.
func PlanRegion(m rombuild.Manifest, id tile.SetID, region image.Rectangle, where Placement) (Plan, error) {
	return PlanSelection(m, id, region, nil, where)
}

// PlanSelection preserves source offsets and skips gaps in a sparse selection.
func PlanSelection(m rombuild.Manifest, id tile.SetID, region image.Rectangle, mask map[image.Point]bool, where Placement) (Plan, error) {
	p, _, err := m.Graphics()
	if err != nil {
		return Plan{}, err
	}
	s, ok := p.SheetFor(id)
	if !ok || region.Empty() || !region.In(image.Rect(0, 0, s.Columns, s.Rows)) {
		return Plan{}, fmt.Errorf("invalid sheet selection")
	}
	block := tile.Sheet{Set: id, Columns: region.Dx(), Rows: region.Dy()}
	var positions []int
	for y := region.Min.Y; y < region.Max.Y; y++ {
		start := y*s.Columns + region.Min.X
		end := start + region.Dx()
		if start < len(s.Cells) {
			for i := start; i < min(end, len(s.Cells)); i++ {
				var c tile.SheetCell
				if mask == nil || mask[image.Pt(i%s.Columns, y)] {
					c = s.Cells[i]
					positions = append(positions, i)
				}
				block.Cells = append(block.Cells, c)
			}
		}
	}
	if len(positions) == 0 {
		return Plan{}, fmt.Errorf("selection has no tiles")
	}
	plan := Plan{SetID: id, Placement: &where, Reused: len(positions), Stored: len(s.Stored)}
	return plan.validate(m, block, positions)
}

func (plan Plan) validate(m rombuild.Manifest, sheet tile.Sheet, positions []int) (Plan, error) {
	if plan.Placement != nil {
		p, _, err := m.Graphics()
		if err != nil {
			return Plan{}, err
		}
		p, err = p.PlacementDraft(sheet.Set, positions)
		if err != nil {
			return Plan{}, err
		}
		m.Tiles = &tile.Patterns{Tiles: p.Tiles, Catalog: p.Catalog}
		updated, _ := p.SheetFor(sheet.Set)
		plan.Stored = len(updated.Stored)
		sheet.Cells = slices.Clone(sheet.Cells)
		j := 0
		for i, c := range sheet.Cells {
			if c.TileID != 0 {
				sheet.Cells[i] = updated.Cells[positions[j]]
				j++
			}
		}
		plan.Changes, err = place(&m, sheet, *plan.Placement)
		if err != nil {
			return Plan{}, err
		}
		if err := m.ValidateWorkspace(); err != nil {
			return Plan{}, err
		}
	} else if err := m.ValidateArtwork(); err != nil {
		return Plan{}, err
	}
	budget, err := m.BackgroundUsage()
	if err != nil {
		return Plan{}, err
	}
	plan.Budget = budget
	plan.Manifest = m
	return plan, nil
}

func (s Set) install(p *tile.Project, deferred bool) (tile.Sheet, bool, error) {
	for _, set := range p.Catalog.Sets {
		if !strings.EqualFold(set.Name, s.Name) {
			continue
		}
		for _, sheet := range p.Catalog.Sheets {
			if sheet.Set != set.ID || sheet.Rows != s.Rows || sheet.Padding != s.Padding || sheet.Columns != s.Columns || sheet.Optimize != s.Optimize || set.PreviewPaletteIDs != s.Previews {
				continue
			}
			// Publication may replace a private pattern with a flipped match.
			// Compare the displayed ink indices in each position.
			displayed, err := p.SheetPixels(set.ID)
			if err != nil {
				return tile.Sheet{}, false, err
			}
			same := slices.Equal(sheet.Groups, s.Groups)
			for i, c := range sheet.Cells {
				other := s.Cells[i]
				if c.Palette != other.Palette || displayed[i] != other.Transform.Apply(s.Patterns[other.Pattern]) {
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
	if deferred {
		sheet, err := p.StoreSet(tile.TileSet{Name: s.Name, PreviewPaletteIDs: s.Previews, LibraryID: s.LibraryID}, s.Patterns)
		if err != nil {
			return tile.Sheet{}, false, err
		}
		sheet.Columns, sheet.Rows, sheet.Padding, sheet.Optimize = s.Columns, s.Rows, s.Padding, s.Optimize
		sheet.Groups = slices.Clone(s.Groups)
		for _, c := range s.Cells {
			sheet.Cells = append(sheet.Cells, tile.SheetCell{TileID: sheet.Stored[c.Pattern].ID, Transform: c.Transform, Palette: c.Palette})
		}
		p.Catalog.Sheets = append(p.Catalog.Sheets, sheet)
		return sheet, true, nil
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
	return s.attachSheet(p, first), true, nil
}

func (s Set) attachSheet(p *tile.Project, first int) tile.Sheet {
	sheet := s.Layout.Sheet(p.Catalog.Slots[first:])
	p.Catalog.Sheets = append(p.Catalog.Sheets, sheet)
	return sheet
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
		if c.TileID == 0 {
			continue
		}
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
