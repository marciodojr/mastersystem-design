package frontend

import (
	"fmt"
	"image"

	"github.com/marciodojr/mastersystem-design/internal/vdp"
)

const (
	frameWidth  = 256
	frameHeight = 192
)

func ValidateFrame(frame vdp.Frame) error {
	if frame.Width != frameWidth || frame.Height != frameHeight {
		return fmt.Errorf("dimensions are %dx%d, want %dx%d", frame.Width, frame.Height, frameWidth, frameHeight)
	}
	if frame.PixelFormat != vdp.PixelFormatRGB24 {
		return fmt.Errorf("pixel format is %d, want RGB24", frame.PixelFormat)
	}
	if frame.Display != (vdp.AspectRatio{Width: 8, Height: 7}) {
		return fmt.Errorf("display aspect is %d:%d, want 8:7", frame.Display.Width, frame.Display.Height)
	}
	if len(frame.Pixels) != frameWidth*frameHeight*3 {
		return fmt.Errorf("RGB24 byte length is %d, want %d", len(frame.Pixels), frameWidth*frameHeight*3)
	}
	return nil
}

func ConvertRGB24ToRGBA(frame vdp.Frame, rgba []byte) error {
	if err := ValidateFrame(frame); err != nil {
		return err
	}
	if len(rgba) != frameWidth*frameHeight*4 {
		return fmt.Errorf("RGBA buffer length is %d, want %d", len(rgba), frameWidth*frameHeight*4)
	}
	for source, target := 0, 0; source < len(frame.Pixels); source, target = source+3, target+4 {
		rgba[target] = frame.Pixels[source]
		rgba[target+1] = frame.Pixels[source+1]
		rgba[target+2] = frame.Pixels[source+2]
		rgba[target+3] = 0xFF
	}
	return nil
}

func DisplayRect(width, height int) image.Rectangle {
	if width <= 0 || height <= 0 {
		return image.Rectangle{}
	}
	const aspectWidth, aspectHeight = 32, 21
	if width*aspectHeight <= height*aspectWidth {
		fittedHeight := width * aspectHeight / aspectWidth
		return image.Rect(0, (height-fittedHeight)/2, width, (height-fittedHeight)/2+fittedHeight)
	}
	fittedWidth := height * aspectWidth / aspectHeight
	return image.Rect((width-fittedWidth)/2, 0, (width-fittedWidth)/2+fittedWidth, height)
}
