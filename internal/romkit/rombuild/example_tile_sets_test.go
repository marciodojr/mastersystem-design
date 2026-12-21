package rombuild_test

import (
	"crypto/sha256"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/artwork"
	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"github.com/marciodojr/mastersystem-design/internal/romkit/rombuild"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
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
		t.Run("import/"+entry.Name, func(t *testing.T) {
			checkPublishedSheet(t, catalog, entry)
		})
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
		project, pair, err := manifest.Graphics()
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
			// Only the editor needs a separate identity for each repeated sheet cell.
			fixed := len(project.Tiles)
			for fixed > 0 && project.Catalog.Slots[fixed-1].SheetOnly {
				fixed--
			}
			if !slices.Equal(loaded.Tiles, project.Tiles[:fixed]) || loaded.Palette != project.Palette {
				t.Fatalf("published patterns or palette differ for %q", name)
			}
			checkSheetCoverage(t, project)
			layout, err := catalog.ReadTileSetLayout(entry, loaded.Tiles)
			if err != nil || layout == nil {
				t.Fatalf("missing example layout: %v", err)
			}
			colors, used := layout.Palettes()
			for slot, required := range used {
				if required && colors[slot] != pair[slot] {
					t.Fatalf("different example colors in slot %d", slot)
				}
			}
			// Library patterns use the original project slot order. Resolve them
			// against those IDs so the comparison includes repeats and flips.
			published := layout.Sheet(project.Catalog.Slots)
			main, _ := project.SheetFor(project.SetForSlot(0).ID)
			if slug == "grimoires" {
				// Additional sheets form groups in project order, including
				// the chamber and winter city below the original 32 × 24 layout.
				if published.Columns != main.Columns || published.Rows != 56 {
					t.Fatal("unexpected Grimoires sheet dimensions")
				}
				extra := project.Catalog.Sets[1:]
				if len(published.Groups) != len(main.Groups)+len(extra) {
					t.Fatal("missing Grimoires sheet groups")
				}
				for i, set := range extra {
					sheet, ok := project.SheetFor(set.ID)
					group := published.Groups[len(main.Groups)+i]
					if !ok || group.Name != set.Name || group.Width != sheet.Columns || group.Height != sheet.Rows {
						t.Fatalf("missing or mis-sized group for %s", set.Name)
					}
					// Resolve sheet-only repeats to the same portable pattern and flip.
					local, patterns := artwork.SheetLayout(project, sheet, set.Name, pair)
					slots := project.AppendSetSlots(nil, set.ID, fixed)
					if len(slots) == 0 || len(slots) != len(patterns) {
						t.Fatalf("unexpected pattern count for %s", set.Name)
					}
					start, end := slots[0], slots[len(slots)-1]+1
					if !slices.Equal(patterns, loaded.Tiles[start:end]) {
						t.Fatalf("wrong %s patterns", set.Name)
					}
					for j, c := range local.Sheet(project.Catalog.Slots[start:end]).Cells {
						at := (group.Y+j/group.Width)*published.Columns + group.X + j%group.Width
						if published.Cells[at] != c {
							t.Fatalf("wrong %s cell %d", set.Name, j)
						}
						if at < len(main.Cells) {
							published.Cells[at] = main.Cells[at]
						}
					}
				}
				published.Groups = published.Groups[:len(main.Groups)]
				published.Rows = main.Rows
				published.Cells = published.Cells[:len(main.Cells)]
			}
			if !reflect.DeepEqual(main, published) {
				t.Fatal("example and library sheets or groups differ")
			}
		})
	}
	checkReviewSheets(t, catalog, published)
	for name := range published {
		t.Errorf("unexpected bundled Tile Set %q", name)
	}
}

// Maintain complete sheets in the kit while accepting older pattern-only
// projects and user libraries in the general-purpose readers.
func checkSheetCoverage(t *testing.T, p tile.Project) {
	t.Helper()
	seen := map[tile.TileID]bool{}
	for _, set := range p.Catalog.Sets {
		sheet, ok := p.SheetFor(set.ID)
		if !ok || sheet.Padding != 0 || len(sheet.Stored) != 0 {
			t.Fatalf("expected a complete, allocated sheet for %q", set.Name)
		}
		for _, c := range sheet.Cells {
			seen[c.TileID] = true
		}
	}
	for i, slot := range p.Catalog.Slots {
		if !seen[slot.ID] {
			t.Fatalf("pattern %d missing from sheet", i)
		}
	}
}

func checkPublishedSheet(t *testing.T, lib assetlibrary.Library, entry assetlibrary.Entry) {
	t.Helper()
	src, err := lib.LoadTileSet(entry)
	if err != nil {
		t.Fatal(err)
	}
	layout, err := lib.ReadTileSetLayout(entry, src.Tiles)
	if err != nil || layout == nil {
		t.Fatalf("missing bundled layout: %v", err)
	}
	if len(src.Tiles) > 1 && len(layout.Groups) == 0 {
		t.Fatal("missing named groups")
	}
	checkSheetCoverage(t, src)
	pair, _ := layout.Palettes()
	if layout.OtherPalette == nil || src.SetForSlot(0).PreviewPaletteIDs != [2]string{} {
		t.Fatal("expected a self-contained artwork pair")
	}
	dst := tile.NewProject()
	before := dst.Palette
	catalog := projectassets.NewPalettes(before)
	if err := tileset.ImportLibrarySet(&dst, catalog, entry.Name, lib, entry, src); err != nil {
		t.Fatal(err)
	}
	set := dst.Catalog.Sets[len(dst.Catalog.Sets)-1]
	got, err := catalog.ArtworkPair(set)
	if err != nil || got != pair {
		t.Fatal("import changed artwork palettes", err)
	}
	local, err := tileset.Inspect(dst, pair, entry.Name)
	if err != nil || local.Previews != [2]string{} || local.LibraryID != entry.ID || before != dst.Palette || !reflect.DeepEqual(local.Layout, *layout) {
		t.Fatalf("import changed the sheet, groups, palette or provenance: %v", err)
	}
}

// Digests cover the prototype's saved cells in row-major order, including
// blank tiles. Pattern allocation and hardware flips can differ.
func checkReviewSheets(t *testing.T, catalog assetlibrary.Library, published map[string]assetlibrary.Entry) {
	palette := [16]byte{0, 16, 1, 6, 27, 47, 20, 24, 45, 36, 57, 18, 23, 43, 58, 63}
	groups := map[string][]tile.SheetGroup{
		"Furniture": {
			{ID: 1, Name: "Bookcase", X: 0, Y: 0, Width: 6, Height: 7},
			{ID: 2, Name: "Clock", X: 9, Y: 0, Width: 4, Height: 7},
			{ID: 3, Name: "Wardrobe", X: 17, Y: 0, Width: 7, Height: 7},
			{ID: 4, Name: "Chest", X: 0, Y: 11, Width: 6, Height: 5},
			{ID: 5, Name: "Fern", X: 9, Y: 10, Width: 4, Height: 6},
			{ID: 6, Name: "Writing desk", X: 15, Y: 11, Width: 9, Height: 5},
		},
		"Study": {
			{ID: 1, Name: "Window", X: 9, Y: 1, Width: 6, Height: 7},
			{ID: 2, Name: "Rug", X: 8, Y: 11, Width: 16, Height: 10},
		},
		"Player": {
			{ID: 1, Name: "Idle", X: 0, Y: 0, Width: 3, Height: 4},
			{ID: 2, Name: "Step L", X: 3, Y: 0, Width: 3, Height: 4},
			{ID: 3, Name: "Stride", X: 6, Y: 0, Width: 3, Height: 4},
			{ID: 4, Name: "Step R", X: 9, Y: 0, Width: 3, Height: 4},
		},
		"Great hall": {
			{ID: 1, Name: "Window", X: 9, Y: 1, Width: 6, Height: 7},
			{ID: 2, Name: "Rug", X: 12, Y: 11, Width: 16, Height: 10},
		},
	}
	for _, want := range []struct {
		name       string
		cols, rows int
		digest     string
	}{
		{"Furniture", 24, 16, "ef675559465ee9ae3c7ee65b61ff6f1068b98e04e1cfbe10ea3c492f54e94735"},
		{"Study", 32, 24, "134ad610c84b146261e95a85e1852785aeed00c9cdf3a418a024fa727f718fb9"},
		{"Player", 12, 4, "9b8f963a62a273af9c4b46c6c3eb1a28b2bc4e30d3c5990472aecdc6a9adf973"},
		{"Coin", 1, 1, "34abb58e603d2d4073a883d2ef29db764ab92b4d88e87ce346ec8c841bd80d68"},
		{"Great hall", 40, 28, "3acbc8451b0e424ed7afa4685510ee56e48771479a0e549907838e5a9760fe8b"},
	} {
		name := "Review · " + want.name
		entry := published[name]
		delete(published, name)
		t.Run(name, func(t *testing.T) {
			art, err := catalog.LoadTileSet(entry)
			if err != nil || art.Palette != palette {
				t.Fatalf("load review art and preview palette: %v", err)
			}
			dst := tile.NewProject()
			original := dst.Palette
			if err := tileset.ImportLibrarySet(&dst, projectassets.NewPalettes(original), want.name, catalog, entry, art); err != nil {
				t.Fatal(err)
			}
			if err := dst.Validate(); err != nil {
				t.Fatal(err)
			}
			set := dst.SetForSlot(1)
			sheet, ok := dst.SheetFor(set.ID)
			if !ok || sheet.Columns != want.cols || sheet.Rows != want.rows || set.Name != want.name || set.LibraryID != entry.ID || dst.Palette != original {
				t.Fatal("import lost the layout, local name, provenance or destination palette")
			}
			if !slices.Equal(sheet.Groups, groups[want.name]) {
				t.Fatalf("changed prototype groups: %+v", sheet.Groups)
			}
			cells, err := dst.SheetPixels(set.ID)
			if err != nil {
				t.Fatal(err)
			}
			h := sha256.New()
			for _, cell := range cells {
				h.Write(cell[:])
			}
			if got := fmt.Sprintf("%x", h.Sum(nil)); got != want.digest {
				t.Fatalf("reopened pixels differ from the prototype: %s", got)
			}
		})
	}
}
