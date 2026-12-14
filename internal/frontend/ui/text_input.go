package ui

import (
	"image"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

// DrawTextInput draws a shared text field and a blinking caret.
func (theme Theme) DrawTextInput(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, field interaction.TextInput, value, placeholder string, enabled bool) {
	if bounds.Empty() || !bounds.Overlaps(screen.Bounds()) {
		return
	}
	FillRect(screen, bounds, theme.Control)
	if enabled {
		CursorTarget(screen, bounds, ebiten.CursorShapeText)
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
		characters := []rune(value)
		width, _ := text.Measure(string(characters[:min(field.Caret(), len(characters))]), face, 0)
		advance := int(math.Round(width))
		x -= max(0, advance+3-textBounds.Dx())
		caretX = x + advance
	}
	DrawLabel(clipped, face, caption, image.Pt(x, y), foreground)
	if enabled && field.CaretVisible() {
		FillRect(clipped, image.Rect(caretX, y, caretX+2, y+buttonLineHeight), theme.Text)
	}
}
