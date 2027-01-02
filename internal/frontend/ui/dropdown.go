package ui

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// Dropdown lays out a trigger and a vertical list of options below it.
type Dropdown struct {
	// MultiSelect displays independent checkboxes instead of a single highlighted row.
	MultiSelect bool
	trigger     image.Rectangle
	rowLimit    int
	above       bool
}

const (
	// DropdownTriggerHeight is the shared height of dropdown triggers and square toolbar buttons.
	DropdownTriggerHeight = IconOnlyButtonSize
	// DropdownRowHeight is the shared height of a menu option.
	DropdownRowHeight = PanelButtonHeight
	// ToolbarDropdownWidth is the standard width for a toolbar dropdown.
	ToolbarDropdownWidth = 180
)

const dropdownArrowWidth = ButtonIconSize + ButtonPadding

// NewDropdown centers a standard-height trigger vertically within its layout slot.
func NewDropdown(slot image.Rectangle) Dropdown {
	y := slot.Min.Y + (slot.Dy()-DropdownTriggerHeight)/2
	return Dropdown{trigger: image.Rect(slot.Min.X, y, slot.Max.X, y+DropdownTriggerHeight)}
}

// WithRowLimit caps the number of visible options in a scrolling menu.
func (menu Dropdown) WithRowLimit(limit int) Dropdown {
	menu.rowLimit = limit
	return menu
}

// VisibleRows caps a caller's row count to the available menu space.
func (menu Dropdown) VisibleRows(count int) int {
	if menu.rowLimit > 0 {
		return min(count, menu.rowLimit)
	}
	return count
}

// ScrollIndicator places the position cue along the option list. Above a
// trigger, later rows are higher on screen.
func (menu Dropdown) ScrollIndicator(count, first int) Scrollbar {
	rows := menu.VisibleRows(count)
	if rows == count {
		return Scrollbar{}
	}
	track := menu.Row(0).Union(menu.Row(rows - 1)).Inset(2)
	track.Min.X = track.Max.X - 4
	limit := count - rows
	if menu.above {
		first = limit - first
	}
	return LayoutScrollbar(track, true, rows, limit, first)
}

// Trigger returns the bounds used for drawing and pointer input.
func (menu Dropdown) Trigger() image.Rectangle {
	return menu.trigger
}

// Above opens the menu toward the top of a bottom dock.
func (menu Dropdown) Above() Dropdown { menu.above = true; return menu }

// Row returns the bounds of an option.
func (menu Dropdown) Row(index int) image.Rectangle {
	y := menu.trigger.Max.Y + DropdownRowHeight*index
	if menu.above {
		y = menu.trigger.Min.Y - DropdownRowHeight*(index+1)
	}
	return image.Rect(menu.trigger.Min.X, y, menu.trigger.Max.X, y+DropdownRowHeight)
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
	box := menu.trigger
	Pointer(screen, box)
	if open {
		Hint(screen, box, "Close the list")
	} else {
		Hint(screen, box, "Show options for "+label)
	}
	FillRect(screen, box, theme.Background)
	vector.StrokeRect(screen, float32(box.Min.X)+.5, float32(box.Min.Y)+.5, float32(box.Dx()-1), float32(box.Dy()-1), 1, theme.SecondaryText, false)
	arrow := image.Rect(box.Max.X-dropdownArrowWidth-1, box.Min.Y+1, box.Max.X-1, box.Max.Y-1)
	fill := theme.Panel
	if open {
		fill = theme.Accent
	}
	FillRect(screen, arrow, fill)
	labelBounds := image.Rect(box.Min.X+1, box.Min.Y+1, arrow.Min.X, box.Max.Y-1)
	theme.drawDropdownLabel(screen.SubImage(labelBounds).(*ebiten.Image), source, box, label)
	x, y := float32(arrow.Min.X+arrow.Dx()/2), float32(box.Min.Y+box.Dy()/2)
	drawDropdownArrow(screen, x, y, theme.Text)
}

func drawDropdownArrow(screen *ebiten.Image, x, y float32, tint color.Color) {
	vector.StrokeLine(screen, x-ButtonIconSize/4, y-ButtonIconSize/8, x, y+ButtonIconSize/8, ButtonIconStroke, tint, true)
	vector.StrokeLine(screen, x, y+ButtonIconSize/8, x+ButtonIconSize/4, y-ButtonIconSize/8, ButtonIconStroke, tint, true)
}

// DrawDropdownOption draws an option using the configured selection mode.
func (theme Theme) DrawDropdownOption(screen *ebiten.Image, source *text.GoTextFaceSource, menu Dropdown, index int, label string, selected bool) {
	if menu.MultiSelect {
		theme.DrawDropdownCheckbox(screen, source, menu, index, label, selected)
		return
	}
	bounds := menu.Row(index)
	Pointer(screen, bounds)
	Hint(screen, bounds, "Choose "+label)
	clipped := screen.SubImage(bounds).(*ebiten.Image)
	fill := theme.Control
	if selected {
		fill = theme.Accent
	}
	FillRect(clipped, bounds, fill)
	theme.drawDropdownLabel(clipped, source, bounds, label)
}

// DrawDropdownCheckbox draws an independent toggle in a dropdown.
func (theme Theme) DrawDropdownCheckbox(screen *ebiten.Image, source *text.GoTextFaceSource, menu Dropdown, index int, label string, checked bool) {
	bounds := menu.Row(index)
	clipped := screen.SubImage(bounds).(*ebiten.Image)
	FillRect(clipped, bounds, theme.Control)
	Pointer(clipped, bounds)
	Hint(clipped, bounds, "Toggle "+label)
	bounds.Min.X += ButtonPadding
	theme.DrawCheckbox(clipped, source, bounds, label, checked)
}

// drawDropdownLabel places trigger and option text at the shared dropdown size.
func (theme Theme) drawDropdownLabel(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, label string) {
	face := &text.GoTextFace{Source: source, Size: DropdownFontSize}
	position := bounds.Min.Add(image.Pt(ButtonPadding, (bounds.Dy()-DropdownFontSize-4)/2))
	DrawLabel(screen, face, label, position, theme.Text)
}
