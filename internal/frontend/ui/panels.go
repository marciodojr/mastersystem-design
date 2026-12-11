package ui

import "image"

const (
	WorkspaceMargin   = 12
	WorkspacePanelGap = 12
	PanelPadding      = 12
	PanelButtonHeight = 30
	PanelButtonGap    = 6
	AssetListWidth    = 174
)

// WorkspaceBody applies the outer margin without inverting a small window.
func WorkspaceBody(bounds image.Rectangle) image.Rectangle {
	inset := image.Pt(min(WorkspaceMargin, bounds.Dx()/2), min(WorkspaceMargin, bounds.Dy()/2))
	return image.Rectangle{Min: bounds.Min.Add(inset), Max: bounds.Max.Sub(inset)}
}

// InspectorWidth gives the shared right inspector its responsive width.
func InspectorWidth(width int) int {
	return min(380, max(294, width/3))
}

// PanelButtonBounds divides a padded row into equal columns, allowing a
// taller row for controls that have an icon above the label.
func PanelButtonBounds(panel image.Rectangle, top, column, columns, height int) image.Rectangle {
	width := max(0, panel.Dx()-2*PanelPadding-(columns-1)*PanelButtonGap)
	start := panel.Min.X + PanelPadding + column*PanelButtonGap
	y := panel.Min.Y + top
	return image.Rect(start+column*width/columns, y, start+(column+1)*width/columns, y+height)
}
