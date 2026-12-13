package tile

import (
	"fmt"
	"strings"
)

// CopySet returns the set's patterns in project order with its optional preview references.
func (project Project) CopySet(set SetID) Project {
	copy := Project{Palette: project.Palette}
	slots := project.AppendSetSlots(nil, set, len(project.Tiles))
	for _, slot := range slots {
		copy.Tiles = append(copy.Tiles, project.Tiles[slot])
	}
	if len(copy.Tiles) > 0 {
		ids := project.SetForSlot(slots[0]).PreviewPaletteIDs
		if ids != [2]string{} {
			copy.EnsureCatalog()
			copy.Catalog.Sets[0].PreviewPaletteIDs = ids
		}
	}
	return copy
}

// ImportSet copies a library snapshot into a newly identified local set.
// Preview colors never change the imported indices or destination palette.
func (project *Project) ImportSet(name, libraryID string, source Project) error {
	if strings.TrimSpace(libraryID) == "" {
		return fmt.Errorf("missing Tile Set library ID")
	}
	if err := source.Validate(); err != nil {
		return err
	}
	// A rejected import must leave a legacy project without a catalog intact.
	next := *project
	if err := next.appendSet(TileSet{Name: name, LibraryID: libraryID, PreviewPaletteIDs: source.SetForSlot(0).PreviewPaletteIDs}, source.Tiles); err != nil {
		return err
	}
	*project = next
	return nil
}
