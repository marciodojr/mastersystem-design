package input

// Port identifies one of the two standard controller ports.
type Port uint8

const (
	Port1 Port = iota
	Port2
)

// Button is a logical controller button, independent of host key codes.
type Button uint8

const (
	ButtonUp Button = 1 << iota
	ButtonDown
	ButtonLeft
	ButtonRight
	Button1
	Button2
)

// Buttons is a bit set of logical buttons currently held.
type Buttons uint8

// Has reports whether button is present in the set.
func (buttons Buttons) Has(button Button) bool {
	return buttons&Buttons(button) != 0
}

// ControllerState is the logical state submitted for one controller.
type ControllerState struct {
	Buttons Buttons
}

// ControllerSink accepts logical controller state without host-specific input types.
type ControllerSink interface {
	SetState(port Port, state ControllerState)
}
