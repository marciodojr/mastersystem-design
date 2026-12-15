// Package tileset plans non-destructive sheet imports and room placement.
package tileset

import (
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Layout travels alongside an unchanged library snapshot. Pattern numbers
// follow the published set's order, independently of destination IDs.
type Layout struct {
	Name     string            `json:"name"`
	Columns  int               `json:"columns"`
	Rows     int               `json:"rows"`
	Optimize bool              `json:"optimize"`
	Palette  [tile.Colors]byte `json:"palette"`
	Padding  int               `json:"padding,omitempty"`
	Cells    []artwork.Cell    `json:"cells"`
	Digest   string            `json:"patternSHA256"`
}

type Set struct {
	Layout
	Patterns  []tile.Tile
	Previews  [2]string
	LibraryID string
}

func digest(patterns []tile.Tile) string {
	h := sha256.New()
	for _, p := range patterns {
		h.Write(p[:])
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

func Converted(r artwork.Result) Set {
	s := Set{Layout: Layout{Name: r.Recipe.Name, Columns: r.Recipe.Columns, Rows: r.Recipe.Rows, Optimize: r.Recipe.Optimize, Palette: r.Recipe.Palette, Cells: r.Cells, Digest: digest(r.Patterns)}, Patterns: r.Patterns}
	s.Previews[r.Recipe.Slot] = r.Recipe.PreviewPaletteID
	return s
}

func (s Set) validate() error {
	if s.Columns < 1 || s.Rows < 1 || s.Columns > 65536/s.Rows || s.Padding < 0 || s.Padding >= s.Columns || len(s.Cells) != s.Columns*s.Rows-s.Padding || len(s.Patterns) == 0 || s.Digest != digest(s.Patterns) {
		return fmt.Errorf("invalid layout dimensions or pattern digest mismatch")
	}
	if len(s.Patterns) > 65536 || slices.Max(s.Palette[:]) > 63 {
		return fmt.Errorf("invalid sheet patterns or palette")
	}
	for _, p := range s.Patterns {
		if slices.Max(p[:]) >= tile.Colors {
			return fmt.Errorf("invalid sheet pixel index")
		}
	}
	transforms := tile.Orientations()
	for i, c := range s.Cells {
		if c.Pattern < 0 || c.Pattern >= len(s.Patterns) || c.Palette > 1 || c.Palette != s.Cells[0].Palette || !slices.Contains(transforms[:], c.Transform) {
			return fmt.Errorf("invalid pattern, palette or transform at cell %d", i)
		}
	}
	return nil
}

// Inspect reconstructs portable pattern numbers using current catalog order.
func Inspect(p tile.Project, pair tile.PalettePair, name string) (Set, error) {
	if err := p.Validate(); err != nil {
		return Set{}, err
	}
	if p.Catalog == nil {
		return Set{}, fmt.Errorf("project has no catalog")
	}
	for _, set := range p.Catalog.Sets {
		if !strings.EqualFold(set.Name, name) {
			continue
		}
		for _, sheet := range p.Catalog.Sheets {
			if sheet.Set != set.ID {
				continue
			}
			slots := p.AppendSetSlots(nil, set.ID, len(p.Tiles))
			ids := make(map[tile.TileID]int)
			s := Set{Layout: Layout{Name: set.Name, Columns: sheet.Columns, Rows: sheet.Rows, Padding: sheet.Padding, Optimize: sheet.Optimize, Palette: pair[sheet.Cells[0].Palette]}, Previews: set.PreviewPaletteIDs, LibraryID: set.LibraryID}
			for i, slot := range slots {
				ids[p.Catalog.Slots[slot].ID] = i
				s.Patterns = append(s.Patterns, p.Tiles[slot])
			}
			for _, p := range sheet.Stored {
				ids[p.ID] = len(s.Patterns)
				s.Patterns = append(s.Patterns, p.Pixels)
			}
			for _, c := range sheet.Cells {
				s.Cells = append(s.Cells, artwork.Cell{Pattern: ids[c.TileID], Transform: c.Transform, Palette: c.Palette})
			}
			s.Digest = digest(s.Patterns)
			return s, s.validate()
		}
		return Set{}, fmt.Errorf("set %q has no sheet", name)
	}
	return Set{}, fmt.Errorf("unknown set %q", name)
}

func (s Set) Preview() (*image.RGBA, error) {
	if err := s.validate(); err != nil {
		return nil, err
	}
	img := image.NewRGBA(image.Rect(0, 0, s.Columns*8, s.Rows*8))
	for i, c := range s.Cells {
		for j, index := range c.Transform.Apply(s.Patterns[c.Pattern]) {
			v := s.Palette[index]
			img.SetRGBA(i%s.Columns*8+j%8, i/s.Columns*8+j/8, color.RGBA{(v & 3) * 85, (v >> 2 & 3) * 85, (v >> 4 & 3) * 85, 255})
		}
	}
	return img, nil
}
