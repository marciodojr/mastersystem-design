package tiles

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

const (
	pixelGridMinZoom    = 20
	tileBoundaryMinZoom = 2
)

// At 1× a boundary would cover an entire row or column of artwork.
func (l editorLayout) tileBoundariesAvailable() bool {
	return l.pixelSize >= tileBoundaryMinZoom
}

func (l editorLayout) pixelGridAvailable() bool {
	return l.pixelSize >= pixelGridMinZoom
}

const (
	canvasWidth  = 980
	canvasHeight = 716
	minWidth     = 780
	minHeight    = 520
)

type editorLayout struct {
	inset                            image.Point
	tabs                             image.Rectangle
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

// ArtworkLayout returns the current mode's toolbar and work areas in local coordinates.
func (editor *editor) ArtworkLayout(size image.Point, height int) (ui.EditorToolbar, ui.Columns, image.Rectangle) {
	toolbar, columns, browser, _ := editor.artworkRegions(size, height, editor.mode())
	return toolbar, columns, browser
}

func (editor *editor) artworkRegions(size image.Point, height int, mode tileMode) (ui.EditorToolbar, ui.Columns, image.Rectangle, image.Rectangle) {
	minBody := 300
	if mode == tileModeEditor && height > 0 {
		// Keep the rail usable while making room for two rows at 848 × 620.
		minBody = 240
		height = max(height, 47+editor.browser.sheets.cardHeight())
	}
	toolbar, columns, browser := ui.LayoutArtworkRows(size, height, editor.visitTools(size.X, nil), minBody)
	var tabs image.Rectangle
	if mode == tileModeEditor && height > 0 && len(editor.tabs.ids) > 1 {
		tabs = box(columns.Center.Min.X, columns.Center.Min.Y, columns.Center.Dx(), 34)
		columns.Center.Min.Y += tabs.Dy()
	}
	return toolbar, columns, browser, tabs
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
	toolbar, columns, browser, tabs := editor.artworkRegions(size, height, mode.Mode)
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
	extent := dims.Mul(pixel)
	offset := editor.pixelOffset
	// Fit may still overflow at 1× because the sheet includes drawing margins.
	if editor.sheet != nil && editor.zoomStep == 0 && !editor.panned {
		offset = extent.Sub(area.Size()).Div(2)
	}
	content := panel.Content(extent, offset)
	content.Bounds = content.Bounds.Add(clampZoomShift(editor.zoomShift, area.Size().Sub(content.Bounds.Size())))
	return editorLayout{
		tabs: tabs, modeDefinition: mode, toolbar: toolbar, rail: columns.Left, canvas: columns.Center,
		inspector: columns.Right, browser: browser,
		inset: inset, content: content, pixelSize: pixel, panel: panel,
	}
}

func box(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }

func (layout editorLayout) mode(index int) image.Rectangle {
	return ui.ToolButtonBounds(layout.rail, index)
}

// Use the same canvas header as the Sheet/Room controls. Keep the
// controls fully visible even when the title needs to be shortened.
func (l editorLayout) previewButtons(room bool) [2]image.Rectangle {
	right := l.panel.Header.Max.X
	if room {
		right = l.viewButton(0).Min.X - ui.ButtonMargin*2
	}
	y := l.viewButton(0).Min.Y
	sprite := box(right-64, y, 64, ui.PanelButtonHeight)
	background := box(sprite.Min.X-ui.ButtonMargin-104, y, 104, ui.PanelButtonHeight)
	return [2]image.Rectangle{background, sprite}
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
