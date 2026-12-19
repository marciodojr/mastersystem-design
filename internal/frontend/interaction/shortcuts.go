package interaction

import (
	"runtime"
	"slices"
	"strings"
)

// Shortcut identifies an action in the combined workspace bindings.
type Shortcut string

type chord struct {
	key         string
	ctrl, shift bool
	label       string
}

// Exact matching keeps undo and redo distinct when they share a key.
func (c chord) matches(ctrl, shift bool) bool { return c.ctrl == ctrl && c.shift == shift }

func (in Input) Pressed(s Shortcut) bool {
	if len(in.Keys) == 0 {
		return false
	}
	for _, c := range shortcuts[s] {
		if c.matches(in.Primary, in.Shift) && slices.Contains(in.Keys, c.key) {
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
func (in Input) HistoryShortcut() (redo, pressed bool) {
	if in.Pressed("undo") {
		return false, true
	}
	return true, in.Pressed("redo")
}

// CancelGesture checks Escape without treating the active drag modifier as
// part of the shortcut. Other bindings still see the original input.
func (in Input) CancelGesture(g Gesture) bool {
	if in.Pressed("cancel") {
		return true
	}
	switch gestureKeys[g] {
	case "Control":
		in.Primary = false
	case "Shift":
		in.Shift = false
	default:
		return false
	}
	return in.Pressed("cancel")
}

// Gesture is a key held during a pointer action.
type Gesture string

func (in Input) Held(g Gesture) bool {
	switch gestureKeys[g] {
	case "Control":
		return in.Primary
	case "Shift":
		return in.Shift
	case "Alt":
		return in.Alt
	case "Space":
		return in.Space
	}
	return false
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
	if key == "Control" {
		return keyLabel("Ctrl")
	}
	return key
}

// ConfirmationHelp substitutes the configured keys in a short prompt.
func ConfirmationHelp(prompt string) string {
	prompt = strings.ReplaceAll(prompt, "{confirm}", Shortcut("confirm").Primary())
	return strings.ReplaceAll(prompt, "{cancel}", Shortcut("cancel").Primary())
}
