// Package ui provides shared controls and styling for Ebitengine views.
package ui

//go:generate go run ../../uigen -all -root ../../..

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
	Tone1         color.RGBA
	Tone2         color.RGBA
	Tone3         color.RGBA
	Noise         color.RGBA
}
