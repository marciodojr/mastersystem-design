package maps

import (
	"image"
	"strings"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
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

func pickerTestEditor(p tile.Project, size image.Point) *Editor {
	w := Editor{State: &shell.State{Size: size, Tab: shell.MapTab}, Graphics: func() tile.Project { return p }}
	w.OpenRooms(RoomList{Entries: []MapRoom{{Stored: Room{Layers: tilemap.NewLayers()}}}}, p)
	return &w
}

func TestMapSourceSelectionKeepsOnlyCompatibleBrush(t *testing.T) {
	p := tile.NewProject()
	items, err := p.SizeSheet(0, "Furniture", 3, 2, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(items, []tile.SheetGroup{
		{ID: 1, Name: "Chest", Width: 2, Height: 2},
		{ID: 2, Name: "Pose", X: 2, Width: 1, Height: 1, PoseOnly: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	single, err := p.SizeSheet(0, "Stone", 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := pickerTestEditor(p, size)
		r := &w.Room
		l := w.Layout()
		menu := l.filterMenu()
		choose := func(id tile.SetID) {
			t.Helper()
			row := 0
			for i, s := range p.Catalog.Sets {
				if s.ID == id {
					row = i + 1
				}
			}
			w.updateInspectorControls(menu.Trigger().Min, true, true, l)
			w.updateInspectorControls(menu.Row(row).Min, true, true, l)
			if r.PickerFilter.Set != id || r.PickerFilter.Open {
				t.Fatalf("%v: source %d not selected", size, id)
			}
		}
		choose(items)
		if len(r.filteredGroups) != 2 || r.groups[0].title != "Whole set" || r.groups[1].title != "Chest" {
			t.Fatal("expected sheet and named group only", r.groups)
		}
		r.useGroup(1)
		r.Transform = tilemap.Rotate90
		r.overridePalette = true
		choose(items)
		if r.BrushName() != "Chest" || r.Transform != tilemap.Rotate90 || !r.overridePalette {
			t.Fatal("reselecting the source reset the brush")
		}
		choose(single)
		if r.BrushName() != "" || r.Transform != tilemap.Identity || r.overridePalette || len(r.filteredGroups) != 1 || r.groups[0].region != image.Rect(0, 0, 1, 1) {
			t.Fatal("new source retained a stale brush or listed extra tiles", r.groups)
		}
		choose(0)
		if r.Dirty || r.History.Len(false) != 0 || r.History.Len(true) != 0 {
			t.Fatal("source selection changed room history")
		}
	}
}

func TestMapClearSearchRevealsActiveGroup(t *testing.T) {
	var r Room
	for i := 1; i <= 55; i++ {
		r.groups = append(r.groups, groupChoice{set: 1, id: uint64(i), name: "Other"})
	}
	r.groups[54].name = "Stone details"
	l := Layout{PickerRows: 2, PickerColumns: 8}
	r.Search = "DeTaIlS"
	r.pickerSearchChanged()
	if len(r.filteredGroups) != 1 {
		t.Fatal(r.filteredGroups)
	}
	r.useGroup(r.filteredGroups[0])
	r.clampPicker(l)
	r.Search = "missing"
	r.pickerSearchChanged()
	r.clampPicker(l)
	if len(r.filteredGroups) != 0 || r.PickerRow != 0 || r.groupIndex() != 54 {
		t.Fatal("no matches should preserve the brush")
	}
	r.Search = ""
	r.pickerSearchChanged()
	r.clampPicker(l)
	if r.PickerRow != 5 || r.groupIndex() != 54 {
		t.Fatalf("selected group %d, first visible row %d", r.groupIndex(), r.PickerRow)
	}
	r.PickerRow = 0
	r.clampPicker(l)
	if r.PickerRow != 0 {
		t.Fatal("manual scrolling snapped back to brush")
	}
}

func TestMapThumbnailGridIndependentOfCanvas(t *testing.T) {
	p := tile.NewProject()
	if _, err := p.SizeSheet(0, "Stone", 1, 1, 0); err != nil {
		t.Fatal(err)
	}
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := pickerTestEditor(p, size)
		r := &w.Room
		r.useGroup(0)
		r.Transform = tilemap.Rotate90
		l := w.Layout()
		var button image.Rectangle
		for i, c := range Inspector.TilesetControls {
			if c.Option == tilesetGrid {
				button = l.PickerOption(i)
			}
		}
		if button.Empty() || !button.In(l.Clip) {
			t.Fatalf("%v: grid button clipped", size)
		}
		for _, hidden := range []bool{true, false} {
			w.updateInspectorControls(button.Min, true, true, l)
			if r.Browser.HideGrid != hidden || r.HideGrid || r.groupIndex() != 0 || r.Transform != tilemap.Rotate90 || r.Dirty || r.History.Len(false) != 0 {
				t.Fatalf("%v: toggling group borders affected the map or brush", size)
			}
		}
	}
}

func TestMapGroupScrollbarSelectsLastFilteredPicture(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := pickerTestEditor(tile.NewProject(), size)
		r := &w.Room
		r.thumbnailZoom = 4
		r.groups = nil
		for i := 1; i <= 110; i++ {
			name := "Other"
			if i%2 == 0 {
				name = "Stone"
			}
			r.groups = append(r.groups, groupChoice{set: 1, id: uint64(i), name: name})
		}
		r.Search = "stone"
		r.pickerSearchChanged()
		l := w.Layout()
		g := l.groupGrid()
		bar := r.PickerScrollbar(l, len(r.filteredGroups))
		if bar.Thumb.Empty() {
			t.Fatal("expected overflow")
		}
		end := bar.Track.Max.Sub(image.Pt(1, 1))
		w.updateInspectorControls(end, true, true, l)
		w.updateInspectorControls(end, false, false, l)
		if r.Dragging || r.PickerRow != g.Limit(55) || r.groupIndex() != -1 {
			t.Fatalf("%v: track did not scroll independently", size)
		}
		first, last := g.Window(r.PickerRow, 55)
		at := g.Picture(last - first - 1).Min.Add(g.Bounds.Min)
		w.updateInspectorControls(at, true, true, l)
		if r.groupIndex() != 109 || r.Dirty {
			t.Fatalf("%v: selected %d", size, r.groupIndex())
		}
		w.updateInspectorControls(at.Add(image.Pt(g.Cell, 0)), true, true, l)
		if r.groupIndex() != 109 {
			t.Fatal("empty cell replaced selected brush")
		}
	}
}

func TestMapBrushHeaderPreservesNamedBrush(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Items", 3, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(id, []tile.SheetGroup{{ID: 1, Name: "Stone", Width: 2, Height: 1}})
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		w := pickerTestEditor(p, size)
		r := &w.Room
		r.Search = "Stone"
		r.pickerSearchChanged()
		r.useGroup(r.filteredGroups[0])
		r.Transform = tilemap.Rotate90
		for _, closed := range []bool{true, false} {
			l := w.Layout()
			w.updateInspectorControls(InspectorHeader(l.BrushSection).Min, true, true, l)
			l = w.Layout()
			if l.BrushPreview.Empty() != closed || l.Picker.Empty() != closed || l.Search.Empty() != closed {
				t.Fatalf("%v: inconsistent Brush layout when collapsed=%v", size, closed)
			}
			if r.group.id != 1 || r.Search != "Stone" || r.groupSize() != image.Pt(1, 2) || r.Dirty || r.History.Len(false) != 0 {
				t.Fatal("toggling Brush changed selection, orientation, search or room history")
			}
		}
	}
}

func TestMapGroupHintUsesSheetOrientation(t *testing.T) {
	var r Room
	r.groups = []groupChoice{{name: "Stone details · Items", region: image.Rect(3, 4, 5, 5)}}
	r.useGroup(0)
	r.Transform = tilemap.Rotate270
	if got := r.groupHint(0); got != "Stone details · Items · 2 × 1 tiles" {
		t.Fatal(got)
	}
	if size := r.groupSize(); size != image.Pt(1, 2) {
		t.Fatal(size)
	}
	r.Search = "tiles"
	r.FilterPicker()
	if len(r.filteredGroups) != 0 {
		t.Fatal("search matched the dimensions label")
	}
}
