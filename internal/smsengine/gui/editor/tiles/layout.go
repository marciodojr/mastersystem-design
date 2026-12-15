package tiles

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

const (
	canvasWidth  = 980
	canvasHeight = 716
	minWidth     = 780
	minHeight    = 520
)

type editorLayout struct {
	inset                            image.Point
	modeDefinition                   tileModeControl
	toolbar                          ui.EditorToolbar
	rail, canvas, inspector, browser image.Rectangle
	content                          ui.CanvasContent
	pixelSize                        int
	panel                            ui.CanvasPanel
}

func (editor *editor) layout() editorLayout {
	return editor.layoutForMode(tileModeDefinition(editor.mode()))
}

func (editor *editor) layoutForMode(mode tileModeControl) editorLayout {
	size := editor.size
	if size == (image.Point{}) {
		size = image.Pt(canvasWidth, canvasHeight)
	}
	height := 0
	if mode.Bottom != noTileComponent {
		height = editor.docks[mode.Mode].height
		if height == 0 {
			height = mode.BottomHeight
		}
	}
	toolbar, columns, browser := ui.LayoutArtworkEditor(size, height)
	panel := mode.Canvas.Layout(columns.Center)
	area := panel.Viewport
	dims := editor.region().bounds().Size()
	var inset image.Point
	if editor.sheet != nil {
		inset = image.Pt(max(1, (33-dims.X/8)/2), max(1, (25-dims.Y/8)/2)).Mul(8)
		dims = dims.Add(inset.Mul(2))
	}
	pixel := editor.zoomStep
	if pixel == 0 {
		pixel = max(1, min(area.Dx()/dims.X, area.Dy()/dims.Y))
	}
	content := panel.Content(dims.Mul(pixel), editor.pixelOffset)
	content.Bounds = content.Bounds.Add(clampZoomShift(editor.zoomShift, area.Size().Sub(content.Bounds.Size())))
	return editorLayout{
		modeDefinition: mode, toolbar: toolbar, rail: columns.Left, canvas: columns.Center,
		inspector: columns.Right, browser: browser,
		inset: inset, content: content, pixelSize: pixel, panel: panel,
	}
}

func box(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }

func (layout editorLayout) mode(index int) image.Rectangle {
	return ui.ToolButtonBounds(layout.rail, index)
}

func (layout editorLayout) viewButton(index int) image.Rectangle {
	header := layout.panel.Header
	return box(header.Max.X-128+index*66, header.Min.Y+(header.Dy()-ui.PanelButtonHeight)/2, 62, ui.PanelButtonHeight)
}

func (layout editorLayout) candidate(index, count int) image.Rectangle {
	if layout.browser.Empty() {
		return image.Rectangle{}
	}
	width := (layout.browser.Dx() - 24) / count
	return box(layout.browser.Min.X+12+index*width, layout.browser.Min.Y+32, width-6, layout.browser.Dy()-38)
}
