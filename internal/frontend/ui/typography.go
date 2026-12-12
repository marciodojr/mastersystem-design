package ui

import (
	"bytes"
	"sync"

	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gomono"
	"golang.org/x/image/font/gofont/goregular"
)

var regularFont = sync.OnceValues(func() (*text.GoTextFaceSource, error) {
	return text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
})

var monospaceFont = sync.OnceValues(func() (*text.GoTextFaceSource, error) {
	return text.NewGoTextFaceSource(bytes.NewReader(gomono.TTF))
})

// DefaultFont returns the shared typeface for application text and controls.
func DefaultFont() (*text.GoTextFaceSource, error) {
	return regularFont()
}

// LogFont returns the fixed-width face used for log wrapping and selection.
func LogFont() (*text.GoTextFace, error) {
	source, err := monospaceFont()
	if err != nil {
		return nil, err
	}
	return &text.GoTextFace{Source: source, Size: LogFontSize}, nil
}
