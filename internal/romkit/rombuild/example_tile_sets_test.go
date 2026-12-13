package rombuild_test

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/romkit/library"
)

func TestExampleTileSetsMatchBundledLibrary(t *testing.T) {
	examplesDir := filepath.Dir(mode4Example)
	dir := filepath.Join(t.TempDir(), "asset-library")
	if err := library.Install(dir); err != nil {
		t.Fatal(err)
	}
	catalog := assetlibrary.Library{Dir: dir}
	entries, err := catalog.TileSets()
	if err != nil {
		t.Fatal(err)
	}
	published := make(map[string]assetlibrary.Entry)
	for _, entry := range entries {
		if _, exists := published[entry.Name]; exists {
			t.Fatalf("duplicate Tile Set publication %q", entry.Name)
		}
		published[entry.Name] = entry
	}
	manifests, err := filepath.Glob(filepath.Join(examplesDir, "*", workspaceFilename))
	if err != nil || len(manifests) == 0 {
		t.Fatalf("locate Go examples: %v", err)
	}
	for _, path := range manifests {
		slug := filepath.Base(filepath.Dir(path))
		manifest, err := rombuild.ReadProject(path)
		if err != nil {
			t.Fatal(err)
		}
		project, _, err := manifest.Graphics()
		if err != nil {
			t.Fatal(err)
		}
		if manifest.Tiles == nil {
			continue
		}
		name := manifest.Name
		if slug == "gopickuproom" {
			name = "Go Pickup Room Tile Set"
		}
		entry, ok := published[name]
		if !ok {
			t.Fatalf("missing Tile Set publication for %q", name)
		}
		delete(published, name)
		t.Run(slug, func(t *testing.T) {
			loaded, err := catalog.LoadTileSet(entry)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(loaded.Tiles, project.Tiles) || loaded.Palette != project.Palette {
				t.Fatalf("published patterns or palette differ for %q", name)
			}
		})
	}
	for name := range published {
		t.Errorf("bundled Tile Set %q has no matching example graphics", name)
	}
}
