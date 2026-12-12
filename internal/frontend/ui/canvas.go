package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// CanvasDefinition is a compiled component. Each editor owns its scroll state.
type CanvasDefinition struct {
	Padding, HeaderHeight, StatusHeight int
	Scrollbars                          bool
	ScrollbarThickness                  int
	ScrollbarGutter                     image.Point
}

// WithScrollbars overrides visibility for this instance only.
func (definition CanvasDefinition) WithScrollbars(enabled bool) CanvasDefinition {
	definition.Scrollbars = enabled
	return definition
}

// CanvasPanel is the default editor canvas. Rendering and hit testing share
// Viewport. Optional right and bottom gutters belong to the scrollbars.
type CanvasPanel struct {
	Bounds, Header, Viewport, Status image.Rectangle
	gutter                           image.Point
	thickness                        int
}

func (definition CanvasDefinition) Layout(bounds image.Rectangle) CanvasPanel {
	gutter := image.Point{}
	if definition.Scrollbars {
		gutter = definition.ScrollbarGutter
	}
	panel := CanvasPanel{Bounds: bounds, gutter: gutter, thickness: definition.ScrollbarThickness}
	inner := bounds.Inset(definition.Padding)
	if inner.Empty() {
		return panel
	}
	panel.Header = image.Rect(inner.Min.X, bounds.Min.Y, inner.Max.X, min(bounds.Min.Y+definition.HeaderHeight, inner.Max.Y))
	top := min(panel.Header.Max.Y+definition.Padding, inner.Max.Y)
	bottom := max(top, bounds.Max.Y-definition.StatusHeight)
	panel.Status = image.Rect(inner.Min.X, bottom, inner.Max.X, bounds.Max.Y)
	panel.Viewport = image.Rect(inner.Min.X, top, max(inner.Min.X, inner.Max.X-max(0, gutter.X)), max(top, bottom-max(0, gutter.Y)))
	return panel
}

// DrawCanvas paints the frame and returns a clipped drawing surface. Callers
// can shorten Header before drawing to leave space for contextual controls.
func (theme Theme) DrawCanvas(screen *ebiten.Image, source *text.GoTextFaceSource, panel CanvasPanel, title, status string) *ebiten.Image {
	FillRect(screen, panel.Bounds, theme.Panel)
	theme.DrawCaption(screen, source, panel.Header, title)
	theme.DrawCaption(screen, source, panel.Status, status)
	view := screen.SubImage(panel.Viewport).(*ebiten.Image)
	view.Fill(theme.Canvas)
	return view
}

func (theme Theme) DrawCaption(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, label string) {
	if bounds.Empty() || label == "" {
		return
	}
	face := text.GoTextFace{Source: source, Size: DropdownFontSize}
	position := bounds.Min.Add(image.Pt(0, (bounds.Dy()-DropdownFontSize-4)/2))
	DrawLabel(screen.SubImage(bounds).(*ebiten.Image), &face, label, position, theme.Text)
}

// DrawCanvasHover outlines one cell on the clipped surface.
func (theme Theme) DrawCanvasHover(view *ebiten.Image, origin image.Point, size int) {
	if size <= 1 {
		FillRect(view, image.Rectangle{Min: origin, Max: origin.Add(image.Pt(size, size))}, theme.Text)
		return
	}
	vector.StrokeRect(view, float32(origin.X)+0.5, float32(origin.Y)+0.5, float32(size-1), float32(size-1), 1, theme.Text, false)
}

// CanvasContent describes the same scroll position for drawing and input.
// Axes that fit are centered and have no active thumb.
type CanvasContent struct {
	Bounds        image.Rectangle
	Offset, Limit image.Point
	Bars          [2]Scrollbar
}

func (panel CanvasPanel) Content(size, offset image.Point) CanvasContent {
	view := panel.Viewport
	space := view.Size().Sub(size)
	limit := image.Pt(max(0, -space.X), max(0, -space.Y))
	offset = ScrollCanvas(offset, limit, 0, 0)
	origin := view.Min.Add(image.Pt(max(0, space.X/2), max(0, space.Y/2))).Sub(offset)
	content := CanvasContent{Bounds: image.Rectangle{Min: origin, Max: origin.Add(size)}, Offset: offset, Limit: limit}
	if view.Empty() {
		return content
	}
	// A zero gutter disables the corresponding track without disabling pan.
	if panel.gutter.Y > 0 {
		bottom := view.Max.Y + panel.gutter.Y
		track := image.Rect(view.Min.X, bottom-min(panel.thickness, panel.gutter.Y), view.Max.X, bottom)
		content.Bars[0] = LayoutScrollbar(track, false, view.Dx(), limit.X, offset.X)
	}
	if panel.gutter.X > 0 {
		right := view.Max.X + panel.gutter.X
		track := image.Rect(right-min(panel.thickness, panel.gutter.X), view.Min.Y, right, view.Max.Y)
		content.Bars[1] = LayoutScrollbar(track, true, view.Dy(), limit.Y, offset.Y)
	}
	return content
}

func (theme Theme) DrawCanvasScrollbars(screen *ebiten.Image, content CanvasContent) {
	for _, bar := range content.Bars {
		theme.DrawScrollbar(screen, bar)
	}
}
