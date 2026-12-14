package rombuild

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const (
	// CartridgeSize is the size of a fixed Master System cartridge.
	CartridgeSize  = 0x8000
	headerOffset   = 0x7ff0
	exportSMS32KiB = 0x4c
)

func cartridge(payload []byte) ([]byte, error) {
	return cartridgeWithBanks(payload, nil)
}

func cartridgeWithBanks(payload, switched []byte) ([]byte, error) {
	if len(payload) == 0 || len(payload) > headerOffset {
		return nil, fmt.Errorf("Go ROM payload must fit before the cartridge header at $7FF0")
	}
	image := bytes.Repeat([]byte{0xff}, CartridgeSize+len(switched))
	copy(image, payload)
	copy(image[CartridgeSize:], switched)
	writeHeader(image)
	return image, nil
}

func writeHeader(image []byte) {
	var checksum uint16
	for _, value := range image[:headerOffset] {
		checksum += uint16(value)
	}
	header := image[headerOffset:CartridgeSize]
	clear(header)
	copy(header, "TMR SEGA")
	binary.LittleEndian.PutUint16(header[10:], checksum)
	header[15] = exportSMS32KiB
}
