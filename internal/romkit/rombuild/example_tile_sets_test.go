package rombuild_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestExampleTileSetsMatchBundledLibrary(t *testing.T) {
	examplesDir := filepath.Dir(mode4Example)
	library := assetlibrary.Library{Dir: filepath.Join(examplesDir, "..", "library")}
	entries, err := library.TileSets()
	if err != nil {
		t.Fatal(err)
	}
	manifests, err := filepath.Glob(filepath.Join(examplesDir, "*", workspaceFilename))
	if err != nil || len(manifests) == 0 {
		t.Fatalf("locate Go examples: %v", err)
	}
	for _, path := range manifests {
		slug := filepath.Base(filepath.Dir(path))
		t.Run(slug, func(t *testing.T) {
			manifest, err := rombuild.ReadProject(path)
			if err != nil {
				t.Fatal(err)
			}
			name, project := manifest.Name, manifest.Tiles
			switch slug {
			case "gopickuproom":
				name = "Go Pickup Room Tile Set"
			case "gofill", "psg":
				// Neither example has a tile asset. Keep its published starter
				// pattern in sync with the green screen or blank placeholder.
				starter := tile.NewProject()
				if slug == "gofill" {
					for pixel := range starter.Tiles[0] {
						starter.Tiles[0][pixel] = 3
					}
				}
				project = &starter
			}
			index := slices.IndexFunc(entries, func(entry assetlibrary.Entry) bool { return entry.Name == name })
			if index < 0 || project == nil {
				t.Fatalf("missing publication or source graphics for %q", name)
			}
			loaded, err := library.LoadTileSet(entries[index])
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(loaded.Tiles, project.Tiles) || loaded.Palette != project.Palette {
				t.Fatalf("published patterns or palette differ for %q", name)
			}
		})
	}
}
