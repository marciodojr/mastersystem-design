package interaction

import (
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SourceBuffer uses rune offsets throughout, including mouse selection and
// search. Snapshots share immutable strings. History is local to one file.
type SourceBuffer struct {
	SourceState
	undo, redo []SourceState
}

type SourceState struct {
	Text          string
	Caret, Anchor int
}

func (b *SourceBuffer) Selection() (int, int) { return min(b.Caret, b.Anchor), max(b.Caret, b.Anchor) }
func (b *SourceBuffer) Selected() string      { a, z := b.Selection(); return string([]rune(b.Text)[a:z]) }
func (b *SourceBuffer) Move(pos int, extend bool) {
	b.Caret = max(0, min(pos, utf8.RuneCountInString(b.Text)))
	if !extend {
		b.Anchor = b.Caret
	}
}

func (b *SourceBuffer) Find(term string) bool {
	if term == "" {
		return false
	}
	txt := []rune(b.Text)
	start := max(b.Caret, b.Anchor)
	i := strings.Index(string(txt[start:]), term)
	if i < 0 {
		start = 0
		i = strings.Index(b.Text, term)
	}
	if i < 0 {
		return false
	}
	b.Anchor = start + utf8.RuneCountInString(string(txt[start:])[:i])
	b.Caret = b.Anchor + utf8.RuneCountInString(term)
	return true
}

func (b *SourceBuffer) replace(a, z int, s string) {
	txt := []rune(b.Text)
	next := string(txt[:a]) + s + string(txt[z:])
	if next != b.Text {
		b.undo = append(b.undo, b.SourceState)
		if len(b.undo) > 128 {
			b.undo = slices.Delete(b.undo, 0, 1)
		}
		b.redo = nil
		b.Text = next
	}
	b.Move(a+utf8.RuneCountInString(s), false)
}

func (b *SourceBuffer) Undo(redo bool) {
	from, to := &b.undo, &b.redo
	if redo {
		from, to = to, from
	}
	if n := len(*from); n > 0 {
		*to = append(*to, b.SourceState)
		b.SourceState = (*from)[n-1]
		*from = (*from)[:n-1]
	}
}

func lineLimits(txt []rune, i int) (int, int) {
	a, z := i, i
	for a > 0 && txt[a-1] != '\n' {
		a--
	}
	for z < len(txt) && txt[z] != '\n' {
		z++
	}
	return a, z
}

func (b *SourceBuffer) Edit(in Input, readOnly bool, page int) {
	if len(in.Keys) == 0 && len(in.Text) == 0 {
		return
	}
	a, z := b.Selection()
	txt := []rune(b.Text)
	first, last := lineLimits(txt, b.Caret)
	nav := in
	nav.Shift = false
	switch {
	case in.Pressed("text.select_all"):
		b.Anchor = 0
		b.Caret = len(txt)
	case nav.Pressed("text.home"):
		b.Move(first, in.Shift)
	case nav.Pressed("text.end"):
		b.Move(last, in.Shift)
	case nav.Pressed("text.left"):
		if a != z && !in.Shift {
			b.Move(a, false)
		} else {
			b.Move(b.Caret-1, in.Shift)
		}
	case nav.Pressed("text.right"):
		if a != z && !in.Shift {
			b.Move(z, false)
		} else {
			b.Move(b.Caret+1, in.Shift)
		}
	case nav.Pressed("source.up"), nav.Pressed("source.down"), nav.Pressed("source.page_up"), nav.Pressed("source.page_down"):
		steps := 1
		if nav.Pressed("source.page_up") || nav.Pressed("source.page_down") {
			steps = page
		}
		col := b.Caret - first
		for range steps {
			if nav.Pressed("source.up") || nav.Pressed("source.page_up") {
				if first == 0 {
					break
				}
				first, last = lineLimits(txt, first-1)
			} else {
				if last == len(txt) {
					break
				}
				first, last = lineLimits(txt, last+1)
			}
		}
		b.Move(min(first+col, last), in.Shift)
	case readOnly:
		return
	case in.Pressed("undo"), in.Pressed("redo"):
		b.Undo(in.Pressed("redo"))
	case in.Pressed("source.cut"):
		b.replace(a, z, "")
	case in.Pressed("text.backspace"):
		if a == z {
			a = max(0, a-1)
		}
		b.replace(a, z, "")
	case in.Pressed("text.delete"):
		if a == z {
			z = min(len(txt), z+1)
		}
		b.replace(a, z, "")
	case in.Pressed("confirm"):
		n := first
		for n < min(a, last) && (txt[n] == '\t' || txt[n] == ' ') {
			n++
		}
		indent := ""
		if n <= a {
			indent = string(txt[first:n])
		}
		b.replace(a, z, "\n"+indent)
	case in.Pressed("source.indent"):
		b.replace(a, z, "\t")
	case len(in.Text) > 0 && (!in.Primary || in.Pressed("text.paste")):
		cleaned := strings.Map(func(r rune) rune {
			if r != '\n' && r != '\t' && unicode.IsControl(r) {
				return -1
			}
			return r
		}, string(in.Text))
		if cleaned != "" {
			b.replace(a, z, cleaned)
		}
	}
}
