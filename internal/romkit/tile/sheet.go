package tile

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
)

// MaxSheetCells limits a sheet's rectangular area, including trailing padding.
const MaxSheetCells = 1 << 16

// ValidSheetSize checks the area without overflowing on large dimensions.
func ValidSheetSize(columns, rows int) bool {
	return columns > 0 && rows > 0 && columns <= MaxSheetCells/rows
}

// Sheet preserves the original artwork independently of hardware slot order.
// Cells are in row-major order and refer only to patterns in this set.
type Sheet struct {
	Stored   []StoredPattern `json:"stored,omitempty"`
	Optimize bool            `json:"optimize,omitempty"`
	Set      SetID           `json:"set"`
	Columns  int             `json:"columns"`
	Rows     int             `json:"rows"`
	Padding  int             `json:"padding,omitempty"` // Empty trailing cells, never pattern references.
	Cells    []SheetCell     `json:"cells"`
	Groups   []SheetGroup    `json:"groups,omitempty"`
}

// SheetGroup names a rectangle in tile coordinates, relative to the saved
// sheet. IDs are local to the sheet and independent of pattern or slot IDs.
type SheetGroup struct {
	PoseOnly bool   `json:"poseOnly,omitempty"`
	ID       uint64 `json:"id"`
	Name     string `json:"name"`
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Width    int    `json:"width"`
	Height   int    `json:"height"`
}

// DuplicateGroupName identifies the existing group that conflicts with a proposed name.
type DuplicateGroupName string

func (DuplicateGroupName) Error() string {
	return "a group with that name already exists in this tile set"
}

// ValidateGroups allows overlapping rectangles and blank tiles. Trailing
// padding is outside the artwork. Whole set is always implicit.
func ValidateGroups(groups []SheetGroup, columns, rows, padding int) error {
	ids := make(map[uint64]bool)
	names := make(map[string]string)
	for _, g := range groups {
		name := strings.ToLower(strings.TrimSpace(g.Name))
		switch {
		case name == "":
			return fmt.Errorf("enter a group name")
		case name == "whole set":
			return fmt.Errorf("Whole set is reserved. Choose another group name")
		case names[name] != "":
			return DuplicateGroupName(names[name])
		case g.ID == 0 || ids[g.ID] || strings.ContainsFunc(g.Name, unicode.IsControl):
			return fmt.Errorf("invalid or duplicate sheet group %d (%q)", g.ID, g.Name)
		}
		if g.X < 0 || g.Y < 0 || g.Width <= 0 || g.Height <= 0 ||
			g.Width > columns-g.X || g.Height > rows-g.Y ||
			(g.Y+g.Height == rows && g.X+g.Width > columns-padding) {
			return fmt.Errorf("group %q must fit inside the sheet without padding", g.Name)
		}
		ids[g.ID], names[name] = true, g.Name
	}
	return nil
}

// StoredPattern has a project identity but occupies no hardware slot.
type StoredPattern struct {
	SheetOnly bool   `json:"sheetOnly,omitempty"`
	ID        TileID `json:"id"`
	Pixels    Tile   `json:"pixels"`
}

type SheetCell struct {
	TileID    TileID    `json:"tileId"`
	Transform Transform `json:"transform,omitempty"`
	Palette   byte      `json:"palette"`
}

func (s Sheet) clone() Sheet {
	s.Stored = slices.Clone(s.Stored)
	s.Cells = slices.Clone(s.Cells)
	s.Groups = slices.Clone(s.Groups)
	return s
}

func (catalog *Catalog) validateSheets(ids map[TileID]SetID) error {
	seen := make(map[SetID]bool)
	for _, s := range catalog.Sheets {
		if s.Set == 0 || seen[s.Set] || !ValidSheetSize(s.Columns, s.Rows) || s.Padding < 0 || s.Padding >= s.Columns || len(s.Cells) != s.Rows*s.Columns-s.Padding {
			return fmt.Errorf("invalid or duplicate sheet for set %d", s.Set)
		}
		seen[s.Set] = true
		if err := ValidateGroups(s.Groups, s.Columns, s.Rows, s.Padding); err != nil {
			return err
		}
		if !slices.ContainsFunc(catalog.Sets, func(set TileSet) bool { return set.ID == s.Set }) || len(s.Stored) > MaxSheetCells {
			return fmt.Errorf("invalid sheet set %d", s.Set)
		}
		for _, p := range s.Stored {
			if p.ID == 0 || p.ID >= catalog.NextID || ids[p.ID] != 0 || slices.Max(p.Pixels[:]) >= Colors {
				return fmt.Errorf("invalid stored pattern %d", p.ID)
			}
			ids[p.ID] = s.Set
		}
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
