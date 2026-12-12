package tileeditor

import (
	"image"

	"github.com/marciodojr/mastersystem-design/internal/frontend/ui"
	"github.com/marciodojr/mastersystem-design/internal/romkit/tile"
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
	grid                                     image.Rectangle
	pixelSize                                int
}

func (editor *editor) layout() editorLayout {
	size := editor.size
	if size == (image.Point{}) {
		size = image.Pt(canvasWidth, canvasHeight)
	}
	statusHeight := 0
	if !editor.embedded {
		statusHeight = 28
	}
	frame := ui.LayoutFrame(size, 0, statusHeight)
	toolbar, content := ui.LayoutEditorToolbar(frame.Content.Size())
	if editor.embedded {
		switch {
		case editor.setLibrary.open:
			toolbar = toolbar.CenterZoomToolbar()
		case !editor.generation.open:
			toolbar = toolbar.CenterArtworkToolbar()
		}
	}
	toolbar = toolbar.WithoutZoom()
	body := ui.WorkspaceBody(content)
	mode := tileModeDefinition(editor.mode())
	var browser image.Rectangle
	if mode.Bottom != noTileComponent {
		// Retain the inspector space available with the default browser at minimum size.
		const minimumInspectorHeight = 304
		height := min(mode.BottomHeight, max(100, body.Dy()-ui.WorkspacePanelGap-minimumInspectorHeight))
		browser = image.Rect(body.Min.X, body.Max.Y-height, body.Max.X, body.Max.Y)
		body.Max.Y = browser.Min.Y - ui.WorkspacePanelGap
	}
	columns := ui.LayoutColumns(body, ui.ToolRailWidth, ui.InspectorWidth(size.X), ui.WorkspacePanelGap)
	area := columns.Center.Inset(ui.PanelPadding)
	area.Min.Y += 40
	fit := max(1, min(area.Dx(), area.Dy())/tile.Side)
	step := editor.selectedZoomStep()
	pixel := 1 + ((fit-1)*step+(ui.ZoomSteps-1)/2)/(ui.ZoomSteps-1)
	dimension := pixel * tile.Side
	origin := area.Min.Add(area.Size().Sub(image.Pt(dimension, dimension)).Div(2))
	return editorLayout{
		modeDefinition: mode, toolbar: toolbar, rail: columns.Left, canvas: columns.Center,
		inspector: columns.Right, browser: browser, status: frame.Bottom,
		grid: image.Rectangle{Min: origin, Max: origin.Add(image.Pt(dimension, dimension))}, pixelSize: pixel,
	}
}

func box(x, y, width, height int) image.Rectangle { return image.Rect(x, y, x+width, y+height) }

func (layout editorLayout) mode(index int) image.Rectangle {
	return ui.ToolButtonBounds(layout.rail, index)
}

func (layout editorLayout) projectAction(index int) image.Rectangle {
	return layout.toolbar.Right(2 - index)
}

func (layout editorLayout) viewButton(index int) image.Rectangle {
	toolbar := ui.Toolbar{
		Bounds:      image.Rect(layout.canvas.Min.X, layout.canvas.Min.Y, layout.canvas.Max.X, layout.canvas.Min.Y+40),
		Orientation: ui.ToolbarHorizontal,
	}
	return toolbar.Button(layout.canvas.Dx() - ui.PanelPadding - ui.ToolbarGroupWidth(2) + index*ui.ToolbarButtonStride)
}

func (layout editorLayout) roomPreview() image.Rectangle {
	area := layout.canvas.Inset(ui.PanelPadding)
	area.Min.Y += 40
	return area
}

func (layout editorLayout) swatch(index int) image.Rectangle {
	width := (layout.inspector.Dx() - 2*ui.PanelPadding) / 8
	return box(layout.inspector.Min.X+ui.PanelPadding+(index%8)*width, layout.inspector.Min.Y+152+(index/8)*32, width-4, 28)
}

func (layout editorLayout) level(channel, level int) image.Rectangle {
	width := (layout.inspector.Dx() - 2*ui.PanelPadding) / 3
	x := layout.inspector.Min.X + ui.PanelPadding + channel*width
	return box(x+level*(width/4), layout.inspector.Min.Y+250, width/4-3, 26)
}

func (layout editorLayout) tileAction(index int) image.Rectangle {
	if layout.browser.Empty() {
		return image.Rectangle{}
	}
	toolbar := ui.Toolbar{
		Bounds:      image.Rect(layout.browser.Min.X, layout.browser.Min.Y, layout.browser.Max.X, layout.browser.Min.Y+44),
		Orientation: ui.ToolbarHorizontal,
	}
	return toolbar.Button(layout.browser.Dx() - ui.PanelPadding - ui.ToolbarGroupWidth(6) + index*ui.ToolbarButtonStride)
}

func (layout editorLayout) thumbnailCount() int { return max(1, (layout.browser.Dx()-24)/76) }

func (layout editorLayout) thumbnail(index int) image.Rectangle {
	if layout.browser.Empty() {
		return image.Rectangle{}
	}
	return box(layout.browser.Min.X+12+index*76, layout.browser.Min.Y+48, 70, 50)
}

func (layout editorLayout) candidate(index int) image.Rectangle {
	if layout.browser.Empty() {
		return image.Rectangle{}
	}
	width := (layout.browser.Dx() - 24) / terrainCount
	return box(layout.browser.Min.X+12+index*width, layout.browser.Min.Y+42, width-6, 50)
}

func (layout editorLayout) filter(row, index int) image.Rectangle {
	return ui.PanelButtonBounds(layout.inspector, 32+row*77+index/3*26, index%3, 3, 24)
}

func (layout editorLayout) generationAction(index int) image.Rectangle {
	return ui.PanelButtonBounds(layout.inspector, 245+index/2*(ui.PanelButtonHeight+ui.PanelButtonGap), index%2, 2, ui.PanelButtonHeight)
}

func (layout editorLayout) setAction(index int) image.Rectangle {
	top := layout.inspector.Dy() - ui.PanelPadding - ui.PanelButtonHeight
	return ui.PanelButtonBounds(layout.inspector, top, index, 4, ui.PanelButtonHeight)
}

func (layout editorLayout) setNameBounds() image.Rectangle {
	bounds := layout.setAction(0)
	bounds.Max.X = layout.setAction(3).Max.X
	return bounds
}
