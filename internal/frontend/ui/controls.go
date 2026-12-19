package ui

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

const (
	checkboxSize      = 18
	checkboxGap       = 8
	CheckboxRowHeight = 22
)

// DrawCheckbox centers a checkbox and its label within the supplied row.
func (theme Theme) DrawCheckbox(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, label string, checked bool) {
	Pointer(screen, bounds)
	if checked {
		Hint(screen, bounds, "Turn off "+label)
	} else {
		Hint(screen, bounds, "Turn on "+label)
	}
	x, y := float32(bounds.Min.X), float32(bounds.Min.Y+(bounds.Dy()-checkboxSize)/2)
	vector.StrokeRect(screen, x+.5, y+.5, checkboxSize-1, checkboxSize-1, 1, theme.SecondaryText, false)
	if checked {
		const inset = 4
		vector.FillRect(screen, x+inset, y+inset, checkboxSize-2*inset, checkboxSize-2*inset, theme.Text, false)
	}
	face := &text.GoTextFace{Source: source, Size: CheckboxFontSize}
	DrawLabel(screen, face, label, bounds.Min.Add(image.Pt(checkboxSize+checkboxGap, (bounds.Dy()-CheckboxFontSize-4)/2)), theme.Text)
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
	Pointer(screen, bounds)
	Hint(screen, bounds, "Drag to adjust the value")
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
	Hint(screen, slider.Bounds, "Drag to change the canvas zoom")
	DrawButtonLabel(screen, source, fmt.Sprintf("%d×", zoom), image.Pt(slider.Bounds.Max.X+8, centerY), theme.Text)
}

// DrawGridButton draws the grid toggle in the shared icon-above-label style.
func (theme Theme) DrawGridButton(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, selected bool) {
	theme.DrawGridButtonWithHover(screen, source, bounds, selected, false)
}

// DrawGridButtonWithHover adds pointer feedback while preserving the selected state.
func (theme Theme) DrawGridButtonWithHover(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, selected, hovered bool) {
	theme.DrawGridFormat(screen, source, bounds, IconName, selected, hovered)
}

func (theme Theme) DrawGridFormat(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, format ButtonFormat, selected, hovered bool) {
	state := ButtonDefault
	if selected {
		state = ButtonSelected
	} else if hovered {
		state = ButtonHovered
	}
	theme.DrawToolbarButton(screen, source, bounds, format, "Grid", state, func(x, y float32, tint color.Color) {
		// Inset the glyph inside the nominal icon box for a compact toolbar.
		const half = ButtonIconSize/2 - 2
		vector.StrokeRect(screen, x-half, y-half, 2*half, 2*half, ButtonIconStroke, tint, true)
		vector.StrokeLine(screen, x-half, y, x+half, y, ButtonIconStroke, tint, true)
		vector.StrokeLine(screen, x, y-half, x, y+half, ButtonIconStroke, tint, true)
	})
}
