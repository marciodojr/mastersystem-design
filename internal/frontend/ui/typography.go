package ui

import (
	"bytes"
	"strings"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

var regularFont = sync.OnceValues(func() (*text.GoTextFaceSource, error) {
	return text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
})

var boldFont = sync.OnceValues(func() (*text.GoTextFaceSource, error) {
	return text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
})

var monospaceFont = sync.OnceValues(func() (*text.GoTextFaceSource, error) {
	return text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
})

// DefaultFont returns the shared typeface for application text and controls.
func DefaultFont() (*text.GoTextFaceSource, error) {
	return regularFont()
}

// BoldFont returns the bold weight of the shared desktop typeface.
func BoldFont() (*text.GoTextFaceSource, error) { return boldFont() }

// WrapLabel splits a paragraph at word boundaries and fits long paths to the available width.
func WrapLabel(face *text.GoTextFace, label string, width int) []string {
	lines, _ := hintLines(face, label, width)
	return lines
}

// LogFont returns the fixed-width face used for log wrapping and selection.
func LogFont() (*text.GoTextFace, error) {
	source, err := monospaceFont()
	if err != nil {
		return nil, err
	}
	return &text.GoTextFace{Source: source, Size: LogFontSize}, nil
}

// ShortLabel truncates a single line to fit a control, keeping its leading identifier.
func ShortLabel(face *text.GoTextFace, value string, maxWidth int) string {
	value = strings.SplitN(value, "\n", 2)[0]
	runes := []rune(value)
	count := fitLabel(face, runes, maxWidth)
	if count == len(runes) {
		return value
	}
	return string(runes[:fitLabel(face, runes, maxWidth-24)]) + "…"
}

func fitLabel(face *text.GoTextFace, runes []rune, maxWidth int) int {
	if len(runes) < 2 {
		return len(runes)
	}
	low, high := 1, len(runes)
	for low < high {
		middle := (low + high + 1) / 2
		size, _ := text.Measure(string(runes[:middle]), face, 0)
		if size <= float64(maxWidth) {
			low = middle
		} else {
			high = middle - 1
		}
	}
	return low
}
