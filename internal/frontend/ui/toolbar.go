package ui

import "image"

const (
	ApplicationToolbarHeight = ButtonHeight + 20
	EditorToolbarHeight      = ButtonHeight + 20
	ToolbarButtonWidth       = ButtonWidth
	ToolbarButtonHeight      = ButtonHeight
	ToolbarButtonGap         = ButtonMargin
	ToolbarButtonStride      = ToolbarButtonWidth + ToolbarButtonGap
	ToolRailWidth            = 88
	ToolRailTopPadding       = 8
	ZoomSteps                = 8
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
}

// LayoutEditorToolbar returns the toolbar and the workspace area below it.
func LayoutEditorToolbar(size image.Point) (EditorToolbar, image.Rectangle) {
	frame := LayoutFrame(size, EditorToolbarHeight, 0)
	return EditorToolbar{Toolbar{Bounds: frame.Top, Orientation: ToolbarHorizontal}}, frame.Content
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

// ZoomSlider returns the shared toolbar zoom track.
func (toolbar EditorToolbar) ZoomSlider() StepSlider {
	return StepSlider{Bounds: toolbar.LeftField(196, 76), Steps: ZoomSteps}
}

// GridButton returns the matching grid-toggle location.
func (toolbar EditorToolbar) GridButton() image.Rectangle {
	return toolbar.Button(PanelPadding + 328)
}
