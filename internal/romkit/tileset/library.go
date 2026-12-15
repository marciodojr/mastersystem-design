package tileset

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

// LibrarySheet resolves a layout against the previewed patterns. Pattern-only
// entries have no sheet and continue to use their existing pattern browser.
func LibrarySheet(lib assetlibrary.Library, entry assetlibrary.Entry, preview tile.Project) (*Set, error) {
	layout, err := lib.ReadTileSetLayout(entry, preview.Tiles)
	if err != nil || layout == nil {
		return nil, err
	}
	return &Set{Layout: *layout, Patterns: preview.Tiles, Previews: preview.SetForSlot(0).PreviewPaletteIDs, LibraryID: entry.ID}, nil
}

// ImportLibrarySet preserves the destination palettes and the local name.
// Check the layout before allocating local IDs, then resolve its references.
func ImportLibrarySet(dst *tile.Project, name string, lib assetlibrary.Library, entry assetlibrary.Entry, preview tile.Project) error {
	source, err := lib.ResolveTileSet(entry, preview)
	if err != nil {
		return err
	}
	return dst.ImportSet(name, entry.ID, source)
}
