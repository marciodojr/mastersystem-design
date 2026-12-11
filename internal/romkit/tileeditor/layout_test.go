package tileeditor

import (
	"testing"

	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
)

func TestEditorUsesAvailableCanvas(t *testing.T) {
	for _, embedded := range []bool{false, true} {
		editor := editor{embedded: embedded, project: tile.NewProject()}
		editor.Layout(minWidth, minHeight)
		small := editor.layout()
		editor.Layout(1440, 960)
		large := editor.layout()
		slider := large.toolbar.ZoomSlider()
		editor.zoomStep = slider.StepAt(slider.Bounds.Min.X) + 1
		if editor.layout().pixelSize != 1 {
			t.Fatal("the left end of the slider should choose native 1× pixels")
		}
		editor.zoomStep = slider.StepAt(slider.Bounds.Max.X) + 1
		if editor.layout().pixelSize != large.pixelSize {
			t.Fatal("the right end of the slider should restore fit zoom")
		}
		if large.pixelSize <= small.pixelSize || large.thumbnailCount() <= small.thumbnailCount() {
			t.Fatal("the canvas and browser should grow with the window")
		}
		for _, layout := range []editorLayout{small, large} {
			if !layout.grid.In(layout.roomPreview()) || layout.grid.Dx() != tile.Side*layout.pixelSize {
				t.Fatalf("invalid pixel canvas: %v", layout.grid)
			}
			if !layout.candidate(terrainCount-1).In(layout.browser) ||
				!layout.generationAction(2).In(layout.inspector) ||
				!layout.filter(2, 4).In(layout.inspector) {
				t.Fatal("generator controls must fit at supported window sizes")
			}
		}
	}
}
