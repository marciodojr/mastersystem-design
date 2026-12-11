package ui

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// DrawCheckboxMark draws the checkbox indicator. The caller lays out the
// label and defines the hit area for the complete control.
func (theme Theme) DrawCheckboxMark(screen *ebiten.Image, origin image.Point, checked bool) {
	x, y := float32(origin.X), float32(origin.Y)
	vector.StrokeRect(screen, x, y, 12, 12, 1, theme.SecondaryText, false)
	if checked {
		vector.FillRect(screen, x+3, y+3, 6, 6, theme.Text, false)
	}
}

// StepSlider maps a horizontal track to zero-based, discrete steps.
type StepSlider struct {
	Bounds image.Rectangle
	Steps  int
}

// StepAt returns the nearest step, clamped to the ends of the track.
func (slider StepSlider) StepAt(x int) int {
	travel := slider.Bounds.Dx() - 1
	if travel <= 0 || slider.Steps <= 1 {
		return 0
	}
	position := min(max(x-slider.Bounds.Min.X, 0), travel)
	return (position*(slider.Steps-1) + travel/2) / travel
}

// DrawStepSlider draws the track and a knob at the current step.
func (theme Theme) DrawStepSlider(screen *ebiten.Image, slider StepSlider, step int) {
	intervals := max(1, slider.Steps-1)
	step = min(max(0, step), max(0, slider.Steps-1))
	theme.DrawSlider(screen, slider.Bounds, float64(step)/float64(intervals))
}

const (
	sliderTrackThickness = 4
	sliderKnobRadius     = 7
)

// DrawSlider draws a horizontal slider at a normalized position from 0 to 1.
func (theme Theme) DrawSlider(screen *ebiten.Image, bounds image.Rectangle, position float64) {
	center := float32(bounds.Min.Y+bounds.Dy()/2) + .5
	knob := bounds.Min.X + int(min(max(0, position), 1)*float64(max(0, bounds.Dx()-1)))
	vector.FillRect(screen, float32(bounds.Min.X), center-sliderTrackThickness/2.0, float32(bounds.Dx()), sliderTrackThickness, theme.SecondaryText, false)
	vector.FillCircle(screen, float32(knob), center, sliderKnobRadius, theme.Text, true)
}

// DrawToolbarZoom draws the shared track and displays the current zoom.
func (theme Theme) DrawToolbarZoom(screen *ebiten.Image, source *text.GoTextFaceSource, toolbar EditorToolbar, step, zoom int) {
	slider := toolbar.ZoomSlider()
	centerY := slider.Bounds.Min.Y + (slider.Bounds.Dy()-buttonLineHeight)/2
	DrawButtonLabel(screen, source, "Zoom", image.Pt(slider.Bounds.Min.X-44, centerY), theme.Text)
	theme.DrawStepSlider(screen, slider, step)
	DrawButtonLabel(screen, source, fmt.Sprintf("%d×", zoom), image.Pt(slider.Bounds.Max.X+8, centerY), theme.Text)
}

// DrawGridButton draws the grid toggle in the shared icon-above-label style.
func (theme Theme) DrawGridButton(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, selected bool) {
	state := ButtonDefault
	if selected {
		state = ButtonSelected
	}
	theme.DrawIconButton(screen, source, bounds, "Grid", state, func(x, y float32, tint color.Color) {
		// Inset the glyph inside the nominal icon box for a compact toolbar.
		const half = ButtonIconSize/2 - 2
		vector.StrokeRect(screen, x-half, y-half, 2*half, 2*half, ButtonIconStroke, tint, true)
		vector.StrokeLine(screen, x-half, y, x+half, y, ButtonIconStroke, tint, true)
		vector.StrokeLine(screen, x, y-half, x, y+half, ButtonIconStroke, tint, true)
	})
}
