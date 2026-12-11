package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
)

// ButtonSample is a native-size snapshot of a rendered production button.
type ButtonSample struct {
	Label  string
	Bounds image.Rectangle
	Image  *ebiten.Image
}

// ButtonGroup contains samples collected from one editor surface.
type ButtonGroup struct {
	Name    string
	Samples []ButtonSample
}

// buttonSampleSink is scoped to a gallery capture on the Ebitengine draw
// thread. Regular editor draws leave it nil.
var buttonSampleSink func(ButtonSample)

// CaptureButtons runs a production draw and captures its visible buttons.
func CaptureButtons(draw func()) []ButtonSample {
	var samples []ButtonSample
	previous := buttonSampleSink
	buttonSampleSink = func(sample ButtonSample) { samples = append(samples, sample) }
	defer func() { buttonSampleSink = previous }()
	draw()
	return samples
}

func captureButton(screen *ebiten.Image, bounds image.Rectangle, label string) {
	if buttonSampleSink == nil || bounds.Empty() || !bounds.In(screen.Bounds()) {
		return
	}
	snapshot := ebiten.NewImage(bounds.Dx(), bounds.Dy())
	snapshot.DrawImage(screen.SubImage(bounds).(*ebiten.Image), nil)
	buttonSampleSink(ButtonSample{Label: label, Bounds: bounds, Image: snapshot})
}
