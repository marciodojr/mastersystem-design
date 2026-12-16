package ui

import (
	"image"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

// inputPositions shares the horizontal scroll offset between drawing and hit testing.
func inputPositions(face *text.GoTextFace, bounds image.Rectangle, field interaction.TextInput, value string) func(int) int {
	chars := []rune(value)
	width := func(i int) int {
		w, _ := text.Measure(string(chars[:min(i, len(chars))]), face, 0)
		return int(math.Round(w))
	}
	x := bounds.Min.X
	if field.Focused() {
		x -= max(0, width(field.Caret())+3-bounds.Dx())
	}
	return func(i int) int { return x + width(i) }
}

// TextInputPointer maps a mouse position to the nearest character boundary.
func TextInputPointer(source *text.GoTextFaceSource, field *interaction.TextInput, in interaction.Input, bounds image.Rectangle, value string) {
	field.Pointer(in, bounds, value, func(x int) int {
		pos := inputPositions(&text.GoTextFace{Source: source, Size: ButtonFontSize}, bounds.Inset(6), *field, value)
		return sort.Search(len([]rune(value)), func(i int) bool { return 2*x < pos(i)+pos(i+1) })
	})
}

// DrawTextInput draws a shared text field and a blinking caret.
func (theme Theme) DrawTextInput(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, field interaction.TextInput, value, placeholder string, enabled bool) {
	if bounds.Empty() || !bounds.Overlaps(screen.Bounds()) {
		return
	}
	FillRect(screen, bounds, theme.Control)
	if enabled {
		CursorTarget(screen, bounds, ebiten.CursorShapeText)
	} else {
		CursorTarget(screen, bounds, ebiten.CursorShapeDefault)
		if Hovered(screen, bounds) {
			cursor.disabled = true
		}
	}
	Hint(screen, bounds, "Edit text")
	if placeholder != "" {
		Hint(screen, bounds, "Edit field · "+placeholder)
	}
	textBounds := bounds.Inset(6)
	if textBounds.Empty() {
		return
	}
	clipped := screen.SubImage(textBounds).(*ebiten.Image)
	face := &text.GoTextFace{Source: source, Size: ButtonFontSize}
	foreground := theme.Text
	caption := value
	if !enabled || value == "" && !field.Focused() {
		foreground = theme.SecondaryText
	}
	if value == "" && !field.Focused() {
		caption = placeholder
	}
	x := textBounds.Min.X
	y := bounds.Min.Y + (bounds.Dy()-buttonLineHeight)/2
	caretX := x
	if field.Focused() && enabled {
		FillRect(screen, image.Rect(bounds.Min.X, bounds.Max.Y-2, bounds.Max.X, bounds.Max.Y), theme.Accent)
		pos := inputPositions(face, textBounds, field, value)
		x, caretX = pos(0), pos(field.Caret())
		if first, last := field.Selection(); first != last {
			FillRect(clipped, image.Rect(pos(first), y, pos(last), y+buttonLineHeight), theme.Accent)
		}
	}
	DrawLabel(clipped, face, caption, image.Pt(x, y), foreground)
	if enabled && field.CaretVisible() {
		FillRect(clipped, image.Rect(caretX, y, caretX+2, y+buttonLineHeight), theme.Text)
	}
}

// EditTextInput uses the same glyph positions for clicks, drags and rendering.
// The caller supplies the panel-local cursor and the click after input routing.
func EditTextInput(source *text.GoTextFaceSource, field *interaction.TextInput, in interaction.Input, bounds image.Rectangle, cursor image.Point, clicked bool, value string, limit int, accept func(rune) bool) (string, bool) {
	in.Cursor = cursor
	in.Left.Clicked = clicked
	TextInputPointer(source, field, in, bounds, value)
	return field.Edit(in, value, limit, accept)
}
