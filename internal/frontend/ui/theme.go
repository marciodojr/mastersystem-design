// Package ui provides shared controls and styling for Ebitengine views.
package ui

import "image/color"

// Theme holds the semantic colors used by the application chrome.
type Theme struct {
	Background    color.RGBA
	Panel         color.RGBA
	Control       color.RGBA
	Hover         color.RGBA
	Border        color.RGBA
	Focus         color.RGBA
	Accent        color.RGBA
	Text          color.RGBA
	SecondaryText color.RGBA
	Success       color.RGBA
	Caution       color.RGBA
	Warning       color.RGBA
	Canvas        color.RGBA
}

// DefaultTheme returns the colors used by the Map workspace.
func DefaultTheme() Theme {
	return Theme{
		Background:    color.RGBA{R: 18, G: 23, B: 32, A: 255},
		Panel:         color.RGBA{R: 33, G: 43, B: 58, A: 255},
		Control:       color.RGBA{R: 42, G: 55, B: 75, A: 255},
		Hover:         color.RGBA{R: 60, G: 77, B: 100, A: 255},
		Border:        color.RGBA{R: 60, G: 77, B: 100, A: 255},
		Focus:         color.RGBA{R: 113, G: 189, B: 249, A: 255},
		Accent:        color.RGBA{R: 48, G: 96, B: 126, A: 255},
		Text:          color.RGBA{R: 231, G: 238, B: 244, A: 255},
		SecondaryText: color.RGBA{R: 163, G: 182, B: 201, A: 255},
		Success:       color.RGBA{R: 141, G: 219, B: 171, A: 255},
		Caution:       color.RGBA{R: 245, G: 201, B: 93, A: 255},
		Warning:       color.RGBA{R: 255, G: 167, B: 148, A: 255},
		Canvas:        color.RGBA{R: 13, G: 18, B: 25, A: 255},
	}
}
