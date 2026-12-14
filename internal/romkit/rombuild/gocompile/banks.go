package gocompile

import (
	"bytes"
	"encoding/binary"
	"fmt"
)

const bankSize = 16 * 1024

// Switched banks have file offsets, never Z80 labels. Only the five-byte
// directory entries participate in fixed-region relocation.
type bankLayout struct {
	data []byte
	free []int
}

func newBankLayout(count int) *bankLayout {
	b := &bankLayout{data: bytes.Repeat([]byte{0xff}, count*bankSize), free: make([]int, count)}
	for i := range b.free {
		b.free[i] = bankSize
	}
	return b
}

func (b *bankLayout) place(name string, record []byte) ([]byte, error) {
	if len(record) > bankSize {
		return nil, fmt.Errorf("asset %q requires %d bytes including prefix, exceeds %d-byte bank", name, len(record), bankSize)
	}
	for i, gap := range b.free {
		if len(record) > gap {
			continue
		}
		offset := bankSize - gap
		copy(b.data[i*bankSize+offset:], record)
		b.free[i] -= len(record)
		entry := binary.LittleEndian.AppendUint16([]byte{byte(i + 2)}, uint16(offset))
		return binary.LittleEndian.AppendUint16(entry, uint16(len(record))), nil
	}
	return nil, fmt.Errorf("asset %q requires %d contiguous bytes, switched bank gaps %v", name, len(record), b.free)
}

func switched(a linkedAsset) bool { return a.Kind == "tiles" || a.Kind == "tilemap" }

// CompileBanked64 returns the fixed payload and banks 2–3 separately so
// the cartridge writer can reserve the boot header between them.
func CompileBanked64(paths []string, assets ...Asset) (fixed, switchedData []byte, usage Usage, err error) {
	banks := newBankLayout(2)
	fixed, err = compile(paths, assets, &usage, banks)
	if err != nil {
		return nil, nil, usage, err
	}
	return fixed, banks.data, usage, nil
}

func (c *compiler) linkAssets(linked []linkedAsset, banks *bankLayout, usage *Usage) error {
	for _, a := range linked {
		if banks != nil && switched(a) {
			continue
		}
		c.bind(a.label)
		c.emitAsset(a, c.byteEnvironments)
	}
	usage.AssetBytes = len(c.code) - usage.CodeBytes
	if banks == nil {
		return nil
	}
	usage.BankFreeBytes = banks.free
	for _, a := range linked {
		if !switched(a) {
			continue
		}
		// Use the same record encoding as fixed builds, including palette flags.
		var record emitter
		record.emitAsset(a, c.byteEnvironments)
		entry, err := banks.place(a.Name, record.code)
		if err != nil {
			return err
		}
		c.bind(a.label)
		c.emit(entry...)
		usage.DirectoryBytes += len(entry)
	}
	return nil
}
