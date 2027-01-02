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
	theme.DrawActionFormat(screen, face, bounds, IconName, label, icon, state)
}

func (theme Theme) DrawActionFormat(screen *ebiten.Image, face *text.GoTextFaceSource, bounds image.Rectangle, format ButtonFormat, label, icon string, state ButtonState) {
	theme.DrawToolbarButton(screen, face, bounds, format, label, state, func(x, y float32, tint color.Color) {
		DrawActionIcon(screen, icon, x, y, tint)
	})
}

// DrawActionIcon centers a toolbar icon at (cx, cy), including in labels and links.
func DrawActionIcon(screen *ebiten.Image, label string, cx, cy float32, tint color.Color) {
	x, y := cx-ButtonIconSize/2, cy-ButtonIconSize/2
	const scale = ButtonIconSize / 12.0
	line := func(x1, y1, x2, y2 float32) {
		vector.StrokeLine(screen, x+x1*scale, y+y1*scale, x+x2*scale, y+y2*scale, ButtonIconStroke, tint, true)
	}
	box := func(left, top, width, height float32) {
		vector.StrokeRect(screen, x+left*scale, y+top*scale, width*scale, height*scale, ButtonIconStroke, tint, true)
	}
	switch label {
	case "TileSelection", "PixelSelection", "Sel":
		DrawSelectionIcon(screen, label, cx, cy, tint)
	case "Filter":
		line(1, 1, 11, 1)
		line(1, 1, 5, 6)
		line(5, 6, 5, 11)
		line(5, 11, 7, 10)
		line(7, 10, 7, 6)
		line(7, 6, 11, 1)
	case "Eye":
		for _, dy := range []float32{-1, 1} {
			line(0, 6, 3, 6+3*dy)
			line(3, 6+3*dy, 6, 6+4*dy)
			line(6, 6+4*dy, 9, 6+3*dy)
			line(9, 6+3*dy, 12, 6)
		}
		vector.FillCircle(screen, x+6*scale, y+6*scale, 2*scale, tint, true)
	case "Hitbox", "Center":
		if label == "Center" {
			vector.StrokeCircle(screen, x+6*scale, y+6*scale, 4*scale, ButtonIconStroke, tint, true)
			line(0, 6, 4, 6)
			line(8, 6, 12, 6)
			line(6, 0, 6, 4)
			line(6, 8, 6, 12)
		} else {
			line(3, 6, 9, 6)
			line(6, 3, 6, 9)
			for _, cx := range []float32{1, 11} {
				for _, cy := range []float32{1, 11} {
					line(cx, cy, cx+(6-cx)/2, cy)
					line(cx, cy, cx, cy+(6-cy)/2)
				}
			}
		}
	case "Apply":
		line(1, 6, 5, 10)
		line(5, 10, 11, 2)
	case "Magnet":
		line(1, 1, 1, 7)
		line(1, 7, 3.5, 11)
		line(3.5, 11, 8.5, 11)
		line(8.5, 11, 11, 7)
		line(11, 7, 11, 1)
		line(1, 1, 4, 1)
		line(8, 1, 11, 1)
		line(4, 1, 4, 7)
		line(4, 7, 5, 8)
		line(5, 8, 7, 8)
		line(7, 8, 8, 7)
		line(8, 7, 8, 1)
		line(1, 4, 4, 4)
		line(8, 4, 11, 4)
	case "Move":
		line(6, 0, 6, 12)
		line(0, 6, 12, 6)
		for _, end := range []float32{0, 12} {
			inner := end + (6-end)/2
			line(3, inner, 6, end)
			line(9, inner, 6, end)
			line(inner, 3, end, 6)
			line(inner, 9, end, 6)
		}
	case "Import":
		line(6, 0, 6, 8)
		line(2.5, 4.5, 6, 8)
		line(9.5, 4.5, 6, 8)
		line(0, 8, 0, 12)
		line(0, 12, 12, 12)
		line(12, 12, 12, 8)
	case "New":
		line(0, 6, 12, 6)
		line(6, 0, 6, 12)
	case "Pencil":
		line(0, 12, 1.5, 8)
		line(1.5, 8, 9.5, 0)
		line(9.5, 0, 12, 2.5)
		line(12, 2.5, 4, 10.5)
		line(4, 10.5, 0, 12)
		line(7, 2.5, 9.5, 5)
	case "Duplicate":
		box(0, 3, 9, 9)
		line(3, 0, 12, 0)
		line(12, 0, 12, 9)
	case "Delete":
		line(0, 2, 12, 2)
		line(4, 0, 8, 0)
		box(2, 3, 8, 9)
		line(6, 5, 6, 10)
	case "+", "-":
		line(1, 6, 11, 6)
		if label == "+" {
			line(6, 1, 6, 11)
		}
	case "Fit":
		for _, i := range []float32{0, 12} {
			for _, j := range []float32{0, 12} {
				line(i, j, i+(6-i)*.6, j)
				line(i, j, i, j+(6-j)*.6)
			}
		}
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
	case "Palettes":
		for _, dx := range []float32{0, 5, 10} {
			box(dx, 2, 3, 9)
		}
	case "Sprites":
		box(1, 4, 7, 7)
		line(4, 1, 11, 1)
		line(11, 1, 11, 8)
	case "Entities":
		vector.StrokeCircle(screen, x+9, y+4.5, 3, ButtonIconStroke, tint, true)
		line(2, 11, 3, 7)
		line(3, 7, 9, 7)
		line(9, 7, 10, 11)
	case "Sound", "Sounds":
		line(1, 6, 3, 6)
		line(3, 6, 4, 2)
		line(4, 2, 7, 10)
		line(7, 10, 9, 5)
		line(9, 5, 11, 5)
	case "Map", "Maps":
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
	case "Log", "Logs":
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
	case "ChevronDown":
		drawDropdownArrow(screen, cx, cy, tint)
	case "Onion":
		for _, cx := range []float32{4, 8} {
			vector.StrokeCircle(screen, x+cx*scale, y+6*scale, 3.75*scale, ButtonIconStroke, tint, true)
		}
	case "Generate":
		line(2, 10, 9, 3)
		line(7, 0, 7, 5)
		line(5, 2, 10, 2)
	case "Pause":
		line(4, 1, 4, 11)
		line(8, 1, 8, 11)
	case "Stop":
		box(2, 2, 8, 8)
	case "Close":
		line(2, 2, 10, 10)
		line(10, 2, 2, 10)
	case "First":
		line(1, 1, 1, 11)
		line(9, 2, 3, 6)
		line(3, 6, 9, 10)
		line(9, 10, 9, 2)
	case "Previous", "Next":
		tip, tail := float32(3), float32(8)
		if label == "Next" {
			tip, tail = 9, 4
		}
		line(tail, 1, tip, 6)
		line(tip, 6, tail, 11)
	case "Back", "Forward":
		tip := float32(2)
		if label == "Forward" {
			tip = 10
		}
		line(12-tip, 6, tip, 6)
		line(tip, 6, 6, 2)
		line(tip, 6, 6, 10)
	case "Speed", "SpeedFast", "SpeedSlow":
		vector.StrokeCircle(screen, x+6*scale, y+6*scale, 5.5*scale, ButtonIconStroke, tint, true)
		switch label {
		case "SpeedFast":
			line(6, 7, 9, 4)
		case "SpeedSlow":
			line(6, 7, 3, 4)
		default:
			line(6, 7, 6, 2.5)
		}
		line(4, 8.5, 8, 8.5)
	case "Build & Play", "Play", "Preview":
		line(3, 1, 10, 6)
		line(10, 6, 3, 11)
		line(3, 11, 3, 1)
		if label == "Build & Play" {
			line(1, 2, 1, 10)
		}
	case "Loop":
		line(1, 4, 1, 9)
		line(1, 9, 11, 9)
		line(11, 9, 11, 3)
		line(11, 3, 4, 3)
		line(4, 3, 7, 0)
		line(4, 3, 7, 6)
	case "Step", "From":
		line(3, 2, 9, 6)
		line(9, 6, 3, 10)
		line(3, 10, 3, 2)
		if label == "Step" {
			line(11, 1, 11, 11)
		} else {
			line(0, 1, 0, 11)
		}
	case "Channel":
		line(0, 5, 0, 7)
		line(3, 2, 3, 10)
		line(6, 0, 6, 12)
		line(9, 3, 9, 9)
		line(12, 5, 12, 7)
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

func (theme Theme) DrawHistoryButton(screen *ebiten.Image, face *text.GoTextFaceSource, rect image.Rectangle, format ButtonFormat, label string, redo bool, state ButtonState) {
	theme.DrawToolbarButton(screen, face, rect, format, label, state, func(x, y float32, tint color.Color) { drawHistoryArrow(screen, x, y, redo, tint) })
}

// A hooked return arrow keeps history distinct from the rotation controls.
func drawHistoryArrow(screen *ebiten.Image, x, y float32, redo bool, tint color.Color) {
	dx := float32(ButtonIconSize / 18.0)
	if redo {
		dx = -dx
	}
	var path vector.Path
	path.MoveTo(x-3*dx, y-8)
	path.LineTo(x-8*dx, y-3)
	path.LineTo(x-3*dx, y+2)
	path.MoveTo(x-8*dx, y-3)
	path.LineTo(x+3*dx, y-3)
	path.CubicTo(x+10*dx, y-3, x+10*dx, y+7, x+3*dx, y+7)
	path.LineTo(x-3*dx, y+7)
	var opts vector.DrawPathOptions
	opts.ColorScale.ScaleWithColor(tint)
	opts.AntiAlias = true
	vector.StrokePath(screen, &path, &vector.StrokeOptions{Width: ButtonIconStroke}, &opts)
}

// DrawSelectionIcon shares the dashed selection tools between Tiles and Sprites.
func DrawSelectionIcon(s *ebiten.Image, icon string, cx, cy float32, tint color.Color) {
	x, y := cx-ButtonIconSize/2, cy-ButtonIconSize/2
	stroke := func(a, b, c, d float32) { vector.StrokeLine(s, x+a, y+b, x+c, y+d, 2, tint, true) }
	if icon == "PixelSelection" {
		vector.FillRect(s, x+6, y+6, 6, 6, tint, false)
	}
	if icon == "TileSelection" {
		stroke(9, 2, 9, 16)
		stroke(2, 9, 16, 9)
	}
	for i := float32(0); i < 18; i += 7 {
		stroke(i, 0, i+4, 0)
		stroke(i, 18, i+4, 18)
		stroke(0, i, 0, i+4)
		stroke(18, i, 18, i+4)
	}
}
