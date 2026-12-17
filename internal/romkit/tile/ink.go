package tile

import "slices"

// InkIndex preserves an index when possible, including repeated colors.
// Only an explicit drawing or conversion operation may substitute an index.
func InkIndex(from, to [Colors]byte, ink byte) (byte, bool) {
	if from[ink] == to[ink] {
		return ink, true
	}
	index := slices.Index(to[:], from[ink])
	if index < 0 {
		return 0, false
	}
	return byte(index), true
}

// BrushInk selects the palette and index for one displayed background cell.
// Empty cells adopt the brush. Existing artwork keeps its palette.
func (pair PalettePair) BrushInk(pixels Tile, current, bank, ink byte) (byte, byte, bool) {
	if current == bank {
		return bank, ink, true
	}
	if pixels == (Tile{}) && ink != 0 {
		return bank, ink, true
	}
	index, ok := InkIndex(pair[bank], pair[current], ink)
	return current, index, ok
}
