package interaction

import (
	"image"
	"time"
	"unicode"
)

// TextInput holds interaction state for a single-line field. The caller owns its value.
type TextInput struct {
	focused        bool
	shortcutLetter rune
	caret, anchor  int
	dragging       bool
	lastClick      time.Time
	clickPoint     image.Point
	activity       time.Time
}

// Focus places the caret at the end when opening an inline editor.
func (field *TextInput) Focus(value string) {
	field.shortcutLetter = 0
	field.focused = true
	field.caret = len([]rune(value))
	field.anchor = field.caret
	field.activity = time.Now()
}

// SelectAll focuses the field with its entire value ready for replacement.
func (field *TextInput) SelectAll(value string) {
	field.Focus(value)
	field.anchor = 0
	field.dragging = false
	field.lastClick = time.Time{}
}

func (field *TextInput) Focused() bool { return field.focused }

func (field *TextInput) Blur() {
	field.focused, field.dragging = false, false
	field.anchor = field.caret
	field.lastClick = time.Time{}
}

// Selection returns the half-open range of selected rune indices.
func (field TextInput) Selection() (int, int) {
	return min(field.anchor, field.caret), max(field.anchor, field.caret)
}

// Pointer positions the caret using the renderer's hit test. Call Edit afterwards.
func (field *TextInput) Pointer(in Input, bounds image.Rectangle, value string, indexAt func(int) int) {
	if in.Left.Clicked {
		if !in.Cursor.In(bounds) {
			field.Blur()
			return
		}
		now := time.Now()
		delta := in.Cursor.Sub(field.clickPoint)
		if withinDoubleClick(now.Sub(field.lastClick), delta) {
			field.SelectAll(value)
			return
		}
		field.lastClick, field.clickPoint = now, in.Cursor
		field.caret = indexAt(in.Cursor.X)
		if !field.focused || !in.Shift {
			field.anchor = field.caret
		}
		field.focused, field.dragging = true, true
		field.activity = now
	} else if field.dragging && in.Left.Down {
		field.caret = indexAt(in.Cursor.X)
		if field.anchor != field.caret {
			field.lastClick = time.Time{}
		}
	} else {
		field.dragging = false
	}
}

// Update handles keyboard input for a focused field and reports whether it captured input.
// An optional accept function limits input to characters allowed by the caller.
func (field *TextInput) Update(in Input, bounds image.Rectangle, cursor image.Point, clicked bool, value string, maxLength int, accept func(rune) bool) (string, bool) {
	if clicked {
		field.Blur()
		if cursor.In(bounds) {
			field.Focus(value)
		}
	}
	return field.Edit(in, value, maxLength, accept)
}

// Edit handles keyboard input after pointer focus has been resolved.
func (field *TextInput) Edit(in Input, value string, maxLength int, accept func(rune) bool) (string, bool) {
	if !field.focused {
		return value, false
	}
	// A delayed desktop update may batch auto-repeats with modifier release.
	// Only discard the shortcut letter on that update without a new key.
	if !in.Primary || in.Alt {
		if !in.Alt && len(in.Keys) == 0 && field.shortcutLetter != 0 {
			for len(in.Text) > 0 && unicode.ToLower(in.Text[0]) == field.shortcutLetter {
				in.Text = in.Text[1:]
			}
		}
		field.shortcutLetter = 0
	}
	// A platform can report the printable key together with a history chord.
	// Fields without their own history must still consume that key.
	if _, ok := in.HistoryShortcut(); ok {
		return value, true
	}
	if in.Pressed("cancel") || in.Pressed("confirm") {
		field.Blur()
		return value, true
	}
	characters := []rune(value)
	field.caret = min(field.caret, len(characters))
	field.anchor = min(field.anchor, len(characters))
	previous, anchor := field.caret, field.anchor
	start, end := field.Selection()
	remove := func(start, end int) {
		characters = append(characters[:start], characters[end:]...)
		field.anchor, field.caret = start, start
	}
	nav := in
	nav.Shift = false // Shift extends the selection for the configured movement keys.
	move := func(to int) {
		field.caret = to
		if !in.Shift {
			field.anchor = to
		}
	}
	switch {
	case in.Pressed("text.copy"):
		// Desktop input may include the shortcut letter as typed text.
		return value, true
	case in.Pressed("text.select_all"):
		field.SelectAll(value)
		if in.Primary && len(in.Text) > 0 {
			field.shortcutLetter = unicode.ToLower(in.Text[0])
		}
		return value, true
	case nav.Pressed("text.left"):
		if start != end && !in.Shift {
			move(start)
		} else {
			move(max(0, field.caret-1))
		}
	case nav.Pressed("text.right"):
		if start != end && !in.Shift {
			move(end)
		} else {
			move(min(len(characters), field.caret+1))
		}
	case nav.Pressed("text.home"):
		move(0)
	case nav.Pressed("text.end"):
		move(len(characters))
	case in.Pressed("text.backspace"):
		if start == end {
			start = max(0, start-1)
		}
		remove(start, end)
	case in.Pressed("text.delete"):
		if start == end {
			end = min(len(characters), end+1)
		}
		remove(start, end)
	}
	// Held shortcuts can repeat printable text after the initial key event.
	// Keep clipboard input and AltGr (Ctrl+Alt) text available.
	if in.Primary && !in.Alt && !in.Pressed("text.paste") {
		in.Text = nil
	}
	for _, char := range in.Text {
		if unicode.IsControl(char) || accept != nil && !accept(char) {
			continue
		}
		if field.anchor != field.caret {
			remove(field.Selection())
		}
		if len(characters) >= maxLength {
			break
		}
		characters = append(characters, 0)
		copy(characters[field.caret+1:], characters[field.caret:])
		characters[field.caret] = char
		field.caret++
		field.anchor = field.caret
	}
	updated := string(characters)
	if updated != value || field.caret != previous || field.anchor != anchor {
		field.lastClick = time.Time{}
		field.activity = time.Now()
	}
	return updated, true
}

func (field TextInput) Caret() int { return field.caret }
func (field TextInput) CaretVisible() bool {
	return field.focused && time.Since(field.activity)/(500*time.Millisecond)%2 == 0
}
