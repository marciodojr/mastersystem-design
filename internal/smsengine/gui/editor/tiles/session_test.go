package tiles

import (
	"image"
	"slices"
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestFitIsLocalToTileSessionAndMode(t *testing.T) {
	modes := generatedTileModes
	actions := tileActions
	for i := range actions {
		actions[i] = slices.Clone(actions[i])
	}
	dir := t.TempDir()
	first, err := NewEmbedded(tile.NewProject(), nil, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewEmbedded(tile.NewProject(), [][]int{{0}}, dir, nil)
	if err != nil {
		t.Fatal(err)
	}
	first.Layout(1280, 720)
	second.Layout(1280, 720)
	offset := image.Pt(10, 15)
	second.showRoom = true
	second.selectedColor = 4
	second.roomZoom, second.previewOffset = 90, offset
	first.zoomStep, first.pixelOffset, first.zoomShift = 100, offset, offset
	first.selectMode(tileModeGenerator)
	first.generation.previewZoom, first.generation.previewOffset = 30, offset
	first.generation.selected = 1
	clickFit(t, first.editor)
	if p := &first.generation; p.previewZoom != 0 || p.previewOffset != (image.Point{}) || p.selected != 1 {
		t.Fatal("Generator Fit should recenter without changing the candidate")
	}
	if second.mode() != tileModeEditor || !second.showRoom || second.roomZoom != 90 || second.previewOffset != offset || second.selectedColor != 4 {
		t.Fatal("Generator changed the second room session")
	}
	clickFit(t, second.editor)
	if !second.showRoom || second.roomZoom != 0 || second.previewOffset != (image.Point{}) || second.selectedColor != 4 {
		t.Fatal("room Fit should preserve preview and color selection")
	}
	if first.mode() != tileModeGenerator || first.zoomStep != 100 || first.pixelOffset != offset || first.zoomShift != offset {
		t.Fatal("preview Fit changed the inactive pixel canvas")
	}
	first.selectMode(tileModeEditor)
	clickFit(t, first.editor)
	if first.zoomStep != 0 || first.pixelOffset != (image.Point{}) || first.zoomShift != (image.Point{}) || first.selectedColor != 1 {
		t.Fatal("pixel Fit should reset zoom and pan only")
	}
	if first.HasUnsavedChanges() || second.HasUnsavedChanges() || first.EditRevision() != 0 || second.EditRevision() != 0 {
		t.Fatal("Fit recorded a project edit")
	}
	if modes != generatedTileModes {
		t.Fatal("mode definitions changed")
	}
	for i := range actions {
		if !slices.Equal(actions[i], tileActions[i]) {
			t.Fatalf("actions changed for mode %d", i)
		}
	}
}

func clickFit(t *testing.T, e *editor) {
	t.Helper()
	l := e.layout()
	var bounds image.Rectangle
	e.actions(l, func(a tileAction, r image.Rectangle, menu bool) {
		if a.id == "fit" {
			bounds = r
		}
	})
	if bounds.Empty() {
		t.Fatalf("missing visible Fit action in mode %d", e.mode())
	}
	e.cursor = bounds.Min.Add(bounds.Size().Div(2))
	if !e.toolbarInput(l, true) {
		t.Fatal("Fit click was not handled")
	}
}
