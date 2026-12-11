package tile

import (
	"bytes"
	"path/filepath"
	"slices"
	"testing"
)

func TestTileCatalogMigratesAndPreservesIdentity(t *testing.T) {
	project := NewProject()
	project.Tiles = append(project.Tiles, Tile{2})
	patterns, palette, err := project.Encode()
	if err != nil {
		t.Fatal(err)
	}
	project.EnsureCatalog()
	first, second := project.Catalog.Slots[0], project.Catalog.Slots[1]
	project.EnsureCatalog()
	migrated, migratedPalette, err := project.Encode()
	if err != nil || !bytes.Equal(patterns, migrated) || !bytes.Equal(palette, migratedPalette) {
		t.Fatalf("migration changed ROM assets: %v", err)
	}

	if err := project.CreateSet("Dungeon Collection"); err != nil {
		t.Fatal(err)
	}
	set := project.SetForSlot(2)
	if err := project.RenameSet(set.ID, "Dungeon"); err != nil {
		t.Fatal(err)
	}
	if err := project.CreateSet(" dungeon "); err == nil || len(project.Tiles) != 3 {
		t.Fatal("duplicate names should leave patterns unchanged")
	}
	project.SwapTiles(0, 1)
	if project.Catalog.Slots[0] != second || project.Catalog.Slots[1] != first || project.Tiles[0][0] != 2 {
		t.Fatal("moving a pattern must move its identity with it")
	}
	path := filepath.Join(t.TempDir(), "tiles.json")
	if err := project.Save(path); err != nil {
		t.Fatal(err)
	}
	reopened, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if reopened.Catalog.Slots[0] != second || reopened.Catalog.Slots[2] != project.Catalog.Slots[2] ||
		reopened.SetForSlot(2) != (TileSet{ID: set.ID, Name: "Dungeon"}) {
		t.Fatalf("saved tile identities or names changed: %+v", reopened.Catalog)
	}
	reopened.Catalog.Slots[1].ID = second.ID
	if err := reopened.Save(path); err == nil {
		t.Fatal("duplicate tile identities must be rejected before saving")
	}
}

func TestAppendSetSlotsPreservesProjectOrderAndLimit(t *testing.T) {
	project := NewProject()
	project.Tiles = append(project.Tiles, Tile{}, Tile{})
	if err := project.CreateSet("Forest"); err != nil {
		t.Fatal(err)
	}
	forest := project.SetForSlot(3).ID
	if err := project.AddTiles(forest, []Tile{{}}); err != nil {
		t.Fatal(err)
	}
	project.SwapTiles(1, 3)
	if got := project.AppendSetSlots(nil, forest, 5); !slices.Equal(got, []int{1, 4}) {
		t.Fatalf("forest slots = %v, want [1 4]", got)
	}
	if got := project.AppendSetSlots(nil, forest, 4); !slices.Equal(got, []int{1}) {
		t.Fatalf("forest slots below limit = %v, want [1]", got)
	}
	if got := project.AppendSetSlots(nil, 0, 4); !slices.Equal(got, []int{0, 1, 2, 3}) {
		t.Fatalf("all slots below limit = %v, want [0 1 2 3]", got)
	}
}

func TestDuplicateSetCopiesPatternsAndAllocatesFreshIdentities(t *testing.T) {
	project := NewProject()
	project.Tiles[0][0] = 3
	if err := project.CreateSet("Other"); err != nil {
		t.Fatal(err)
	}
	if err := project.AddTiles(1, []Tile{{9}}); err != nil {
		t.Fatal(err)
	}
	originalSlots := slices.Clone(project.Catalog.Slots)
	if err := project.DuplicateSet(1, "Default Copy"); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(project.Tiles, []Tile{{3}, {}, {9}, {3}, {9}}) ||
		!slices.Equal(project.Catalog.Slots[:3], originalSlots) {
		t.Fatalf("unexpected patterns or original slots: %v, %v", project.Tiles, project.Catalog.Slots)
	}
	copySet := project.SetForSlot(3)
	if copySet.Name != "Default Copy" || copySet.ID == 1 ||
		project.Catalog.Slots[3] != (TileSlot{ID: 4, Set: copySet.ID}) ||
		project.Catalog.Slots[4] != (TileSlot{ID: 5, Set: copySet.ID}) {
		t.Fatalf("unexpected duplicate identities: %+v, %+v", copySet, project.Catalog.Slots)
	}
	project.Tiles[3][0] = 5
	if project.Tiles[0][0] != 3 {
		t.Fatal("editing the duplicate edited its source")
	}
	if err := project.AddTiles(copySet.ID, make([]Tile, MaxTiles-len(project.Tiles))); err != nil {
		t.Fatal(err)
	}
	next := project.Catalog.NextID
	if err := project.DuplicateSet(1, "Over capacity"); err == nil ||
		len(project.Catalog.Sets) != 3 || len(project.Catalog.Slots) != MaxTiles || project.Catalog.NextID != next {
		t.Fatal("a failed duplicate changed the catalog")
	}
}

func TestWithoutSlotsKeepsSurvivorIdentityAndRetiresEmptySet(t *testing.T) {
	project := NewProject()
	if err := project.CreateSet("To Remove"); err != nil {
		t.Fatal(err)
	}
	if err := project.AddTiles(1, []Tile{{9}}); err != nil {
		t.Fatal(err)
	}
	next, remap, err := project.WithoutSlots([]int{1})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(remap, []int{0, -1, 1}) ||
		!slices.Equal(next.Tiles, []Tile{{}, {9}}) || len(next.Catalog.Sets) != 1 ||
		next.Catalog.Slots[1] != project.Catalog.Slots[2] || len(project.Catalog.Sets) != 2 {
		t.Fatalf("unexpected removal: slots %v, tiles %v, catalog %+v", remap, next.Tiles, next.Catalog)
	}
	path := filepath.Join(t.TempDir(), "tiles.json")
	if err := next.Save(path); err != nil {
		t.Fatal(err)
	}
	reopened, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := reopened.CreateSet("New"); err != nil {
		t.Fatal(err)
	}
	if got := reopened.Catalog.Slots[2]; got != (TileSlot{ID: 4, Set: 3}) {
		t.Fatalf("reused a deleted identity after reopening: %+v", got)
	}
	if _, _, err := project.WithoutSlots([]int{0, 1, 2}); err == nil {
		t.Fatal("allowed removing every pattern")
	}
}

func TestImportSetCopiesPatternsAndPreservesHardwarePalette(t *testing.T) {
	target := NewProject()
	source := NewProject()
	source.Palette[4], source.Palette[2] = source.Palette[2], source.Palette[4]
	source.Tiles[0][3] = 4
	palette := target.Palette
	if err := target.ImportSet("Forest", "library-entry", source); err != nil {
		t.Fatal(err)
	}
	if target.Palette != palette || target.Tiles[1][3] != 2 ||
		target.SetForSlot(1) != (TileSet{ID: 2, Name: "Forest", LibraryID: "library-entry"}) {
		t.Fatal("import did not remap colors exactly or retain provenance")
	}
	target.Tiles[1][3] = 3
	if source.Tiles[0][3] != 4 {
		t.Fatal("the imported tile shares mutable state with its source")
	}
	if err := target.ImportSet("forest", "different-entry", source); err == nil {
		t.Fatal("import overwrote an existing local set")
	}
	source.Palette[4] = 0x01
	if err := target.ImportSet("Incompatible", "library-entry", source); err == nil ||
		len(target.Tiles) != 2 || len(target.Catalog.Sets) != 2 || target.Palette != palette {
		t.Fatal("an incompatible import changed the project")
	}
}
