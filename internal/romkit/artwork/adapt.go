package artwork

import (
	"fmt"
	"slices"
	"strings"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// AdaptSheet builds a detached, unallocated copy for explicit review. A shared
// pattern can require different indices in different cells, so translate each
// occurrence using its own palette. Never modify a source or placed pattern.
func AdaptSheet(p tile.Project, set tile.TileSet, from, to tile.PalettePair, ids [2]tile.PaletteID) (tile.Project, tile.SetID, int, error) {
	sheet, ok := p.SheetFor(set.ID)
	if !ok {
		return tile.Project{}, 0, 0, fmt.Errorf("missing sheet")
	}
	pixels, err := p.SheetPixels(set.ID)
	if err != nil {
		return tile.Project{}, 0, 0, err
	}
	var indices [2][tile.Colors]byte
	for bank, palette := range from {
		for i, color := range palette {
			index, ok := tile.InkIndex(palette, to[bank], byte(i))
			if !ok {
				index = nearest(channels(color), to[bank], false)[0]
			}
			indices[bank][i] = index
		}
	}
	approximate := 0
	for i, cell := range sheet.Cells {
		bank := cell.Palette
		for j, ink := range pixels[i] {
			mapped := indices[bank][ink]
			if from[bank][ink] != to[bank][mapped] {
				approximate++
			}
			pixels[i][j] = mapped
		}
	}
	next := p.Clone()
	base := set.Name + " · Game"
	name := base
	for n := 2; slices.ContainsFunc(next.Catalog.Sets, func(s tile.TileSet) bool { return strings.EqualFold(s.Name, name) }); n++ {
		name = fmt.Sprintf("%s %d", base, n)
	}
	copy, err := next.StoreSet(tile.TileSet{Name: name, PaletteIDs: ids}, pixels)
	if err != nil {
		return tile.Project{}, 0, 0, err
	}
	copy.Columns, copy.Rows, copy.Padding, copy.Optimize = sheet.Columns, sheet.Rows, sheet.Padding, sheet.Optimize
	copy.Groups = slices.Clone(sheet.Groups)
	for i, cell := range sheet.Cells {
		copy.Stored[i].SheetOnly = true
		copy.Cells = append(copy.Cells, tile.SheetCell{TileID: copy.Stored[i].ID, Palette: cell.Palette})
	}
	next.Catalog.Sheets = append(next.Catalog.Sheets, copy)
	return next, copy.Set, approximate, next.Validate()
}
