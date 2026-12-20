package assetgen

import (
	"fmt"
	"image"
	"math/bits"
	"slices"
	"sort"

	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// Piece owns its artwork independently of the sample scene and future seeds.
type Piece struct {
	Pixels  tile.Tile
	Palette [tile.Colors]byte
}

const Background byte = 0x14

// Pieces returns the two ground variants followed by the left end, wall and
// right end. Object recipes use ink 2 for the sample floor, never the object.
func Pieces(p tile.Project, terrain bool) []Piece {
	palette := p.Palette
	palette[0] = Background
	if terrain {
		out := make([]Piece, 0, 5)
		for _, i := range []int{0, 1, 3, 2, 4} {
			out = append(out, Piece{p.Tiles[i], palette})
		}
		return out
	}
	// Drop the sample terrain colors too, so identical stamps compare equal.
	clear(palette[1:7])
	obj := p.Tiles[len(p.Tiles)-1]
	for i, v := range obj {
		if v == 2 {
			obj[i] = 0
		}
	}
	return []Piece{{obj, palette}}
}

// PaletteConflict identifies the first placement that exceeds the two banks
// in row order. Editing any earlier placement can also resolve the conflict.
type PaletteConflict struct {
	Cell   image.Point
	Reason string
}

func (c *PaletteConflict) Error() string {
	return fmt.Sprintf("%s at %v. Replace or erase a tile and try again", c.Reason, c.Cell)
}

type Draft map[image.Point]Piece

func (d Draft) Bounds() image.Rectangle {
	var r image.Rectangle
	for at := range d {
		r = r.Union(image.Rectangle{Min: at, Max: at.Add(image.Pt(1, 1))})
	}
	return r
}

// Each tile must fit a single bank. Reserve zero in both, including when a
// visible color equals the background. Try the larger sets first, revisiting
// earlier choices if a later tile cannot fit. Only distinct masks matter.
func pack(masks []uint64) ([2]uint64, bool) {
	var all uint64
	for _, m := range masks {
		all |= m
	}
	spare := 2*(tile.Colors-1) - bits.OnesCount64(all)
	slices.SortFunc(masks, func(a, b uint64) int { return bits.OnesCount64(b) - bits.OnesCount64(a) })
	var solve func(int, [2]uint64) ([2]uint64, bool)
	solve = func(i int, banks [2]uint64) ([2]uint64, bool) {
		for ; i < len(masks); i++ {
			m := masks[i]
			if m&^banks[0] == 0 || m&^banks[1] == 0 {
				continue
			}
			for slot := range banks {
				if slot == 1 && banks[0] == banks[1] {
					break
				}
				next := banks
				next[slot] |= m
				if bits.OnesCount64(next[slot]) < tile.Colors && bits.OnesCount64(next[0]&next[1]) <= spare {
					if result, ok := solve(i+1, next); ok {
						return result, true
					}
				}
			}
			return banks, false
		}
		return banks, true
	}
	return solve(0, [2]uint64{})
}

func (d Draft) indexed(r image.Rectangle) ([]tile.Tile, []byte, tile.PalettePair, error) {
	var pair tile.PalettePair
	masks := make([]uint64, r.Dx()*r.Dy())
	var all uint64
	var unique []uint64
	at := func(i int) image.Point { return r.Min.Add(image.Pt(i%r.Dx(), i/r.Dx())) }
	for i := range masks {
		piece := d[at(i)]
		for _, ink := range piece.Pixels {
			if ink == 0 {
				continue
			}
			if ink >= tile.Colors || piece.Palette[ink] >= 64 {
				return nil, nil, pair, fmt.Errorf("invalid color at %v", at(i))
			}
			masks[i] |= 1 << piece.Palette[ink]
		}
		all |= masks[i]
		if bits.OnesCount64(all) > 2*(tile.Colors-1) {
			return nil, nil, pair, &PaletteConflict{at(i), "More than 30 visible colors"}
		}
		if !slices.Contains(unique, masks[i]) {
			unique = append(unique, masks[i])
		}
	}
	banks, ok := pack(slices.Clone(unique))
	if !ok {
		// Locate the first cell that makes the plan impossible in row order.
		i := sort.Search(len(unique), func(i int) bool {
			_, fits := pack(slices.Clone(unique[:i+1]))
			return !fits
		})
		return nil, nil, pair, &PaletteConflict{at(slices.Index(masks, unique[i])), "Tiles cannot fit two palettes"}
	}
	var reverse [2][64]byte
	for slot, mask := range banks {
		pair[slot][0] = Background
		for ink := 1; mask != 0; ink++ {
			c := bits.TrailingZeros64(mask)
			pair[slot][ink] = byte(c)
			reverse[slot][c] = byte(ink)
			mask &= mask - 1
		}
	}
	pixels := make([]tile.Tile, len(masks))
	slots := make([]byte, len(masks))
	for i, m := range masks {
		if m&^banks[0] != 0 {
			slots[i] = 1
		}
		piece := d[at(i)]
		for j, ink := range piece.Pixels {
			if ink != 0 {
				pixels[i][j] = reverse[slots[i]][piece.Palette[ink]]
			}
		}
	}
	return pixels, slots, pair, nil
}

// Create validates a complete stored sheet and its portable palettes before
// installing either. No room, game palette or hardware allocation is changed.
func (d Draft) Create(project *tile.Project, palettes *projectassets.Palettes) (tile.SetID, error) {
	r := d.Bounds()
	if r.Empty() || !r.In(image.Rect(0, 0, 32, 24)) {
		return 0, fmt.Errorf("place tiles inside the 32 × 24 canvas")
	}
	pixels, slots, pair, err := d.indexed(r)
	if err != nil {
		return 0, err
	}
	next := project.Clone()
	name := next.NextSheetName()
	catalog, ids, err := palettes.WithArtwork(name, pair)
	if err != nil {
		return 0, err
	}
	id, err := next.SizeSheet(0, name, r.Dx(), r.Dy(), 0)
	if err != nil {
		return 0, err
	}
	next, err = next.EditSheet(id, pixels)
	if err != nil {
		return 0, err
	}
	s, _ := next.SheetFor(id)
	for i, slot := range slots {
		s.Cells[i].Palette = slot
	}
	for i, set := range next.Catalog.Sets {
		if set.ID == id {
			next.Catalog.Sets[i].PaletteIDs = ids
		}
	}
	catalog.BindSets(&next)
	if err := catalog.ValidateSets(next); err != nil {
		return 0, err
	}
	if err := next.Validate(); err != nil {
		return 0, err
	}
	*project, *palettes = next, catalog
	return id, nil
}
