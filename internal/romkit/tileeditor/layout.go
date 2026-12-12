package tileeditor

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
)

const (
	canvasWidth  = 980
	canvasHeight = 716
	minWidth     = 780
	minHeight    = 540
)

type editorLayout struct {
	modeDefinition                           tileModeControl
	toolbar                                  ui.EditorToolbar
	rail, canvas, inspector, browser, status image.Rectangle
	content                                  ui.CanvasContent
	pixelSize                                int
	panel                                    ui.CanvasPanel
}

func (editor *editor) editorToolbar(size image.Point) (ui.EditorToolbar, image.Rectangle) {
	if editor.embedded {
		return ui.LayoutWorkspaceToolbar(size)
	}
	return ui.LayoutEditorToolbar(size)
}

func (editor *editor) layout() editorLayout {
	size := editor.size
	if size == (image.Point{}) {
		size = image.Pt(canvasWidth, canvasHeight)
	}
	statusHeight := 0
	if !editor.embedded {
		statusHeight = ui.StatusBarHeight
	}
	frame := ui.LayoutFrame(size, 0, statusHeight)
	toolbar, bodyBounds := editor.editorToolbar(frame.Content.Size())
	toolbar = toolbar.WithoutZoom()
	body := ui.WorkspaceBody(bodyBounds)
	mode := tileModeDefinition(editor.mode())
	var browser image.Rectangle
	if mode.Bottom != noTileComponent {
		height := editor.docks[mode.Mode].height
		if height == 0 {
			height = mode.BottomHeight
		}
		height = min(max(100, height), max(100, body.Dy()-ui.WorkspacePanelGap-300))
		browser = image.Rect(body.Min.X, body.Max.Y-height, body.Max.X, body.Max.Y)
		body.Max.Y = browser.Min.Y - ui.WorkspacePanelGap
	}
	columns := ui.LayoutColumns(body, ui.ToolRailWidth, ui.InspectorWidth(size.X), ui.WorkspacePanelGap)
	panel := mode.Canvas.Layout(columns.Center)
	area := panel.Viewport
	dims := editor.region().bounds().Size()
	pixel := editor.zoomStep
	if pixel == 0 {
		pixel = max(1, min(area.Dx()/dims.X, area.Dy()/dims.Y))
	}
	content := panel.Content(dims.Mul(pixel), editor.pixelOffset)
	content.Bounds = content.Bounds.Add(clampZoomShift(editor.zoomShift, area.Size().Sub(content.Bounds.Size())))
	return editorLayout{
		modeDefinition: mode, toolbar: toolbar, rail: columns.Left, canvas: columns.Center,
		inspector: columns.Right, browser: browser, status: frame.Bottom,
		content: content, pixelSize: pixel, panel: panel,
	}
}

func box(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }

func (layout editorLayout) mode(index int) image.Rectangle {
	return ui.ToolButtonBounds(layout.rail, index)
}

func (layout editorLayout) projectAction(id string) image.Rectangle {
	return layout.toolbar.Right(len(projectOps) - 1 - projectOps.index(id))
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
