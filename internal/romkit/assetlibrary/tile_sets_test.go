package assetlibrary

import (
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
