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
		if !large.toolbar.ZoomSlider().Bounds.Empty() {
			t.Fatal("tile toolbars should leave zoom to the shortcut")
		}
		editor.zoomStep = 1
		if editor.layout().pixelSize != 1 {
			t.Fatal("the minimum zoom step should use native pixels")
		}
		if large.pixelSize <= small.pixelSize || editor.thumbs(large, 1).cols <= editor.thumbs(small, 1).cols {
			t.Fatal("the canvas and browser should grow with the window")
		}
		for _, layout := range []editorLayout{small, large} {
			if !layout.content.Bounds.In(layout.panel.Viewport) || layout.content.Bounds.Dx() != tile.Side*layout.pixelSize {
				t.Fatalf("invalid pixel canvas: %v", layout.content.Bounds)
			}
			if !layout.candidate(terrainCount-1, terrainCount).In(layout.browser) {
				t.Fatal("generator controls must fit at supported window sizes")
			}
		}
	}
}
