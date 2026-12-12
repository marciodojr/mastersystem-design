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
	return toolbar.place(offset, IconName.Size())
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
	Format ButtonFormat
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

// LayoutWorkspaceToolbar reserves the same bar as a standalone editor, with square actions.
func LayoutWorkspaceToolbar(size image.Point) (EditorToolbar, image.Rectangle) {
	toolbar, body := LayoutEditorToolbar(size)
	toolbar.Format = IconOnly
	return toolbar, body
}

// Left places an action a fixed distance from the padded left edge.
func (toolbar EditorToolbar) Left(index int) image.Rectangle {
	size := toolbar.Format.Size()
	return toolbar.place(PanelPadding+index*(size.X+ToolbarButtonGap), size)
}

// Right places an action a fixed distance from the padded right edge.
func (toolbar EditorToolbar) Right(index int) image.Rectangle {
	size := toolbar.Format.Size()
	return toolbar.place(toolbar.Bounds.Dx()-PanelPadding-size.X-index*(size.X+ToolbarButtonGap), size)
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
	size := toolbar.Format.Size()
	stride := size.X + ToolbarButtonGap
	offset := (toolbar.Bounds.Dx() - count*stride + ToolbarButtonGap) / 2
	return toolbar.place(offset+index*stride, size)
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

// ButtonFormat pairs the rendering and hit target of a toolbar button.
type ButtonFormat uint8

const (
	IconName ButtonFormat = iota
	IconOnly
)

func (format ButtonFormat) Size() image.Point {
	if format == IconOnly {
		return image.Pt(IconOnlyButtonSize, IconOnlyButtonSize)
	}
	return image.Pt(ButtonWidth, ButtonHeight)
}

// CompactToolbar centers the visible buttons, including the overflow trigger.
// Trailing project actions keep their own space on the right.
type CompactToolbar struct {
	Format                    ButtonFormat
	Gap, Separator, MenuWidth int
}

// Visit reports the overflow trigger with index -1. The first pinned buttons
// have no separators and always stay in the row.
func (bar CompactToolbar) Visit(toolbar EditorToolbar, pinned, trailing, height, count int, open bool, separator func(int) bool, visit func(int, image.Rectangle, bool)) {
	size := bar.Format.Size()
	end := toolbar.Bounds.Dx() - PanelPadding
	if trailing > 0 {
		end = toolbar.Right(trailing-1).Min.X - PanelButtonGap - toolbar.Bounds.Min.X
	}
	stride := size.X + bar.Gap
	width := pinned * stride
	visible := count
	for i := range count {
		extra := 0
		if separator(i) {
			extra = bar.Separator
		}
		// Keep room for More until the last tool fits.
		needed := width + extra + size.X
		if i+1 < count {
			needed += stride
		}
		if needed > end-PanelPadding {
			visible = i
			break
		}
		width += extra + stride
	}
	if visible < count {
		width += stride
	}
	width -= bar.Gap
	x := max(PanelPadding, min((toolbar.Bounds.Dx()-width)/2, end-width))
	for i := range pinned {
		visit(i, toolbar.place(x, size), false)
		x += stride
	}
	for i := range visible {
		if separator(i) {
			x += bar.Separator
		}
		visit(pinned+i, toolbar.place(x, size), false)
		x += stride
	}
	if visible == count {
		return
	}
	more := toolbar.place(x, size)
	visit(-1, more, false)
	if !open {
		return
	}
	y := toolbar.Bounds.Max.Y
	rows := max(1, (height-y-PanelPadding)/PanelButtonHeight)
	for j := range count - visible {
		left := more.Max.X - bar.MenuWidth*(1+j/rows)
		top := y + j%rows*PanelButtonHeight
		visit(pinned+visible+j, image.Rect(left, top, left+bar.MenuWidth, top+PanelButtonHeight), true)
	}
}
