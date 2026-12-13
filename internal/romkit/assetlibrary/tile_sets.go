package assetlibrary

import (
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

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

// PublishTileSet stores a new immutable snapshot under a unique library name.
func (library Library) PublishTileSet(name string, project tile.Project) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 96 || strings.ContainsFunc(name, unicode.IsControl) {
		return fmt.Errorf("enter a Tile Set name of 1 to 96 characters")
	}
	if err := project.Validate(); err != nil {
		return err
	}
	if project.Catalog != nil && len(project.Catalog.Sets) != 1 {
		return fmt.Errorf("select a single Tile Set to publish")
	}
	snapshot := publishedSet{Version: artworkVersion, Tiles: project.Tiles}
	ids := project.SetForSlot(0).PreviewPaletteIDs
	if ids != [2]string{} {
		snapshot.Previews = ids[:]
		for slot, id := range ids {
			if id == "" {
				continue
			}
			if _, err := library.LoadPalette(Entry{Kind: palettes, ID: id}); err != nil {
				return fmt.Errorf("preview slot %d: %w", slot, err)
			}
		}
	}
	entry := Entry{Kind: tileSets, Name: name}
	return library.publishNamed(entry, func(path string) error {
		return writeArtwork(path, snapshot)
	})
}

// LoadTileSet reads a published copy. Its identities belong to the library.
func (library Library) LoadTileSet(entry Entry) (tile.Project, error) {
	return library.PreviewTileSet(entry, tile.NewProject().Palette)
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
