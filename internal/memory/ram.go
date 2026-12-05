package memory

const systemRAMSize = 8 * 1024

// RAM is the SMS's 8 KiB work RAM, mirrored throughout $C000-$FFFF.
type RAM struct {
	data [systemRAMSize]byte
}

// NewRAM creates zero-initialized system RAM.
func NewRAM() *RAM {
	return &RAM{}
}

// Read returns the byte at a work-RAM or mirrored address.
func (ram *RAM) Read(address uint16) byte {
	return ram.data[address&0x1FFF]
}

// Write stores a byte at a work-RAM or mirrored address.
func (ram *RAM) Write(address uint16, value byte) {
	ram.data[address&0x1FFF] = value
}

// Reset clears all work RAM.
func (ram *RAM) Reset() {
	ram.data = [systemRAMSize]byte{}
}
