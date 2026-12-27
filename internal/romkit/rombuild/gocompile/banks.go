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
	data          []byte
	free          []int
	reserveTracks bool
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

// CompileBanked returns the fixed payload and switched banks separately so
// the cartridge writer can reserve the boot header between them.
func CompileBanked(paths []string, kib int, assets ...Asset) (fixed, switchedData []byte, usage Usage, err error) {
	if kib < 64 || kib > 1024 || kib&(kib-1) != 0 {
		return nil, nil, usage, fmt.Errorf("unsupported banked cartridge size %d KiB", kib)
	}
	banks := newBankLayout(kib*1024/bankSize - 2)
	fixed, err = compile(paths, assets, &usage, banks)
	// Preserve the original layout for projects that already fit. On fixed
	// overflow, try packing the tracks before the graphics in bank 2.
	if err != nil && usage.CapacityBytes != 0 && usage.RemainingBytes() < 0 {
		alternate := newBankLayout(len(banks.free))
		alternate.reserveTracks = true
		var retry Usage
		if payload, retryErr := compile(paths, assets, &retry, alternate); retryErr == nil {
			return payload, alternate.data, retry, nil
		}
	}
	if err != nil {
		return nil, nil, usage, err
	}
	return fixed, banks.data, usage, nil
}

// Startup and every tile or map reader restore bank 2 before returning
// to game code. Keep the entire mixer working set there, so every stream
// can keep a direct pointer even while a cue interrupts a music loop.
func (b *bankLayout) placeTracks(linked []linkedAsset) error {
	for i, a := range linked {
		if a.Kind != "psg" {
			continue
		}
		if len(a.Data) > b.free[0] {
			return fmt.Errorf("tracks exceed the default bank")
		}
		offset := bankSize - b.free[0]
		copy(b.data[offset:], a.Data)
		b.free[0] -= len(a.Data)
		linked[i].trackAddress = 0x8000 + offset
	}
	return nil
}

// Place required records first, preserving manifest order. Startup may only
// consume space left over after these records have been assigned.
func (b *bankLayout) placeAssets(linked []linkedAsset, byteEnvironments bool) error {
	for i, a := range linked {
		if !switched(a) {
			continue
		}
		var record emitter
		record.emitAsset(a, byteEnvironments)
		entry, err := b.place(a.Name, record.code)
		if err != nil {
			return err
		}
		linked[i].directory = entry
	}
	return nil
}

func (c *compiler) linkAssets(linked []linkedAsset, usage *Usage) {
	// Named rooms each export a grid, even when the game computes terrain
	// itself. Identical read-only grids can share one fixed-bank address.
	grids := make(map[string]int)
	for _, a := range linked {
		if a.directory == nil && a.trackAddress == 0 {
			if len(usage.BankFreeBytes) != 0 && a.Kind == "environment" {
				if address, ok := grids[string(a.Data)]; ok {
					c.labels[a.label] = address
					continue
				}
				grids[string(a.Data)] = len(c.code)
			}
			c.bind(a.label)
			c.emitAsset(a, c.byteEnvironments)
		}
	}
	usage.AssetBytes = len(c.code) - usage.CodeBytes
	for _, a := range linked {
		if a.directory != nil {
			c.bind(a.label)
			c.emit(a.directory...)
			usage.DirectoryBytes += len(a.directory)
		}
	}
}

// selectAsset runs just after the prologue. Only the private argument copy
// becomes a slot-2 pointer. The caller retains the fixed directory address.
func (c *compiler) selectAsset(offset byte) {
	if c.bankShadow == 0 {
		return
	}
	c.word(0x3a, c.bankShadow)
	c.emit(0xf5) // PUSH AF, one saved mapping per call
	c.loadArgument(offset)
	c.emit(0x7e) // bank
	c.setBank()
	c.emit(0x23, 0x5e, 0x23, 0x7e, 0xf6, 0x80) // E = low offset, A = high | $80
	c.emit(0xdd, 0x73, offset, 0xdd, 0x77, offset+1)
}

func (c *compiler) setBank() {
	c.word(0x32, 0xffff)
	c.word(0x32, c.bankShadow)
}

func (c *compiler) restoreBank() {
	if c.bankShadow != 0 {
		c.emit(0xf1) // POP AF preserves the result in HL.
		c.setBank()
	}
}
