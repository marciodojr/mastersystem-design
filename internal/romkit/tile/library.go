package tile

import (
	"fmt"
	"slices"
	"strings"
)

// CopySet returns the set's patterns in project order with its shared palette.
func (project Project) CopySet(set SetID) Project {
	copy := Project{Palette: project.Palette}
	for _, slot := range project.AppendSetSlots(nil, set, len(project.Tiles)) {
		copy.Tiles = append(copy.Tiles, project.Tiles[slot])
	}
	return copy
}

// ImportSet copies a library snapshot into a newly identified local set.
// Only exact colors are used and transparency retains its index.
func (project *Project) ImportSet(name, libraryID string, source Project) error {
	if strings.TrimSpace(libraryID) == "" {
		return fmt.Errorf("missing Tile Set library ID")
	}
	if err := source.validate(); err != nil {
		return err
	}
	var mapping [Colors]byte
	var mapped [Colors]bool
	patterns := slices.Clone(source.Tiles)
	for slot := range patterns {
		for pixel, index := range patterns[slot] {
			if !mapped[index] {
				color := source.Palette[index]
				if index == 0 {
					if project.Palette[0] != color {
						return fmt.Errorf("palette index 0 needs color $%02X", color)
					}
				} else if project.Palette[index] == color {
					mapping[index] = index
				} else {
					match := slices.Index(project.Palette[1:], color)
					if match < 0 {
						return fmt.Errorf("project palette is missing color $%02X", color)
					}
					mapping[index] = byte(match + 1)
				}
				mapped[index] = true
			}
			patterns[slot][pixel] = mapping[index]
		}
	}
	// A rejected import must leave a legacy project without a catalog intact.
	next := *project
	if err := next.appendSet(TileSet{Name: name, LibraryID: libraryID}, patterns); err != nil {
		return err
	}
	*project = next
	return nil
}
