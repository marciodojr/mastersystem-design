package cartridge

import "fmt"

const (
	bankSize       = 16 * 1024
	cartridgeLimit = 48 * 1024
	maximumROMSize = 1024 * 1024
)

// Cartridge maps a supported raw ROM image into the SMS cartridge window.
type Cartridge struct {
	rom   []byte
	banks [3]byte
}

// Load validates and copies a raw ROM image.
func Load(image []byte) (*Cartridge, error) {
	if !supportedSize(len(image)) {
		return nil, fmt.Errorf("unsupported ROM image size %d bytes; supported sizes are 8, 16, 32, or 48 KiB, or power-of-two sizes from 64 KiB through 1 MiB", len(image))
	}

	cartridge := &Cartridge{rom: append([]byte(nil), image...)}
	cartridge.Reset()
	return cartridge, nil
}

func supportedSize(size int) bool {
	switch size {
	case 8 * 1024, 16 * 1024, 32 * 1024, 48 * 1024:
		return true
	}
	return size >= 64*1024 && size <= maximumROMSize && size&(size-1) == 0
}

// Reset restores the project's initial slot mapping to banks 0, 1, and 2.
func (cartridge *Cartridge) Reset() {
	cartridge.banks = [3]byte{0, 1, 2}
}

// Read returns the byte mapped at a cartridge-window address.
func (cartridge *Cartridge) Read(address uint16) byte {
	if len(cartridge.rom) <= cartridgeLimit {
		return cartridge.rom[int(address)%len(cartridge.rom)]
	}

	if address < 0x0400 {
		return cartridge.rom[int(address)]
	}

	slot := int(address) / bankSize
	bankCount := len(cartridge.rom) / bankSize
	bank := int(cartridge.banks[slot]) & (bankCount - 1)
	romAddress := bank*bankSize + int(address)%bankSize
	return cartridge.rom[romAddress]
}

// Write applies standard Sega ROM-bank register writes; ROM itself is read-only.
func (cartridge *Cartridge) Write(address uint16, value byte) {
	if len(cartridge.rom) <= cartridgeLimit || address < 0xFFFD {
		return
	}
	cartridge.banks[address-0xFFFD] = value
}
