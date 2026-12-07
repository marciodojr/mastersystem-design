package frontend

import "github.com/marciodojr/mastersystem-design/internal/input"

const leftStickDeadZone = 0.35

type gamepadState struct {
	Connected      bool
	StandardLayout bool
	Buttons        input.Buttons
	AxisX          float64
	AxisY          float64
}

func controllerStates(keyboard [2]input.ControllerState, gamepads []gamepadState) (input.ControllerState, input.ControllerState) {
	states := keyboard
	port := 0
	for _, pad := range gamepads {
		if !pad.Connected || !pad.StandardLayout || port >= len(states) {
			continue
		}
		buttons := pad.Buttons
		if pad.AxisX < -leftStickDeadZone {
			buttons |= input.Buttons(input.ButtonLeft)
		} else if pad.AxisX > leftStickDeadZone {
			buttons |= input.Buttons(input.ButtonRight)
		}
		if pad.AxisY < -leftStickDeadZone {
			buttons |= input.Buttons(input.ButtonUp)
		} else if pad.AxisY > leftStickDeadZone {
			buttons |= input.Buttons(input.ButtonDown)
		}
		states[port].Buttons |= buttons
		port++
	}
	return states[0], states[1]
}
