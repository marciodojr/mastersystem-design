package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// DrawActionButton uses the common icon and label layout for toolbar actions.
func (theme Theme) DrawActionButton(screen *ebiten.Image, face *text.GoTextFaceSource, bounds image.Rectangle, label string, state ButtonState) {
	theme.DrawActionButtonWithIcon(screen, face, bounds, label, label, state)
}

// DrawActionButtonWithIcon draws a standard action button with an explicit icon name.
func (theme Theme) DrawActionButtonWithIcon(screen *ebiten.Image, face *text.GoTextFaceSource, bounds image.Rectangle, label, icon string, state ButtonState) {
	theme.DrawIconButton(screen, face, bounds, label, state, func(x, y float32, tint color.Color) {
		drawToolbarIcon(screen, icon, x-ButtonIconSize/2, y-ButtonIconSize/2, tint)
	})
}

func drawToolbarIcon(screen *ebiten.Image, label string, x, y float32, tint color.Color) {
	const scale = ButtonIconSize / 12.0
	line := func(x1, y1, x2, y2 float32) {
		vector.StrokeLine(screen, x+x1*scale, y+y1*scale, x+x2*scale, y+y2*scale, ButtonIconStroke, tint, true)
	}
	box := func(left, top, width, height float32) {
		vector.StrokeRect(screen, x+left*scale, y+top*scale, width*scale, height*scale, ButtonIconStroke, tint, true)
	}
	switch label {
	case "Animations":
		box(0, 2, 12, 8)
		line(4, 2, 4, 10)
		line(8, 2, 8, 10)
	case "Emulator":
		box(0, 1, 12, 8)
		line(6, 9, 6, 11)
		line(3, 11, 9, 11)
	case "Tiles":
		box(1, 1, 10, 10)
		line(6, 1, 6, 11)
		line(1, 6, 11, 6)
	case "Sprites":
		box(1, 4, 7, 7)
		line(4, 1, 11, 1)
		line(11, 1, 11, 8)
	case "Entities":
		vector.StrokeCircle(screen, x+9, y+4.5, 3, ButtonIconStroke, tint, true)
		line(2, 11, 3, 7)
		line(3, 7, 9, 7)
		line(9, 7, 10, 11)
	case "Sound":
		line(1, 6, 3, 6)
		line(3, 6, 4, 2)
		line(4, 2, 7, 10)
		line(7, 10, 9, 5)
		line(9, 5, 11, 5)
	case "Map":
		line(1, 2, 5, 0)
		line(5, 0, 8, 2)
		line(8, 2, 11, 1)
		line(11, 1, 11, 9)
		line(11, 9, 8, 11)
		line(8, 11, 5, 9)
		line(5, 9, 1, 11)
		line(1, 11, 1, 2)
		line(5, 0, 5, 9)
		line(8, 2, 8, 11)
	case "Log":
		box(1, 1, 10, 10)
		for _, row := range []float32{4, 6, 8} {
			line(3, row, 9, row)
		}
	case "Save":
		box(1, 1, 10, 10)
		box(4, 1, 4, 3)
		box(3, 7, 6, 4)
	case "Build":
		line(2, 10, 8, 4)
		line(5, 1, 9, 1)
		line(9, 1, 11, 3)
		line(11, 3, 8, 6)
	case "Generate":
		line(2, 10, 9, 3)
		line(7, 0, 7, 5)
		line(5, 2, 10, 2)
	case "Stop":
		box(2, 2, 8, 8)
	case "Back":
		line(10, 6, 2, 6)
		line(2, 6, 6, 2)
		line(2, 6, 6, 10)
	case "Build & Play", "Play", "Preview":
		line(3, 1, 10, 6)
		line(10, 6, 3, 11)
		line(3, 11, 3, 1)
		if label == "Build & Play" {
			line(1, 2, 1, 10)
		}
	case "Restart":
		vector.StrokeCircle(screen, x+9, y+9, 6, ButtonIconStroke, tint, true)
		line(1, 1, 1, 5)
		line(1, 5, 5, 5)
	case "Export":
		box(1, 6, 10, 5)
		line(6, 8, 6, 0)
		line(6, 0, 3, 3)
		line(6, 0, 9, 3)
	case "Open folder", "Reopen":
		box(1, 4, 10, 7)
		line(1, 4, 1, 2)
		line(1, 2, 5, 2)
		line(5, 2, 7, 4)
	}
}
