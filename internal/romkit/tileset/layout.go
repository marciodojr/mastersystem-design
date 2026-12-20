// Package tileset plans non-destructive sheet imports and room placement.
package tileset

import (
	"fmt"
	"image"
	"image/color"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

type Layout = artwork.Layout

type Set struct {
	Layout
	Patterns  []tile.Tile
	Previews  [2]string
	LibraryID string
}

func Converted(r artwork.Result) Set {
	s := Set{Layout: Layout{Name: r.Recipe.Name, Columns: r.Recipe.Columns, Rows: r.Recipe.Rows, Optimize: r.Recipe.Optimize, Palette: r.Recipe.Palette, Cells: r.Cells, Digest: artwork.PatternDigest(r.Patterns)}, Patterns: r.Patterns}
	s.Previews[r.Recipe.Slot] = r.Recipe.PreviewPaletteID
	return s
}

func (s Set) validate() error {
	return s.Layout.Validate(s.Patterns)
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
			layout, patterns := artwork.SheetLayout(p, sheet, set.Name, pair)
			s := Set{Layout: layout, Patterns: patterns, Previews: set.PreviewPaletteIDs, LibraryID: set.LibraryID}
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
	pair, _ := s.Palettes()
	img := image.NewRGBA(image.Rect(0, 0, s.Columns*8, s.Rows*8))
	for i, c := range s.Cells {
		for j, index := range c.Transform.Apply(s.Patterns[c.Pattern]) {
			v := pair[c.Palette][index]
			img.SetRGBA(i%s.Columns*8+j%8, i/s.Columns*8+j/8, color.RGBA{(v & 3) * 85, (v >> 2 & 3) * 85, (v >> 4 & 3) * 85, 255})
		}
	}
	return img, nil
}
