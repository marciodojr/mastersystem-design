package vdp

const (
	vramSize          = 16 * 1024
	cramSize          = 32
	rasterPixels      = 342
	rasterLines       = 262
	activePixelWidth  = 256
	activePixelHeight = 192
)

// VDP models the selected SMS II 315-5246 VDP in Mode 4 / 192-line mode.
type VDP struct {
	registers [11]byte
	vram      [vramSize]byte
	cram      [cramSize]byte

	address         uint16
	command         byte
	commandLatched  bool
	readBuffer      byte
	status          byte
	frameIRQPending bool
	lineIRQPending  bool
	lineCounter     byte
	pixel           uint16
	line            uint16
	tickRemainder   uint8
	hCounter        byte
	workingPixels   []byte
	completedPixels []byte
	frameAvailable  bool
	frameNumber     uint64
	lineRendered    bool
}

// New returns a VDP in the deterministic project reset state.
func New() *VDP {
	device := &VDP{}
	device.Reset()
	return device
}

// Reset clears video memory and starts the raster without emitting a frame.
func (device *VDP) Reset() {
	*device = VDP{}
	device.registers[0] = 0x04
	device.workingPixels = make([]byte, activePixelWidth*activePixelHeight*3)
}

// Register returns the current value of one implemented register.
func (device *VDP) Register(index uint8) byte {
	if index >= uint8(len(device.registers)) {
		return 0
	}
	return device.registers[index]
}

// FrameNumber returns the number of complete rasters produced since reset.
func (device *VDP) FrameNumber() uint64 {
	return device.frameNumber
}

// ReadVCounter returns the selected NTSC 192-line counter value for the current line.
func (device *VDP) ReadVCounter() byte {
	if device.line <= 218 {
		return byte(device.line)
	}
	return byte(device.line - 6)
}

// ReadHCounter returns the most recently latched horizontal counter value.
func (device *VDP) ReadHCounter() byte {
	return device.hCounter
}

// LatchHCounter captures the current pixel position using the selected pixel >> 1 approximation.
func (device *VDP) LatchHCounter() {
	device.hCounter = byte(device.pixel >> 1)
}

// WriteData writes through the VDP data port.
func (device *VDP) WriteData(value byte) {
	device.commandLatched = false
	if device.command == 3 {
		device.cram[device.address%cramSize] = value
	} else {
		device.vram[device.address%vramSize] = value
	}
	device.readBuffer = value
	device.incrementAddress()
}

// ReadData reads the buffered value and prefetches the next VRAM byte.
func (device *VDP) ReadData() byte {
	device.commandLatched = false
	value := device.readBuffer
	device.readBuffer = device.vram[device.address%vramSize]
	device.incrementAddress()
	return value
}

// WriteControl accepts one byte of a two-byte command or a register write.
func (device *VDP) WriteControl(value byte) {
	if !device.commandLatched {
		device.address = uint16(value)
		device.commandLatched = true
		return
	}
	device.commandLatched = false
	device.command = value >> 6
	switch device.command {
	case 0:
		device.address = (device.address & 0x00FF) | uint16(value&0x3F)<<8
		device.readBuffer = device.vram[device.address%vramSize]
		device.incrementAddress()
	case 1, 3:
		device.address = (device.address & 0x00FF) | uint16(value&0x3F)<<8
	case 2:
		index := value & 0x0F
		if index < uint8(len(device.registers)) {
			device.registers[index] = byte(device.address)
		}
	}
}

// ReadStatus returns status and acknowledges pending VDP conditions.
func (device *VDP) ReadStatus() byte {
	value := device.status
	if device.frameIRQPending {
		value |= 0x80
	}
	device.status = 0
	device.frameIRQPending = false
	device.lineIRQPending = false
	device.commandLatched = false
	return value
}

// InterruptRequested reports the combined enabled frame and line IRQ level.
func (device *VDP) InterruptRequested() bool {
	return device.frameIRQPending && device.registers[1]&0x20 != 0 ||
		device.lineIRQPending && device.registers[0]&0x10 != 0
}

func (device *VDP) incrementAddress() {
	device.address = (device.address + 1) & 0x3FFF
}
