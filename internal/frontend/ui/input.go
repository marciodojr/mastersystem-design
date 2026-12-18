package ui

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/marciodojr/mastersystem-design/internal/frontend/interaction"
)

// ReadInput samples the desktop once per focused editor update.
func ReadInput() interaction.Input {
	button := func(b ebiten.MouseButton) interaction.Button {
		return interaction.Button{Clicked: inpututil.IsMouseButtonJustPressed(b), Down: ebiten.IsMouseButtonPressed(b)}
	}
	x, y := ebiten.Wheel()
	in := interaction.Input{
		Cursor: image.Pt(ebiten.CursorPosition()),
		Left:   button(ebiten.MouseButtonLeft),
		Right:  button(ebiten.MouseButtonRight),
		Middle: button(ebiten.MouseButtonMiddle),
		WheelX: x, WheelY: y,
		Text:    ebiten.AppendInputChars(nil),
		Primary: ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyMeta),
		Shift:   ebiten.IsKeyPressed(ebiten.KeyShift),
		Alt:     ebiten.IsKeyPressed(ebiten.KeyAlt),
		Space:   ebiten.IsKeyPressed(ebiten.KeySpace),
	}
	for _, k := range inpututil.AppendJustPressedKeys(nil) {
		in.Keys = append(in.Keys, k.String())
	}
	// AppendInputChars reports typed keys, not clipboard contents. Some hosts
	// include the printable shortcut letter alongside Ctrl+V or Cmd+V.
	if in.Primary && in.Pressed("text.paste") && len(in.Text) == 1 && (in.Text[0] == 'v' || in.Text[0] == 'V') {
		in.Text = nil
	}
	return in
}
