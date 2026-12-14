package gocompile

import (
	"encoding/binary"
	"fmt"
)

const (
	codeStart   = 0x0100
	romLimit    = 0x7ff0
	staticStart = 0xc000
	staticLimit = 0xd000
	stackTop    = 0xdff0
)

const (
	jump   = 0xc3
	jumpNZ = 0xc2
	jumpZ  = 0xca
	jumpNC = 0xd2
	jumpC  = 0xda
	call   = 0xcd
	loadHL = 0x21
	loadDE = 0x11
	loadBC = 0x01
	pushHL = 0xe5
	popHL  = 0xe1
	popDE  = 0xd1
	popBC  = 0xc1
)

// Usage reports the linked ROM and the compiler's separate RAM budgets.
// Code includes vectors and runtime. Assets include their cartridge prefixes.
type Usage struct {
	CodeBytes        int
	AssetBytes       int // Resident records only.
	DirectoryBytes   int
	BankFreeBytes    []int // Gaps in switched banks, starting at bank 2.
	CapacityBytes    int
	StaticRAMBytes   int // Globals, mapper shadow and PSG runtime state.
	StackBudgetBytes int // Largest checked call path including NMI headroom.
}

// RemainingBytes counts fixed space only. Switched gaps cannot hold code.
func (usage Usage) RemainingBytes() int {
	return usage.CapacityBytes - usage.CodeBytes - usage.AssetBytes - usage.DirectoryBytes
}

func (usage Usage) ImageBytes() int { return 2*bankSize + len(usage.BankFreeBytes)*bankSize }

func (usage Usage) String() string {
	if len(usage.BankFreeBytes) > 0 {
		return fmt.Sprintf("%d B code + %d B resident assets + %d B directory · %d B fixed free · bank gaps (B) %v", usage.CodeBytes, usage.AssetBytes, usage.DirectoryBytes, usage.RemainingBytes(), usage.BankFreeBytes)
	}
	return fmt.Sprintf("%d B code + %d B assets · %d B free of %d B",
		usage.CodeBytes, usage.AssetBytes, usage.RemainingBytes(), usage.CapacityBytes)
}

type fixup struct {
	offset int
	label  int
}

type emitter struct {
	code   []byte
	labels []int
	fixups []fixup
}

func (e *emitter) emit(bytes ...byte) {
	e.code = append(e.code, bytes...)
}

func (e *emitter) word(opcode byte, operand int) {
	e.emit(opcode, byte(operand), byte(operand>>8))
}

func (e *emitter) label() int {
	e.labels = append(e.labels, -1)
	return len(e.labels) - 1
}

func (e *emitter) bind(label int) {
	e.labels[label] = len(e.code)
}

func (e *emitter) branch(opcode byte, label int) {
	e.fixups = append(e.fixups, fixup{len(e.code) + 1, label})
	e.word(opcode, 0)
}

func (e *emitter) resolve() ([]byte, error) {
	if len(e.code) > romLimit {
		return nil, fmt.Errorf("ROM payload uses %d bytes, maximum %d before the cartridge header", len(e.code), romLimit)
	}
	for _, reference := range e.fixups {
		target := e.labels[reference.label]
		if target < 0 || target >= len(e.code) {
			return nil, fmt.Errorf("unresolved Z80 label %d", reference.label)
		}
		binary.LittleEndian.PutUint16(e.code[reference.offset:], uint16(target))
	}
	return e.code, nil
}
