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
		source := project.SetForSlot(slots[0])
		if source.PreviewPaletteIDs != [2]string{} || source.PaletteIDs != [2]PaletteID{} {
			copy.EnsureCatalog()
			copy.Catalog.Sets[0].PreviewPaletteIDs = source.PreviewPaletteIDs
			copy.Catalog.Sets[0].PaletteIDs = source.PaletteIDs
		}
	}
	return copy
}

// PreviewSet includes sheet artwork that has never been used in a room.
func (project Project) PreviewSet(id SetID) Project {
	preview := project.CopySet(id)
	if s, ok := project.SheetFor(id); ok {
		for _, stored := range s.Stored {
			preview.Tiles = append(preview.Tiles, stored.Pixels)
		}
	}
	return preview
}

// CopySetWithSheet also retains a private copy of the source sheet and its
// referenced IDs. Publication translates those IDs into pattern numbers.
func (project Project) CopySetWithSheet(set SetID) Project {
	out := project.CopySet(set)
	sheet, ok := project.SheetFor(set)
	if !ok {
		return out
	}
	for _, item := range project.Catalog.Sets {
		if item.ID == set {
			out.Catalog = &Catalog{NextID: project.Catalog.NextID, Sets: []TileSet{item}, Sheets: []Sheet{sheet.clone()}}
			for _, slot := range project.Catalog.Slots {
				if slot.Set == set {
					out.Catalog.Slots = append(out.Catalog.Slots, slot)
				}
			}
			break
		}
	}
	return out
}

// ImportSet copies a library snapshot into a newly identified local set.
// Preview colors never change the imported indices or destination palette.
func (project *Project) ImportSet(name, libraryID string, source Project) error {
	return project.ImportSheet(name, libraryID, source, MaxTiles)
}

// ImportSheet defers allocation when a library drawing exceeds the available slots.
func (project *Project) ImportSheet(name, libraryID string, source Project, limit int) error {
	if strings.TrimSpace(libraryID) == "" {
		return fmt.Errorf("missing Tile Set library ID")
	}
	if err := source.Validate(); err != nil {
		return err
	}
	if source.Catalog != nil && len(source.Catalog.Sheets) > 0 && (len(source.Catalog.Sets) != 1 || len(source.Catalog.Sheets[0].Stored) > 0) {
		return fmt.Errorf("import requires a single fully allocated sheet")
	}
	set := TileSet{Name: name, LibraryID: libraryID, PreviewPaletteIDs: source.SetForSlot(0).PreviewPaletteIDs}
	if source.Catalog != nil && len(source.Catalog.Sheets) == 1 && (len(project.Tiles)+len(source.Tiles) > limit || project.HasMovableTail()) {
		return project.copyToStorage(set, source)
	}
	// Initialize the destination catalog only if the import succeeds.
	next := *project
	if err := next.appendSet(set, source.Tiles); err != nil {
		return err
	}
	next.copySheet(source, len(project.Tiles))
	*project = next
	return nil
}
