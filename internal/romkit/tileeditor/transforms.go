package tileeditor

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"
)

type tileTransformPanel struct {
	Visible  bool
	Label    string
	Controls []tileTransformControl
}

type tileTransformControl struct {
	Transform tilemap.Transform
	Label     string
}

func (layout editorLayout) tileTransformButton(index int) image.Rectangle {
	// Place the controls beside the two previews in the palette inspector.
	left := layout.inspector.Min.X + ui.PanelPadding + 198
	width := (layout.inspector.Max.X - ui.PanelPadding - left - 4) / 2
	return box(left+(index%2)*(width+4), layout.inspector.Min.Y+38+(index/2)*28, width, 24)
}

func (editor *editor) drawTileTransforms(screen *ebiten.Image, layout editorLayout, panel tileTransformPanel) {
	if !panel.Visible {
		return
	}
	origin := layout.tileTransformButton(0).Min
	editor.label(screen, panel.Label, origin.X, layout.inspector.Min.Y+9, ui.CompactFontSize, theme.SecondaryText)
	for index, control := range panel.Controls {
		editor.button(screen, layout.tileTransformButton(index), control.Label, false)
	}
}

func (editor *editor) clickTileTransform(cursor image.Point, layout editorLayout) bool {
	panel := generatedTileTransforms
	if !panel.Visible {
		return false
	}
	for index, control := range panel.Controls {
		if cursor.In(layout.tileTransformButton(index)) {
			editor.transformTile(control.Transform)
			return true
		}
	}
	return false
}

func (editor *editor) transformTile(transform tilemap.Transform) {
	pattern := &editor.project.Tiles[editor.selectedTile]
	if result := transform.Apply(*pattern); result != *pattern {
		*pattern = result
		editor.markDirty()
	}
}
