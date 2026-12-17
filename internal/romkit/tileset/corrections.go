package tileset

import (
	"fmt"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// CorrectedRecipe records the displayed differences from the original sampling
// pass. Rebuild from the uncorrected recipe so edits can also undo earlier fixes.
// The replay preserves indexed pixels, independent of project slot allocation.
func (s Set) CorrectedRecipe(source, mask []byte, r artwork.Recipe) (artwork.Recipe, error) {
	if err := s.validate(); err != nil {
		return artwork.Recipe{}, err
	}
	_, used := s.Palettes()
	if r.Version == 0 || !strings.EqualFold(s.Name, r.Name) || s.Columns != r.Columns || s.Rows != r.Rows || s.Padding != 0 || used[0] && used[1] || s.Palette != r.Palette || s.Cells[0].Palette != r.Slot || s.Optimize != r.Optimize {
		return artwork.Recipe{}, fmt.Errorf("the recipe must match the saved sheet name, dimensions, palette and optimization")
	}
	r.Corrections = nil
	base, err := artwork.Convert(source, mask, r, nil)
	if err != nil {
		return artwork.Recipe{}, err
	}
	for i, c := range s.Cells {
		cell := base.Cells[i]
		before := cell.Transform.Apply(base.Patterns[cell.Pattern])
		after := c.Transform.Apply(s.Patterns[c.Pattern])
		for j, index := range after {
			if before[j] == index {
				continue
			}
			pos := artwork.Pixel{X: i%s.Columns*tile.Side + j%tile.Side, Y: i/s.Columns*tile.Side + j/tile.Side, Index: index}
			r.Corrections = append(r.Corrections, artwork.Correction{Pixel: pos, Scope: "local"})
		}
	}
	return r, nil
}
