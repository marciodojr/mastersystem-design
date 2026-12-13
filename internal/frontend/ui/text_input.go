package ui

import (
	"image"
	"math"
	"time"
	"unicode"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
)

// TextInput holds interaction state for a single-line field. The caller owns its value.
type TextInput struct {
	focused  bool
	caret    int
	activity time.Time
}

// Focus places the caret at the end when opening an inline editor.
func (field *TextInput) Focus(value string) {
	field.focused = true
	field.caret = len([]rune(value))
	field.activity = time.Now()
}

func (field *TextInput) Focused() bool { return field.focused }

func (field *TextInput) Blur() { field.focused = false }

// Update handles keyboard input for a focused field and reports whether it captured input.
// An optional accept function limits input to characters allowed by the caller.
func (field *TextInput) Update(bounds image.Rectangle, cursor image.Point, clicked bool, value string, maxLength int, accept func(rune) bool) (string, bool) {
	if clicked {
		field.Blur()
		if cursor.In(bounds) {
			field.Focus(value)
		}
	}
	if !field.focused {
		return value, false
	}
	if inpututil.IsKeyJustPressed(ebiten.KeyEscape) || inpututil.IsKeyJustPressed(ebiten.KeyEnter) {
		field.Blur()
		return value, true
	}
	characters := []rune(value)
	field.caret = min(field.caret, len(characters))
	previous := field.caret
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyLeft):
		field.caret = max(0, field.caret-1)
	case inpututil.IsKeyJustPressed(ebiten.KeyRight):
		field.caret = min(len(characters), field.caret+1)
	case inpututil.IsKeyJustPressed(ebiten.KeyHome):
		field.caret = 0
	case inpututil.IsKeyJustPressed(ebiten.KeyEnd):
		field.caret = len(characters)
	case inpututil.IsKeyJustPressed(ebiten.KeyBackspace) && field.caret > 0:
		field.caret--
		characters = append(characters[:field.caret], characters[field.caret+1:]...)
	case inpututil.IsKeyJustPressed(ebiten.KeyDelete) && field.caret < len(characters):
		characters = append(characters[:field.caret], characters[field.caret+1:]...)
	}
	for _, char := range ebiten.AppendInputChars(nil) {
		if len(characters) < maxLength && !unicode.IsControl(char) && (accept == nil || accept(char)) {
			characters = append(characters, 0)
			copy(characters[field.caret+1:], characters[field.caret:])
			characters[field.caret] = char
			field.caret++
		}
	}
	updated := string(characters)
	if updated != value || field.caret != previous {
		field.activity = time.Now()
	}
	return updated, true
}

// DrawTextInput draws a shared text field and a solid blinking caret.
func (theme Theme) DrawTextInput(screen *ebiten.Image, source *text.GoTextFaceSource, bounds image.Rectangle, field TextInput, value, placeholder string, enabled bool) {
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
	if !enabled || value == "" && !field.focused {
		foreground = theme.SecondaryText
	}
	if value == "" && !field.focused {
		caption = placeholder
	}
	x := textBounds.Min.X
	y := bounds.Min.Y + (bounds.Dy()-buttonLineHeight)/2
	caretX := x
	if field.focused && enabled {
		FillRect(screen, image.Rect(bounds.Min.X, bounds.Max.Y-2, bounds.Max.X, bounds.Max.Y), theme.Accent)
		characters := []rune(value)
		width, _ := text.Measure(string(characters[:min(field.caret, len(characters))]), face, 0)
		advance := int(math.Round(width))
		x -= max(0, advance+3-textBounds.Dx())
		caretX = x + advance
	}
	DrawLabel(clipped, face, caption, image.Pt(x, y), foreground)
	if field.focused && enabled && time.Since(field.activity)/(500*time.Millisecond)%2 == 0 {
		FillRect(clipped, image.Rect(caretX, y, caretX+2, y+buttonLineHeight), theme.Text)
	}
}
