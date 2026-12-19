package maps

import (
	"image"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/shell"
)

func TestMapGroupChoices(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Items", 3, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(id, []tile.SheetGroup{{ID: 1, Name: "Pose", Width: 1, Height: 1, PoseOnly: true}, {ID: 2, Name: "Chest", X: 1, Width: 2, Height: 2}})
	if err != nil {
		t.Fatal(err)
	}
	got := groupChoices(p, id, "")
	if len(got) != 2 || got[0].named || got[0].region != image.Rect(0, 0, 3, 2) || !got[1].named || got[1].region != image.Rect(1, 0, 3, 2) {
		t.Fatal(got)
	}
	if len(groupChoices(p, 0, "cHeSt")) != 1 || len(groupChoices(p, 0, "pose")) != 0 {
		t.Fatal("visibility or search")
	}
}

func TestInitialPaletteAndGroupSourceBanks(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Items", 2, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(id, []tile.SheetGroup{{ID: 1, Name: "Single", Width: 1, Height: 1}})
	if err != nil {
		t.Fatal(err)
	}
	s, _ := p.SheetFor(id)
	s.Cells[1].Palette = 0
	w := Editor{State: &shell.State{Size: image.Pt(848, 620), Tab: shell.MapTab}}
	w.OpenRooms(RoomList{Entries: []MapRoom{{}}}, p)
	r := &w.Room
	if bank := r.brushPalette(); r.paletteChoice() != 0 || bank != nil || r.Dirty {
		t.Fatal("opening Map must follow tile colors without editing")
	}
	r.overridePalette = true
	r.palette = 1
	w.Activate()
	if r.paletteChoice() != 1 {
		t.Fatal("tab activation reset the palette")
	}
	r.PickerFilter.Set = id
	r.SyncPicker(p)
	r.useGroup(0)
	if r.paletteChoice() != mixedPalette || r.brushPalette() != nil {
		t.Fatal("mixed source incorrectly forced a bank")
	}
	l := w.Layout()
	menu := l.PlacementColors()
	r.placementMenu = true
	w.choosePlacementColors(l, menu.Row(2).Min.Add(image.Pt(4, 4)), true)
	if r.placementMenu || !w.PointerClaimed || r.brushPalette() == nil || *r.brushPalette() != 1 || r.Dirty {
		t.Fatal("placement override should only change the brush", menu, l.Clip)
	}
	r.placementMenu = true
	w.choosePlacementColors(l, menu.Row(0).Min.Add(image.Pt(4, 4)), true)
	if r.paletteChoice() != mixedPalette || r.brushPalette() != nil {
		t.Fatal("return to per-cell colors")
	}
	r.useGroup(1)
	if r.paletteChoice() != 1 || r.brushPalette() != nil || r.Dirty {
		t.Fatal("uniform source did not indicate its bank")
	}
}

func TestGroupPlacementHint(t *testing.T) {
	var warning string
	w := Editor{Warn: func(err error) { warning = err.Error() }}
	r := &w.Room
	check := func(at image.Point, want string) {
		t.Helper()
		got := r.placementHint(at)
		if (want == "" && got != "") || !strings.Contains(got, want) {
			t.Fatalf("at %v: got %q, want %q", at, got, want)
		}
		if got != "" {
			warning = ""
			w.beginPlacement(at)
			if warning != got || r.Placement.Active() || r.Dirty {
				t.Fatalf("blocked press: warning %q, expected %q and no edit", warning, got)
			}
		}
	}
	r.Tool = PaintTiles
	check(image.Pt(1, 1), "")
	r.group = groupChoice{set: 1, region: image.Rect(0, 0, 32, 24)}
	check(image.Point{}, "")
	check(image.Pt(1, 0), "top-left")
	r.Transform = tile.Rotate90
	check(image.Point{}, "24 × 32")
	r.Tool = PaintScenery
	r.group.region = image.Rect(3, 4, 5, 7)
	check(image.Pt(29, 22), "")
	check(image.Pt(30, 22), "3 × 2")
	check(image.Pt(29, 23), "room edge")
	r.Tool = SelectCells
	check(image.Pt(31, 23), "")
}
