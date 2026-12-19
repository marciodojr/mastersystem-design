package interaction

import "time"

// TextRun groups adjacent insertions. The caller owns the history stack.
type TextRun struct {
	typing *TextEdit
	last   time.Time
}

type textPosition struct {
	value         string
	caret, anchor int
}

// TextEdit retains both selections even after the user moves the caret.
type TextEdit struct{ before, after textPosition }

func (f *TextInput) position(value string) textPosition {
	return textPosition{value, f.caret, f.anchor}
}

func (r *TextRun) End() { r.typing = nil }

// Restore leaves focus where it is, including when another control owns it.
func (change *TextEdit) Restore(f *TextInput, redo bool) string {
	pos := change.before
	if redo {
		pos = change.after
	}
	f.caret, f.anchor = pos.caret, pos.anchor
	f.dragging = false
	f.lastClick = time.Time{}
	f.activity = time.Now()
	return pos.value
}

// Edit returns a new history entry only at the start of a run. Subsequent
// insertions extend that entry until navigation, a pause or another edit.
func (r *TextRun) Edit(f *TextInput, in Input, value string, limit int, clearOnCancel bool) (string, bool, *TextEdit) {
	if !f.Focused() {
		return value, false, nil
	}
	// Desktop updates can contain several typed characters. Only a paste
	// chord identifies pasted text in the input snapshot.
	paste := in.Pressed("text.paste")
	if paste || in.Left.Clicked || f.activity != r.last {
		r.End()
	}
	before := f.position(value)
	next, captured := f.Edit(in, value, limit, nil)
	if clearOnCancel && in.Pressed("cancel") {
		next = ""
		f.caret, f.anchor = 0, 0
	}
	if next == value {
		return next, captured, nil
	}
	after := f.position(next)
	typing := len(in.Text) > 0 && !in.Primary && !paste && before.anchor == before.caret &&
		after.caret == before.caret+len(in.Text) && len(next) == len(value)+len(string(in.Text))
	return next, captured, r.record(before, after, typing, f.activity)
}

func (r *TextRun) record(before, after textPosition, typing bool, now time.Time) *TextEdit {
	extend := typing && r.typing != nil && r.typing.after == before && now.Sub(r.last) < 500*time.Millisecond
	r.last = now
	if extend {
		r.typing.after = after
		return nil
	}
	change := &TextEdit{before, after}
	r.End()
	if typing {
		r.typing = change
	}
	return change
}
