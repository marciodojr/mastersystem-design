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

func groupBrowserProject(t *testing.T) (tile.Project, tile.SetID) {
	t.Helper()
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
	return p, id
}

func TestCompactGroupScroll(t *testing.T) {
	p, id := groupBrowserProject(t)
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.Layout(848, 520)
	v.RevealImportedSet(id)
	clip := v.layout().inspector.Inset(8)
	input := func(at image.Point, in interaction.Input) {
		t.Helper()
		v.Events = in
		if err := v.UpdateAt(at.X, at.Y); err != nil {
			t.Fatal(err)
		}
	}
	click := func(at image.Point) {
		input(at, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
		input(at, interaction.Input{})
	}
	for _, section := range []string{"colors", "groups"} {
		click(v.inspectorLayout(clip).section(section).Header.Min.Add(image.Pt(5, 5)))
	}
	grid := v.groups.layout(v.inspectorLayout(clip).section("groups").Content).ClipRows(clip)
	at := grid.Bounds.Min.Add(image.Pt(6, 6))
	if grid.Rows != 1 || !at.In(clip) {
		t.Fatal("expected one visible row", grid)
	}
	scroll, rev := v.colors.scroll, v.EditRevision()
	// The extra Whole set picture puts Item 63 at slot 64.
	last := len(v.sheet.layout.Groups)
	for range 4 * grid.Limit(last+1) {
		input(at, interaction.Input{WheelY: -0.25})
	}
	click(at.Add(grid.Picture(last % grid.Columns).Min))
	if v.art.focusedGroup != 64 || v.selectedRegion() != image.Rect(7, 7, 8, 8) || v.colors.scroll != scroll || v.EditRevision() != rev {
		t.Fatal("last picture must be selectable without moving the inspector or editing", v.art.focusedGroup, v.groups.PickerRow)
	}
}

func TestGroupBrowserControls(t *testing.T) {
	p, id := groupBrowserProject(t)
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		v, err := NewEmbedded(p, t.TempDir(), nil)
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
		if grid.Columns != 7 || grid.Rows != 7 {
			t.Fatal("default group grid", grid)
		}
		art, info := groupgrid.PreviewBounds(body, groupgrid.PreviewHeight)
		row := groupSearch(body)
		if art.Max.X != info.Min.X || !art.Union(info).In(r) || art.Max.Y >= body.Min.Y+groupActionTop ||
			row.Grid.Size() != ui.IconOnly.Size() || row.Zoom.Size() != ui.IconOnly.Size() ||
			row.Search.Max.X+ui.ToolbarButtonGap != row.Zoom.Min.X || row.Zoom.Max.X+ui.ToolbarButtonGap != row.Grid.Min.X ||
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
		click(b.layout(body).Bounds.Min.Add(image.Pt(8, 8)))
		if v.selectedRegion() != image.Rect(7, 2, 8, 3) || v.SearchFocused() || b.PickerRow != 0 {
			t.Fatal("filtered group", v.selectedRegion(), b.PickerRow, b.slots)
		}
		if !reflect.DeepEqual(v.project, before.Project) {
			t.Fatal("browsing changed artwork")
		}
	}
}

func TestCancelRemovalKeepsOverlappingGroup(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newMirroredSheetView(t)
			v.Layout(size.X, size.Y)
			first := tile.SheetGroup{ID: 3, Name: "Gem", X: 1, Width: 1, Height: 1}
			second := tile.SheetGroup{ID: 17, Name: "Coin", X: 1, Width: 1, Height: 1, PoseOnly: true}
			state := v.CaptureHistory()
			state.Project.Catalog.Sheets[0].Groups = []tile.SheetGroup{first, second}
			v.RestoreHistory(state)
			input := func(at image.Point, in interaction.Input) {
				t.Helper()
				v.Events = in
				if err := v.UpdateAt(at.X, at.Y); err != nil {
					t.Fatal(err)
				}
			}
			click := func(at image.Point) {
				t.Helper()
				input(at, interaction.Input{Left: interaction.Button{Clicked: true, Down: true}})
				input(at, interaction.Input{})
			}
			clip := v.layout().inspector.Inset(8)
			click(v.inspectorLayout(clip).section("groups").Header.Min.Add(image.Pt(5, 5)))
			body := v.inspectorLayout(clip).section("groups").Content
			grid := v.groups.layout(body)
			// Whole set precedes the two named groups.
			click(grid.Bounds.Min.Add(grid.Picture(2).Min).Add(image.Pt(6, 6)))
			before := v.CaptureHistory()
			rev := v.EditRevision()
			v.report("Undid tile edit.", false)
			status := v.status
			remove := image.Pt(body.Min.X+body.Dx()*3/4, body.Min.Y+groupActionTop+2*32+14)
			dialog := ui.LayoutDialog(size, 560, 68)
			request := func() {
				t.Helper()
				click(remove)
				if !v.confirmDialog.Open || v.sheet.pending == nil || v.sheet.pendingStatus != "Removed Coin. Artwork kept." {
					t.Fatal("wrong removal target", v.art.focusedGroup, v.sheet.pendingStatus)
				}
			}
			for _, route := range []string{"Cancel", "Escape"} {
				request()
				if route == "Cancel" {
					click(dialog.Cancel.Min.Add(dialog.Cancel.Size().Div(2)))
				} else {
					input(remove, interaction.Input{Keys: []string{"Escape"}})
				}
				if v.confirmDialog.Open || v.sheet.pending != nil || v.sheet.pendingStatus != "" || v.status != status {
					t.Fatal(route, "left a pending removal or changed the status", v.status)
				}
				if v.art.focusedGroup != second.ID || v.selectedRegion() != second.Bounds() || v.EditRevision() != rev || !reflect.DeepEqual(v.CaptureHistory(), before) {
					t.Fatal(route, "changed the selection or project")
				}
			}
			request()
			click(dialog.Confirm.Min.Add(dialog.Confirm.Size().Div(2)))
			if v.EditRevision() != rev+1 || v.status != "Removed Coin. Artwork kept." || !reflect.DeepEqual(v.sheet.layout.Groups, []tile.SheetGroup{first}) {
				t.Fatal("retry removed the wrong group", v.sheet.layout.Groups, v.status)
			}
			after := v.CaptureHistory()
			checkDetached := func() {
				t.Helper()
				revision := v.EditRevision()
				click(remove)
				if v.selectedRegion() != second.Bounds() || v.activeGroup(v.selectedRegion()) != -1 || v.confirmDialog.Open || v.sheet.pending != nil || v.EditRevision() != revision {
					t.Fatal("repeated Remove targeted the other group or lost the rectangle")
				}
			}
			checkDetached()
			v.RestoreHistory(before)
			if !reflect.DeepEqual(v.sheet.layout.Groups, []tile.SheetGroup{first, second}) || v.sheet.pendingStatus != "" || v.activeGroup(v.selectedRegion()) != 1 {
				t.Fatal("Undo did not restore both groups and the original target")
			}
			v.RestoreHistory(after)
			if !reflect.DeepEqual(v.sheet.layout.Groups, []tile.SheetGroup{first}) || v.sheet.pendingStatus != "" {
				t.Fatal("Redo restored stale removal state")
			}
			checkDetached()
			click(grid.Bounds.Min.Add(grid.Picture(1).Min).Add(image.Pt(6, 6)))
			click(remove)
			if !v.confirmDialog.Open || v.sheet.pendingStatus != "Removed Gem. Artwork kept." {
				t.Fatal("explicit reselection did not enable Gem removal")
			}
			input(remove, interaction.Input{Keys: []string{"Escape"}})

			// Drawing the same rectangle also starts a fresh selection.
			v.RestoreHistory(before)
			draw := func() {
				at := first.Bounds().Min.Mul(8)
				v.selectShape(at, v.region(), &stroke{origin: at, step: 8})
			}
			draw()
			if v.activeGroup(v.selectedRegion()) != 0 {
				t.Fatal("drawn selection did not match Gem")
			}
			click(remove)
			click(dialog.Confirm.Min.Add(dialog.Confirm.Size().Div(2)))
			checkDetached()
			draw()
			if v.activeGroup(v.selectedRegion()) != 0 || v.sheet.layout.Groups[0].ID != second.ID {
				t.Fatal("redrawing should match Coin")
			}
		})
	}
}

func openGroupPanel(t *testing.T, v *View) (image.Rectangle, func(image.Point)) {
	t.Helper()
	click := func(at image.Point) {
		t.Helper()
		for _, left := range []interaction.Button{{Clicked: true, Down: true}, {}} {
			v.Events = interaction.Input{Left: left}
			if err := v.UpdateAt(at.X, at.Y); err != nil {
				t.Fatal(err)
			}
		}
	}
	clip := v.layout().inspector.Inset(8)
	click(v.inspectorLayout(clip).section("groups").Header.Min.Add(image.Pt(5, 5)))
	body := v.inspectorLayout(clip).section("groups").Content
	return body, click
}

func TestWholeSetAndNamedGroupWithIdenticalBounds(t *testing.T) {
	for _, extent := range []image.Point{{1, 1}, {4, 3}} {
		t.Run(extent.String(), func(t *testing.T) {
			p := tile.NewProject()
			id, err := p.SizeSheet(0, "Art", extent.X, extent.Y, 0)
			if err != nil {
				t.Fatal(err)
			}
			gem := tile.SheetGroup{ID: 7, Name: "Gem", Width: extent.X, Height: extent.Y}
			p, err = p.WithGroups(id, []tile.SheetGroup{gem})
			if err != nil {
				t.Fatal(err)
			}
			v, err := NewEmbedded(p, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer v.Dispose()
			v.Layout(848, 620)
			v.RevealImportedSet(id)
			before, rev := v.CaptureHistory(), v.EditRevision()
			body, click := openGroupPanel(t, v)
			grid := v.groups.layout(body)
			check := func(whole bool) {
				t.Helper()
				if v.selectedRegion() != gem.Bounds() || v.art.wholeSet != whole {
					t.Fatal("wrong selection", v.selectedRegion(), v.art.wholeSet)
				}
				enabled := map[string]bool{}
				v.groupPanel(nil, body, func(_ image.Rectangle, label string, _ bool) bool { enabled[label] = true; return false })
				for _, action := range []string{"pose", "renameGroup", "removeGroup"} {
					if enabled[sheetLabel(action)] == whole {
						t.Fatalf("%s availability wrong for whole set = %t", action, whole)
					}
				}
				if !v.commands.Enabled("tile.editor.fill") {
					t.Fatal("fill unavailable")
				}
			}
			for _, slot := range []int{1, 0, 0, 1} {
				click(grid.Bounds.Min.Add(grid.Picture(slot).Min).Add(image.Pt(6, 6)))
				check(slot == 0)
			}
			v.dispatch("select_all", v.layout())
			check(true)
			v.tool = "select_tiles"
			v.startStroke(image.Point{}, false)
			v.cancelStroke()
			check(true)
			v.startStroke(image.Point{}, false)
			v.dragStroke(extent.Mul(tile.Side).Sub(image.Pt(1, 1)))
			v.gesture.Release()
			check(false)
			if v.EditRevision() != rev || !reflect.DeepEqual(v.CaptureHistory(), before) {
				t.Fatal("selection edited the project")
			}
		})
	}
}

func TestFilteredNamedGroupAfterSheetGrowth(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newMirroredSheetView(t)
			v.Layout(size.X, size.Y)
			state := v.CaptureHistory()
			pattern := tile.Tile{1, 2, 3}
			state.Project.Tiles[0] = pattern
			sheet := &state.Project.Catalog.Sheets[0]
			sheet.Rows = 2
			sheet.Cells = append(sheet.Cells, sheet.Cells...)
			sheet.Groups = []tile.SheetGroup{
				{ID: 2, Name: "Gem", Width: 1, Height: 1},
				{ID: 7, Name: "Pair", X: 1, Y: 1, Width: 2, Height: 1},
			}
			v.RestoreHistory(state)
			body, click := openGroupPanel(t, v)
			grid := v.groups.layout(body)
			first := grid.Bounds.Min.Add(grid.Picture(0).Min).Add(image.Pt(6, 6))
			if v.groupHint(1) != "Gem · 1 × 1 tile" || v.groupHint(2) != "Pair · 2 × 1 tiles" || v.groupName(2) != "Pair" {
				t.Fatal("thumbnail hints and search names", v.groupHint(1), v.groupHint(2), v.groupName(2))
			}
			v.groups.query = "pAiR"
			v.groups.applySearch()
			check := func(y int) {
				t.Helper()
				before, rev := v.CaptureHistory(), v.EditRevision()
				click(first)
				click(first)
				if !reflect.DeepEqual(before.Project, v.CaptureHistory().Project) || rev != v.EditRevision() {
					t.Fatal("selection changed artwork or revision")
				}
				index := y*3 + 1
				if v.selectedRegion() != image.Rect(1, y, 3, y+1) || v.art.focusedGroup != 7 || v.art.wholeSet || v.sheet.active != index {
					t.Fatal("wrong group", v.selectedRegion(), v.art.focusedGroup, v.sheet.active)
				}
				if v.sheet.pixels[index] != tile.FlipHorizontal.Apply(pattern) || v.sheet.pixels[index+1] != pattern {
					t.Fatal("wrong drawing or orientation")
				}
			}
			check(1)
			before := v.CaptureHistory()
			v.Events = interaction.Input{Keys: []string{"Escape"}}
			if err := v.UpdateAt(-1, -1); err != nil {
				t.Fatal(err)
			}
			v.Events = interaction.Input{}
			v.tool = "pencil"
			v.selectedColor = 1
			v.startStroke(image.Pt(3, -4), false)
			v.gesture.Release()
			after := v.CaptureHistory()
			check(2)
			v.RestoreHistory(before)
			check(1)
			v.RestoreHistory(after)
			check(2)
		})
	}
}

func TestGroupZoomAndReturn(t *testing.T) {
	for _, size := range []image.Point{{848, 620}, {1160, 820}} {
		t.Run(size.String(), func(t *testing.T) {
			p := tile.NewProject()
			id, err := p.SizeSheet(0, "Scene", 32, 25, 0)
			if err != nil {
				t.Fatal(err)
			}
			groups := []tile.SheetGroup{
				{ID: 1, Name: "Tree", X: 3, Y: 1, Width: 8, Height: 8},
				{ID: 2, Name: "Corner", X: 31, Y: 24, Width: 1, Height: 1},
			}
			p, err = p.WithGroups(id, groups)
			if err != nil {
				t.Fatal(err)
			}
			v, err := NewEmbedded(p, t.TempDir(), nil)
			if err != nil {
				t.Fatal(err)
			}
			defer v.Dispose()
			v.Layout(size.X, size.Y-ui.ApplicationToolbarHeight-ui.StatusBarHeight)
			v.RevealImportedSet(id)
			body, click := openGroupPanel(t, v)
			grid, row := v.groups.layout(body), groupSearch(body)
			pick := func(i int) { click(grid.Bounds.Min.Add(grid.Picture(i).Min).Add(image.Pt(6, 6))) }
			zoom := func() { click(row.Zoom.Min.Add(row.Zoom.Size().Div(2))) }
			initial := v.layout()
			before, rev := v.CaptureHistory(), v.EditRevision()
			fit := func() {
				t.Helper()
				if v.sheet.framedGroup != 0 || v.layout().content.Bounds != initial.content.Bounds || v.zoomStep != 0 || v.panned {
					t.Fatal("expected default camera", v.zoomStep, v.sheet.framedGroup)
				}
			}
			zoom()
			fit()
			pick(0)
			zoom()
			if v.zoomStep != 0 {
				t.Fatal("zoomed Whole set")
			}
			pick(1)
			click(row.Search.Min.Add(image.Pt(6, 6)))
			if !v.SearchFocused() {
				t.Fatal("search not focused")
			}
			zoom()
			if v.SearchFocused() {
				t.Fatal("zoom retained search focus")
			}
			check := func(g tile.SheetGroup) {
				t.Helper()
				l := v.layout()
				bounds := v.art.selection.Add(l.inset)
				actual := image.Rectangle{Min: bounds.Min.Mul(l.pixelSize), Max: bounds.Max.Mul(l.pixelSize)}.Add(l.content.Bounds.Min)
				if v.sheet.framedGroup != g.ID || v.selectedRegion() != g.Bounds() || !actual.In(l.panel.Viewport) || l.pixelSize <= initial.pixelSize {
					t.Fatal(g.Name, "not framed", v.sheet.framedGroup, actual, l.panel.Viewport, l.pixelSize)
				}
			}
			check(groups[0])
			zoom()
			fit()
			if v.selectedRegion() != groups[0].Bounds() {
				t.Fatal("return lost selection")
			}
			zoom()
			pick(2)
			if v.sheet.framedGroup != 0 {
				t.Fatal("stale return after switching groups")
			}
			zoom()
			check(groups[1])
			send := func(in interaction.Input) {
				t.Helper()
				v.Events = in
				center := initial.panel.Viewport.Min.Add(initial.panel.Viewport.Size().Div(2))
				if err := v.UpdateAt(center.X, center.Y); err != nil {
					t.Fatal(err)
				}
			}
			send(interaction.Input{Keys: []string{"F"}})
			fit()
			zoom()
			send(interaction.Input{Primary: true, WheelY: -1})
			if v.sheet.framedGroup != 0 {
				t.Fatal("manual zoom kept Return")
			}
			pick(1)
			zoom()
			send(interaction.Input{WheelY: -1})
			if v.sheet.framedGroup != 0 {
				t.Fatal("manual pan kept Return")
			}
			zoom()
			send(interaction.Input{Keys: []string{"Escape"}})
			if !v.art.selection.Empty() {
				t.Fatal("Escape did not deselect")
			}
			zoom()
			fit()
			if !reflect.DeepEqual(before.Project, v.CaptureHistory().Project) || v.EditRevision() != rev || v.HasUnsavedChanges() {
				t.Fatal("camera edited the project")
			}
		})
	}
}

func TestGroupZoomOversizedAndTabChange(t *testing.T) {
	p := tile.NewProject()
	id, err := p.SizeSheet(0, "Large", 64, 40, 0)
	if err != nil {
		t.Fatal(err)
	}
	other, err := p.SizeSheet(0, "Other", 1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	p, err = p.WithGroups(id, []tile.SheetGroup{{ID: 1, Name: "Landscape", Width: 64, Height: 40}})
	if err != nil {
		t.Fatal(err)
	}
	v, err := NewEmbedded(p, t.TempDir(), nil)
	if err != nil {
		t.Fatal(err)
	}
	defer v.Dispose()
	v.Layout(848, 520)
	v.RevealImportedSet(id)
	v.focusGroup(image.Rect(0, 0, 64, 40))
	v.toggleGroupZoom(v.layout())
	if v.zoomStep != 1 || v.sheet.framedGroup != 1 {
		t.Fatalf("oversized group zoom %d, framed %d", v.zoomStep, v.sheet.framedGroup)
	}
	if !v.openSheet(other) || v.sheet.framedGroup != 0 || !v.openSheet(id) || v.sheet.framedGroup != 0 {
		t.Fatal("stale Return after switching sheets")
	}
}

func TestPoseNavigation(t *testing.T) {
	p, id := groupBrowserProject(t)
	for _, size := range []image.Point{{848, 520}, {1160, 720}} {
		v, err := NewEmbedded(p, t.TempDir(), nil)
		if err != nil {
			t.Fatal(err)
		}
		defer v.Dispose()
		v.Layout(size.X, size.Y)
		v.RevealImportedSet(id)
		clip := v.layout().inspector.Inset(8)
		click := func(r image.Rectangle) {
			pt := r.Min.Add(r.Size().Div(2))
			if !pt.In(clip) {
				t.Fatal("outside inspector", pt)
			}
			for _, down := range []bool{true, false} {
				v.Events = interaction.Input{Left: interaction.Button{Down: down, Clicked: down}}
				if err := v.UpdateAt(pt.X, pt.Y); err != nil {
					t.Fatal(err)
				}
			}
		}
		for _, section := range []string{"colors", "groups"} {
			click(v.inspectorLayout(clip).section(section).Header)
		}
		body := v.inspectorLayout(clip).section("groups").Content
		grid := v.groups.layout(body).ClipRows(clip)
		rev := v.EditRevision()
		click(grid.Picture(1).Add(grid.Bounds.Min))
		buttons := poseButtons(body)
		for _, step := range []struct {
			direction int
			id        uint64
		}{{0, 64}, {1, 1}, {1, 2}, {0, 1}} {
			click(buttons[step.direction])
			if v.art.focusedGroup != step.id || v.activeGroup(v.selectedRegion()) != int(step.id)-1 || v.EditRevision() != rev {
				t.Fatal(size, step, v.art.focusedGroup, v.art.selection)
			}
		}
		v.sheet.layout.Groups[1].Width = 2
		v.groups.slots = []int{0, 1, 2, 4, 6}
		if prev, next := v.poseNeighbors(0); prev != 4 || next != 3 {
			t.Fatal(prev, next)
		}
		for _, active := range []int{-1, 1, 2} {
			if prev, next := v.poseNeighbors(active); prev != -1 || next != -1 {
				t.Fatal(active, prev, next)
			}
		}
	}
}
