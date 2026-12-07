package bus

import (
	"fmt"

	"github.com/marciodojr/mastersystem-design/internal/cartridge"
	"github.com/marciodojr/mastersystem-design/internal/cpu/z80"
	"github.com/marciodojr/mastersystem-design/internal/memory"
)

// System routes CPU memory transactions and keeps I/O transactions on ports.
type System struct {
	cartridge *cartridge.Cartridge
	ram       *memory.RAM
	ports     z80.IO
}

// NewSystem creates a system bus for a cartridge and optional I/O port handler.
func NewSystem(cart *cartridge.Cartridge, ports z80.IO) (*System, error) {
	if cart == nil {
		return nil, fmt.Errorf("system bus requires a cartridge")
	}
	return &System{
		cartridge: cart,
		ram:       memory.NewRAM(),
		ports:     ports,
	}, nil
}

// Read routes cartridge and mirrored system-RAM memory reads.
func (system *System) Read(address uint16) byte {
	if address < 0xC000 {
		return system.cartridge.Read(address)
	}
	return system.ram.Read(address)
}

// Write routes writes to ROM mapper controls or mirrored system RAM.
func (system *System) Write(address uint16, value byte) {
	if address < 0xC000 {
		system.cartridge.Write(address, value)
		return
	}
	system.ram.Write(address, value)
	if address >= 0xFFFC {
		system.cartridge.Write(address, value)
	}
}

// ReadPort reads an 8-bit I/O port, returning $FF when no handler is attached.
func (system *System) ReadPort(port uint8) uint8 {
	if system.ports == nil {
		return 0xFF
	}
	return system.ports.ReadPort(port)
}

// WritePort forwards an 8-bit I/O write when a handler is attached.
func (system *System) WritePort(port uint8, value uint8) {
	if system.ports != nil {
		system.ports.WritePort(port, value)
	}
}

// Reset resets the cartridge mapping and clears system RAM.
func (system *System) Reset() {
	system.cartridge.Reset()
	system.ram.Reset()
}

var _ z80.Memory = (*System)(nil)
var _ z80.IO = (*System)(nil)
