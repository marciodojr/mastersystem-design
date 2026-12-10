package rombuild

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const (
	// CartridgeSize is the fixed size of a generated Master System cartridge.
	CartridgeSize  = 0x8000
	headerOffset   = 0x7ff0
	exportSMS32KiB = 0x4c
)

func cartridge(payload []byte) ([]byte, error) {
	if len(payload) == 0 || len(payload) > headerOffset {
		return nil, fmt.Errorf("Go ROM payload must fit before the cartridge header at $7FF0")
	}
	image := bytes.Repeat([]byte{0xff}, CartridgeSize)
	copy(image, payload)
	writeHeader(image)
	return image, nil
}

func writeHeader(image []byte) {
	var checksum uint16
	for _, value := range image[:headerOffset] {
		checksum += uint16(value)
	}
	header := image[headerOffset:]
	clear(header)
	copy(header, "TMR SEGA")
	binary.LittleEndian.PutUint16(header[10:], checksum)
	header[15] = exportSMS32KiB
}
