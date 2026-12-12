package assetlibrary

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

const tileSets = "tile-sets"

// TileSets lists manually published Tile Sets separately from approved candidates.
func (library Library) TileSets() ([]Entry, error) {
	return library.Entries(tileSets)
}

// PublishTileSet stores a new immutable snapshot under a unique library name.
func (library Library) PublishTileSet(name string, project tile.Project) error {
	name = strings.TrimSpace(name)
	if name == "" || utf8.RuneCountInString(name) > 96 || strings.ContainsFunc(name, unicode.IsControl) {
		return fmt.Errorf("enter a Tile Set name of 1 to 96 characters")
	}
	if _, _, err := project.Encode(); err != nil {
		return err
	}
	snapshot := tile.Project{Palette: project.Palette, Tiles: project.Tiles}
	entry := Entry{Kind: tileSets, Name: name}
	return library.publishNamed(entry, snapshot.Save)
}

// LoadTileSet reads a published copy. Its identities belong to the library.
func (library Library) LoadTileSet(entry Entry) (tile.Project, error) {
	if entry.Kind != tileSets {
		return tile.Project{}, fmt.Errorf("invalid Tile Set library entry")
	}
	if err := validateID(entry.ID); err != nil {
		return tile.Project{}, err
	}
	return tile.Load(library.projectPath(tileSets, entry.ID))
}
