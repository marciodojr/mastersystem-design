package ui

import "image"

// Frame divides a window into optional top and bottom bars and a content region.
type Frame struct {
	Top, Content, Bottom image.Rectangle
}

// LayoutFrame fits the bars to the available height, leaving at least one
// content row in a nonempty window.
func LayoutFrame(size image.Point, topHeight, bottomHeight int) Frame {
	top := min(max(0, topHeight), max(0, size.Y-1))
	bottom := min(max(0, bottomHeight), max(0, size.Y-top-1))
	contentEnd := size.Y - bottom
	return Frame{
		Top:     image.Rect(0, 0, size.X, top),
		Content: image.Rect(0, top, size.X, contentEnd),
		Bottom:  image.Rect(0, contentEnd, size.X, size.Y),
	}
}

// Columns divides content into a flexible center with optional side panels.
type Columns struct {
	Left, Center, Right image.Rectangle
}

// LayoutColumns places side panels inside bounds. A zero width omits the
// corresponding panel and its gap.
func LayoutColumns(bounds image.Rectangle, leftWidth, rightWidth, gap int) Columns {
	gap = max(0, gap)
	leftWidth = min(max(0, leftWidth), bounds.Dx())
	rightWidth = min(max(0, rightWidth), bounds.Dx()-leftWidth)
	left := image.Rect(bounds.Min.X, bounds.Min.Y, bounds.Min.X+leftWidth, bounds.Max.Y)
	right := image.Rect(bounds.Max.X-rightWidth, bounds.Min.Y, bounds.Max.X, bounds.Max.Y)
	start, end := left.Max.X, right.Min.X
	if leftWidth > 0 {
		start = min(start+gap, end)
	}
	if rightWidth > 0 {
		end = max(start, end-gap)
	}
	return Columns{Left: left, Center: image.Rect(start, bounds.Min.Y, end, bounds.Max.Y), Right: right}
}
