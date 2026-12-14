package ebiten

import (
	"github.com/hajimehoshi/ebiten/v2"

	"github.com/marciodojr/mastersystem-design/internal/input"
	"github.com/marciodojr/mastersystem-design/internal/playback"
)

func (*host) Poll() (input.ControllerState, input.ControllerState) {
	keyboard := [2]input.ControllerState{
		{Buttons: keyboardButtons(ebiten.IsKeyPressed(ebiten.KeyArrowUp), ebiten.IsKeyPressed(ebiten.KeyArrowDown), ebiten.IsKeyPressed(ebiten.KeyArrowLeft), ebiten.IsKeyPressed(ebiten.KeyArrowRight), ebiten.IsKeyPressed(ebiten.KeyZ), ebiten.IsKeyPressed(ebiten.KeyX))},
		{Buttons: keyboardButtons(ebiten.IsKeyPressed(ebiten.KeyW), ebiten.IsKeyPressed(ebiten.KeyS), ebiten.IsKeyPressed(ebiten.KeyA), ebiten.IsKeyPressed(ebiten.KeyD), ebiten.IsKeyPressed(ebiten.KeyF), ebiten.IsKeyPressed(ebiten.KeyG))},
	}
	ids := ebiten.AppendGamepadIDs(nil)
	gamepads := make([]playback.GamepadState, 0, 2)
	for _, id := range ids {
		if !ebiten.IsStandardGamepadLayoutAvailable(id) {
			continue
		}
		state := playback.GamepadState{Connected: true, StandardLayout: true}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonLeftTop) {
			state.Buttons |= input.Buttons(input.ButtonUp)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonLeftBottom) {
			state.Buttons |= input.Buttons(input.ButtonDown)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonLeftLeft) {
			state.Buttons |= input.Buttons(input.ButtonLeft)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonLeftRight) {
			state.Buttons |= input.Buttons(input.ButtonRight)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonRightBottom) {
			state.Buttons |= input.Buttons(input.Button1)
		}
		if standardButtonPressed(id, ebiten.StandardGamepadButtonRightRight) {
			state.Buttons |= input.Buttons(input.Button2)
		}
		if ebiten.IsStandardGamepadAxisAvailable(id, ebiten.StandardGamepadAxisLeftStickHorizontal) {
			state.AxisX = ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickHorizontal)
		}
		if ebiten.IsStandardGamepadAxisAvailable(id, ebiten.StandardGamepadAxisLeftStickVertical) {
			state.AxisY = ebiten.StandardGamepadAxisValue(id, ebiten.StandardGamepadAxisLeftStickVertical)
		}
		gamepads = append(gamepads, state)
		if len(gamepads) == 2 {
			break
		}
	}
	return playback.ControllerStates(keyboard, gamepads)
}

func keyboardButtons(up, down, left, right, button1, button2 bool) input.Buttons {
	var buttons input.Buttons
	if up {
		buttons |= input.Buttons(input.ButtonUp)
	}
	if down {
		buttons |= input.Buttons(input.ButtonDown)
	}
	if left {
		buttons |= input.Buttons(input.ButtonLeft)
	}
	if right {
		buttons |= input.Buttons(input.ButtonRight)
	}
	if button1 {
		buttons |= input.Buttons(input.Button1)
	}
	if button2 {
		buttons |= input.Buttons(input.Button2)
	}
	return buttons
}

func standardButtonPressed(id ebiten.GamepadID, button ebiten.StandardGamepadButton) bool {
	return ebiten.IsStandardGamepadButtonAvailable(id, button) && ebiten.IsStandardGamepadButtonPressed(id, button)
}
