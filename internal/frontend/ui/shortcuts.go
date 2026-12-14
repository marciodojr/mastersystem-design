package ui

import (
	"runtime"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

// Shortcut identifies an action in the combined workspace bindings.
type Shortcut string

type chord struct {
	key         ebiten.Key
	ctrl, shift bool
	label       string
}

// Exact matching keeps undo and redo distinct when they share a key.
func (c chord) matches(ctrl, shift bool) bool { return c.ctrl == ctrl && c.shift == shift }

func primaryModifier() bool {
	return ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta)
}

func (s Shortcut) Pressed() bool {
	for _, c := range shortcuts[s] {
		if inpututil.IsKeyJustPressed(c.key) && c.matches(primaryModifier(), ebiten.IsKeyPressed(ebiten.KeyShift)) {
			return true
		}
	}
	return false
}

func (s Shortcut) Hint(label string) string {
	keys := shortcuts[s]
	if len(keys) == 0 {
		return label
	}
	labels := make([]string, len(keys))
	for i, k := range keys {
		labels[i] = keyLabel(k.label)
	}
	return label + "  [" + strings.Join(labels, " or ") + "]"
}

// HistoryShortcut is shared by the project and Map history handlers.
func HistoryShortcut() (redo, pressed bool) {
	if Shortcut("undo").Pressed() {
		return false, true
	}
	return true, Shortcut("redo").Pressed()
}

// Gesture is a key held during a pointer action.
type Gesture string

func (g Gesture) Held() bool {
	key, ok := gestureKeys[g]
	if !ok {
		return false
	}
	if key == ebiten.KeyControl {
		return primaryModifier()
	}
	return ebiten.IsKeyPressed(key)
}

func keyLabel(label string) string {
	if runtime.GOOS == "darwin" {
		return strings.Replace(label, "Ctrl", "Cmd", 1)
	}
	return label
}

// Primary returns the first binding for compact inline help.
func (s Shortcut) Primary() string {
	if keys := shortcuts[s]; len(keys) > 0 {
		return keyLabel(keys[0].label)
	}
	return ""
}

func (g Gesture) Label() string {
	key := gestureKeys[g]
	if key == ebiten.KeyControl {
		return keyLabel("Ctrl")
	}
	return key.String()
}

// ConfirmationHelp substitutes the configured keys in a short prompt.
func ConfirmationHelp(prompt string) string {
	prompt = strings.ReplaceAll(prompt, "{confirm}", Shortcut("confirm").Primary())
	return strings.ReplaceAll(prompt, "{cancel}", Shortcut("cancel").Primary())
}
