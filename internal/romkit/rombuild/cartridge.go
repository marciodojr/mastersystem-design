package rombuild

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"io"
)

const (
	romSize        = 0x8000
	headerOffset   = 0x7ff0
	exportSMS32KiB = 0x4c
)

// cartridge converts SDCC Intel HEX output into the kit's fixed 32 KiB profile.
func cartridge(input io.Reader) ([]byte, error) {
	image := bytes.Repeat([]byte{0xff}, romSize)
	written := make([]bool, headerOffset)
	scanner := bufio.NewScanner(input)
	var base int64
	var eof bool
	for line := 1; scanner.Scan(); line++ {
		record := bytes.TrimSpace(scanner.Bytes())
		if len(record) == 0 {
			continue
		}
		if eof {
			return nil, fmt.Errorf("Intel HEX line %d follows EOF", line)
		}
		if record[0] != ':' {
			return nil, fmt.Errorf("Intel HEX line %d has no record prefix", line)
		}
		raw, err := hex.DecodeString(string(record[1:]))
		if err != nil || len(raw) < 5 || len(raw) != int(raw[0])+5 {
			return nil, fmt.Errorf("invalid Intel HEX record on line %d", line)
		}
		var sum byte
		for _, value := range raw {
			sum += value
		}
		if sum != 0 {
			return nil, fmt.Errorf("Intel HEX checksum mismatch on line %d", line)
		}
		offset := binary.BigEndian.Uint16(raw[1:3])
		data := raw[4 : len(raw)-1]
		switch raw[3] {
		case 0:
			start := base + int64(offset)
			if start+int64(len(data)) > headerOffset {
				return nil, fmt.Errorf("ROM data on Intel HEX line %d overlaps the header or exceeds the fixed cartridge window", line)
			}
			for index, value := range data {
				address := int(start) + index
				if written[address] {
					return nil, fmt.Errorf("overlapping ROM data at %#04x", address)
				}
				image[address] = value
				written[address] = true
			}
		case 1:
			if offset != 0 || len(data) != 0 {
				return nil, fmt.Errorf("invalid EOF record on Intel HEX line %d", line)
			}
			eof = true
		case 2, 4:
			if offset != 0 || len(data) != 2 {
				return nil, fmt.Errorf("invalid base address on Intel HEX line %d", line)
			}
			base = int64(binary.BigEndian.Uint16(data))
			if raw[3] == 2 {
				base <<= 4
			} else {
				base <<= 16
			}
		default:
			return nil, fmt.Errorf("unsupported Intel HEX record type %d on line %d", raw[3], line)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	if !eof || !written[0] {
		return nil, fmt.Errorf("Intel HEX must contain an EOF record and reset code at address $0000")
	}
	writeHeader(image)
	return image, nil
}

func cartridgeFromGo(payload []byte) ([]byte, error) {
	if len(payload) == 0 || len(payload) > headerOffset {
		return nil, fmt.Errorf("Go ROM payload must fit before the cartridge header at $7FF0")
	}
	image := bytes.Repeat([]byte{0xff}, romSize)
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
