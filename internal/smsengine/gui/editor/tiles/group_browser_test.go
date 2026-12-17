package tiles

import (
	"fmt"
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
	"github.com/marciodojr/mastersystem-design/internal/smsengine/gui/editor/groupgrid"
)

func TestGroupBrowserControls(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Furniture", 8, 8, 0)
	if err != nil {
		t.Fatal(err)
	}
	groups := make([]tile.SheetGroup, 64)
	for i := range groups {
		groups[i] = tile.SheetGroup{ID: uint64(i + 1), Name: fmt.Sprintf("Item %02d", i), X: i % 8, Y: i / 8, Width: 1, Height: 1}
	}
	p, err = p.WithGroups(id, groups)
	if err != nil {
		t.Fatal(err)
	}
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		v, err := NewEmbedded(p, nil, t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer v.Dispose()
		v.Layout(size.X, size.Y)
		v.RevealImportedSet(id)
		before := v.CaptureHistory()
		r := v.layout().inspector.Inset(8)
		input := func(pt image.Point, in interaction.Input) {
			t.Helper()
			v.Events = in
			if err := v.UpdateAt(pt.X, pt.Y); err != nil {
				t.Fatal(err)
			}
		}
		click := func(pt image.Point) {
			input(pt, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
		}
		click(v.inspectorLayout(r).section("groups").Header.Min.Add(image.Pt(5, 5)))
		body := v.inspectorLayout(r).section("groups").Content
		scroll := v.colors.scroll
		b := &v.groups
		grid := b.layout(body)
		if grid.Columns != 8 || grid.Rows != 7 {
			t.Fatal("default group grid", grid)
		}
		art, info := groupgrid.PreviewBounds(body, groupgrid.PreviewHeight)
		row := groupSearch(body)
		if art.Max.X != info.Min.X || !art.Union(info).In(r) || art.Max.Y >= body.Min.Y+groupActionTop ||
			row.Grid.Size() != ui.IconOnly.Size() || row.Search.Max.X+ui.ToolbarButtonGap != row.Grid.Min.X ||
			row.Search.Min.Y != row.Grid.Min.Y || row.Grid.Max.Y >= grid.Panel.Min.Y || !row.Grid.In(r) {
			t.Fatal("group preview or search layout", size, art, info, row)
		}
		first := grid.Bounds.Min.Add(image.Pt(8, 8))
		click(groupSearch(body).Grid.Min.Add(image.Pt(10, 10)))
		if !b.HideGrid {
			t.Fatal("Grid toggle")
		}
		input(first, interaction.Input{WheelY: -1})
		if b.PickerRow != 1 || v.colors.scroll != scroll {
			t.Fatal("wheel escaped grid", b.PickerRow, v.colors.scroll)
		}
		input(first, interaction.Input{Primary: true, WheelY: 1})
		if b.zoom != 4 {
			t.Fatal("zoom", b.zoom)
		}
		search := groupSearch(body).Search.Min.Add(image.Pt(8, 8))
		click(search)
		var undo func(bool)
		v.OnSearchEdit(func(fn func(bool)) { undo = fn })
		input(search, interaction.Input{Text: []rune("iTEM 23")})
		if !v.SearchFocused() || b.query != "iTEM 23" || undo == nil {
			t.Fatal("group search focus or history", b.query)
		}
		undo(false)
		if b.query != "" {
			t.Fatal("undo search")
		}
		undo(true)
		click(first)
		if v.selectedRegion() != image.Rect(7, 2, 8, 3) || v.SearchFocused() || b.PickerRow != 0 {
			t.Fatal("filtered group", v.selectedRegion(), b.PickerRow, b.slots)
		}
		if !reflect.DeepEqual(v.project, before.Project) {
			t.Fatal("browsing changed artwork")
		}
	}
}
