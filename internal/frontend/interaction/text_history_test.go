package interaction

import (
	"strings"
	"testing"
	"time"
)

func TestTextEditSelection(t *testing.T) {
	bindTestInput(t)
	var f TextInput
	var r TextRun
	f.Focus("Déf")
	f.Edit(Input{Keys: []string{"ArrowLeft"}, Shift: true}, "Déf", 96, nil)
	value, captured, change := r.Edit(&f, Input{Text: []rune("mo")}, "Déf", 96, false)
	if !captured || value != "Démo" || change == nil {
		t.Fatal("replacement", value)
	}
	f.Blur()
	value = change.Restore(&f, false)
	lo, hi := f.Selection()
	if value != "Déf" || f.Caret() != 2 || lo != 2 || hi != 3 || f.Focused() {
		t.Fatal("undo lost selection or stole focus")
	}
	if change.Restore(&f, true) != "Démo" || f.Caret() != 4 {
		t.Fatal("redo")
	}
}

func TestPlainFieldConsumesHistoryChords(t *testing.T) {
	bindTestInput(t)
	var f TextInput
	f.SelectAll("Def")
	for _, input := range []Input{
		{Primary: true, Keys: []string{"Z"}, Text: []rune("z")},
		{Primary: true, Keys: []string{"Y"}, Text: []rune("y")},
		{Primary: true, Shift: true, Keys: []string{"Z"}, Text: []rune("Z")},
	} {
		value, captured := f.Edit(input, "Def", 96, nil)
		lo, hi := f.Selection()
		if !captured || value != "Def" || lo != 0 || hi != 3 {
			t.Fatalf("history chord changed selection %q %d:%d", value, lo, hi)
		}
	}
}

func TestTypingWindow(t *testing.T) {
	var h TextRun
	at := time.Unix(1, 0)
	p := func(n int) textPosition { return textPosition{string([]rune("DéfX")[:n]), n, n} }
	var steps []*TextEdit
	for i, ms := range []int{0, 499, 998, 1498} {
		if ch := h.record(p(i), p(i+1), true, at.Add(time.Duration(ms)*time.Millisecond)); ch != nil {
			steps = append(steps, ch)
		}
	}
	if len(steps) != 2 || steps[0].before != p(0) || steps[0].after != p(3) || steps[1].before != p(3) || steps[1].after != p(4) {
		t.Fatal("expected two runs split at 500ms")
	}
}

func TestTypingBoundaries(t *testing.T) {
	bindTestInput(t)
	for _, boundary := range []string{"idle", "focus", "move", "multi", "selection", "delete", "other edit"} {
		t.Run(boundary, func(t *testing.T) {
			var h TextRun
			var f TextInput
			f.Focus("")
			value := ""
			var last *TextEdit
			typeIn := func(in Input) {
				var ch *TextEdit
				value, _, ch = h.Edit(&f, in, value, 96, false)
				if ch != nil {
					last = ch
				}
			}
			write := func(s string) { typeIn(Input{Text: []rune(s)}) }
			write("a")
			write("é")
			want := "aé"
			switch boundary {
			case "idle":
				typeIn(Input{})
				want = ""
			case "focus":
				f.Blur()
				f.Focus(value)
			case "move":
				typeIn(Input{Keys: []string{"ArrowLeft"}})
				typeIn(Input{Keys: []string{"ArrowRight"}})
			case "multi":
				write("bc")
				want = ""
			case "selection":
				f.SelectAll(value)
				write("c")
				want = "c"
			case "delete":
				typeIn(Input{Keys: []string{"Backspace"}})
				want = "a"
			case "other edit":
				h.End()
			}
			write("x")
			if got := last.Restore(&f, false); got != want {
				t.Fatalf("undo got %q want %q", got, want)
			}
		})
	}
}

func TestTypingAcrossFrames(t *testing.T) {
	bindTestInput(t)
	for _, frames := range [][]string{{"D", "é", "f"}, {"D", "éf"}, {"Dé", "f"}, {"Déf"}} {
		t.Run(strings.Join(frames, "+"), func(t *testing.T) {
			var f TextInput
			var h TextRun
			f.Focus("")
			var step *TextEdit
			value := ""
			for _, frame := range frames {
				next, _, change := h.Edit(&f, Input{Text: []rune(frame)}, value, 96, false)
				if change != nil {
					if step != nil {
						t.Fatal("extra undo step at", frame)
					}
					step = change
				}
				value = next
			}
			if value != "Déf" || step == nil || step.Restore(&f, false) != "" || f.Caret() != 0 {
				t.Fatal("undo", value, f.Caret())
			}
			if step.Restore(&f, true) != "Déf" || f.Caret() != 3 {
				t.Fatal("redo lost final caret")
			}
		})
	}
}

func TestPasteSeparatesTyping(t *testing.T) {
	bindTestInput(t)
	for _, in := range []Input{{Primary: true, Keys: []string{"V"}}, {Shift: true, Keys: []string{"Insert"}}} {
		var f TextInput
		var h TextRun
		f.Focus("")
		value, _, first := h.Edit(&f, Input{Text: []rune("D")}, "", 96, false)
		in.Text = []rune("ef")
		value, _, paste := h.Edit(&f, in, value, 96, false)
		value, _, last := h.Edit(&f, Input{Text: []rune("x")}, value, 96, false)
		if value != "Defx" || first == nil || paste == nil || last == nil {
			t.Fatal("paste merged with adjacent typing", in.Keys)
		}
		if last.Restore(&f, false) != "Def" || paste.Restore(&f, false) != "D" || f.Caret() != 1 || first.Restore(&f, false) != "" {
			t.Fatal("undo paste", in.Keys)
		}
	}
}
