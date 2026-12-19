package tiles

import (
	"image"
	"reflect"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestRoomPreviewSwitchesWithoutEditing(t *testing.T) {
	const (
		sheet = 0
		room  = 1
	)
	for _, size := range []image.Point{{1160, 720}, {848, 520}} {
		t.Run(size.String(), func(t *testing.T) {
			v := newMirroredSheetView(t)
			v.Layout(size.X, size.Y)
			click := func(index int) {
				t.Helper()
				r := v.layout().viewButton(index)
				p := r.Min.Add(r.Size().Div(2))
				for _, button := range []interaction.Button{{Clicked: true, Down: true}, {Down: true}, {}} {
					v.Events = interaction.Input{Left: button}
					if err := v.UpdateAt(p.X, p.Y); err != nil {
						t.Fatal(err)
					}
				}
			}
			empty := v.CaptureHistory()
			click(room)
			if v.showRoom {
				t.Fatal("opened Room without a layout")
			}
			v.previewLayout = [][]int{{0, 0}, {0, 0}}
			before, revision := v.CaptureHistory(), v.EditRevision()
			for step, index := range []int{room, room, sheet, sheet, room, sheet, room} {
				click(index)
				if v.showRoom != (index == room) {
					t.Fatalf("step %d: showRoom = %t after clicking button %d", step, v.showRoom, index)
				}
				if v.EditRevision() != revision || v.HasUnsavedChanges() || !reflect.DeepEqual(before, v.CaptureHistory()) {
					t.Fatalf("step %d: switching views changed the edit state", step)
				}
			}
			v.RestoreHistory(empty)
			if v.showRoom || len(v.previewLayout) != 0 {
				t.Fatal("restoring a project without a layout retained Room")
			}
		})
	}
}

func TestRoomPreviewSelectsExportedTileSlot(t *testing.T) {
	layout, err := validatePreviewLayout([][]int{{2, 0}, {1, 0}})
	if err != nil {
		t.Fatal(err)
	}
	editor := editor{project: tile.NewProject(), previewLayout: layout, tileSession: tileSession{showRoom: true}}
	editor.project.Tiles = make([]tile.Tile, 3)
	if err := editor.project.EnsureSheets(); err != nil {
		t.Fatal(err)
	}
	area := editor.layout().panel.Viewport
	scale := editor.roomPreviewZoom(area)
	bounds := roomGeometryAtZoom(area, layout, image.Point{}, scale)
	if !editor.clickRoomPreview(bounds.Min.Add(image.Pt(1, tile.Side*scale+1))) || editor.selectedTile != 1 {
		t.Fatal("expected the lower-left room cell to select tile slot 1")
	}
	editor.project.Tiles = editor.project.Tiles[:2]
	editor.clickRoomPreview(bounds.Min.Add(image.Pt(1, 1)))
	if !editor.failed || editor.selectedTile != 1 {
		t.Fatal("a missing tile slot should report an error and preserve the selection")
	}
}

func TestRoomPreviewClampsPanAtIntegerScale(t *testing.T) {
	area := image.Rect(10, 20, 42, 36)
	layout := [][]int{make([]int, 8), make([]int, 8), make([]int, 8)}
	scale := fitRoomZoom(area, layout)
	start := roomGeometryAtZoom(area, layout, image.Point{}, scale)
	if scale != 1 || start.Min != area.Min {
		t.Fatalf("preview must start at the canvas origin at 1×: bounds %v, scale %d", start, scale)
	}
	end := roomGeometryAtZoom(area, layout, image.Pt(1000, 1000), scale)
	if scale != 1 || end.Max != area.Max {
		t.Fatalf("panning must reveal the far edge at 1×: bounds %v, scale %d", end, scale)
	}
}

func TestTileRemovalPreservesRoomPreviewReferences(t *testing.T) {
	project := tile.NewProject()
	project.Tiles = []tile.Tile{{}, {1}, {2}}
	view := editor{project: project, previewLayout: [][]int{{2}}, tileSession: tileSession{selectedTile: 1}}
	if err := view.removeTiles([]int{2}); err == nil {
		t.Fatal("embedded removal would have deleted a preview tile")
	}
	if len(view.project.Tiles) != 3 || view.previewLayout[0][0] != 2 || view.dirty {
		t.Fatal("a blocked removal edited the project")
	}
	if err := view.removeTiles([]int{1}); err != nil {
		t.Fatal(err)
	}
	if view.previewLayout[0][0] != 1 || view.project.Tiles[1][0] != 2 || !view.dirty {
		t.Fatal("embedded preview did not retain its tile")
	}
}

func TestRoomAndGeneratorCanvasWheel(t *testing.T) {
	panel := ui.CanvasPanel{Viewport: image.Rect(30, 40, 158, 168)}
	layout := make([][]int, 16)
	for i := range layout {
		layout[i] = make([]int, 16)
	}
	var drag ui.CanvasScroll
	zoom := 2
	offset := image.Pt(32, 32)
	point := image.Pt(94, 104)
	for _, tc := range []struct {
		shift, ctrl bool
		want        image.Point
		scale       int
	}{
		{false, false, image.Pt(32, 56), 2},
		{true, false, image.Pt(56, 56), 2},
		{false, true, image.Point{}, 1},
	} {
		in := interaction.Input{WheelY: -1, Shift: tc.shift, Primary: tc.ctrl}
		updateRoomScroll(in, panel, layout, &zoom, &offset, &drag, point, false, false)
		if offset != tc.want || zoom != tc.scale {
			t.Fatal(offset, zoom)
		}
	}
}

func TestLibraryCanvasWheel(t *testing.T) {
	e := testArtwork(t)
	p := &e.setLibrary
	p.publish = true
	p.locals = make([]tile.Project, 30)
	l := editorLayout{canvas: image.Rect(0, 0, 640, 480)}
	e.cursor = image.Pt(90, 60)
	e.Events = interaction.Input{WheelY: -1}
	e.gallery(nil, l, false)
	if p.listStart != 1 || p.scale != 0 {
		t.Fatal("gallery scroll")
	}
	e.Events.Shift = true
	e.gallery(nil, l, false)
	if p.listStart != 1 || p.scale != 0 {
		t.Fatal("gallery moved on horizontal input")
	}
	e.Events = interaction.Input{WheelY: 1, Primary: true}
	e.gallery(nil, l, false)
	if p.scale != 1 || p.listStart != 1 {
		t.Fatal("gallery zoom lost hovered row", p.scale, p.listStart)
	}
}
