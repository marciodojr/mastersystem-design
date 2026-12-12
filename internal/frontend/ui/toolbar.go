package ui

import "image"

const (
	ToolbarButtonWidth  = ButtonWidth
	ToolbarButtonHeight = ButtonHeight
	ToolbarButtonGap    = ButtonMargin
	ToolbarButtonStride = ToolbarButtonWidth + ToolbarButtonGap
	toolbarZoomWidth    = ToolbarZoomWidth
	ZoomSteps           = 8
)

// ToolbarOrientation defines the axis along which buttons are placed.
type ToolbarOrientation uint8

const (
	ToolbarHorizontal ToolbarOrientation = iota
	ToolbarVertical
)

// Toolbar has a fixed thickness and takes its length from the surrounding
// layout. Horizontal bars fill the available width and vertical rails fill
// the available height.
type Toolbar struct {
	Bounds      image.Rectangle
	Orientation ToolbarOrientation
}

// Button places a button at an offset along the toolbar and centers it across
// the toolbar. An odd remainder leaves one extra pixel on the trailing side.
func (toolbar Toolbar) Button(offset int) image.Rectangle {
	return toolbar.place(offset, image.Pt(ToolbarButtonWidth, ToolbarButtonHeight))
}

func (toolbar Toolbar) place(offset int, size image.Point) image.Rectangle {
	origin := toolbar.Bounds.Min
	if toolbar.Orientation == ToolbarVertical {
		origin.X += (toolbar.Bounds.Dx() - size.X) / 2
		origin.Y += offset
	} else {
		origin.X += offset
		origin.Y += (toolbar.Bounds.Dy() - size.Y) / 2
	}
	return image.Rectangle{Min: origin, Max: origin.Add(size)}
}

// ToolButtonBounds places an icon-and-label button in the left rail.
func ToolButtonBounds(rail image.Rectangle, index int) image.Rectangle {
	toolbar := Toolbar{Bounds: rail, Orientation: ToolbarVertical}
	offset := ToolRailTopPadding + index*(ToolbarButtonHeight+ToolbarButtonGap)
	return toolbar.Button(offset)
}

// EditorToolbar is the secondary horizontal bar below application navigation.
type EditorToolbar struct {
	Toolbar
	artwork     bool
	zoomOnly    bool
	hideZoom    bool
	zoomButtons int
}

// LayoutEditorToolbar returns the toolbar and the workspace area below it.
func LayoutEditorToolbar(size image.Point) (EditorToolbar, image.Rectangle) {
	frame := LayoutFrame(size, EditorToolbarHeight, 0)
	return EditorToolbar{Toolbar: Toolbar{Bounds: frame.Top, Orientation: ToolbarHorizontal}}, frame.Content
}

// Left places an action a fixed distance from the padded left edge.
func (toolbar EditorToolbar) Left(index int) image.Rectangle {
	return toolbar.Button(PanelPadding + index*ToolbarButtonStride)
}

// Right places an action a fixed distance from the padded right edge.
func (toolbar EditorToolbar) Right(index int) image.Rectangle {
	return toolbar.Button(toolbar.Bounds.Dx() - PanelPadding - ToolbarButtonWidth - index*ToolbarButtonStride)
}

// LeftField positions a non-button control, such as a slider or text field.
func (toolbar EditorToolbar) LeftField(offset, width int) image.Rectangle {
	return toolbar.place(PanelPadding+offset, image.Pt(width, ToolbarButtonHeight))
}

// ToolbarGroupWidth includes the gaps between the requested buttons.
func ToolbarGroupWidth(count int) int {
	return count*ToolbarButtonWidth + max(0, count-1)*ToolbarButtonGap
}

// WithoutZoom removes the slider slot from an editor toolbar.
func (toolbar EditorToolbar) WithoutZoom() EditorToolbar {
	toolbar.hideZoom = true
	return toolbar
}

// ZoomSlider returns the shared toolbar zoom track.
func (toolbar EditorToolbar) ZoomSlider() StepSlider {
	if toolbar.hideZoom {
		return StepSlider{}
	}
	if toolbar.artwork || toolbar.zoomOnly {
		bounds := toolbar.HistoryZoomControl(2)
		bounds.Min.X += 48
		bounds.Max.X -= 34
		return StepSlider{Bounds: bounds, Steps: ZoomSteps}
	}
	return StepSlider{Bounds: toolbar.LeftField(196, 76), Steps: ZoomSteps}
}

// GridButton returns the matching grid-toggle location.
func (toolbar EditorToolbar) GridButton() image.Rectangle {
	if toolbar.artwork {
		return toolbar.ArtworkControl(3)
	}
	if toolbar.zoomButtons > 0 {
		return toolbar.HistoryZoomControl(3)
	}
	return toolbar.Button(PanelPadding + 328)
}

// CenteredField lays out equally centered toolbar controls with shared gaps.
func (toolbar EditorToolbar) CenteredField(index int, widths ...int) image.Rectangle {
	total := max(0, len(widths)-1) * ToolbarButtonGap
	for _, width := range widths {
		total += width
	}
	offset := (toolbar.Bounds.Dx() - total) / 2
	for _, width := range widths[:index] {
		offset += width + ToolbarButtonGap
	}
	return toolbar.place(offset, image.Pt(widths[index], ToolbarButtonHeight))
}

// CenteredButton centers a group of standard toolbar buttons.
func (toolbar EditorToolbar) CenteredButton(index, count int) image.Rectangle {
	offset := (toolbar.Bounds.Dx() - ToolbarGroupWidth(count)) / 2
	return toolbar.Button(offset + index*ToolbarButtonStride)
}

var artworkToolbarWidths = [...]int{ToolbarButtonWidth, ToolbarButtonWidth, toolbarZoomWidth, ToolbarButtonWidth, ToolbarDropdownWidth}

// ArtworkControl positions history, zoom, Grid, and the tile-set selector.
func (toolbar EditorToolbar) ArtworkControl(index int) image.Rectangle {
	if toolbar.hideZoom {
		if index == 2 {
			return image.Rectangle{}
		}
		if index > 2 {
			index--
		}
		return toolbar.CenteredField(index, ToolbarButtonWidth, ToolbarButtonWidth, ToolbarButtonWidth, ToolbarDropdownWidth)
	}
	return toolbar.CenteredField(index, artworkToolbarWidths[:]...)
}

// CenterArtworkToolbar enables the shared Map and Tiles control group.
func (toolbar EditorToolbar) CenterArtworkToolbar() EditorToolbar {
	toolbar.artwork = true
	return toolbar
}

// ArtworkSelector returns the tile-set field in the current toolbar layout.
func (toolbar EditorToolbar) ArtworkSelector() image.Rectangle {
	if toolbar.artwork {
		return toolbar.ArtworkControl(4)
	}
	return toolbar.LeftField(394, ToolbarDropdownWidth)
}

// CenterZoomToolbar centers history and zoom when the editor only shows a preview.
func (toolbar EditorToolbar) CenterZoomToolbar() EditorToolbar {
	toolbar.zoomOnly = true
	return toolbar
}

// HistoryZoomControl returns a control from the compact history and zoom group.
func (toolbar EditorToolbar) HistoryZoomControl(index int) image.Rectangle {
	if toolbar.zoomOnly {
		if toolbar.hideZoom {
			if index == 2 {
				return image.Rectangle{}
			}
			if index > 2 {
				index--
			}
			return toolbar.CenteredButton(index, 2+toolbar.zoomButtons)
		}
		widths := [...]int{ToolbarButtonWidth, ToolbarButtonWidth, toolbarZoomWidth, ToolbarButtonWidth, ToolbarButtonWidth}
		return toolbar.CenteredField(index, widths[:3+toolbar.zoomButtons]...)
	}
	return toolbar.ArtworkControl(index)
}

// WithZoomActions places Grid and an editor action after the centered zoom slider.
func (toolbar EditorToolbar) WithZoomActions() EditorToolbar {
	toolbar = toolbar.CenterZoomToolbar()
	toolbar.zoomButtons = 2
	return toolbar
}

// WithZoomGrid centers history, Zoom, and Grid.
func (toolbar EditorToolbar) WithZoomGrid() EditorToolbar {
	toolbar = toolbar.CenterZoomToolbar()
	toolbar.zoomButtons = 1
	return toolbar
}

// ZoomByWheel changes the zoom by one step in the wheel's direction.
func ZoomByWheel(zoom int, delta float64) int {
	switch {
	case delta > 0:
		return min(ZoomSteps, zoom+1)
	case delta < 0:
		return max(1, zoom-1)
	default:
		return zoom
	}
}
