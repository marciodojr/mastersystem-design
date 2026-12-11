package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Dropdown lays out a trigger and a vertical list of options below it.
type Dropdown struct {
	Trigger   image.Rectangle
	RowHeight int
}

// Row returns the bounds of an option.
func (menu Dropdown) Row(index int) image.Rectangle {
	y := menu.Trigger.Max.Y + menu.RowHeight*index
	return image.Rect(menu.Trigger.Min.X, y, menu.Trigger.Max.X, y+menu.RowHeight)
}

// RowAt returns the option at the pointer, or -1 outside the list.
func (menu Dropdown) RowAt(cursor image.Point, count int) int {
	for index := range count {
		if cursor.In(menu.Row(index)) {
			return index
		}
	}
	return -1
}

// DrawDropdown draws the trigger for a dropdown. The caller draws its options.
func (theme Theme) DrawDropdown(screen *ebiten.Image, source *text.GoTextFaceSource, menu Dropdown, label string, open bool) {
	box := menu.Trigger
	FillRect(screen, box, theme.Background)
	vector.StrokeRect(screen, float32(box.Min.X)+.5, float32(box.Min.Y)+.5, float32(box.Dx()-1), float32(box.Dy()-1), 1, theme.SecondaryText, false)
	arrow := image.Rect(box.Max.X-29, box.Min.Y+1, box.Max.X-1, box.Max.Y-1)
	fill := theme.Panel
	if open {
		fill = theme.Accent
	}
	FillRect(screen, arrow, fill)
	DrawButtonLabel(screen, source, label, box.Min.Add(image.Pt(ButtonPadding, (box.Dy()-buttonLineHeight)/2)), theme.Text)
	x, y := float32(arrow.Min.X+arrow.Dx()/2), float32(box.Min.Y+box.Dy()/2)
	vector.StrokeLine(screen, x-ButtonIconSize/4, y-ButtonIconSize/8, x, y+ButtonIconSize/8, ButtonIconStroke, theme.Text, true)
	vector.StrokeLine(screen, x, y+ButtonIconSize/8, x+ButtonIconSize/4, y-ButtonIconSize/8, ButtonIconStroke, theme.Text, true)
}
