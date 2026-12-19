package assetlibrary

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const tileSets = "tile-sets"

type publishedSet struct {
	Version  int         `json:"version"`
	Previews []string    `json:"previewPaletteIds,omitempty"`
	Tiles    []tile.Tile `json:"tiles"`
}

// TileSets lists published Tile Sets.
func (library Library) TileSets() ([]Entry, error) {
	return library.entries(tileSets)
}

// ReadTileSetLayout decodes the optional layout next to a published snapshot.
// A missing layout is normal for pattern-only publications.
func (library Library) ReadTileSetLayout(entry Entry, patterns []tile.Tile) (*artwork.Layout, error) {
	if entry.Kind != tileSets || validateID(entry.ID) != nil {
		return nil, fmt.Errorf("invalid Tile Set library entry")
	}
	var layout artwork.Layout
	err := readArtwork(filepath.Join(library.Dir, tileSets, entry.ID, "layout.json"), &layout)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read Tile Set layout: %w", err)
	}
	if layout.Name != entry.Name {
		return nil, fmt.Errorf("layout belongs to %q, expected %q", layout.Name, entry.Name)
	}
	if err := layout.Validate(patterns); err != nil {
		return nil, err
	}
	return &layout, nil
}

// PublishTileSet stores a new immutable snapshot under a unique library name.
func (library Library) PublishTileSet(name string, project tile.Project) error {
	return library.publishTileSet(name, project, nil)
}

// PublishTileSetWithPalettes embeds both artwork palettes independently of the game.
func (library Library) PublishTileSetWithPalettes(name string, project tile.Project, pair tile.PalettePair) error {
	return library.publishTileSet(name, project, &pair)
}

func (library Library) publishTileSet(name string, project tile.Project, pair *tile.PalettePair) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 96 || strings.ContainsFunc(name, unicode.IsControl) {
		return fmt.Errorf("enter a Tile Set name of 1 to 96 characters")
	}
	// An isolated copy of an unplaced set has no allocated slots. Resolve
	// the stored IDs privately, never by allocating in the artist's project.
	if len(project.Tiles) == 0 && project.Catalog != nil && len(project.Catalog.Sheets) == 1 {
		project = project.Clone()
		sheet := project.Catalog.Sheets[0]
		if err := project.AllocateSheet(sheet.Set, sheet.Cells); err != nil {
			return err
		}
	}
	if err := project.Validate(); err != nil {
		return err
	}
	if project.Catalog != nil && len(project.Catalog.Sets) != 1 {
		return fmt.Errorf("select a single Tile Set to publish")
	}
	snapshot := publishedSet{Version: artworkVersion}
	colors := tile.PalettePair{project.Palette, project.Palette}
	if pair != nil {
		colors = *pair
	}
	ids := project.SetForSlot(0).PreviewPaletteIDs
	if pair == nil && ids != [2]string{} {
		snapshot.Previews = ids[:]
		for slot, id := range ids {
			if id == "" {
				continue
			}
			preview, err := library.LoadPalette(Entry{Kind: palettes, ID: id})
			if err != nil {
				return fmt.Errorf("preview slot %d: %w", slot, err)
			}
			colors[slot] = preview
		}
	}
	project = project.Clone()
	if err := project.EnsureSheets(); err != nil {
		return err
	}
	sheet, ok := project.SheetFor(project.SetForSlot(0).ID)
	if !ok {
		return fmt.Errorf("missing sheet")
	}
	l, patterns := artwork.SheetLayout(project, sheet, name, colors)
	snapshot.Tiles = patterns
	if _, used := l.Palettes(); used[1] && pair == nil && ids[1] == "" {
		return fmt.Errorf("publishing a mixed sheet requires both palettes")
	}
	if err := l.Validate(snapshot.Tiles); err != nil {
		return err
	}

	entry := Entry{Kind: tileSets, Name: name}
	return library.publishNamed(entry, func(path string) error {
		if err := writeArtwork(filepath.Join(filepath.Dir(path), "layout.json"), &l); err != nil {
			return err
		}
		return writeArtwork(path, snapshot)
	})
}

// LoadTileSet reads a published copy. Its identities belong to the library.
func (library Library) LoadTileSet(entry Entry) (tile.Project, error) {
	preview, err := library.PreviewTileSet(entry, tile.NewProject().Palette)
	if err != nil {
		return tile.Project{}, err
	}
	return library.ResolveTileSet(entry, preview)
}

// PreviewLayout gives every consumer a sheet, including snapshots without saved geometry.
func (library Library) PreviewLayout(entry Entry, preview tile.Project) (*artwork.Layout, error) {
	layout, err := library.ReadTileSetLayout(entry, preview.Tiles)
	if err != nil || layout != nil {
		return layout, err
	}
	p := preview.Clone()
	if err := p.EnsureSheets(); err != nil {
		return nil, err
	}
	s, ok := p.SheetFor(p.SetForSlot(0).ID)
	if !ok {
		return nil, fmt.Errorf("missing sheet")
	}
	l, _ := artwork.SheetLayout(p, s, entry.Name, tile.PalettePair{p.Palette, p.Palette})
	return &l, l.Validate(p.Tiles)
}

// ResolveTileSet restores the sheet before importing the previewed patterns.
// Always check the current layout against those patterns before allocating IDs.
func (library Library) ResolveTileSet(entry Entry, preview tile.Project) (tile.Project, error) {
	layout, err := library.PreviewLayout(entry, preview)
	if err != nil {
		return tile.Project{}, err
	}

	p := preview.Clone()
	p.EnsureCatalog()
	p.Catalog.Sets[0].Name = entry.Name
	pair, _ := layout.Palettes()
	p.Palette = pair[0]
	p.Catalog.Sheets = []tile.Sheet{layout.Sheet(p.Catalog.Slots)}
	return p, p.Validate()
}

// PreviewTileSet uses the destination colors when a preview is unset or missing.
func (library Library) PreviewTileSet(entry Entry, fallback [tile.Colors]byte) (tile.Project, error) {
	if entry.Kind != tileSets {
		return tile.Project{}, fmt.Errorf("invalid Tile Set library entry")
	}
	if err := validateID(entry.ID); err != nil {
		return tile.Project{}, err
	}
	var set publishedSet
	if err := readArtwork(library.projectPath(tileSets, entry.ID), &set); err != nil {
		return tile.Project{}, err
	}
	if set.Version != artworkVersion {
		return tile.Project{}, fmt.Errorf("expected Tile Set version %d", artworkVersion)
	}
	project := tile.Project{Tiles: set.Tiles, Palette: fallback}
	if len(set.Tiles) > tile.MaxTiles {
		project.EnsureCatalog()
		for i := range project.Catalog.Slots {
			project.Catalog.Slots[i].SheetOnly = true
		}
	}
	if set.Previews != nil {
		if len(set.Previews) != 2 {
			return tile.Project{}, fmt.Errorf("expected two preview slots")
		}
		project.EnsureCatalog()
		for slot, id := range set.Previews {
			if id == "" {
				continue
			}
			project.Catalog.Sets[0].PreviewPaletteIDs[slot] = id
			colors, err := library.LoadPalette(Entry{Kind: palettes, ID: id})
			if os.IsNotExist(err) {
				continue
			}
			if err != nil {
				return tile.Project{}, fmt.Errorf("preview slot %d: %w", slot, err)
			}
			if slot == 0 {
				project.Palette = colors
			}
		}
	}
	return project, project.Validate()
}
