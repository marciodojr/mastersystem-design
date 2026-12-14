// Package interaction handles editor input without a window or rendering backend.
package interaction

import "image"

// Input is a read-only snapshot of one update. Keys contains newly pressed
// key names. Primary includes either Control or Command.
type Input struct {
	Cursor                     image.Point
	Left, Right, Middle        Button
	WheelX, WheelY             float64
	Keys                       []string
	Text                       []rune
	Primary, Shift, Alt, Space bool
}

type Button struct {
	Clicked, Down bool
}

func (in Input) MouseHeld() bool { return in.Left.Down || in.Right.Down }
