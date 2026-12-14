package ui

import (
	"runtime"
	"testing"

	"github.com/hajimehoshi/ebiten/v2"
)

func TestShortcutAlternatives(t *testing.T) {
	const test Shortcut = "test.action"
	shortcuts[test] = []chord{
		{key: ebiten.KeyZ, ctrl: true, shift: true, label: "Ctrl+Shift+Z"},
		{key: ebiten.KeyY, ctrl: true, label: "Ctrl+Y"},
	}
	defer delete(shortcuts, test)
	z, y := shortcuts[test][0], shortcuts[test][1]
	if z.matches(true, false) || z.matches(false, true) || !z.matches(true, true) || !y.matches(true, false) || y.matches(true, true) {
		t.Fatal("shortcut modifiers were not matched exactly")
	}
	want := "Redo  [Ctrl+Shift+Z or Ctrl+Y]"
	if runtime.GOOS == "darwin" {
		want = "Redo  [Cmd+Shift+Z or Cmd+Y]"
	}
	if got := test.Hint("Redo"); got != want {
		t.Fatalf("hint %q, want %q", got, want)
	}
	if got := Shortcut("unbound").Hint("Action"); got != "Action" {
		t.Fatalf("unbound hint %q", got)
	}
}
