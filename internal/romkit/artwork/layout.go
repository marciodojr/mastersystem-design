package artwork

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"slices"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// LayoutPalette rejects partial arrays instead of silently padding them with black.
type LayoutPalette [tile.Colors]byte

func (p *LayoutPalette) UnmarshalJSON(data []byte) error {
	var colors []*byte
	if err := json.Unmarshal(data, &colors); err != nil || len(colors) != tile.Colors {
		return fmt.Errorf("layout needs %d palette entries", tile.Colors)
	}
	for i, c := range colors {
		if c == nil || *c > 63 {
			return fmt.Errorf("invalid palette color %d", i)
		}
		p[i] = *c
	}
	return nil
}

// Layout travels alongside an unchanged library snapshot. Pattern numbers
// follow the published set's order, independently of destination IDs.
type Layout struct {
	Name     string `json:"name"`
	Columns  int    `json:"columns"`
	Rows     int    `json:"rows"`
	Optimize bool   `json:"optimize"`
	// Palette belongs to the first cell's slot, including slot 1-only sheets.
	Palette      LayoutPalette     `json:"palette"`
	OtherPalette *LayoutPalette    `json:"otherPalette,omitempty"`
	Padding      int               `json:"padding,omitempty"`
	Cells        []Cell            `json:"cells"`
	Groups       []tile.SheetGroup `json:"groups,omitempty"`
	Digest       string            `json:"patternSHA256"`
}

func PatternDigest(patterns []tile.Tile) string {
	h := sha256.New()
	for _, p := range patterns {
		h.Write(p[:])
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func (s Layout) Validate(patterns []tile.Tile) error {
	if s.Columns < 1 || s.Rows < 1 || s.Columns > 65536/s.Rows || s.Padding < 0 || s.Padding >= s.Columns || len(s.Cells) != s.Columns*s.Rows-s.Padding || len(patterns) == 0 || s.Digest != PatternDigest(patterns) {
		return fmt.Errorf("invalid layout dimensions or pattern digest mismatch")
	}
	if len(patterns) > 65536 || slices.Max(s.Palette[:]) > 63 || (s.OtherPalette != nil && slices.Max(s.OtherPalette[:]) > 63) {
		return fmt.Errorf("invalid sheet patterns or palette")
	}
	for _, p := range patterns {
		if slices.Max(p[:]) >= tile.Colors {
			return fmt.Errorf("invalid sheet pixel index")
		}
	}
	mixed := false
	transforms := tile.Orientations()
	for i, c := range s.Cells {
		if c.Pattern < 0 || c.Pattern >= len(patterns) || c.Palette > 1 || !slices.Contains(transforms[:], c.Transform) {
			return fmt.Errorf("invalid pattern, palette or transform at cell %d", i)
		}
		mixed = mixed || c.Palette != s.Cells[0].Palette
	}
	if mixed != (s.OtherPalette != nil) {
		return fmt.Errorf("provide otherPalette exactly when both palette slots are used")
	}
	return tile.ValidateGroups(s.Groups, s.Columns, s.Rows, s.Padding)
}

// Palettes returns the colors and occupied slots of a validated layout.
func (s Layout) Palettes() (tile.PalettePair, [2]bool) {
	var pair tile.PalettePair
	var used [2]bool
	slot := s.Cells[0].Palette
	pair[slot], used[slot] = s.Palette, true
	if s.OtherPalette != nil {
		pair[1-slot], used[1-slot] = *s.OtherPalette, true
	}
	return pair, used
}

// SheetLayout translates the IDs of a validated sheet into the published
// pattern order. Group rectangles already use sheet-local coordinates.
func SheetLayout(p tile.Project, sheet tile.Sheet, name string, pair tile.PalettePair) (Layout, []tile.Tile) {
	l := Layout{Name: name, Columns: sheet.Columns, Rows: sheet.Rows, Padding: sheet.Padding, Optimize: sheet.Optimize, Palette: pair[sheet.Cells[0].Palette], Groups: slices.Clone(sheet.Groups)}
	slots := p.AppendSetSlots(nil, sheet.Set, len(p.Tiles))
	patterns := make([]tile.Tile, 0, len(slots)+len(sheet.Stored))
	ids := make(map[tile.TileID]int, cap(patterns))
	for i, slot := range slots {
		ids[p.Catalog.Slots[slot].ID] = i
		patterns = append(patterns, p.Tiles[slot])
	}
	for _, stored := range sheet.Stored {
		ids[stored.ID] = len(patterns)
		patterns = append(patterns, stored.Pixels)
	}
	for _, c := range sheet.Cells {
		if c.Palette != sheet.Cells[0].Palette && l.OtherPalette == nil {
			other := LayoutPalette(pair[c.Palette])
			l.OtherPalette = &other
		}
		l.Cells = append(l.Cells, Cell{Pattern: ids[c.TileID], Transform: c.Transform, Palette: c.Palette})
	}
	l.Digest = PatternDigest(patterns)
	return l, patterns
}

// Sheet resolves a validated portable layout against its allocated slots.
func (l Layout) Sheet(slots []tile.TileSlot) tile.Sheet {
	sheet := tile.Sheet{Set: slots[0].Set, Columns: l.Columns, Rows: l.Rows, Padding: l.Padding, Optimize: l.Optimize, Groups: slices.Clone(l.Groups)}
	for _, c := range l.Cells {
		sheet.Cells = append(sheet.Cells, tile.SheetCell{TileID: slots[c.Pattern].ID, Transform: c.Transform, Palette: c.Palette})
	}
	return sheet
}
