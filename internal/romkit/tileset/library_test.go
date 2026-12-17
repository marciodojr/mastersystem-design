package tileset_test

import (
	"github.com/marciodojr/mastersystem-design/internal/romkit/projectassets"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/assetlibrary"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tileset"
)

func TestMismatchedLibrarySheetLeavesProjectUntouched(t *testing.T) {
	dir := t.TempDir()
	lib := assetlibrary.Library{Dir: dir}
	art := tile.NewProject()
	if err := lib.PublishTileSet("Coin", art); err != nil {
		t.Fatal(err)
	}
	entries, err := lib.TileSets()
	if err != nil || len(entries) != 1 {
		t.Fatal(entries, err)
	}
	entry := entries[0]
	path := filepath.Join(dir, entry.Kind, entry.ID, "layout.json")
	if err := os.WriteFile(path, []byte(`{"name":"Coin","columns":1,"rows":1,"cells":[{"pattern":0}],"patternSHA256":"wrong"}`), 0644); err != nil {
		t.Fatal(err)
	}
	dst := tile.NewProject()
	before := dst.Clone()
	catalog := projectassets.NewPalettes(dst.Palette)
	old := catalog.Clone()
	if err := tileset.ImportLibrarySet(&dst, catalog, "Local", lib, entry, art); err == nil || !reflect.DeepEqual(*catalog, old) || !reflect.DeepEqual(dst, before) {
		t.Fatalf("expected atomic rejection of mismatched art, got %v", err)
	}
}
