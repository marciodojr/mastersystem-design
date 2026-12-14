package interaction

import (
	"image"
	"time"
	"unicode"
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
func (field *TextInput) Update(in Input, bounds image.Rectangle, cursor image.Point, clicked bool, value string, maxLength int, accept func(rune) bool) (string, bool) {
	if clicked {
		field.Blur()
		if cursor.In(bounds) {
			field.Focus(value)
		}
	}
	if !field.focused {
		return value, false
	}
	if in.Pressed("cancel") || in.Pressed("confirm") {
		field.Blur()
		return value, true
	}
	characters := []rune(value)
	field.caret = min(field.caret, len(characters))
	previous := field.caret
	switch {
	case in.Pressed("text.left"):
		field.caret = max(0, field.caret-1)
	case in.Pressed("text.right"):
		field.caret = min(len(characters), field.caret+1)
	case in.Pressed("text.home"):
		field.caret = 0
	case in.Pressed("text.end"):
		field.caret = len(characters)
	case in.Pressed("text.backspace") && field.caret > 0:
		field.caret--
		characters = append(characters[:field.caret], characters[field.caret+1:]...)
	case in.Pressed("text.delete") && field.caret < len(characters):
		characters = append(characters[:field.caret], characters[field.caret+1:]...)
	}
	for _, char := range in.Text {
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

func (field TextInput) Caret() int { return field.caret }
func (field TextInput) CaretVisible() bool {
	return field.focused && time.Since(field.activity)/(500*time.Millisecond)%2 == 0
}
