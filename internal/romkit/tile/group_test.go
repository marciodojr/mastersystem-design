package tile

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestSheetGroupValidation(t *testing.T) {
	// Only the first two tiles of the last row exist. Blanks and overlapping
	// groups within that area are valid, including a named one-tile group.
	first := SheetGroup{ID: 1, Name: "Frame", Width: 2, Height: 2}
	second := SheetGroup{ID: 2, Name: "Detail", X: 1, Y: 1, Width: 1, Height: 1}
	if err := ValidateGroups([]SheetGroup{first, second}, 3, 2, 1); err != nil {
		t.Fatal(err)
	}
	for _, change := range []func(*SheetGroup){
		func(g *SheetGroup) { g.ID = 0 }, func(g *SheetGroup) { g.ID = 1 },
		func(g *SheetGroup) { g.Name = " " }, func(g *SheetGroup) { g.Name = " fRaMe " }, func(g *SheetGroup) { g.Name = "WHOLE SET" },
		func(g *SheetGroup) { g.X = -1 }, func(g *SheetGroup) { g.Height = 0 }, func(g *SheetGroup) { g.Width = 2 },
		func(g *SheetGroup) { g.Y = 2 }, func(g *SheetGroup) { g.X = int(^uint(0) >> 1) },
	} {
		invalid := second
		change(&invalid)
		if ValidateGroups([]SheetGroup{first, invalid}, 3, 2, 1) == nil {
			t.Errorf("accepted invalid group %+v", invalid)
		}
	}
}

func TestSheetGroupsSurviveEditingDuplicationAndResize(t *testing.T) {
	p := NewProject()
	set, err := p.SizeSheet(0, "Player", 6, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	pose := SheetGroup{ID: 23, Name: "Step", X: 3, Y: 0, Width: 3, Height: 4}
	p.Catalog.Sheets[0].Groups = []SheetGroup{pose}
	original := p.Clone()
	if _, err = p.SizeSheet(set, "", 5, 4, 0); err == nil || !reflect.DeepEqual(p, original) {
		t.Fatal("crop through group must fail before mutation")
	}
	if _, err = p.SizeSheet(set, "", 7, 5, 0); err != nil {
		t.Fatal(err)
	}
	pixels, err := p.SheetPixels(set)
	if err != nil {
		t.Fatal(err)
	}
	pixels[3][5] = 3
	p, err = p.EditSheet(set, pixels, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = p.DuplicateSet(set, "Player B"); err != nil {
		t.Fatal(err)
	}
	p.Catalog.Sheets[1].Groups[0].Name = "Jump"
	if p.Catalog.Sheets[0].Groups[0] != pose || original.Catalog.Sheets[0].Groups[0] != pose {
		t.Fatal("duplicate shared group data")
	}
	path := filepath.Join(t.TempDir(), "tiles.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	q, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(q.Catalog.Sheets, p.Catalog.Sheets) {
		t.Fatal("reopening changed the saved sheets")
	}
	q.Catalog.Sheets[0].Groups[0].Width = 10
	if q.Validate() == nil {
		t.Fatal("project accepted a group beyond its sheet")
	}
}
