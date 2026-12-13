package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// FillRect fills pixel-aligned layout bounds.
func FillRect(screen *ebiten.Image, bounds image.Rectangle, fill color.Color) {
	vector.FillRect(screen, float32(bounds.Min.X), float32(bounds.Min.Y), float32(bounds.Dx()), float32(bounds.Dy()), fill, false)
}

// DrawPanelSurface draws the shared panel body and header with its configured colors.
func DrawPanelSurface(screen *ebiten.Image, regions PanelRegions, background, border color.Color) {
	Pointer(screen, regions.Header)
	CursorTarget(screen, regions.Resize, ebiten.CursorShapeEWResize)
	FillRect(screen, regions.Body, background)
	FillRect(screen, regions.Header, background)
	bounds := regions.Header.Union(regions.Body)
	if !bounds.Empty() && border != nil {
		vector.StrokeRect(screen, float32(bounds.Min.X)+.5, float32(bounds.Min.Y)+.5,
			float32(bounds.Dx()-1), float32(bounds.Dy()-1), 1, border, false)
	}
}

// DrawLabel draws text at the given position.
func DrawLabel(screen *ebiten.Image, face text.Face, label string, position image.Point, foreground color.Color) {
	opts := &text.DrawOptions{}
	opts.GeoM.Translate(float64(position.X), float64(position.Y))
	opts.ColorScale.ScaleWithColor(foreground)
	text.Draw(screen, label, face, opts)
}

const (
	// Button dimensions are logical pixels at the native UI scale.
	// Margin separates neighboring buttons; padding insets their labels.
	ButtonIconSize     = 18
	ButtonIconStroke   = 1.5
	ButtonPadding      = 10
	buttonIconLabelGap = 1
	toolLabelTop       = 31
	toolIconCenter     = 17
	buttonLineHeight   = ButtonFontSize + 4
)

// DrawButtonLabel draws a label at the standard button text size.
func DrawButtonLabel(screen *ebiten.Image, source *text.GoTextFaceSource, label string, position image.Point, foreground color.Color) {
	DrawLabel(screen, &text.GoTextFace{Source: source, Size: ButtonFontSize}, label, position, foreground)
}

// drawCenteredButtonLabel centers a label at the standard displayed size.
// Scale is the scale applied when compositing the destination onto the window.
func drawCenteredButtonLabel(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, label string, foreground color.Color, scale float64) {
	if scale <= 0 {
		scale = 1
	}
	face := &text.GoTextFace{Source: source, Size: ButtonFontSize / scale}
	width, _ := text.Measure(label, face, 0)
	opts := &text.DrawOptions{}
	opts.GeoM.Translate(float64(bounds.Min.X)+(float64(bounds.Dx())-width)/2, float64(bounds.Min.Y)+(float64(bounds.Dy())-buttonLineHeight/scale)/2)
	opts.ColorScale.ScaleWithColor(foreground)
	text.Draw(screen, label, face, opts)
}

// DrawButton draws a text button. The caller supplies its bounds and visual state.
func (theme Theme) DrawButton(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, label string, highlighted bool) {
	state := ButtonDefault
	if highlighted {
		state = ButtonSelected
	}
	theme.DrawButtonState(screen, source, bounds, label, state)
}

// DrawButtonState draws a text button using the shared button states.
func (theme Theme) DrawButtonState(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, label string, state ButtonState) {
	foreground := theme.buttonFill(screen, bounds, state)
	DrawButtonLabel(screen, source, label, bounds.Min.Add(image.Pt(ButtonPadding, (bounds.Dy()-buttonLineHeight)/2)), foreground)
}

// DrawScrollbar draws a scroll track and thumb when scrolling is available.
func (theme Theme) DrawScrollbar(screen *ebiten.Image, bar Scrollbar) {
	if bar.Thumb.Empty() {
		return
	}
	FillRect(screen, bar.Track, theme.Panel)
	Pointer(screen, bar.Track)
	FillRect(screen, bar.Thumb, theme.SecondaryText)
}

// ButtonState selects the visual state of a button. Callers route input.
type ButtonState int

const (
	ButtonDefault ButtonState = iota
	ButtonHovered
	ButtonSelected
	ButtonDisabled
)

// DrawCenteredButton draws a centered label with the shared button states.
func (theme Theme) DrawCenteredButton(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, label string, state ButtonState, scale float64) {
	foreground := theme.buttonFill(screen, bounds, state)
	drawCenteredButtonLabel(screen, source, bounds, label, foreground, scale)
}

func (theme Theme) buttonFill(screen *ebiten.Image, bounds image.Rectangle, state ButtonState) color.Color {
	if state == ButtonDisabled {
		CursorTarget(screen, bounds, ebiten.CursorShapeDefault)
	} else {
		Pointer(screen, bounds)
	}
	fill := theme.Control
	switch state {
	case ButtonHovered:
		fill = theme.Hover
	case ButtonSelected:
		fill = theme.Accent
	case ButtonDisabled:
		FillRect(screen, bounds, theme.Background)
		return theme.SecondaryText
	}
	FillRect(screen, bounds, fill)
	return theme.Text
}

// DrawIconButton draws a toolbar icon above its label with the shared states.
func (theme Theme) DrawIconButton(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, label string, state ButtonState, icon func(float32, float32, color.Color)) {
	theme.DrawToolbarButton(screen, source, bounds, IconName, label, state, icon)
}

// DrawToolbarButton draws an icon with an optional label below it.
func (theme Theme) DrawToolbarButton(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, format ButtonFormat, label string, state ButtonState, icon func(float32, float32, color.Color)) {
	foreground := theme.buttonFill(screen, bounds, state)
	center := bounds.Min.X + bounds.Dx()/2
	if format == IconOnly {
		icon(float32(center), float32(bounds.Min.Y+bounds.Dy()/2), foreground)
		return
	}
	labelTop := min(toolLabelTop, bounds.Dy()-buttonLineHeight)
	iconY := min(toolIconCenter, labelTop-ButtonIconSize/2-buttonIconLabelGap)
	icon(float32(center), float32(bounds.Min.Y+iconY), foreground)
	labelBounds := image.Rect(bounds.Min.X, bounds.Min.Y+labelTop, bounds.Max.X, bounds.Min.Y+labelTop+buttonLineHeight)
	drawCenteredButtonLabel(screen, source, labelBounds, label, foreground, 1)
}

// DrawToolbarHint displays the hovered action below the toolbar.
func (theme Theme) DrawToolbarHint(screen *ebiten.Image, source *text.GoTextFaceSource, toolbar EditorToolbar, cursor image.Point, label string) {
	if label == "" {
		return
	}
	face := &text.GoTextFace{Source: source, Size: ButtonFontSize}
	width, _ := text.Measure(label, face, 0)
	w := min(screen.Bounds().Dx(), int(width)+2*ButtonPadding)
	x := max(screen.Bounds().Min.X, min(cursor.X-w/2, screen.Bounds().Max.X-w))
	y := toolbar.Bounds.Max.Y
	if toolbar.Orientation == ToolbarVertical {
		x = min(toolbar.Bounds.Max.X, screen.Bounds().Max.X-w)
		y = max(screen.Bounds().Min.Y, min(cursor.Y-PanelButtonHeight/2, screen.Bounds().Max.Y-PanelButtonHeight))
	}
	bounds := image.Rect(x, y, x+w, y+PanelButtonHeight)
	FillRect(screen, bounds, theme.Canvas)
	drawCenteredButtonLabel(screen, source, bounds, label, theme.Text, 1)
}
