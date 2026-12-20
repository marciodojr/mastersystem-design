package interaction

import (
	"image"
	"testing"
)

// Use fixed test bindings so workspace customization cannot change these cases.
func bindTestInput(t *testing.T) {
	oldKeys, oldGestures := shortcuts, gestureKeys
	t.Cleanup(func() { shortcuts, gestureKeys = oldKeys, oldGestures })
	shortcuts = map[Shortcut][]chord{
		"undo":           {{key: "Z", ctrl: true}},
		"redo":           {{key: "Z", ctrl: true, shift: true}, {key: "Y", ctrl: true}},
		"text.left":      {{key: "ArrowLeft"}},
		"text.paste":     {{key: "V", ctrl: true}, {key: "Insert", shift: true}},
		"text.backspace": {{key: "Backspace"}},
		"confirm":        {{key: "Enter"}},
	}
	gestureKeys = map[Gesture]string{"canvas.pan": "Space", "canvas.zoom": "Control", "canvas.horizontal_scroll": "Shift"}
}

func TestHistoryKeys(t *testing.T) {
	bindTestInput(t)
	for _, tc := range []struct {
		key                      string
		primary, shift, redo, ok bool
	}{
		{"Z", true, false, false, true}, {"Z", true, true, true, true}, {"Y", true, false, true, true},
		{"Z", false, true, false, false}, {"Y", true, true, false, false}, {"", true, false, false, false},
	} {
		in := Input{Keys: []string{tc.key}, Primary: tc.primary, Shift: tc.shift}
		if redo, ok := in.HistoryShortcut(); ok != tc.ok || ok && redo != tc.redo {
			t.Errorf("%+v: redo=%v pressed=%v", tc, redo, ok)
		}
	}
}

func TestTextFocusAndEditing(t *testing.T) {
	bindTestInput(t)
	var f TextInput
	box := image.Rect(0, 0, 40, 20)
	input := func(in Input, value string) (string, bool) {
		return f.Update(in, box, in.Cursor, in.Left.Clicked, value, 3, func(r rune) bool { return r != '!' })
	}
	if v, used := input(Input{Text: []rune("x")}, ""); used || v != "" {
		t.Fatal("unfocused field consumed typing")
	}
	v, used := input(Input{Left: Button{Clicked: true}, Text: []rune("é!\nABC")}, "")
	if !used || v != "éAB" || f.Caret() != 3 {
		t.Fatalf("typed %q at %d", v, f.Caret())
	}
	v, _ = input(Input{Keys: []string{"ArrowLeft"}}, v)
	v, _ = input(Input{Keys: []string{"Backspace"}}, v)
	if v != "éB" || f.Caret() != 1 {
		t.Fatalf("deleted %q at %d", v, f.Caret())
	}
	v, used = input(Input{Keys: []string{"Enter"}, Text: []rune("x")}, v)
	if !used || v != "éB" || f.Focused() {
		t.Fatal("confirmation must capture input and blur")
	}
}

func TestPanCapture(t *testing.T) {
	bindTestInput(t)
	var p CanvasPan
	box := image.Rect(0, 0, 20, 20)
	start := image.Pt(5, 5)
	down := Button{Clicked: true, Down: true}
	if _, ok := p.Update(Input{Left: down}, box, start); ok {
		t.Fatal("plain click began pan")
	}
	for _, middle := range []bool{false, true} {
		in := Input{Left: down, Space: true}
		if middle {
			in = Input{Middle: down}
		}
		if _, ok := p.Update(in, box, start); !ok || !p.Active() {
			t.Fatal("pan did not capture")
		}
		in.Space = false
		in.Middle.Clicked = false
		in.Left.Clicked = false
		if d, ok := p.Update(in, box, image.Pt(25, 2)); !ok || d != image.Pt(20, -3) {
			t.Fatalf("drag outside viewport: %v, %v", d, ok)
		}
		if _, ok := p.Update(Input{Left: Button{Down: middle}, Middle: Button{Down: !middle}}, box, start); !ok || p.Active() {
			t.Fatal("pan did not consume release of initiating button")
		}
	}
}

func TestWheelGestures(t *testing.T) {
	bindTestInput(t)
	in := Input{WheelX: 1, WheelY: -3}
	if x, y, z := in.CanvasWheel(); x != 1 || y != -3 || z != 0 {
		t.Fatal("ordinary scroll")
	}
	in.Shift = true
	if x, y, z := in.CanvasWheel(); x != -2 || y != 0 || z != 0 {
		t.Fatal("horizontal scroll")
	}
	in.Primary = true
	if x, y, z := in.CanvasWheel(); x != 0 || y != 0 || z != -3 {
		t.Fatal("zoom precedence")
	}
}

func TestCopyShortcutKeepsTextSelection(t *testing.T) {
	bindTestInput(t)
	shortcuts["text.copy"] = []chord{{key: "C", ctrl: true}}
	var field TextInput
	field.SelectAll("def")
	value, captured := field.Edit(Input{Primary: true, Keys: []string{"C"}, Text: []rune("c")}, "def", 96, nil)
	if a, b := field.Selection(); !captured || value != "def" || a != 0 || b != 3 {
		t.Fatal("Copy changed the selected query", value, a, b)
	}
	if next, _ := field.Edit(Input{Text: []rune("c")}, value, 96, nil); next != "c" {
		t.Fatal("ordinary typing should replace the selection")
	}
}

func TestTextSelection(t *testing.T) {
	bindTestInput(t)
	shortcuts["text.select_all"] = []chord{{key: "A", ctrl: true}}
	shortcuts["text.delete"] = []chord{{key: "Delete"}}
	var field TextInput
	value := "1é3"
	field.Focus(value)
	edit := func(in Input) {
		value, _ = field.Update(in, image.Rectangle{}, image.Point{}, false, value, 3, func(r rune) bool { return r >= '0' && r <= '9' })
	}
	edit(Input{Keys: []string{"A"}, Primary: true})
	edit(Input{Text: []rune("x")})
	if a, b := field.Selection(); a != 0 || b != 3 || value != "1é3" {
		t.Fatal("invalid input disturbed selection", a, b, value)
	}
	edit(Input{Text: []rune("123")})
	if value != "123" {
		t.Fatal("replacement at length limit", value)
	}
	edit(Input{Keys: []string{"ArrowLeft"}, Shift: true})
	edit(Input{Keys: []string{"ArrowLeft"}, Shift: true})
	edit(Input{Keys: []string{"Delete"}})
	if value != "1" || field.Caret() != 1 {
		t.Fatal("delete range", value)
	}
	edit(Input{Keys: []string{"A"}, Primary: true})
	edit(Input{Keys: []string{"Backspace"}})
	if value != "" || field.Caret() != 0 {
		t.Fatal("backspace range", value)
	}
}

func TestCanvasWheelOwnership(t *testing.T) {
	bindTestInput(t)
	viewport := image.Rect(100, 80, 300, 200)
	in := Input{WheelY: 1, Primary: true}
	for _, p := range []image.Point{viewport.Max, viewport.Min.Sub(image.Pt(1, 0))} {
		if x, y, z := in.CanvasWheelAt(p, viewport); x != 0 || y != 0 || z != 0 {
			t.Fatal("wheel outside viewport")
		}
	}
	for _, b := range []*Button{&in.Left, &in.Right, &in.Middle} {
		b.Down = true
		if x, y, z := in.CanvasWheelAt(viewport.Min, viewport); x != 0 || y != 0 || z != 0 {
			t.Fatal("wheel during drag")
		}
		b.Down = false
	}
	if _, _, z := in.CanvasWheelAt(viewport.Min, viewport); z != 1 {
		t.Fatal("zoom lost after release")
	}
}

func TestCancelGestureIgnoresOnlyItsModifier(t *testing.T) {
	bindTestInput(t)
	shortcuts["cancel"] = []chord{{key: "Escape"}}
	for _, key := range []string{"Control", "Shift"} {
		gestureKeys["toggle"] = key
		in := Input{Keys: []string{"Escape"}, Primary: key == "Control", Shift: key == "Shift"}
		if !in.CancelGesture("toggle") || in.Pressed("cancel") || !in.Held("toggle") {
			t.Fatal("gesture must leave ordinary shortcuts exact", key)
		}
		in.Primary, in.Shift = true, true
		if in.CancelGesture("toggle") {
			t.Fatal("ignored an unrelated modifier", key)
		}
	}
}

func TestTextInputHeldShortcut(t *testing.T) {
	bindTestInput(t)
	shortcuts["text.select_all"] = []chord{{key: "A", ctrl: true}}
	var field TextInput
	value := "gem"
	field.Focus(value)
	edit := func(in Input) {
		t.Helper()
		var captured bool
		value, captured = field.Edit(in, value, 96, nil)
		if !captured {
			t.Fatal("lost focus")
		}
	}
	edit(Input{Primary: true, Keys: []string{"A"}, Text: []rune("a")})
	for _, repeat := range []string{"a", "aaa", "A"} {
		edit(Input{Primary: true, Text: []rune(repeat)})
		if start, end := field.Selection(); value != "gem" || start != 0 || end != 3 {
			t.Fatal(value, start, end)
		}
	}
	// The final repeat batch can arrive in the first update after release.
	edit(Input{Text: []rune("aaa")})
	if start, end := field.Selection(); value != "gem" || start != 0 || end != 3 {
		t.Fatal("release changed selection", value, start, end)
	}
	edit(Input{Primary: true, Keys: []string{"A"}, Text: []rune("a")})
	edit(Input{Keys: []string{"A"}, Text: []rune("a")})
	if value != "a" {
		t.Fatal("new key press was swallowed", value)
	}
	edit(Input{Primary: true, Keys: []string{"A"}, Text: []rune("a")})
	edit(Input{Text: []rune("Café")})
	edit(Input{Primary: true, Alt: true, Text: []rune("@")})
	edit(Input{Primary: true, Keys: []string{"V"}, Text: []rune("home")})
	if value != "Café@home" {
		t.Fatal(value)
	}
}
