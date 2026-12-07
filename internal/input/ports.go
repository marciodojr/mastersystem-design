package input

// Ports holds the emulated controller and system I/O port state.
type Ports struct {
	controllers [2]ControllerState
	control     byte
}

// NewPorts creates controller ports in their released, input-only state.
func NewPorts() *Ports {
	ports := &Ports{}
	ports.Reset()
	return ports
}

// Reset releases both controllers and restores the $3F input control register.
func (ports *Ports) Reset() {
	ports.controllers = [2]ControllerState{}
	ports.control = 0xFF
}

// SetState replaces the complete logical state for one controller.
func (ports *Ports) SetState(port Port, state ControllerState) {
	if port > Port2 {
		return
	}
	ports.controllers[port] = state
}

// ReadPort reads mirrored controller registers; unimplemented reads return $FF.
func (ports *Ports) ReadPort(address uint8) uint8 {
	if address < 0xC0 {
		return 0xFF
	}
	if address&1 == 0 {
		return ports.readPortA()
	}
	return ports.readPortB()
}

// WritePort updates mirrored odd-addressed $3F control registers and reports effective TH changes.
func (ports *Ports) WritePort(address uint8, value uint8) bool {
	if address >= 0x01 && address <= 0x3F && address&1 != 0 {
		thA, thB := ports.thLevels()
		ports.control = value
		newTHA, newTHB := ports.thLevels()
		return thA != newTHA || thB != newTHB
	}
	return false
}

func (ports *Ports) thLevels() (bool, bool) {
	return ports.lineHigh(1, 5, true), ports.lineHigh(3, 7, true)
}

func (ports *Ports) readPortA() uint8 {
	value := uint8(0xFF)
	portA := ports.controllers[Port1].Buttons
	portB := ports.controllers[Port2].Buttons

	for _, mapping := range [...]struct {
		button Button
		bit    uint8
	}{
		{ButtonUp, 0},
		{ButtonDown, 1},
		{ButtonLeft, 2},
		{ButtonRight, 3},
		{Button1, 4},
	} {
		if portA.Has(mapping.button) {
			value &^= 1 << mapping.bit
		}
	}
	setBit(&value, 5, ports.lineHigh(0, 4, !portA.Has(Button2)))
	if portB.Has(ButtonUp) {
		value &^= 1 << 6
	}
	if portB.Has(ButtonDown) {
		value &^= 1 << 7
	}
	return value
}

func (ports *Ports) readPortB() uint8 {
	value := uint8(0xFF)
	portB := ports.controllers[Port2].Buttons

	for _, mapping := range [...]struct {
		button Button
		bit    uint8
	}{
		{ButtonLeft, 0},
		{ButtonRight, 1},
		{Button1, 2},
	} {
		if portB.Has(mapping.button) {
			value &^= 1 << mapping.bit
		}
	}
	setBit(&value, 3, ports.lineHigh(2, 6, !portB.Has(Button2)))
	setBit(&value, 6, ports.lineHigh(1, 5, true))
	setBit(&value, 7, ports.lineHigh(3, 7, true))
	return value
}

func (ports *Ports) lineHigh(directionBit, outputBit uint8, inputHigh bool) bool {
	if ports.control&(1<<directionBit) != 0 {
		return inputHigh
	}
	return ports.control&(1<<outputBit) != 0
}

func setBit(value *uint8, bit uint8, high bool) {
	if high {
		*value |= 1 << bit
	} else {
		*value &^= 1 << bit
	}
}

var _ ControllerSink = (*Ports)(nil)
