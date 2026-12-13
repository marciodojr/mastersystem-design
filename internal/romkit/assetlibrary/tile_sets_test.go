package assetlibrary

import (
	"os"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestPublishedTileSetsAreIndependentAndNeverOverwritten(t *testing.T) {
	library := Library{Dir: t.TempDir()}
	project := tile.NewProject()
	project.Tiles[0][1] = 4
	if err := library.PublishTileSet("Forest", project); err != nil {
		t.Fatal(err)
	}
	project.Tiles[0][1] = 2
	if err := library.PublishTileSet(" forest ", project); err == nil {
		t.Fatal("publishing overwrote an existing library name")
	}
	if err := library.PublishTileSet("Forest Revision", project); err != nil {
		t.Fatal(err)
	}
	entries, err := library.TileSets()
	if err != nil || len(entries) != 2 {
		t.Fatalf("expected two independent library entries, got %v, %v", entries, err)
	}
	for index, color := range []byte{4, 2} {
		stored, err := library.LoadTileSet(entries[index])
		if err != nil || stored.Tiles[0][1] != color {
			t.Fatalf("unexpected stored copy for %s: %v, %v", entries[index].Name, stored, err)
		}
	}
}

func TestSharedPreviewPublication(t *testing.T) {
	lib := Library{Dir: t.TempDir()}
	project := tile.NewProject()
	project.Tiles[0][0] = 15
	if err := lib.PublishPalette("Leaves", project.Palette); err != nil {
		t.Fatal(err)
	}
	project.EnsureCatalog()
	project.Catalog.Sets[0].PreviewPaletteIDs[0] = paletteID(project.Palette)
	for _, name := range []string{"Forest", "Meadow"} {
		if err := lib.PublishTileSet(name, project); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := lib.Palettes()
	if err != nil || len(entries) != 1 {
		t.Fatalf("shared preview: %v %v", entries, err)
	}
	sets, err := lib.TileSets()
	if err != nil || len(sets) != 2 {
		t.Fatalf("sets: %v %v", sets, err)
	}
	path := lib.projectPath(palettes, entries[0].ID)
	fallback := project.Palette
	fallback[15] ^= 1
	for _, set := range sets {
		loaded, err := lib.PreviewTileSet(set, fallback)
		if err != nil || loaded.Palette != project.Palette {
			t.Fatalf("preview %s: %v", set.Name, err)
		}
	}
	if err := os.WriteFile(path, []byte(`{"version":3,"colors":[0,0,0,0,0,0,0,0,0,0,0,0,0,0,0,0]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.LoadTileSet(sets[0]); err == nil {
		t.Fatal("accepted modified palette")
	}
	if err := lib.PublishTileSet("Blocked", project); err == nil {
		t.Fatal("reused corrupt publication")
	}
	if sets, err := lib.TileSets(); err != nil || len(sets) != 2 {
		t.Fatal("partial publication")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	loaded, err := lib.PreviewTileSet(sets[0], fallback)
	if err != nil || loaded.Palette != fallback || loaded.Tiles[0] != project.Tiles[0] {
		t.Fatalf("missing preview blocked indexed art: %v", err)
	}
	if err := project.Save(lib.projectPath(tileSets, sets[0].ID)); err != nil {
		t.Fatal(err)
	}
	if _, err := lib.LoadTileSet(sets[0]); err == nil {
		t.Fatal("accepted embedded palette format")
	}
}

func TestSecondaryPreviewPublication(t *testing.T) {
	lib := Library{Dir: t.TempDir()}
	art := tile.NewProject()
	art.EnsureCatalog()
	ids := [2]string{"", paletteID(art.Palette)}
	art.Catalog.Sets[0].PreviewPaletteIDs = ids
	if err := lib.PublishTileSet("Tree", art); err == nil {
		t.Fatal("published missing second preview")
	}
	if err := lib.PublishPalette("Autumn", art.Palette); err != nil {
		t.Fatal(err)
	}
	if err := lib.PublishTileSet("Tree", art); err != nil {
		t.Fatal(err)
	}
	entries, err := lib.TileSets()
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	if err := os.Remove(lib.projectPath(palettes, ids[1])); err != nil {
		t.Fatal(err)
	}
	got, err := lib.LoadTileSet(entries[0])
	if err != nil || got.SetForSlot(0).PreviewPaletteIDs != ids {
		t.Fatal("missing preview must remain repairable", err)
	}
	path := lib.projectPath(tileSets, entries[0].ID)
	for _, invalid := range []any{
		map[string]any{"version": 3, "previewPaletteId": ids[1], "tiles": art.Tiles},
		publishedSet{Version: 3, Previews: []string{ids[1]}, Tiles: art.Tiles},
	} {
		if err := writeArtwork(path, invalid); err != nil {
			t.Fatal(err)
		}
		if _, err := lib.LoadTileSet(entries[0]); err == nil {
			t.Fatal("accepted obsolete or incomplete preview pair")
		}
	}
}
