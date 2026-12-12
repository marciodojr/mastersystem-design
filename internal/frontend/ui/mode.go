package ui

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

func DrawModeIcon(screen *ebiten.Image, mode string, x, y float32, tint color.Color) {
	const scale = ButtonIconSize / 20.0
	line := func(x1, y1, x2, y2 float32) {
		vector.StrokeLine(screen, x+x1*scale, y+y1*scale, x+x2*scale, y+y2*scale, ButtonIconStroke, tint, true)
	}
	outline := func(left, top, width, height float32) {
		vector.StrokeRect(screen, x+left*scale, y+top*scale, width*scale, height*scale, ButtonIconStroke, tint, true)
	}
	switch mode {
	case "editor":
		outline(-9, -9, 18, 18)
		line(-9, 0, 9, 0)
		line(0, -9, 0, 9)
	case "generator":
		line(-7, 8, 6, -5)
		line(-4, -9, -4, -3)
		line(-7, -6, -1, -6)
		line(7, 1, 7, 7)
		line(4, 4, 10, 4)
	case "library":
		outline(-10, -8, 20, 16)
		line(-5, -5, -5, 5)
		line(0, -5, 0, 5)
		line(4, -5, 7, 5)
	}
}
