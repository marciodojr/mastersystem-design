package z80

// Memory is the CPU's addressable memory read/write boundary.
type Memory interface {
	Read(address uint16) byte
	Write(address uint16, value byte)
}

// IO is the CPU's isolated 8-bit port read/write boundary.
type IO interface {
	ReadPort(port uint8) uint8
	WritePort(port uint8, value uint8)
}
