package tileset

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

// LibrarySheet resolves a layout against the previewed patterns.
func LibrarySheet(lib assetlibrary.Library, entry assetlibrary.Entry, preview tile.Project) (*Set, error) {
	layout, err := lib.PreviewLayout(entry, preview)
	if err != nil {
		return nil, err
	}
	return &Set{Layout: *layout, Patterns: preview.Tiles, Previews: preview.SetForSlot(0).PreviewPaletteIDs, LibraryID: entry.ID}, nil
}

// ImportLibrarySet stages both the local assets and the indexed drawing before
// installing either. The two game slots and the published sheet are read-only.
func ImportLibrarySet(dst *tile.Project, p *projectassets.Palettes, name string, lib assetlibrary.Library, entry assetlibrary.Entry, preview tile.Project) error {
	layout, err := lib.PreviewLayout(entry, preview)
	if err != nil {
		return err
	}
	pair, _ := layout.Palettes()
	next, ids, err := p.WithArtwork(name, pair)
	if err != nil {
		return err
	}
	source := preview.Clone()
	source.EnsureCatalog()
	source.Catalog.Sets[0].PreviewPaletteIDs = [2]string{}
	source.Catalog.Sheets = []tile.Sheet{layout.Sheet(source.Catalog.Slots)}
	if err := dst.ImportSheet(name, entry.ID, source, tilemap.PatternLimit); err != nil {
		return err
	}
	dst.Catalog.Sets[len(dst.Catalog.Sets)-1].PaletteIDs = ids
	*p = next
	return nil
}
