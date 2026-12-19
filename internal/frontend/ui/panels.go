package ui

import "image"

// PanelHeaderHeight is the shared logical height for panel title rows.
const PanelHeaderHeight = 28

// PanelOptions describes the interaction and content limits for a panel.
type PanelOptions struct {
	MinimumWidth, MaximumWidth         int
	HeaderHeight                       int
	ContentExtent, ViewportExtent      int
	Scrollable, Resizable, Collapsible bool
}

// PanelRegions contains the geometry calculated for a panel instance.
type PanelRegions struct {
	Header, Body, Resize image.Rectangle
	Scrollbar            Scrollbar
}

// PanelState holds mutable presentation state for one configured panel instance.
type PanelState struct {
	Visible, Collapsed       bool
	Resized                  bool
	Width, Scroll            int
	drag                     panelDrag
	grab, startX, startWidth int
}

type panelDrag uint8

const (
	noPanelDrag panelDrag = iota
	resizePanelDrag
	scrollPanelDrag
)

// NewPanelState creates independent state using the configured initial visibility.
func NewPanelState(visible bool, width int) PanelState {
	return PanelState{Visible: visible, Width: width}
}

// Layout calculates header, body, resize handle, and scrollbar bounds.
func (state *PanelState) Layout(bounds image.Rectangle, options PanelOptions) PanelRegions {
	if !state.Visible {
		return PanelRegions{}
	}
	width := state.Width
	if width > 0 {
		maximum := options.MaximumWidth
		if maximum <= 0 {
			maximum = bounds.Dx()
		}
		maximum = min(maximum, bounds.Dx())
		width = min(maximum, max(options.MinimumWidth, width))
		state.Width = width
	}
	if width > 0 && width < bounds.Dx() {
		bounds.Min.X = bounds.Max.X - width
	}
	headerHeight := min(max(0, options.HeaderHeight), bounds.Dy())
	regions := PanelRegions{Header: image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Max.X, bounds.Min.Y+headerHeight)}
	if options.Resizable {
		regions.Resize = image.Rect(max(bounds.Min.X, bounds.Max.X-6), bounds.Min.Y, bounds.Max.X, bounds.Max.Y)
	}
	if state.Collapsed {
		return regions
	}
	regions.Body = image.Rect(bounds.Min.X, regions.Header.Max.Y, bounds.Max.X, bounds.Max.Y)
	if options.Scrollable {
		track := image.Rect(max(regions.Body.Min.X, regions.Body.Max.X-8), regions.Body.Min.Y, regions.Body.Max.X, regions.Body.Max.Y)
		limit := max(0, options.ContentExtent-options.ViewportExtent)
		state.Scroll = min(max(0, state.Scroll), limit)
		regions.Scrollbar = LayoutScrollbar(track, true, options.ViewportExtent, limit, state.Scroll)
	}
	return regions
}

// Update routes input to panel controls before the panel's child components.
func (state *PanelState) Update(bounds image.Rectangle, options PanelOptions, cursor image.Point, clicked, pressed bool, wheelY float64) bool {
	regions := state.Layout(bounds, options)
	if !state.Visible {
		return false
	}
	if !pressed || clicked {
		state.drag = noPanelDrag
	}
	if clicked && options.Resizable && cursor.In(regions.Resize) {
		state.drag, state.startX, state.startWidth = resizePanelDrag, cursor.X, state.Width
	} else if clicked && options.Scrollable && !regions.Scrollbar.Thumb.Empty() && cursor.In(regions.Scrollbar.Track) {
		state.drag, state.grab = scrollPanelDrag, regions.Scrollbar.Grab(cursor)
	}
	if clicked && state.drag == noPanelDrag && options.Collapsible && cursor.In(regions.Header) {
		state.Collapsed = !state.Collapsed
		return true
	}
	switch state.drag {
	case resizePanelDrag:
		maximum := options.MaximumWidth
		if maximum <= 0 {
			maximum = bounds.Dx()
		}
		maximum = min(maximum, bounds.Dx())
		width := min(maximum, max(options.MinimumWidth, state.startWidth+state.startX-cursor.X))
		if width != state.Width {
			state.Resized = true
		}
		state.Width = width
		return true
	case scrollPanelDrag:
		bar := state.Layout(bounds, options).Scrollbar
		state.Scroll = bar.OffsetAt(cursor, state.grab)
		return true
	}
	if options.Scrollable && cursor.In(regions.Body) && wheelY != 0 {
		state.Scroll = min(max(0, state.Scroll-int(wheelY*24)), max(0, options.ContentExtent-options.ViewportExtent))
		return true
	}
	return clicked && cursor.In(regions.Header)
}

// WorkspaceBody applies the outer margin without inverting a small window.
func WorkspaceBody(bounds image.Rectangle) image.Rectangle {
	inset := image.Pt(min(WorkspaceMargin, bounds.Dx()/2), min(WorkspaceMargin, bounds.Dy()/2))
	return image.Rectangle{Min: bounds.Min.Add(inset), Max: bounds.Max.Sub(inset)}
}

// InspectorWidth gives the shared right inspector its responsive width.
func InspectorWidth(width int) int {
	return min(InspectorMaxWidth, max(InspectorMinWidth, width/3))
}

// PanelButtonBounds divides a padded row into equal columns, allowing a
// taller row for controls that have an icon above the label.
func PanelButtonBounds(panel image.Rectangle, top, column, columns, height int) image.Rectangle {
	width := max(0, panel.Dx()-2*PanelPadding-(columns-1)*PanelButtonGap)
	start := panel.Min.X + PanelPadding + column*PanelButtonGap
	y := panel.Min.Y + top
	return image.Rect(start+column*width/columns, y, start+(column+1)*width/columns, y+height)
}

// LayoutArtworkEditor shares the rail, inspector and resizable browser geometry
// between the tile and palette workspaces. Zero height hides the browser.
func LayoutArtworkEditor(size image.Point, height int) (EditorToolbar, Columns, image.Rectangle) {
	return LayoutArtworkRows(size, height, 0, 300)
}

// LayoutArtworkRows reserves the extra toolbar rows and minBody pixels
// for the rail, canvas and inspector before sizing the browser.
func LayoutArtworkRows(size image.Point, height, extra, minBody int) (EditorToolbar, Columns, image.Rectangle) {
	toolbar, bounds := LayoutWorkspaceToolbar(size)
	toolbar.Bounds.Max.Y += extra
	bounds.Min.Y += extra
	body := WorkspaceBody(bounds)
	var browser image.Rectangle
	if height > 0 {
		height = min(max(100, height), max(100, body.Dy()-WorkspacePanelGap-minBody))
		browser = image.Rect(body.Min.X, body.Max.Y-height, body.Max.X, body.Max.Y)
		body.Max.Y = browser.Min.Y - WorkspacePanelGap
	}
	return toolbar.WithoutZoom(), LayoutColumns(body, ToolRailWidth, InspectorWidth(size.X), WorkspacePanelGap), browser
}
