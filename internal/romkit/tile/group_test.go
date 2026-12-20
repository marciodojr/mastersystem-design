package tile

import (
	"image"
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
	p, err = p.EditSheet(set, pixels)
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

func TestFrameSheetAndGroups(t *testing.T) {
	p := NewProject()
	id, err := p.SizeSheet(0, "Poses", 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	pixels, _ := p.SheetPixels(id)
	pixels[0][0] = 1
	p, err = p.PaintSheet(id, pixels, map[image.Point]byte{{-16, -8}: 2}, 0)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), "poses.json")
	if err := p.Save(path); err != nil {
		t.Fatal(err)
	}
	p, err = Load(path)
	if err != nil {
		t.Fatal(err)
	}
	s, _ := p.SheetFor(id)
	keep, err := p.NonblankCells(id, image.Rect(0, 0, 3, 2), nil)
	if err != nil || s.Columns != 3 || s.Rows != 2 || len(s.Cells) != 6 || len(keep) != 2 || !keep[image.Pt(0, 0)] || !keep[image.Pt(2, 1)] {
		t.Fatal(s, keep, err)
	}
	r := image.Rect(0, 0, 2, 2)
	frames, err := s.GroupFrames(r, image.Pt(1, 1), "Walk")
	if err != nil || len(frames) != 4 || frames[2].Name != "Walk 3" || frames[2].Bounds().Min != image.Pt(0, 1) {
		t.Fatal(frames, err)
	}
	frames[0].PoseOnly = true
	p, err = p.WithGroups(id, frames)
	if err != nil {
		t.Fatal(err)
	}
	original := p.Clone()
	if _, err = p.FrameSheet(id, image.Rect(1, 0, 3, 2), 0); err == nil {
		t.Fatal("lost group")
	}
	next, err := p.FrameSheet(id, image.Rect(-1, -1, 3, 2), 0)
	if err != nil {
		t.Fatal(err)
	}
	ns, _ := next.SheetFor(id)
	if !reflect.DeepEqual(p, original) || ns.Groups[0].Bounds().Min != image.Pt(1, 1) || len(ns.Cells) != 12 || !ns.Groups[0].PoseOnly || ns.Cells[5] != s.Cells[0] {
		t.Fatal("bounds changed identities", ns)
	}
	if _, err := ns.GroupFrames(r, image.Pt(1, 1), "walk"); err != DuplicateGroupName("Walk 1") {
		t.Fatalf("expected the existing spelling of the conflicting frame, got %v", err)
	}
	if _, err := ns.GroupFrames(r, image.Pt(3, 1), "Jump"); err == nil {
		t.Fatal("partial frame")
	}
}

func TestFrameGridMatchesGroupFrames(t *testing.T) {
	full := image.Rect(0, 0, 6, 4)
	for _, tc := range []struct {
		name    string
		region  image.Rectangle
		frame   image.Point
		padding int
		want    image.Point
	}{
		{"whole", full, full.Size(), 0, image.Pt(1, 1)},
		{"multiple", full, image.Pt(2, 2), 0, image.Pt(3, 2)},
		{"uneven width", full, image.Pt(4, 2), 0, image.Point{}},
		{"uneven height", full, image.Pt(2, 3), 0, image.Point{}},
		{"zero width", full, image.Pt(0, 1), 0, image.Point{}},
		{"outside", image.Rect(1, 0, 7, 4), image.Pt(1, 1), 0, image.Point{}},
		{"padded end", full, image.Pt(2, 2), 1, image.Point{}},
		{"before padding", image.Rect(1, 2, 5, 4), image.Pt(2, 1), 1, image.Pt(2, 2)},
		{"above padding", image.Rect(2, 1, 6, 3), image.Pt(2, 2), 1, image.Pt(2, 1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := Sheet{Columns: 6, Rows: 4, Padding: tc.padding}
			grid, ok := s.FrameGrid(tc.region, tc.frame)
			if grid != tc.want || ok != (tc.want != image.Point{}) {
				t.Fatalf("grid %v, valid %v", grid, ok)
			}
			batch, err := s.GroupFrames(tc.region, tc.frame, "Walk")
			if (err == nil) != ok || len(batch) != grid.X*grid.Y {
				t.Fatalf("groups %v, error %v", batch, err)
			}
			for i, g := range batch {
				want := tc.region.Min.Add(image.Pt(i%grid.X*tc.frame.X, i/grid.X*tc.frame.Y))
				if g.Bounds().Min != want || g.Bounds().Size() != tc.frame {
					t.Fatalf("frame %d: %v", i, g)
				}
			}
		})
	}
}
