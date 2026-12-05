package z80

import (
	"reflect"
	"testing"
)

type testTransaction struct {
	device    byte
	operation byte
	address   uint16
	value     byte
}

type testMemory struct {
	data         [1 << 16]byte
	reads        int
	readAddrs    []uint16
	writes       int
	writeAddrs   []uint16
	writeValues  []byte
	transactions *[]testTransaction
}

func (memory *testMemory) Read(address uint16) byte {
	memory.reads++
	memory.readAddrs = append(memory.readAddrs, address)
	value := memory.data[address]
	if memory.transactions != nil {
		*memory.transactions = append(*memory.transactions, testTransaction{device: 'M', operation: 'R', address: address, value: value})
	}
	return value
}

func (memory *testMemory) Write(address uint16, value byte) {
	memory.writes++
	memory.writeAddrs = append(memory.writeAddrs, address)
	memory.writeValues = append(memory.writeValues, value)
	if memory.transactions != nil {
		*memory.transactions = append(*memory.transactions, testTransaction{device: 'M', operation: 'W', address: address, value: value})
	}
	memory.data[address] = value
}

type testIO struct {
	readValue    byte
	reads        []byte
	writes       [][2]byte
	transactions *[]testTransaction
}

func (io *testIO) ReadPort(port uint8) uint8 {
	io.reads = append(io.reads, port)
	if io.transactions != nil {
		*io.transactions = append(*io.transactions, testTransaction{device: 'I', operation: 'R', address: uint16(port), value: io.readValue})
	}
	return io.readValue
}

func (io *testIO) WritePort(port uint8, value uint8) {
	io.writes = append(io.writes, [2]byte{port, value})
	if io.transactions != nil {
		*io.transactions = append(*io.transactions, testTransaction{device: 'I', operation: 'W', address: uint16(port), value: value})
	}
}

func newTestCPU(program ...byte) (*CPU, *testMemory, *testIO) {
	transactions := &[]testTransaction{}
	memory := &testMemory{transactions: transactions}
	copy(memory.data[:], program)
	io := &testIO{readValue: 0xA5, transactions: transactions}
	return NewCPU(memory, io), memory, io
}

func TestResetAndBasicStep(t *testing.T) {
	cpu, memory, _ := newTestCPU(0x00, 0x76)
	cpu.A, cpu.F, cpu.B, cpu.C = 1, 2, 3, 4
	cpu.AltResetForTest()
	cpu.IX, cpu.IY, cpu.SP, cpu.PC = 1, 2, 3, 4
	cpu.I, cpu.R, cpu.IFF1, cpu.IFF2, cpu.IM, cpu.Halted = 5, 6, true, true, 2, true
	cpu.totalTStates, cpu.eiDelay = 99, 1
	cpu.Reset()
	if cpu.A|cpu.F|cpu.B|cpu.C|cpu.D|cpu.E|cpu.H|cpu.L != 0 || cpu.AAlt|cpu.FAlt|cpu.BAlt|cpu.CAlt|cpu.DAlt|cpu.EAlt|cpu.HAlt|cpu.LAlt != 0 || cpu.PC != 0 || cpu.IX != 0 || cpu.IY != 0 || cpu.SP != 0 || cpu.I != 0 || cpu.R != 0 {
		t.Fatalf("reset did not clear visible state: %+v", cpu)
	}
	if cpu.IFF1 || cpu.IFF2 || cpu.IM != 0 || cpu.Halted || cpu.totalTStates != 0 || cpu.eiDelay != 0 || cpu.AcknowledgeByte != 0xFF {
		t.Fatalf("reset state mismatch: %+v", cpu)
	}
	cpu.Reset()
	first := cpu.Step()
	if first.TStates != 4 || first.MachineTicks != 12 || first.TotalTStates != 4 {
		t.Fatalf("NOP result = %+v, want 4 T-states / 12 ticks", first)
	}
	second := cpu.Step()
	if second.TStates != 4 || !cpu.Halted || cpu.PC != 2 {
		t.Fatalf("HALT step = %+v, PC=%04X halted=%v", second, cpu.PC, cpu.Halted)
	}
	third := cpu.Step()
	if third.TStates != 4 || cpu.PC != 2 || memory.reads != 2 {
		t.Fatalf("halt cycle fetched an opcode: result=%+v PC=%04X reads=%d", third, cpu.PC, memory.reads)
	}
}

func baseRegisterState(cpu *CPU) [7]byte {
	return [7]byte{cpu.A, cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L}
}

func baseOpcodeName(opcode byte) string {
	const hexadecimal = "0123456789ABCDEF"
	return "0x" + string([]byte{hexadecimal[opcode>>4], hexadecimal[opcode&0x0F]})
}

func baseRegisterForCode(registers [7]byte, code byte) byte {
	switch code {
	case 0:
		return registers[1]
	case 1:
		return registers[2]
	case 2:
		return registers[3]
	case 3:
		return registers[4]
	case 4:
		return registers[5]
	case 5:
		return registers[6]
	default:
		return registers[0]
	}
}

func expectedBaseALU(operation, accumulator, operand, initialFlags byte) (byte, byte) {
	carry := byte(0)
	if initialFlags&oracleFlagC != 0 {
		carry = 1
	}
	switch operation {
	case 0, 1:
		if operation == 0 {
			carry = 0
		}
		sum := uint16(accumulator) + uint16(operand) + uint16(carry)
		result := byte(sum)
		flags := oracleSZ53Parity(result) &^ oracleFlagPV
		if (accumulator^operand^result)&0x10 != 0 {
			flags |= oracleFlagH
		}
		if (^(accumulator ^ operand) & (accumulator ^ result) & 0x80) != 0 {
			flags |= oracleFlagPV
		}
		if sum > 0xFF {
			flags |= oracleFlagC
		}
		return result, flags
	case 2, 3, 7:
		if operation == 2 || operation == 7 {
			carry = 0
		}
		difference := int(accumulator) - int(operand) - int(carry)
		result := byte(difference)
		flags := oracleSZ53Parity(result)&^oracleFlagPV | oracleFlagN
		if (accumulator^operand^result)&0x10 != 0 {
			flags |= oracleFlagH
		}
		if ((accumulator ^ operand) & (accumulator ^ result) & 0x80) != 0 {
			flags |= oracleFlagPV
		}
		if difference < 0 {
			flags |= oracleFlagC
		}
		if operation == 7 {
			flags = flags&^(oracleFlagX|oracleFlagY) | operand&(oracleFlagX|oracleFlagY)
			return accumulator, flags
		}
		return result, flags
	case 4:
		result := accumulator & operand
		return result, oracleSZ53Parity(result) | oracleFlagH
	case 5:
		result := accumulator ^ operand
		return result, oracleSZ53Parity(result)
	default:
		result := accumulator | operand
		return result, oracleSZ53Parity(result)
	}
}

func assertBaseMemoryTrace(t *testing.T, memory *testMemory, reads []uint16, writes []uint16, values []byte) {
	t.Helper()
	if memory.reads != len(reads) || len(memory.readAddrs) != len(reads) {
		t.Fatalf("memory reads=%d at %v, want %d at %v", memory.reads, memory.readAddrs, len(reads), reads)
	}
	for index := range reads {
		if memory.readAddrs[index] != reads[index] {
			t.Fatalf("memory read addresses=%v, want %v", memory.readAddrs, reads)
		}
	}
	if memory.writes != len(writes) || len(memory.writeAddrs) != len(writes) || len(memory.writeValues) != len(values) {
		t.Fatalf("memory writes=%d addresses=%v values=%v, want addresses=%v values=%v", memory.writes, memory.writeAddrs, memory.writeValues, writes, values)
	}
	for index := range writes {
		if memory.writeAddrs[index] != writes[index] || memory.writeValues[index] != values[index] {
			t.Fatalf("memory write trace addresses=%v values=%v, want addresses=%v values=%v", memory.writeAddrs, memory.writeValues, writes, values)
		}
	}
}

func clearBaseMemoryTrace(memory *testMemory) {
	memory.reads = 0
	memory.readAddrs = memory.readAddrs[:0]
	memory.writes = 0
	memory.writeAddrs = memory.writeAddrs[:0]
	memory.writeValues = memory.writeValues[:0]
	if memory.transactions != nil {
		*memory.transactions = (*memory.transactions)[:0]
	}
}

func TestBaseLDAndHALTOpcodesAgainstOracle(t *testing.T) {
	cpu, memory, _ := newTestCPU()
	const hlAddress uint16 = 0x5A6B
	const memoryMarker byte = 0xC7
	const initialFlags byte = 0xD5

	for opcode := 0x40; opcode <= 0x7F; opcode++ {
		byteOpcode := byte(opcode)
		t.Run(baseOpcodeName(byteOpcode), func(t *testing.T) {
			cpu.Reset()
			clearBaseMemoryTrace(memory)
			memory.data[0] = byteOpcode
			memory.data[hlAddress] = memoryMarker
			cpu.A, cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L = 0x17, 0x28, 0x39, 0x4A, 0x5B, byte(hlAddress>>8), byte(hlAddress&0xFF)
			cpu.F = initialFlags
			before := baseRegisterState(cpu)
			wantRegisters := before
			wantReads := []uint16{0}
			var wantWrites []uint16
			var wantWriteValues []byte
			wantHalted := byteOpcode == 0x76

			if !wantHalted {
				destination, source := (byteOpcode>>3)&7, byteOpcode&7
				value := memoryMarker
				if source == 6 {
					wantReads = append(wantReads, hlAddress)
				} else {
					value = baseRegisterForCode(before, source)
				}
				if destination == 6 {
					wantWrites = append(wantWrites, hlAddress)
					wantWriteValues = append(wantWriteValues, value)
				} else {
					switch destination {
					case 0:
						wantRegisters[1] = value
					case 1:
						wantRegisters[2] = value
					case 2:
						wantRegisters[3] = value
					case 3:
						wantRegisters[4] = value
					case 4:
						wantRegisters[5] = value
					case 5:
						wantRegisters[6] = value
					case 7:
						wantRegisters[0] = value
					}
				}
			}

			result := cpu.Step()
			wantCycles := uint32(4)
			if !wantHalted && (((byteOpcode>>3)&7 == 6) || (byteOpcode&7 == 6)) {
				wantCycles = 7
			}
			if result.TStates != wantCycles || result.MachineTicks != wantCycles*3 || cpu.PC != 1 {
				t.Fatalf("Step=%+v PC=%04X, want %d T-states / PC=0001", result, cpu.PC, wantCycles)
			}
			if got := baseRegisterState(cpu); got != wantRegisters || cpu.F != initialFlags || cpu.Halted != wantHalted {
				t.Fatalf("registers=%02X F=%02X halted=%v, want registers=%02X F=%02X halted=%v", got, cpu.F, cpu.Halted, wantRegisters, initialFlags, wantHalted)
			}
			assertBaseMemoryTrace(t, memory, wantReads, wantWrites, wantWriteValues)
			if len(wantWrites) == 0 && memory.data[hlAddress] != memoryMarker {
				t.Fatalf("HL marker changed to %02X without a write", memory.data[hlAddress])
			}
		})
	}
}

type lowerBaseState struct {
	registers [16]byte
	pc        uint16
	sp        uint16
}

type lowerBaseExpected struct {
	state       lowerBaseState
	reads       []uint16
	writes      []uint16
	writeValues []byte
	cycles      uint32
}

func snapshotLowerBase(cpu *CPU) lowerBaseState {
	return lowerBaseState{
		registers: [16]byte{
			cpu.A, cpu.F, cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L,
			cpu.AAlt, cpu.FAlt, cpu.BAlt, cpu.CAlt, cpu.DAlt, cpu.EAlt, cpu.HAlt, cpu.LAlt,
		},
		pc: cpu.PC,
		sp: cpu.SP,
	}
}

func lowerBasePair(state lowerBaseState, pair byte) uint16 {
	switch pair {
	case 0:
		return uint16(state.registers[2])<<8 | uint16(state.registers[3])
	case 1:
		return uint16(state.registers[4])<<8 | uint16(state.registers[5])
	case 2:
		return uint16(state.registers[6])<<8 | uint16(state.registers[7])
	default:
		return state.sp
	}
}

func setLowerBasePair(state *lowerBaseState, pair byte, value uint16) {
	switch pair {
	case 0:
		state.registers[2], state.registers[3] = byte(value>>8), byte(value)
	case 1:
		state.registers[4], state.registers[5] = byte(value>>8), byte(value)
	case 2:
		state.registers[6], state.registers[7] = byte(value>>8), byte(value)
	default:
		state.sp = value
	}
}

func lowerBaseRegister(state lowerBaseState, code byte) byte {
	registerIndexes := [8]int{2, 3, 4, 5, 6, 7, -1, 0}
	return state.registers[registerIndexes[code]]
}

func setLowerBaseRegister(state *lowerBaseState, code byte, value byte) {
	registerIndexes := [8]int{2, 3, 4, 5, 6, 7, -1, 0}
	if code != 6 {
		state.registers[registerIndexes[code]] = value
	}
}

func lowerBaseCondition(flags, condition byte) bool {
	switch condition {
	case 0:
		return flags&oracleFlagZ == 0
	case 1:
		return flags&oracleFlagZ != 0
	case 2:
		return flags&oracleFlagC == 0
	case 3:
		return flags&oracleFlagC != 0
	case 4:
		return flags&oracleFlagPV == 0
	case 5:
		return flags&oracleFlagPV != 0
	case 6:
		return flags&oracleFlagS == 0
	default:
		return flags&oracleFlagS != 0
	}
}

func expectedLowerBase(opcode byte, before lowerBaseState, memory *testMemory) lowerBaseExpected {
	expected := lowerBaseExpected{state: before, reads: []uint16{before.pc}}
	sequentialPC := before.pc + 1
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	pair, q := y>>1, y&1

	readImmediateByte := func() byte {
		address := sequentialPC
		expected.reads = append(expected.reads, address)
		value := memory.data[address]
		sequentialPC++
		return value
	}
	readImmediateWord := func() uint16 {
		low := uint16(readImmediateByte())
		high := uint16(readImmediateByte())
		return low | high<<8
	}

	if x == 0 {
		switch z {
		case 0:
			switch y {
			case 0:
				expected.cycles = 4
			case 1:
				expected.state.registers[0], expected.state.registers[8] = before.registers[8], before.registers[0]
				expected.state.registers[1], expected.state.registers[9] = before.registers[9], before.registers[1]
				expected.cycles = 4
			case 2:
				displacement := int8(readImmediateByte())
				expected.state.registers[2]--
				if expected.state.registers[2] != 0 {
					sequentialPC = uint16(int32(sequentialPC) + int32(displacement))
					expected.cycles = 13
				} else {
					expected.cycles = 8
				}
			default:
				displacement := int8(readImmediateByte())
				taken := y == 3 || lowerBaseCondition(before.registers[1], y-4)
				if taken {
					sequentialPC = uint16(int32(sequentialPC) + int32(displacement))
				}
				if y == 3 || taken {
					expected.cycles = 12
				} else {
					expected.cycles = 7
				}
			}
		case 1:
			if q == 0 {
				setLowerBasePair(&expected.state, pair, readImmediateWord())
				expected.cycles = 10
			} else {
				left := lowerBasePair(before, 2)
				right := lowerBasePair(before, pair)
				sum := uint32(left) + uint32(right)
				result := uint16(sum)
				flags := before.registers[1] & (oracleFlagS | oracleFlagZ | oracleFlagPV)
				flags |= byte(result>>8) & (oracleFlagX | oracleFlagY)
				if (left&0x0FFF)+(right&0x0FFF) > 0x0FFF {
					flags |= oracleFlagH
				}
				if sum > 0xFFFF {
					flags |= oracleFlagC
				}
				expected.state.registers[1] = flags
				setLowerBasePair(&expected.state, 2, result)
				expected.cycles = 11
			}
		case 2:
			if pair < 2 {
				address := lowerBasePair(before, pair)
				if q == 0 {
					expected.writes = append(expected.writes, address)
					expected.writeValues = append(expected.writeValues, before.registers[0])
				} else {
					expected.reads = append(expected.reads, address)
					expected.state.registers[0] = memory.data[address]
				}
			} else {
				address := readImmediateWord()
				if pair == 2 {
					if q == 0 {
						value := lowerBasePair(before, 2)
						expected.writes = append(expected.writes, address, address+1)
						expected.writeValues = append(expected.writeValues, byte(value), byte(value>>8))
					} else {
						lowAddress, highAddress := address, address+1
						expected.reads = append(expected.reads, lowAddress, highAddress)
						value := uint16(memory.data[lowAddress]) | uint16(memory.data[highAddress])<<8
						setLowerBasePair(&expected.state, 2, value)
					}
				} else if q == 0 {
					expected.writes = append(expected.writes, address)
					expected.writeValues = append(expected.writeValues, before.registers[0])
				} else {
					expected.reads = append(expected.reads, address)
					expected.state.registers[0] = memory.data[address]
				}
			}
			expected.cycles = 7
			if pair >= 2 {
				expected.cycles = 13
				if pair == 2 {
					expected.cycles = 16
				}
			}
		case 3:
			value := lowerBasePair(before, pair)
			if q == 0 {
				value++
			} else {
				value--
			}
			setLowerBasePair(&expected.state, pair, value)
			expected.cycles = 6
		case 4, 5:
			address := lowerBasePair(before, 2)
			value := byte(0)
			if y == 6 {
				expected.reads = append(expected.reads, address)
				value = memory.data[address]
			} else {
				value = lowerBaseRegister(before, y)
			}
			oldValue := value
			if z == 4 {
				value++
			} else {
				value--
			}
			flags := before.registers[1] & oracleFlagC
			flags |= oracleSZ53Parity(value) &^ oracleFlagPV
			if z == 5 {
				flags |= oracleFlagN
				if oldValue == 0x80 {
					flags |= oracleFlagPV
				}
				if oldValue&0x0F == 0 {
					flags |= oracleFlagH
				}
			} else {
				if oldValue == 0x7F {
					flags |= oracleFlagPV
				}
				if oldValue&0x0F == 0x0F {
					flags |= oracleFlagH
				}
			}
			expected.state.registers[1] = flags
			if y == 6 {
				expected.writes = append(expected.writes, address)
				expected.writeValues = append(expected.writeValues, value)
			} else {
				setLowerBaseRegister(&expected.state, y, value)
			}
			expected.cycles = 4
			if y == 6 {
				expected.cycles = 11
			}
		case 6:
			value := readImmediateByte()
			if y == 6 {
				address := lowerBasePair(before, 2)
				expected.writes = append(expected.writes, address)
				expected.writeValues = append(expected.writeValues, value)
				expected.cycles = 10
			} else {
				setLowerBaseRegister(&expected.state, y, value)
				expected.cycles = 7
			}
		case 7:
			a, flags := before.registers[0], before.registers[1]
			carry := byte(0)
			switch y {
			case 0:
				carry = a >> 7
				a = a<<1 | carry
			case 1:
				carry = a & 1
				a = a>>1 | carry<<7
			case 2:
				carry = a >> 7
				a = a<<1 | (flags & oracleFlagC)
			case 3:
				carry = a & 1
				a = a>>1 | (flags&oracleFlagC)<<7
			case 4:
				correction := byte(0)
				newCarry := flags&oracleFlagC != 0
				if flags&oracleFlagH != 0 || (flags&oracleFlagN == 0 && a&0x0F > 9) {
					correction |= 0x06
				}
				if newCarry || (flags&oracleFlagN == 0 && a > 0x99) {
					correction |= 0x60
					newCarry = true
				}
				oldA := a
				if flags&oracleFlagN == 0 {
					a += correction
				} else {
					a -= correction
				}
				flags = flags & oracleFlagN
				flags |= oracleSZ53Parity(a)
				if (oldA^a)&0x10 != 0 {
					flags |= oracleFlagH
				}
				if newCarry {
					flags |= oracleFlagC
				}
				expected.state.registers[0], expected.state.registers[1] = a, flags
				expected.cycles = 4
			case 5:
				a = ^a
				flags = (flags & (oracleFlagS | oracleFlagZ | oracleFlagPV | oracleFlagC)) | (a & (oracleFlagX | oracleFlagY)) | oracleFlagH | oracleFlagN
				expected.state.registers[0], expected.state.registers[1] = a, flags
				expected.cycles = 4
			case 6:
				flags = (flags & (oracleFlagS | oracleFlagZ | oracleFlagPV)) | (a & (oracleFlagX | oracleFlagY)) | oracleFlagC
				expected.state.registers[1] = flags
				expected.cycles = 4
			case 7:
				oldCarry := flags & oracleFlagC
				flags = (flags & (oracleFlagS | oracleFlagZ | oracleFlagPV)) | (a & (oracleFlagX | oracleFlagY))
				if oldCarry != 0 {
					flags |= oracleFlagH
				} else {
					flags |= oracleFlagC
				}
				expected.state.registers[1] = flags
				expected.cycles = 4
			}
			if y <= 3 {
				flags = (flags & (oracleFlagS | oracleFlagZ | oracleFlagPV)) | (a & (oracleFlagX | oracleFlagY)) | carry
				expected.state.registers[0], expected.state.registers[1] = a, flags
				expected.cycles = 4
			}
		}
	}
	expected.state.pc = sequentialPC
	return expected
}

func lowerBaseProfiles(opcode byte) []string {
	if opcode == 0x10 {
		return []string{"taken-positive", "not-taken-negative"}
	}
	if opcode == 0x18 {
		return []string{"positive", "negative-wrap"}
	}
	if opcode >= 0x20 && opcode <= 0x38 && opcode&7 == 0 {
		return []string{"taken-positive", "not-taken-negative"}
	}
	if opcode&0xCF == 0x09 {
		return []string{"half-carry", "carry-overflow"}
	}
	if opcode&0xC7 == 0x03 || opcode&0xC7 == 0x0B {
		return []string{"default", "boundary"}
	}
	if opcode&0xC7 == 0x04 || opcode&0xC7 == 0x05 {
		return []string{"overflow", "half-carry", "byte-wrap"}
	}
	if opcode&0xC7 == 0x07 {
		return []string{"default", "carry-edge"}
	}
	if opcode == 0x27 {
		return []string{"add-low", "add-high", "add-both-carry", "subtract-half", "subtract-carry"}
	}
	if opcode == 0x3F {
		return []string{"carry-set", "carry-clear"}
	}
	return []string{"default"}
}

func seedLowerBaseCase(cpu *CPU, memory *testMemory, opcode byte, profile string) {
	cpu.PC, cpu.SP = 0x4000, 0x9ABC
	cpu.A, cpu.F, cpu.B, cpu.C = 0x53, 0xD5, 0x21, 0x43
	cpu.D, cpu.E, cpu.H, cpu.L = 0x65, 0x87, 0x30, 0x80
	cpu.AAlt, cpu.FAlt, cpu.BAlt, cpu.CAlt = 0xA1, 0xB2, 0xC3, 0xD4
	cpu.DAlt, cpu.EAlt, cpu.HAlt, cpu.LAlt = 0xE5, 0xF6, 0x17, 0x28
	memory.data[cpu.PC] = opcode
	memory.data[cpu.PC+1], memory.data[cpu.PC+2] = 0x34, 0x12
	memory.data[0x3080] = 0x6D
	memory.data[0x1234], memory.data[0x1235] = 0x9A, 0xBC
	memory.data[0xFFFF], memory.data[0] = 0x12, 0x34

	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	if x != 0 {
		return
	}
	switch {
	case z == 0 && y == 2:
		if profile == "taken-positive" {
			cpu.B = 2
			memory.data[cpu.PC+1] = 0x05
		} else {
			cpu.B = 1
			cpu.PC = 0xFFFE
			memory.data[cpu.PC], memory.data[cpu.PC+1] = opcode, 0x80
		}
	case z == 0 && y == 3:
		if profile == "negative-wrap" {
			cpu.PC = 0xFFFE
			memory.data[cpu.PC], memory.data[cpu.PC+1] = opcode, 0xFE
		} else {
			memory.data[cpu.PC+1] = 0x05
		}
	case z == 0 && y >= 4:
		condition := y - 4
		taken := profile == "taken-positive"
		cpu.F = 0x2A
		conditionMask := [8]byte{oracleFlagZ, oracleFlagZ, oracleFlagC, oracleFlagC, oracleFlagPV, oracleFlagPV, oracleFlagS, oracleFlagS}[condition]
		if taken == (condition == 1 || condition == 3 || condition == 5 || condition == 7) {
			cpu.F |= conditionMask
		}
		if taken {
			memory.data[cpu.PC+1] = 0x05
		} else {
			cpu.PC = 0xFFFE
			memory.data[cpu.PC], memory.data[cpu.PC+1] = opcode, 0x80
		}
	case z == 1 && y&1 == 0:
		memory.data[cpu.PC+1], memory.data[cpu.PC+2] = 0xEF, 0xBE
		if opcode == 0x01 {
			cpu.PC = 0xFFFE
			memory.data[cpu.PC], memory.data[cpu.PC+1], memory.data[0] = opcode, 0xEF, 0xBE
		}
	case z == 1 && y&1 == 1:
		if profile == "half-carry" {
			cpu.H, cpu.L = 0x0F, 0xFF
			switch y >> 1 {
			case 0:
				cpu.B, cpu.C = 0, 1
			case 1:
				cpu.D, cpu.E = 0, 1
			case 3:
				cpu.SP = 1
			}
		} else {
			cpu.H, cpu.L = 0xFF, 0xFF
			switch y >> 1 {
			case 0:
				cpu.B, cpu.C = 0, 1
			case 1:
				cpu.D, cpu.E = 0, 1
			case 3:
				cpu.SP = 1
			}
		}
	case z == 2 && y>>1 < 2:
		if y>>1 == 0 {
			cpu.B, cpu.C = 0xFF, 0xFF
		} else {
			cpu.D, cpu.E = 0xFF, 0xFF
		}
	case z == 2 && y>>1 >= 2:
		memory.data[cpu.PC+1], memory.data[cpu.PC+2] = 0xFF, 0xFF
	case z == 3:
		pair := y >> 1
		value := uint16(0x5678)
		if y&1 == 0 {
			value = 0xFFFF
		} else if profile == "boundary" {
			value = 0
		}
		if pair == 0 {
			cpu.B, cpu.C = byte(value>>8), byte(value)
		} else if pair == 1 {
			cpu.D, cpu.E = byte(value>>8), byte(value)
		} else if pair == 2 {
			cpu.H, cpu.L = byte(value>>8), byte(value)
		} else {
			cpu.SP = value
		}
	case z == 4 || z == 5:
		value := byte(0x41)
		switch profile {
		case "overflow":
			if z == 4 {
				value = 0x7F
			} else {
				value = 0x80
			}
		case "half-carry":
			if z == 4 {
				value = 0x0F
			} else {
				value = 0x10
			}
		case "byte-wrap":
			if z == 4 {
				value = 0xFF
			} else {
				value = 0x00
			}
		}
		if y == 6 {
			memory.data[0x3080] = value
		} else {
			setCPUBaseRegister(cpu, y, value)
		}
	case z == 6:
		memory.data[cpu.PC+1] = 0xA6
	case z == 7 && y == 4:
		switch profile {
		case "add-low":
			cpu.A, cpu.F = 0x0A, 0
		case "add-high":
			cpu.A, cpu.F = 0x9A, 0
		case "add-both-carry":
			cpu.A, cpu.F = 0x9F, oracleFlagC
		case "subtract-half":
			cpu.A, cpu.F = 0x10, oracleFlagN|oracleFlagH
		case "subtract-carry":
			cpu.A, cpu.F = 0x00, oracleFlagN|oracleFlagC
		}
	case z == 7 && y <= 3 && profile == "carry-edge":
		cpu.A, cpu.F = 0x81, 0xA8
	case z == 7 && y == 7 && profile == "carry-clear":
		cpu.F = 0xD4
	}
}

func setCPUBaseRegister(cpu *CPU, code byte, value byte) {
	switch code {
	case 0:
		cpu.B = value
	case 1:
		cpu.C = value
	case 2:
		cpu.D = value
	case 3:
		cpu.E = value
	case 4:
		cpu.H = value
	case 5:
		cpu.L = value
	case 7:
		cpu.A = value
	}
}

func TestBaseLowerOpcodesAgainstOracle(t *testing.T) {
	cpu, memory, _ := newTestCPU()
	for opcode := 0; opcode <= 0x3F; opcode++ {
		byteOpcode := byte(opcode)
		for _, profile := range lowerBaseProfiles(byteOpcode) {
			profile := profile
			t.Run(baseOpcodeName(byteOpcode)+"/"+profile, func(t *testing.T) {
				cpu.Reset()
				clearBaseMemoryTrace(memory)
				seedLowerBaseCase(cpu, memory, byteOpcode, profile)
				before := snapshotLowerBase(cpu)
				want := expectedLowerBase(byteOpcode, before, memory)

				result := cpu.Step()
				if result.TStates != want.cycles || result.MachineTicks != want.cycles*3 || result.TotalTStates != uint64(want.cycles) {
					t.Fatalf("Step=%+v, want %d T-states / %d ticks", result, want.cycles, want.cycles*3)
				}
				got := snapshotLowerBase(cpu)
				if got.registers != want.state.registers || got.pc != want.state.pc || got.sp != want.state.sp || cpu.Halted {
					t.Fatalf("state=%+v halted=%v, want registers=%02X PC=%04X SP=%04X", got, cpu.Halted, want.state.registers, want.state.pc, want.state.sp)
				}
				assertBaseMemoryTrace(t, memory, want.reads, want.writes, want.writeValues)
			})
		}
	}
}

func TestBaseALUOpcodesAgainstOracle(t *testing.T) {
	profiles := []struct {
		name   string
		acc    byte
		b, c   byte
		d, e   byte
		flags  byte
		marker byte
	}{
		{name: "distinct-registers", acc: 0x17, b: 0x28, c: 0x39, d: 0x4A, e: 0x5B, flags: 0xD4, marker: 0xC7},
		{name: "add-overflow", acc: 0x7F, b: 0x01, c: 0x02, d: 0x03, e: 0x04, flags: 0x01, marker: 0x9E},
		{name: "subtract-sign", acc: 0x80, b: 0x01, c: 0x02, d: 0x03, e: 0x04, flags: 0x00, marker: 0xA5},
		{name: "zero-and-borrow", acc: 0x00, b: 0xFF, c: 0xFE, d: 0xFD, e: 0xFC, flags: 0xFF, marker: 0xF1},
	}
	cpu, memory, _ := newTestCPU()
	const hlAddress uint16 = 0x5A6B

	for operation := byte(0); operation < 8; operation++ {
		for source := byte(0); source < 8; source++ {
			for _, profile := range profiles {
				profile := profile
				opcode := byte(0x80) | operation<<3 | source
				t.Run(baseOpcodeName(opcode)+"/"+profile.name, func(t *testing.T) {
					cpu.Reset()
					clearBaseMemoryTrace(memory)
					memory.data[0] = opcode
					memory.data[hlAddress] = profile.marker
					cpu.A, cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L = profile.acc, profile.b, profile.c, profile.d, profile.e, byte(hlAddress>>8), byte(hlAddress&0xFF)
					cpu.F = profile.flags
					before := baseRegisterState(cpu)
					operand := profile.marker
					reads := []uint16{0}
					if source == 6 {
						reads = append(reads, hlAddress)
					} else {
						operand = baseRegisterForCode(before, source)
					}
					wantA, wantFlags := expectedBaseALU(operation, profile.acc, operand, profile.flags)
					wantRegisters := before
					wantRegisters[0] = wantA

					result := cpu.Step()
					wantCycles := uint32(4)
					if source == 6 {
						wantCycles = 7
					}
					if result.TStates != wantCycles || result.MachineTicks != wantCycles*3 || cpu.PC != 1 {
						t.Fatalf("Step=%+v PC=%04X, want %d T-states / PC=0001", result, cpu.PC, wantCycles)
					}
					if got := baseRegisterState(cpu); got != wantRegisters || cpu.F != wantFlags {
						t.Fatalf("registers=%02X F=%02X, want registers=%02X F=%02X (op=%d source=%d A=%02X operand=%02X initialF=%02X)", got, cpu.F, wantRegisters, wantFlags, operation, source, profile.acc, operand, profile.flags)
					}
					assertBaseMemoryTrace(t, memory, reads, nil, nil)
					if memory.data[hlAddress] != profile.marker {
						t.Fatalf("ALU opcode changed HL marker from %02X to %02X", profile.marker, memory.data[hlAddress])
					}
				})
			}
		}
	}
}

type upperBaseState struct {
	registers [16]byte
	ix, iy    uint16
	pc, sp    uint16
	i, r, im  byte
	iff1      bool
	iff2      bool
	halted    bool
	irq       bool
	ack       byte
	eiDelay   uint8
}

type upperBaseExpected struct {
	state        upperBaseState
	transactions []testTransaction
	cycles       uint32
}

func snapshotUpperBase(cpu *CPU) upperBaseState {
	return upperBaseState{
		registers: [16]byte{
			cpu.A, cpu.F, cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L,
			cpu.AAlt, cpu.FAlt, cpu.BAlt, cpu.CAlt, cpu.DAlt, cpu.EAlt, cpu.HAlt, cpu.LAlt,
		},
		ix: cpu.IX, iy: cpu.IY, pc: cpu.PC, sp: cpu.SP, i: cpu.I, r: cpu.R, im: cpu.IM,
		iff1: cpu.IFF1, iff2: cpu.IFF2, halted: cpu.Halted, irq: cpu.IRQ,
		ack: cpu.AcknowledgeByte, eiDelay: cpu.eiDelay,
	}
}

func upperPair(state upperBaseState, pair byte) uint16 {
	indexes := [4]int{2, 4, 6, 0}
	index := indexes[pair]
	return uint16(state.registers[index])<<8 | uint16(state.registers[index+1])
}

func setUpperPair(state *upperBaseState, pair byte, value uint16) {
	indexes := [4]int{2, 4, 6, 0}
	index := indexes[pair]
	state.registers[index], state.registers[index+1] = byte(value>>8), byte(value)
}

func upperCondition(flags, condition byte) bool {
	flagMasks := [8]byte{oracleFlagZ, oracleFlagZ, oracleFlagC, oracleFlagC, oracleFlagPV, oracleFlagPV, oracleFlagS, oracleFlagS}
	setMeansTrue := [8]bool{false, true, false, true, false, true, false, true}
	set := flags&flagMasks[condition] != 0
	return set == setMeansTrue[condition]
}

func upperBaseOracle(opcode byte, before upperBaseState, memory *testMemory, ioRead byte) upperBaseExpected {
	want := upperBaseExpected{state: before, cycles: 4}
	pc := before.pc
	read := func(address uint16) byte {
		value := memory.data[address]
		want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'R', address: address, value: value})
		return value
	}
	write := func(address uint16, value byte) {
		want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'W', address: address, value: value})
	}
	fetchOpcode := func() byte {
		value := read(pc)
		pc++
		want.state.r = (want.state.r & 0x80) | ((want.state.r + 1) & 0x7F)
		return value
	}
	fetchByte := func() byte {
		value := read(pc)
		pc++
		return value
	}
	_ = fetchOpcode()
	pcChanged := false
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	pair, q := y>>1, y&1

	if x != 3 {
		want.state.pc = pc
		return want
	}
	switch z {
	case 0:
		taken := upperCondition(before.registers[1], y)
		if taken {
			low := uint16(read(before.sp))
			high := uint16(read(before.sp + 1))
			want.state.sp = before.sp + 2
			want.state.pc = low | high<<8
			pcChanged = true
			want.cycles = 11
		} else {
			want.cycles = 5
		}
	case 1:
		if q == 0 {
			low := uint16(read(before.sp))
			high := uint16(read(before.sp + 1))
			setUpperPair(&want.state, pair, low|high<<8)
			want.state.sp = before.sp + 2
			want.cycles = 10
		} else {
			switch pair {
			case 0:
				low := uint16(read(before.sp))
				high := uint16(read(before.sp + 1))
				want.state.pc = low | high<<8
				want.state.sp = before.sp + 2
				pcChanged = true
				want.cycles = 10
			case 1:
				for _, index := range []int{2, 4, 6} {
					want.state.registers[index], want.state.registers[index+8] = before.registers[index+8], before.registers[index]
					want.state.registers[index+1], want.state.registers[index+9] = before.registers[index+9], before.registers[index+1]
				}
			case 2:
				want.state.pc = upperPair(before, 2)
				pcChanged = true
			case 3:
				want.state.sp = upperPair(before, 2)
				want.cycles = 6
			}
		}
	case 2:
		low := uint16(fetchByte())
		high := uint16(fetchByte())
		target := low | high<<8
		if upperCondition(before.registers[1], y) {
			want.state.pc = target
			pcChanged = true
		}
		want.cycles = 10
	case 3:
		switch y {
		case 0:
			low := uint16(fetchByte())
			high := uint16(fetchByte())
			want.state.pc = low | high<<8
			pcChanged = true
			want.cycles = 10
		case 2:
			port := fetchByte()
			want.transactions = append(want.transactions, testTransaction{device: 'I', operation: 'W', address: uint16(port), value: before.registers[0]})
			want.cycles = 11
		case 3:
			port := fetchByte()
			want.state.registers[0] = ioRead
			want.transactions = append(want.transactions, testTransaction{device: 'I', operation: 'R', address: uint16(port), value: ioRead})
			want.cycles = 11
		case 4:
			low := uint16(read(before.sp))
			highAddress := before.sp + 1
			high := uint16(read(highAddress))
			oldHL := upperPair(before, 2)
			write(before.sp, byte(oldHL))
			write(highAddress, byte(oldHL>>8))
			setUpperPair(&want.state, 2, low|high<<8)
			want.cycles = 19
		case 5:
			de, hl := upperPair(before, 1), upperPair(before, 2)
			setUpperPair(&want.state, 1, hl)
			setUpperPair(&want.state, 2, de)
		case 6:
			want.state.iff1, want.state.iff2 = false, false
		case 7:
			want.state.iff1, want.state.iff2 = true, true
			want.state.eiDelay = 1
		}
	case 4:
		low := uint16(fetchByte())
		high := uint16(fetchByte())
		target := low | high<<8
		if upperCondition(before.registers[1], y) {
			returnAddress := pc
			want.state.sp = before.sp - 2
			write(want.state.sp+1, byte(returnAddress>>8))
			write(want.state.sp, byte(returnAddress))
			want.state.pc = target
			pcChanged = true
			want.cycles = 17
		} else {
			want.cycles = 10
		}
	case 5:
		if q == 0 {
			value := upperPair(before, pair)
			want.state.sp = before.sp - 2
			write(want.state.sp+1, byte(value>>8))
			write(want.state.sp, byte(value))
			want.cycles = 11
		} else if pair == 0 {
			low := uint16(fetchByte())
			high := uint16(fetchByte())
			returnAddress := pc
			want.state.sp = before.sp - 2
			write(want.state.sp+1, byte(returnAddress>>8))
			write(want.state.sp, byte(returnAddress))
			want.state.pc = low | high<<8
			pcChanged = true
			want.cycles = 17
		}
	case 6:
		operand := fetchByte()
		accumulator, flags := expectedBaseALU(y, before.registers[0], operand, before.registers[1])
		want.state.registers[0], want.state.registers[1] = accumulator, flags
		want.cycles = 7
	case 7:
		returnAddress := pc
		want.state.sp = before.sp - 2
		write(want.state.sp+1, byte(returnAddress>>8))
		write(want.state.sp, byte(returnAddress))
		want.state.pc = uint16(y) * 8
		pcChanged = true
		want.cycles = 11
	}
	if !pcChanged {
		want.state.pc = pc
	}
	return want
}

func conditionFlags(condition byte, taken bool) byte {
	flags := byte(oracleFlagX | oracleFlagN)
	conditionMask := [8]byte{oracleFlagZ, oracleFlagZ, oracleFlagC, oracleFlagC, oracleFlagPV, oracleFlagPV, oracleFlagS, oracleFlagS}[condition]
	setMeansTrue := [8]bool{false, true, false, true, false, true, false, true}[condition]
	if taken == setMeansTrue {
		flags |= conditionMask
	}
	return flags
}

func upperBaseProfiles(opcode byte) []string {
	x, z := opcode>>6, opcode&7
	if x == 3 && (z == 0 || z == 2 || z == 4) {
		profiles := []string{"taken", "not-taken"}
		if z == 2 || z == 4 {
			profiles = append(profiles, "fetch-wrap-taken")
		}
		return profiles
	}
	if x == 3 && z == 6 {
		return []string{"default", "carry-edge", "fetch-wrap"}
	}
	switch opcode {
	case 0xC1, 0xD1, 0xE1, 0xF1, 0xC5, 0xD5, 0xE5, 0xF5, 0xC9, 0xE3:
		return []string{"default", "stack-wrap"}
	case 0xC3, 0xD3, 0xDB:
		return []string{"default", "fetch-wrap"}
	case 0xCD:
		return []string{"default", "stack-wrap", "fetch-wrap"}
	}
	if x == 3 && z == 7 {
		return []string{"default", "stack-wrap"}
	}
	return []string{"distinct"}
}

func seedUpperBaseCase(cpu *CPU, memory *testMemory, io *testIO, opcode byte, profile string) {
	cpu.PC, cpu.SP = 0x4200, 0x9ABC
	cpu.A, cpu.F, cpu.B, cpu.C = 0x53, 0xD5, 0x21, 0x43
	cpu.D, cpu.E, cpu.H, cpu.L = 0x65, 0x87, 0x30, 0x80
	cpu.AAlt, cpu.FAlt, cpu.BAlt, cpu.CAlt = 0xA1, 0xB2, 0xC3, 0xD4
	cpu.DAlt, cpu.EAlt, cpu.HAlt, cpu.LAlt = 0xE5, 0xF6, 0x17, 0x28
	cpu.IX, cpu.IY, cpu.I, cpu.R, cpu.IM = 0x1357, 0x2468, 0x39, 0xFC, 2
	cpu.IFF1, cpu.IFF2, cpu.IRQ, cpu.AcknowledgeByte = true, false, false, 0x6E
	io.readValue = 0xA6
	memory.data[cpu.PC] = opcode
	memory.data[cpu.PC+1], memory.data[cpu.PC+2] = 0xED, 0xBE
	memory.data[0x9ABC], memory.data[0x9ABD] = 0x6D, 0xA9
	if profile == "taken" || profile == "not-taken" || profile == "fetch-wrap-taken" {
		condition := (opcode >> 3) & 7
		cpu.F = conditionFlags(condition, profile != "not-taken")
	}
	if profile == "stack-wrap" {
		cpu.SP = 0xFFFF
		memory.data[0xFFFF], memory.data[0] = 0x6D, 0xA9
		if opcode&0xCF == 0xC5 || opcode&0xC7 == 0xC7 || opcode == 0xCD {
			cpu.SP = 1
		}
	}
	if profile == "taken" || profile == "fetch-wrap-taken" {
		if opcode&7 == 0 {
			cpu.SP = 0xFFFF
		} else if opcode&7 == 4 {
			cpu.SP = 1
		}
	}
	if profile == "fetch-wrap" || profile == "fetch-wrap-taken" {
		cpu.PC = 0xFFFE
		memory.data[0xFFFE], memory.data[0xFFFF], memory.data[0] = opcode, 0xED, 0xBE
	}
	if profile == "carry-edge" {
		cpu.A, cpu.F = 0x7F, oracleFlagC
		memory.data[cpu.PC+1] = 0x01
	}
	if opcode == 0xD3 || opcode == 0xDB {
		memory.data[cpu.PC+1] = 0xE4
	}
	if opcode == 0xC9 || opcode == 0xE3 || opcode&0xCF == 0xC1 || opcode&7 == 0 && profile == "taken" || opcode&7 == 0 && profile == "fetch-wrap-taken" {
		memory.data[cpu.SP], memory.data[cpu.SP+1] = 0x6D, 0xA9
	}
}

func TestBaseUpperOpcodesAgainstOracle(t *testing.T) {
	cpu, memory, io := newTestCPU()
	for opcodeValue := 0xC0; opcodeValue <= 0xFF; opcodeValue++ {
		opcode := byte(opcodeValue)
		if opcode == 0xCB || opcode == 0xDD || opcode == 0xED || opcode == 0xFD {
			continue
		}
		for _, profile := range upperBaseProfiles(opcode) {
			profile := profile
			t.Run(baseOpcodeName(opcode)+"/"+profile, func(t *testing.T) {
				cpu.Reset()
				clearBaseMemoryTrace(memory)
				io.reads = io.reads[:0]
				io.writes = io.writes[:0]
				seedUpperBaseCase(cpu, memory, io, opcode, profile)
				before := snapshotUpperBase(cpu)
				want := upperBaseOracle(opcode, before, memory, io.readValue)

				result := cpu.Step()
				if result.TStates != want.cycles || result.MachineTicks != want.cycles*3 || result.TotalTStates != uint64(want.cycles) {
					t.Fatalf("Step=%+v, want %d T-states / %d ticks", result, want.cycles, want.cycles*3)
				}
				if got := snapshotUpperBase(cpu); got != want.state {
					t.Fatalf("state=%+v, want %+v", got, want.state)
				}
				if got := *memory.transactions; len(got) != len(want.transactions) {
					t.Fatalf("transactions=%+v, want %+v", got, want.transactions)
				} else {
					for index := range got {
						if got[index] != want.transactions[index] {
							t.Fatalf("transactions=%+v, want %+v", got, want.transactions)
						}
					}
				}
				if opcode == 0xD3 {
					if len(io.writes) != 1 || io.writes[0] != [2]byte{0xE4, before.registers[0]} || len(io.reads) != 0 {
						t.Fatalf("I/O writes=%v reads=%v, want one OUT to E4", io.writes, io.reads)
					}
				} else if opcode == 0xDB {
					if len(io.reads) != 1 || io.reads[0] != 0xE4 || len(io.writes) != 0 {
						t.Fatalf("I/O reads=%v writes=%v, want one IN from E4", io.reads, io.writes)
					}
				} else if len(io.reads) != 0 || len(io.writes) != 0 {
					t.Fatalf("unexpected I/O reads=%v writes=%v", io.reads, io.writes)
				}
			})
		}
	}
}

func TestBaseUpperPrefixDispatchAndUndefinedED(t *testing.T) {
	tests := []struct {
		name      string
		program   []byte
		cycles    uint32
		wantPC    uint16
		wantB     byte
		wantFlags byte
	}{
		{name: "CB-register-op", program: []byte{0xCB, 0x00}, cycles: 8, wantPC: 2, wantB: 0x03, wantFlags: oracleFlagPV | oracleFlagC},
		{name: "DD-ignored-prefix", program: []byte{0xDD, 0x00}, cycles: 8, wantPC: 2, wantB: 0x81, wantFlags: 0xD5},
		{name: "FD-ignored-prefix", program: []byte{0xFD, 0x00}, cycles: 8, wantPC: 2, wantB: 0x81, wantFlags: 0xD5},
		{name: "ED-undefined-noop", program: []byte{0xED, 0x00}, cycles: 8, wantPC: 2, wantB: 0x81, wantFlags: 0xD5},
		{name: "ED-another-undefined-noop", program: []byte{0xED, 0xFF}, cycles: 8, wantPC: 2, wantB: 0x81, wantFlags: 0xD5},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cpu, memory, _ := newTestCPU(test.program...)
			cpu.B, cpu.F, cpu.R = 0x81, 0xD5, 0xFC
			cpu.SP, cpu.IX, cpu.IY = 0x9ABC, 0x1357, 0x2468
			before := snapshotUpperBase(cpu)
			result := cpu.Step()
			if result.TStates != test.cycles || result.MachineTicks != test.cycles*3 || cpu.PC != test.wantPC || cpu.B != test.wantB || cpu.F != test.wantFlags {
				t.Fatalf("Step=%+v PC=%04X B=%02X F=%02X, want %d T PC=%04X B=%02X F=%02X", result, cpu.PC, cpu.B, cpu.F, test.cycles, test.wantPC, test.wantB, test.wantFlags)
			}
			wantState := before
			wantState.pc, wantState.r = test.wantPC, 0xFE
			if test.program[0] == 0xCB {
				wantState.registers[2], wantState.registers[1] = test.wantB, test.wantFlags
			}
			if got := snapshotUpperBase(cpu); got != wantState {
				t.Fatalf("state=%+v, want %+v", got, wantState)
			}
			if len(memory.readAddrs) != 2 || memory.readAddrs[0] != 0 || memory.readAddrs[1] != 1 || memory.writes != 0 {
				t.Fatalf("memory reads=%v writes=%v, want ordered prefix/suffix reads only", memory.readAddrs, memory.writeAddrs)
			}
		})
	}
}

func (cpu *CPU) AltResetForTest() {
	cpu.AAlt, cpu.FAlt, cpu.BAlt, cpu.CAlt = 5, 6, 7, 8
	cpu.DAlt, cpu.EAlt, cpu.HAlt, cpu.LAlt = 9, 10, 11, 12
}

func TestEveryOpcodeMapDispatchesDeterministically(t *testing.T) {
	for opcode := 0; opcode < 256; opcode++ {
		t.Run("base", func(t *testing.T) {
			program := []byte{byte(opcode), 0, 0, 0, 0}
			cpu, _, _ := newTestCPU(program...)
			cpu.SP, cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L = 0x9000, 1, 2, 3, 4, 0x40, 0
			cpu.IX, cpu.IY = 0x4000, 0x5000
			if result := cpu.Step(); result.TStates == 0 {
				t.Fatalf("opcode %02X reported zero cycles", opcode)
			}
		})
		for _, mapName := range []string{"CB", "ED", "DD", "FD", "DDCB", "FDCB"} {
			mapName, opcode := mapName, opcode
			t.Run(mapName, func(t *testing.T) {
				program := []byte{0, byte(opcode), 0, 0, 0, 0}
				switch mapName {
				case "CB", "ED":
					program = []byte{map[bool]byte{true: 0xCB, false: 0xED}[mapName == "CB"], byte(opcode), 0, 0, 0}
				case "DD":
					program = []byte{0xDD, byte(opcode), 0, 0, 0}
				case "FD":
					program = []byte{0xFD, byte(opcode), 0, 0, 0}
				case "DDCB":
					program = []byte{0xDD, 0xCB, 0, byte(opcode), 0}
				case "FDCB":
					program = []byte{0xFD, 0xCB, 0, byte(opcode), 0}
				}
				cpu, _, _ := newTestCPU(program...)
				cpu.SP, cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L = 0x9000, 1, 2, 3, 4, 0x40, 0
				cpu.IX, cpu.IY = 0x4000, 0x5000
				cpu.Memory.(*testMemory).data[0x4000] = 0x81
				cpu.Memory.(*testMemory).data[0x5000] = 0x81
				if result := cpu.Step(); result.TStates == 0 {
					t.Fatalf("opcode %02X reported zero cycles", opcode)
				}
			})
		}
	}
}

func TestArithmeticFlagsAndConditionalTiming(t *testing.T) {
	cpu, _, _ := newTestCPU(0x3E, 0x7F, 0xC6, 0x01, 0x20, 0x02)
	cpu.Step()
	cpu.Step()
	if cpu.A != 0x80 || cpu.F != flagS|flagH|flagPV {
		t.Fatalf("ADD A,1 result A=%02X F=%02X", cpu.A, cpu.F)
	}
	taken := cpu.Step()
	if taken.TStates != 12 || cpu.PC != 8 {
		t.Fatalf("JR NZ taken = %+v, PC=%04X", taken, cpu.PC)
	}
	cpu, _, _ = newTestCPU(0x28, 0x02)
	notTaken := cpu.Step()
	if notTaken.TStates != 7 || cpu.PC != 2 {
		t.Fatalf("JR Z not taken = %+v, PC=%04X", notTaken, cpu.PC)
	}
}

func TestIndexedDisplacementAndIndexedCB(t *testing.T) {
	cpu, memory, _ := newTestCPU(0xDD, 0x36, 0x80, 0xA5)
	cpu.IX = 0x0080
	result := cpu.Step()
	if result.TStates != 19 || cpu.PC != 4 || memory.data[0] != 0xA5 {
		t.Fatalf("LD (IX-128),n = %+v PC=%04X value=%02X", result, cpu.PC, memory.data[0])
	}

	cpu, memory, _ = newTestCPU(0xDD, 0xCB, 0xFF, 0x00)
	cpu.IX = 0x0100
	memory.data[0x00FF] = 0x80
	result = cpu.Step()
	if result.TStates != 23 || cpu.B != 1 || memory.data[0x00FF] != 1 || cpu.PC != 4 {
		t.Fatalf("RLC (IX-1),B = %+v B=%02X memory=%02X PC=%04X", result, cpu.B, memory.data[0x00FF], cpu.PC)
	}

	cpu, memory, _ = newTestCPU(0xFD, 0xCB, 0x01, 0x46)
	cpu.IY = 0x2000
	memory.data[0x2001] = 0x08
	result = cpu.Step()
	if result.TStates != 20 || cpu.F&flagZ == 0 || cpu.F&flagY == 0 || cpu.PC != 4 {
		t.Fatalf("BIT 0,(IY+1) = %+v F=%02X PC=%04X", result, cpu.F, cpu.PC)
	}
}

func TestEDBlockRepeatAndIOIsolation(t *testing.T) {
	cpu, memory, _ := newTestCPU(0xED, 0xB0)
	cpu.setPair(0, 0, 2)
	cpu.setPair(2, 0, 0x1000)
	cpu.setPair(1, 0, 0x2000)
	cpu.A = 0x20
	memory.data[0x1000] = 0x33
	result := cpu.Step()
	if result.TStates != 21 || cpu.PC != 0 || cpu.getPair(0, 0) != 1 || memory.data[0x2000] != 0x33 {
		t.Fatalf("LDIR repeat = %+v PC=%04X BC=%04X copied=%02X", result, cpu.PC, cpu.getPair(0, 0), memory.data[0x2000])
	}

	cpu, _, io := newTestCPU(0xDB, 0x34, 0xD3, 0x56)
	cpu.A = 0x77
	cpu.Step()
	cpu.Step()
	if len(io.reads) != 1 || io.reads[0] != 0x34 || len(io.writes) != 1 || io.writes[0] != [2]byte{0x56, 0xA5} {
		t.Fatalf("I/O transactions reads=%v writes=%v", io.reads, io.writes)
	}
}

func TestInterruptModesEIDelayAndHALT(t *testing.T) {
	cpu, memory, _ := newTestCPU(0xFB, 0x00, 0x00)
	cpu.IM = 1
	cpu.SP = 0x9000
	cpu.SetInterrupt(true, 0xFF)
	if result := cpu.Step(); result.TStates != 4 || !cpu.IFF1 {
		t.Fatalf("EI = %+v IFF1=%v", result, cpu.IFF1)
	}
	if result := cpu.Step(); result.TStates != 4 || cpu.PC != 2 {
		t.Fatalf("instruction after EI = %+v PC=%04X", result, cpu.PC)
	}
	result := cpu.Step()
	if result.TStates != 13 || cpu.PC != 0x38 || memory.data[0x8FFE] != 2 || memory.data[0x8FFF] != 0 || cpu.IFF1 || cpu.IFF2 {
		t.Fatalf("IM1 entry = %+v PC=%04X stack=%02X%02X IFF=%v/%v", result, cpu.PC, memory.data[0x8FFF], memory.data[0x8FFE], cpu.IFF1, cpu.IFF2)
	}

	cpu, memory, _ = newTestCPU()
	cpu.PC, cpu.SP, cpu.IFF1, cpu.IM = 0x1234, 0x8000, true, 0
	cpu.SetInterruptLine(true)
	result = cpu.Step()
	if result.TStates != 13 || cpu.PC != 0x38 || cpu.AcknowledgeByte != 0xFF {
		t.Fatalf("default IM0 RST38 = %+v PC=%04X ack=%02X", result, cpu.PC, cpu.AcknowledgeByte)
	}

	cpu, memory, _ = newTestCPU()
	cpu.PC, cpu.SP, cpu.IFF1, cpu.IM, cpu.I = 0x4567, 0x9000, true, 2, 0xFF
	cpu.SetInterrupt(true, 0xFF)
	memory.data[0xFFFF], memory.data[0] = 0x34, 0x12
	result = cpu.Step()
	if result.TStates != 19 || cpu.PC != 0x1234 || memory.data[0x8FFE] != 0x67 || memory.data[0x8FFF] != 0x45 {
		t.Fatalf("IM2 wrapped vector = %+v PC=%04X", result, cpu.PC)
	}

	cpu, memory, _ = newTestCPU(0x76, 0x00)
	cpu.SP = 0x8000
	cpu.Step()
	if cpu.PC != 1 || !cpu.Halted {
		t.Fatalf("HALT entry PC=%04X halted=%v", cpu.PC, cpu.Halted)
	}
	if result = cpu.Step(); result.TStates != 4 || cpu.PC != 1 {
		t.Fatalf("HALT repeat=%+v PC=%04X", result, cpu.PC)
	}
	cpu.IFF1, cpu.IM = true, 1
	cpu.SetInterruptLine(true)
	if result = cpu.Step(); result.TStates != 13 || cpu.PC != 0x38 || memory.data[0x7FFE] != 1 {
		t.Fatalf("HALT wakeup=%+v PC=%04X return=%02X", result, cpu.PC, memory.data[0x7FFE])
	}
}

func TestCanonicalTimingClasses(t *testing.T) {
	tests := []struct {
		name    string
		program []byte
		setup   func(*CPU, *testMemory)
		want    uint32
	}{
		{name: "LD rr,nn", program: []byte{0x01, 0x34, 0x12}, want: 10},
		{name: "INC (HL)", program: []byte{0x34}, setup: func(cpu *CPU, memory *testMemory) { cpu.setPair(2, 0, 0x1000); memory.data[0x1000] = 0x7F }, want: 11},
		{name: "conditional JR taken", program: []byte{0x20, 0x01}, want: 12},
		{name: "conditional CALL not taken", program: []byte{0xC4, 0x10, 0x00}, setup: func(cpu *CPU, _ *testMemory) { cpu.F = flagZ }, want: 10},
		{name: "conditional RET taken", program: []byte{0xC0}, setup: func(cpu *CPU, memory *testMemory) {
			cpu.SP = 0x8000
			memory.data[0x8000] = 0x34
			memory.data[0x8001] = 0x12
		}, want: 11},
		{name: "CB register rotate", program: []byte{0xCB, 0x00}, want: 8},
		{name: "CB BIT (HL)", program: []byte{0xCB, 0x46}, setup: func(cpu *CPU, memory *testMemory) { cpu.setPair(2, 0, 0x1000); memory.data[0x1000] = 1 }, want: 12},
		{name: "CB RES (HL)", program: []byte{0xCB, 0x86}, setup: func(cpu *CPU, memory *testMemory) { cpu.setPair(2, 0, 0x1000); memory.data[0x1000] = 1 }, want: 15},
		{name: "ED ADC HL,BC", program: []byte{0xED, 0x4A}, want: 15},
		{name: "ED LD (nn),BC", program: []byte{0xED, 0x43, 0x00, 0x20}, want: 20},
		{name: "ED RLD", program: []byte{0xED, 0x6F}, want: 18},
		{name: "ED LDI complete", program: []byte{0xED, 0xA0}, setup: func(cpu *CPU, _ *testMemory) { cpu.setPair(0, 0, 1) }, want: 16},
		{name: "ED LDIR repeat", program: []byte{0xED, 0xB0}, setup: func(cpu *CPU, _ *testMemory) { cpu.setPair(0, 0, 2) }, want: 21},
		{name: "DD ignored prefix", program: []byte{0xDD, 0x00}, want: 8},
		{name: "DD repeated prefix", program: []byte{0xDD, 0xDD, 0x21, 0x34, 0x12}, want: 18},
		{name: "DD LD IX,nn", program: []byte{0xDD, 0x21, 0x34, 0x12}, want: 14},
		{name: "DD IXH increment", program: []byte{0xDD, 0x24}, want: 8},
		{name: "DD indexed load", program: []byte{0xDD, 0x7E, 0x01}, setup: func(cpu *CPU, memory *testMemory) { cpu.IX = 0x1000; memory.data[0x1001] = 0xA5 }, want: 19},
		{name: "DDCB BIT", program: []byte{0xDD, 0xCB, 0x00, 0x46}, setup: func(cpu *CPU, _ *testMemory) { cpu.IX = 0x1000 }, want: 20},
		{name: "FDCB rotate", program: []byte{0xFD, 0xCB, 0x00, 0x06}, setup: func(cpu *CPU, memory *testMemory) { cpu.IY = 0x1000; memory.data[0x1000] = 0x80 }, want: 23},
		{name: "HALT repeat", program: []byte{}, setup: func(cpu *CPU, _ *testMemory) { cpu.Halted = true }, want: 4},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			cpu, memory, _ := newTestCPU(test.program...)
			if test.setup != nil {
				test.setup(cpu, memory)
			}
			result := cpu.Step()
			if result.TStates != test.want || result.MachineTicks != test.want*3 {
				t.Fatalf("Step()=%+v, want %d T-states and %d ticks", result, test.want, test.want*3)
			}
		})
	}
}

func TestDAAAndAlternateIM0AcknowledgeOpcodes(t *testing.T) {
	cpu, _, _ := newTestCPU(0x27)
	cpu.A = 0x9A
	result := cpu.Step()
	if result.TStates != 4 || cpu.A != 0 || cpu.F != flagZ|flagPV|flagH|flagC {
		t.Fatalf("DAA after 9A = A:%02X F:%02X", cpu.A, cpu.F)
	}

	cpu, memory, _ := newTestCPU()
	cpu.PC, cpu.SP, cpu.IFF1, cpu.IM = 0x2468, 0x9000, true, 0
	cpu.SetInterrupt(true, 0x00)
	result = cpu.Step()
	if result.TStates != 6 || cpu.PC != 0x2468 || cpu.SP != 0x9000 {
		t.Fatalf("IM0 NOP acknowledge = %+v PC=%04X SP=%04X", result, cpu.PC, cpu.SP)
	}

	cpu.Reset()
	cpu.PC, cpu.SP, cpu.IFF1, cpu.IM = 0x2468, 0x9000, true, 0
	cpu.SetInterrupt(true, 0xC7)
	result = cpu.Step()
	if result.TStates != 13 || cpu.PC != 0 || memory.data[0x8FFE] != 0x68 || memory.data[0x8FFF] != 0x24 {
		t.Fatalf("IM0 RST 00 acknowledge = %+v PC=%04X", result, cpu.PC)
	}
}

func TestPrefixPrecedenceAndEDAfterIndex(t *testing.T) {
	cpu, _, _ := newTestCPU(0xDD, 0xFD, 0x21, 0x34, 0x12)
	result := cpu.Step()
	if result.TStates != 18 || cpu.IY != 0x1234 || cpu.IX != 0 {
		t.Fatalf("DD FD LD IY,nn = %+v IX=%04X IY=%04X", result, cpu.IX, cpu.IY)
	}

	cpu, _, _ = newTestCPU(0xFD, 0xDD, 0x21, 0x78, 0x56)
	result = cpu.Step()
	if result.TStates != 18 || cpu.IX != 0x5678 || cpu.IY != 0 {
		t.Fatalf("FD DD LD IX,nn = %+v IX=%04X IY=%04X", result, cpu.IX, cpu.IY)
	}

	cpu, _, _ = newTestCPU(0xDD, 0xED, 0x44)
	cpu.A = 1
	result = cpu.Step()
	if result.TStates != 12 || cpu.A != 0xFF {
		t.Fatalf("DD ED NEG = %+v A=%02X", result, cpu.A)
	}

	cpu, _, _ = newTestCPU(0xDD, 0xEB)
	cpu.setPair(1, 0, 0x2222)
	cpu.setPair(2, 0, 0x1111)
	cpu.IX = 0x3333
	result = cpu.Step()
	if result.TStates != 8 || cpu.getPair(1, 0) != 0x1111 || cpu.getPair(2, 0) != 0x2222 || cpu.IX != 0x3333 {
		t.Fatalf("DD EX DE,HL ignored-prefix behavior = %+v DE=%04X HL=%04X IX=%04X", result, cpu.getPair(1, 0), cpu.getPair(2, 0), cpu.IX)
	}
}

func TestDIAndMaskedHALTRemainsStopped(t *testing.T) {
	cpu, memory, _ := newTestCPU(0xF3, 0x76, 0x00)
	cpu.IFF1, cpu.IFF2, cpu.IM, cpu.SP = true, true, 1, 0x9000
	if result := cpu.Step(); result.TStates != 4 || cpu.PC != 1 || cpu.IFF1 || cpu.IFF2 {
		t.Fatalf("DI = %+v PC=%04X IFF=%v/%v", result, cpu.PC, cpu.IFF1, cpu.IFF2)
	}
	cpu.SetInterruptLine(true)
	if result := cpu.Step(); result.TStates != 4 || !cpu.Halted || cpu.PC != 2 {
		t.Fatalf("HALT with masked IRQ = %+v PC=%04X halted=%v", result, cpu.PC, cpu.Halted)
	}
	if result := cpu.Step(); result.TStates != 4 || !cpu.Halted || cpu.PC != 2 || memory.reads != 2 {
		t.Fatalf("masked IRQ resumed HALT: %+v PC=%04X halted=%v reads=%d", result, cpu.PC, cpu.Halted, memory.reads)
	}
	cpu.IFF1 = true
	if result := cpu.Step(); result.TStates != 13 || cpu.Halted || cpu.PC != 0x38 || memory.data[0x8FFE] != 2 {
		t.Fatalf("enabled IRQ did not wake HALT: %+v PC=%04X halted=%v", result, cpu.PC, cpu.Halted)
	}
}

func TestEDPortOperationsUseIOBoundary(t *testing.T) {
	cpu, memory, io := newTestCPU(0xED, 0x40, 0xED, 0x41)
	cpu.B, cpu.C = 0x12, 0x34
	result := cpu.Step()
	if result.TStates != 12 || cpu.B != 0xA5 || len(io.reads) != 1 || io.reads[0] != 0x34 {
		t.Fatalf("IN B,(C) = %+v B=%02X ports=%v", result, cpu.B, io.reads)
	}
	cpu.B = 0x56
	result = cpu.Step()
	if result.TStates != 12 || len(io.writes) != 1 || io.writes[0] != [2]byte{0x34, 0x56} || memory.writes != 0 {
		t.Fatalf("OUT (C),B = %+v writes=%v memoryWrites=%d", result, io.writes, memory.writes)
	}
}

func TestUndefinedEDEncodingIsDeterministicNoOp(t *testing.T) {
	cpu, _, _ := newTestCPU(0xED, 0x00)
	cpu.A, cpu.F, cpu.B, cpu.C = 0xA5, 0xD7, 0x12, 0x34
	result := cpu.Step()
	if result.TStates != 8 || result.MachineTicks != 24 || cpu.PC != 2 || cpu.A != 0xA5 || cpu.F != 0xD7 || cpu.B != 0x12 || cpu.C != 0x34 {
		t.Fatalf("undefined ED encoding result=%+v PC=%04X A=%02X F=%02X BC=%02X%02X", result, cpu.PC, cpu.A, cpu.F, cpu.B, cpu.C)
	}
}

func TestUndefinedED77And7FAreEightTCycleNoOps(t *testing.T) {
	for _, opcode := range []byte{0x77, 0x7F} {
		cpu, _, _ := newTestCPU(0xED, opcode)
		cpu.A, cpu.F = 0xA5, 0xD7
		result := cpu.Step()
		if result.TStates != 8 || result.MachineTicks != 24 || cpu.PC != 2 || cpu.A != 0xA5 || cpu.F != 0xD7 {
			t.Errorf("ED %02X = %+v PC=%04X A=%02X F=%02X, want 8-T no-op", opcode, result, cpu.PC, cpu.A, cpu.F)
		}
	}
}

func TestCPUndocumentedFlagsComeFromComparedOperand(t *testing.T) {
	cpu, _, _ := newTestCPU(0xFE, 0x01)
	cpu.A = 0x80
	cpu.Step()
	if cpu.A != 0x80 || cpu.F&(flagX|flagY) != 0 {
		t.Fatalf("CP 01 left A=%02X, XY flags=%02X; want A unchanged and XY from operand 01", cpu.A, cpu.F&(flagX|flagY))
	}
}

func TestINIFlagsUseIncrementedCForIntermediateSum(t *testing.T) {
	cpu, memory, io := newTestCPU(0xED, 0xA2)
	cpu.B, cpu.C = 2, 0
	cpu.setPair(2, 0, 0x1000)
	io.readValue = 0xFF
	result := cpu.Step()
	if result.TStates != 16 || cpu.B != 1 || memory.data[0x1000] != 0xFF {
		t.Fatalf("INI result=%+v B=%02X memory=%02X", result, cpu.B, memory.data[0x1000])
	}
	if cpu.F != flagH|flagC|flagN {
		t.Fatalf("INI flags = %02X, want H|C|N (%02X)", cpu.F, flagH|flagC|flagN)
	}
}

func TestExhaustiveEightBitAddSubtractFlags(t *testing.T) {
	for _, operation := range []byte{0, 1, 2, 3, 7} {
		for left := 0; left < 256; left++ {
			for right := 0; right < 256; right++ {
				for carry := 0; carry <= 1; carry++ {
					cpu := &CPU{A: byte(left), F: byte(carry) * flagC}
					cpu.alu(operation, byte(right))
					useCarry := carry
					if operation == 0 || operation == 2 || operation == 7 {
						useCarry = 0
					}
					var result int
					var expected byte
					if operation == 0 || operation == 1 {
						result = left + right + useCarry
						value := byte(result)
						expected = sz53(value)
						if (left^right^int(value))&0x10 != 0 {
							expected |= flagH
						}
						if (^(left ^ right) & (left ^ int(value)) & 0x80) != 0 {
							expected |= flagPV
						}
						if result > 255 {
							expected |= flagC
						}
					} else {
						result = left - right - useCarry
						value := byte(result)
						expected = sz53(value) | flagN
						if (left^right^int(value))&0x10 != 0 {
							expected |= flagH
						}
						if ((left ^ right) & (left ^ int(value)) & 0x80) != 0 {
							expected |= flagPV
						}
						if result < 0 {
							expected |= flagC
						}
						if operation == 7 {
							expected = expected&^(flagX|flagY) | byte(right)&(flagX|flagY)
						}
					}
					if cpu.F != expected {
						t.Fatalf("op=%d A=%02X value=%02X carry=%d: F=%02X want %02X", operation, left, right, carry, cpu.F, expected)
					}
				}
			}
		}
	}
}

type edOracleState struct {
	registers [16]byte
	ix, iy    uint16
	pc, sp    uint16
	i, r, im  byte
	iff1      bool
	iff2      bool
	halted    bool
	irq       bool
	ack       byte
	eiDelay   uint8
	pvReset   bool
	total     uint64
}

type edOracleStep struct {
	state        edOracleState
	transactions []testTransaction
	cycles       uint32
}

func snapshotED(cpu *CPU) edOracleState {
	return edOracleState{
		registers: [16]byte{
			cpu.A, cpu.F, cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L,
			cpu.AAlt, cpu.FAlt, cpu.BAlt, cpu.CAlt, cpu.DAlt, cpu.EAlt, cpu.HAlt, cpu.LAlt,
		},
		ix: cpu.IX, iy: cpu.IY, pc: cpu.PC, sp: cpu.SP, i: cpu.I, r: cpu.R, im: cpu.IM,
		iff1: cpu.IFF1, iff2: cpu.IFF2, halted: cpu.Halted, irq: cpu.IRQ,
		ack: cpu.AcknowledgeByte, eiDelay: cpu.eiDelay, pvReset: cpu.pvResetOnInterrupt, total: cpu.totalTStates,
	}
}

func edOraclePair(state edOracleState, pair byte) uint16 {
	indexes := [3]int{2, 4, 6}
	if pair == 3 {
		return state.sp
	}
	index := indexes[pair]
	return uint16(state.registers[index])<<8 | uint16(state.registers[index+1])
}

func setEDOraclePair(state *edOracleState, pair byte, value uint16) {
	if pair == 3 {
		state.sp = value
		return
	}
	indexes := [3]int{2, 4, 6}
	index := indexes[pair]
	state.registers[index], state.registers[index+1] = byte(value>>8), byte(value)
}

func edOracleRegisterIndex(code byte) int {
	return [8]int{2, 3, 4, 5, 6, 7, -1, 0}[code]
}

func incrementEDOracleR(value byte) byte {
	return value&0x80 | (value+1)&0x7F
}

func expectedEDStep(opcode byte, before edOracleState, memory *testMemory, ioValue byte) edOracleStep {
	expected := edOracleStep{state: before, cycles: 8}
	state := &expected.state
	pc := before.pc
	read := func(address uint16) byte {
		value := memory.data[address]
		expected.transactions = append(expected.transactions, testTransaction{device: 'M', operation: 'R', address: address, value: value})
		return value
	}
	write := func(address uint16, value byte) {
		expected.transactions = append(expected.transactions, testTransaction{device: 'M', operation: 'W', address: address, value: value})
	}
	state.r = incrementEDOracleR(state.r)
	read(pc)
	state.r = incrementEDOracleR(state.r)
	read(pc + 1)
	state.pc = pc + 2
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	p, q := y>>1, y&1

	if x == 1 {
		switch z {
		case 0:
			value := ioValue
			expected.transactions = append(expected.transactions, testTransaction{device: 'I', operation: 'R', address: uint16(before.registers[3]), value: value})
			if y != 6 {
				state.registers[edOracleRegisterIndex(y)] = value
			}
			state.registers[1] = before.registers[1]&oracleFlagC | oracleSZ53Parity(value)
			expected.cycles = 12
		case 1:
			value := byte(0)
			if y != 6 {
				value = before.registers[edOracleRegisterIndex(y)]
			}
			expected.transactions = append(expected.transactions, testTransaction{device: 'I', operation: 'W', address: uint16(before.registers[3]), value: value})
			expected.cycles = 12
		case 2:
			left, right := edOraclePair(before, 2), edOraclePair(before, p)
			carry := uint32(0)
			if before.registers[1]&oracleFlagC != 0 {
				carry = 1
			}
			var result uint16
			flags := byte(0)
			if q == 0 {
				wide := uint32(left) - uint32(right) - carry
				result = uint16(wide)
				flags = byte(result>>8)&(oracleFlagS|oracleFlagX|oracleFlagY) | oracleFlagN
				if result == 0 {
					flags |= oracleFlagZ
				}
				if (left^right^result)&0x1000 != 0 {
					flags |= oracleFlagH
				}
				if ((left ^ right) & (left ^ result) & 0x8000) != 0 {
					flags |= oracleFlagPV
				}
				if uint32(left) < uint32(right)+carry {
					flags |= oracleFlagC
				}
			} else {
				wide := uint32(left) + uint32(right) + carry
				result = uint16(wide)
				flags = byte(result>>8) & (oracleFlagS | oracleFlagX | oracleFlagY)
				if result == 0 {
					flags |= oracleFlagZ
				}
				if uint32(left&0x0FFF)+uint32(right&0x0FFF)+carry > 0x0FFF {
					flags |= oracleFlagH
				}
				if (^(left ^ right) & (left ^ result) & 0x8000) != 0 {
					flags |= oracleFlagPV
				}
				if wide > 0xFFFF {
					flags |= oracleFlagC
				}
			}
			setEDOraclePair(state, 2, result)
			state.registers[1] = flags
			expected.cycles = 15
		case 3:
			address := uint16(read(pc+2)) | uint16(read(pc+3))<<8
			state.pc = pc + 4
			if q == 0 {
				value := edOraclePair(before, p)
				write(address, byte(value))
				write(address+1, byte(value>>8))
			} else {
				value := uint16(read(address)) | uint16(read(address+1))<<8
				setEDOraclePair(state, p, value)
			}
			expected.cycles = 20
		case 4:
			old := before.registers[0]
			result := byte(0 - old)
			flags := result&(oracleFlagS|oracleFlagX|oracleFlagY) | oracleFlagN
			if result == 0 {
				flags |= oracleFlagZ
			}
			if old&0x0F != 0 {
				flags |= oracleFlagH
			}
			if old == 0x80 {
				flags |= oracleFlagPV
			}
			if old != 0 {
				flags |= oracleFlagC
			}
			state.registers[0], state.registers[1] = result, flags
			expected.cycles = 8
		case 5:
			low := uint16(read(before.sp))
			high := uint16(read(before.sp + 1))
			state.pc = low | high<<8
			state.sp = before.sp + 2
			state.iff1 = before.iff2
			expected.cycles = 14
		case 6:
			state.im = [8]byte{0, 0, 1, 2, 0, 0, 1, 2}[y]
			expected.cycles = 8
		case 7:
			switch y {
			case 0:
				state.i = before.registers[0]
				expected.cycles = 9
			case 1:
				state.r = before.registers[0]
				expected.cycles = 9
			case 2, 3:
				value := before.i
				if y == 3 {
					value = state.r
				}
				state.registers[0] = value
				state.registers[1] = before.registers[1]&oracleFlagC | oracleSZ53Parity(value)&^oracleFlagPV
				if before.iff2 {
					state.registers[1] |= oracleFlagPV
				}
				state.pvReset = true
				expected.cycles = 9
			case 4, 5:
				address := edOraclePair(before, 2)
				value := read(address)
				accumulator := before.registers[0]
				var result byte
				if y == 5 {
					result = value<<4 | accumulator&0x0F
					state.registers[0] = accumulator&0xF0 | value>>4
				} else {
					result = accumulator<<4 | value>>4
					state.registers[0] = accumulator&0xF0 | value&0x0F
				}
				write(address, result)
				state.registers[1] = before.registers[1]&oracleFlagC | oracleSZ53Parity(state.registers[0])
				expected.cycles = 18
			}
		}
	} else if x == 2 && y >= 4 && z <= 3 {
		decrement := y&1 != 0
		repeat := y&2 != 0
		delta := uint16(1)
		if decrement {
			delta = 0xFFFF
		}
		hl := edOraclePair(before, 2)
		repeatAgain := false
		switch z {
		case 0:
			value := read(hl)
			write(edOraclePair(before, 1), value)
			newHL, newDE := hl+delta, edOraclePair(before, 1)+delta
			newBC := edOraclePair(before, 0) - 1
			setEDOraclePair(state, 2, newHL)
			setEDOraclePair(state, 1, newDE)
			setEDOraclePair(state, 0, newBC)
			sum := before.registers[0] + value
			flags := before.registers[1] & (oracleFlagS | oracleFlagZ | oracleFlagC)
			flags |= sum&oracleFlagX | (sum&0x02)<<4
			if newBC != 0 {
				flags |= oracleFlagPV
			}
			state.registers[1] = flags
			repeatAgain = newBC != 0
		case 1:
			value := read(hl)
			result := before.registers[0] - value
			half := (before.registers[0]^value^result)&0x10 != 0
			newHL := hl + delta
			newBC := edOraclePair(before, 0) - 1
			setEDOraclePair(state, 2, newHL)
			setEDOraclePair(state, 0, newBC)
			adjusted := result
			if half {
				adjusted--
			}
			flags := before.registers[1]&oracleFlagC | oracleFlagN | result&oracleFlagS
			if result == 0 {
				flags |= oracleFlagZ
			}
			if half {
				flags |= oracleFlagH
			}
			if newBC != 0 {
				flags |= oracleFlagPV
			}
			flags |= adjusted&oracleFlagX | (adjusted&0x02)<<4
			state.registers[1] = flags
			repeatAgain = newBC != 0 && result != 0
		case 2:
			value := ioValue
			expected.transactions = append(expected.transactions, testTransaction{device: 'I', operation: 'R', address: uint16(before.registers[3]), value: value})
			write(hl, value)
			newHL := hl + delta
			state.registers[2]--
			setEDOraclePair(state, 2, newHL)
			adjust := uint16(value) + uint16(before.registers[3]) + 1
			if decrement {
				adjust = uint16(value) + uint16(byte(before.registers[3]-1))
			}
			state.registers[1] = expectedEDBlockIOFlags(state.registers[2], value, adjust)
			repeatAgain = state.registers[2] != 0
		case 3:
			value := read(hl)
			newHL := hl + delta
			state.registers[2]--
			setEDOraclePair(state, 2, newHL)
			expected.transactions = append(expected.transactions, testTransaction{device: 'I', operation: 'W', address: uint16(before.registers[3]), value: value})
			adjust := uint16(value) + uint16(byte(newHL))
			state.registers[1] = expectedEDBlockIOFlags(state.registers[2], value, adjust)
			repeatAgain = state.registers[2] != 0
		}
		if repeat && repeatAgain {
			state.pc = pc
			expected.cycles = 21
		} else {
			expected.cycles = 16
		}
	}
	return expected
}

func expectedEDBlockIOFlags(counter, value byte, sum uint16) byte {
	flags := counter & (oracleFlagS | oracleFlagX | oracleFlagY)
	if counter == 0 {
		flags |= oracleFlagZ
	}
	if value&0x80 != 0 {
		flags |= oracleFlagN
	}
	if sum > 0xFF {
		flags |= oracleFlagH | oracleFlagC
	}
	parityInput := byte(sum&7) ^ counter
	flags |= oracleSZ53Parity(parityInput) & oracleFlagPV
	return flags
}

func seedEDOracleCPU(cpu *CPU, memory *testMemory, opcode byte) {
	memory.data[0xFFFE], memory.data[0xFFFF] = 0xED, opcode
	memory.data[0], memory.data[1] = 0xFF, 0xFF
	cpu.PC, cpu.SP = 0xFFFE, 0x30FF
	cpu.A, cpu.F = 0x79, 0xD5
	cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L = 0x02, 0xFD, 0x81, 0x27, 0x40, 0x10
	cpu.AAlt, cpu.FAlt, cpu.BAlt, cpu.CAlt = 0x11, 0x22, 0x33, 0x44
	cpu.DAlt, cpu.EAlt, cpu.HAlt, cpu.LAlt = 0x55, 0x66, 0x77, 0x88
	cpu.IX, cpu.IY = 0x1357, 0x2468
	cpu.I, cpu.R, cpu.IM = 0xA5, 0xFE, 2
	cpu.IFF1, cpu.IFF2 = true, false
	memory.data[0x4010], memory.data[0x8127] = 0x8F, 0x52
}

func assertEDOracleStep(t *testing.T, cpu *CPU, memory *testMemory, io *testIO, opcode byte, total uint64) edOracleState {
	t.Helper()
	*memory.transactions = (*memory.transactions)[:0]
	before := snapshotED(cpu)
	want := expectedEDStep(opcode, before, memory, io.readValue)
	result := cpu.Step()
	total += uint64(want.cycles)
	want.state.total = total
	if result.TStates != want.cycles || result.MachineTicks != want.cycles*3 || result.TotalTStates != total {
		t.Fatalf("ED %02X Step=%+v, want %d T-states, %d ticks, total %d", opcode, result, want.cycles, want.cycles*3, total)
	}
	if got := snapshotED(cpu); got != want.state {
		t.Fatalf("ED %02X state=%+v, want %+v", opcode, got, want.state)
	}
	if !reflect.DeepEqual(*memory.transactions, want.transactions) {
		t.Fatalf("ED %02X transactions=%+v, want %+v", opcode, *memory.transactions, want.transactions)
	}
	for _, transaction := range want.transactions {
		if transaction.device == 'M' && transaction.operation == 'W' && memory.data[transaction.address] != transaction.value {
			t.Fatalf("ED %02X memory[%04X]=%02X after write, want %02X", opcode, transaction.address, memory.data[transaction.address], transaction.value)
		}
	}
	return want.state
}

func TestAllEDOpcodeSemanticsAndTimingAgainstOracle(t *testing.T) {
	for opcode := 0; opcode <= 0xFF; opcode++ {
		byteOpcode := byte(opcode)
		t.Run(baseOpcodeName(byteOpcode), func(t *testing.T) {
			cpu, memory, io := newTestCPU()
			seedEDOracleCPU(cpu, memory, byteOpcode)
			assertEDOracleStep(t, cpu, memory, io, byteOpcode, 0)
		})
	}
}

func TestEDBlockOperationsAgainstOracleAcrossPaths(t *testing.T) {
	for _, opcode := range []byte{0xA0, 0xA1, 0xA2, 0xA3, 0xA8, 0xA9, 0xAA, 0xAB, 0xB0, 0xB1, 0xB2, 0xB3, 0xB8, 0xB9, 0xBA, 0xBB} {
		for _, profile := range []string{"zero-counter", "repeat-to-completion", "search-match", "io-no-carry", "address-wrap"} {
			opcode, profile := opcode, profile
			t.Run(baseOpcodeName(opcode)+"/"+profile, func(t *testing.T) {
				cpu, memory, io := newTestCPU()
				seedEDOracleCPU(cpu, memory, opcode)
				y, z := (opcode>>3)&7, opcode&7
				if profile == "zero-counter" {
					cpu.B = 0
				} else {
					cpu.B = 2
				}
				if z <= 1 {
					cpu.C = 0
				}
				if profile == "address-wrap" {
					cpu.PC = 0x1000
					memory.data[0x1000], memory.data[0x1001] = 0xED, opcode
					cpu.B = 0
					if z <= 1 {
						cpu.C = 1
					} else {
						cpu.B = 1
					}
					address := uint16(0xFFFF)
					if y&1 != 0 {
						address = 0
					}
					cpu.H, cpu.L, cpu.D, cpu.E = byte(address>>8), byte(address), byte(address>>8), byte(address)
					memory.data[address] = 0x31
				}
				if z == 0 || z == 1 {
					memory.data[0x4010] = 0x21
					if profile == "search-match" {
						cpu.A = 0x21
					} else {
						cpu.A = 0x20
					}
				}
				if z == 2 {
					io.readValue = 0xFF
					if profile == "io-no-carry" {
						cpu.C, io.readValue = 1, 1
					}
				}
				if z == 3 {
					memory.data[0x4010] = 0xFF
					if profile == "io-no-carry" {
						memory.data[0x4010] = 0
					}
				}
				state := assertEDOracleStep(t, cpu, memory, io, opcode, 0)
				if y&2 != 0 && profile == "repeat-to-completion" {
					for state.pc == 0xFFFE {
						state = assertEDOracleStep(t, cpu, memory, io, opcode, cpu.TotalTStates())
					}
				}
			})
		}
	}
}

func TestEDSixteenBitArithmeticCarryAndOverflowProfiles(t *testing.T) {
	for _, opcode := range []byte{0x42, 0x4A, 0x52, 0x5A, 0x62, 0x6A, 0x72, 0x7A} {
		for carry := byte(0); carry <= 1; carry++ {
			opcode, carry := opcode, carry
			carryName := [2]string{"clear", "set"}[carry]
			t.Run(baseOpcodeName(opcode)+"/carry-"+carryName, func(t *testing.T) {
				cpu, memory, io := newTestCPU()
				seedEDOracleCPU(cpu, memory, opcode)
				y := (opcode >> 3) & 7
				pair := y >> 1
				if y&1 == 0 {
					cpu.H, cpu.L = 0x80, 0x00
					if pair != 2 {
						setPair := func(value uint16) {
							switch pair {
							case 0:
								cpu.B, cpu.C = byte(value>>8), byte(value)
							case 1:
								cpu.D, cpu.E = byte(value>>8), byte(value)
							case 3:
								cpu.SP = value
							}
						}
						setPair(1)
					}
				} else {
					cpu.H, cpu.L = 0x7F, 0xFF
					if pair != 2 {
						switch pair {
						case 0:
							cpu.B, cpu.C = 0, 1
						case 1:
							cpu.D, cpu.E = 0, 1
						case 3:
							cpu.SP = 1
						}
					}
				}
				cpu.F &^= oracleFlagC
				if carry != 0 {
					cpu.F |= oracleFlagC
				}
				assertEDOracleStep(t, cpu, memory, io, opcode, 0)
			})
		}
	}
}

func TestEDReturnAndSpecialRegisterIFF2Oracle(t *testing.T) {
	for _, opcode := range []byte{0x45, 0x4D, 0x55, 0x5D, 0x65, 0x6D, 0x75, 0x7D, 0x57, 0x5F} {
		for _, iff2 := range []bool{false, true} {
			stackPointers := []uint16{0x30FF}
			if opcode&7 == 5 {
				stackPointers = []uint16{0, 0xFFFF}
			}
			for _, stackPointer := range stackPointers {
				opcode, iff2, stackPointer := opcode, iff2, stackPointer
				iff2Name := "false"
				if iff2 {
					iff2Name = "true"
				}
				t.Run(baseOpcodeName(opcode)+"/IFF2-"+iff2Name+"/SP-"+baseOpcodeName(byte(stackPointer)), func(t *testing.T) {
					cpu, memory, io := newTestCPU()
					seedEDOracleCPU(cpu, memory, opcode)
					cpu.IFF2, cpu.SP = iff2, stackPointer
					assertEDOracleStep(t, cpu, memory, io, opcode, 0)
				})
			}
		}
	}
}

func TestLDInstructionPVAndImmediateInterrupt(t *testing.T) {
	for _, test := range []struct {
		name   string
		opcode byte
	}{
		{name: "LD A,I", opcode: 0x57},
		{name: "LD A,R", opcode: 0x5F},
	} {
		t.Run(test.name+" accepted interrupt", func(t *testing.T) {
			cpu, memory, _ := newTestCPU(0xFB, 0xED, test.opcode)
			cpu.IM, cpu.SP, cpu.I = 1, 0x9000, 0x80
			cpu.Step() // EI
			ldResult := cpu.Step()
			if ldResult.TStates != 9 || cpu.F&flagPV == 0 || !cpu.IFF2 {
				t.Fatalf("LD result=%+v F=%02X IFF2=%v; want IFF2-derived P/V set", ldResult, cpu.F, cpu.IFF2)
			}
			cpu.SetInterruptLine(true)
			interruptResult := cpu.Step()
			if interruptResult.TStates != 13 || cpu.PC != 0x0038 || cpu.IFF1 || cpu.IFF2 {
				t.Fatalf("accepted IM1 interrupt=%+v PC=%04X IFF=%v/%v", interruptResult, cpu.PC, cpu.IFF1, cpu.IFF2)
			}
			if cpu.F&flagPV != 0 {
				t.Fatalf("F=%02X after immediate accepted interrupt, want P/V clear", cpu.F)
			}
			if memory.data[0x8FFE] != 3 || memory.data[0x8FFF] != 0 {
				t.Fatalf("interrupt return address bytes=%02X%02X, want 0003", memory.data[0x8FFF], memory.data[0x8FFE])
			}
		})

		t.Run(test.name+" no immediate acceptance", func(t *testing.T) {
			cpu, _, _ := newTestCPU(0xFB, 0xED, test.opcode, 0x00)
			cpu.IM, cpu.SP, cpu.I = 1, 0x9000, 0x80
			cpu.Step() // EI
			cpu.Step() // LD A,I or LD A,R
			if cpu.F&flagPV == 0 {
				t.Fatal("P/V was not set from IFF2 by the LD instruction")
			}
			cpu.Step() // The immediate boundary passes without /INT.
			if cpu.F&flagPV == 0 {
				t.Fatalf("P/V cleared without interrupt acceptance: F=%02X", cpu.F)
			}
			cpu.SetInterruptLine(true)
			cpu.Step()
			if cpu.PC != 0x0038 || cpu.F&flagPV == 0 {
				t.Fatalf("later interrupt changed expired LD condition: PC=%04X F=%02X", cpu.PC, cpu.F)
			}
		})
	}
}

func TestBITUndocumentedFlagSources(t *testing.T) {
	t.Run("non-indexed operand bits", func(t *testing.T) {
		cpu, memory, _ := newTestCPU(0xCB, 0x46) // BIT 0,(HL)
		cpu.setPair(2, 0, 0x1234)
		cpu.F = flagC
		memory.data[0x1234] = 0x28
		result := cpu.Step()
		const wantFlags = flagC | flagH | flagZ | flagPV | flagX | flagY
		if result.TStates != 12 || cpu.F != wantFlags {
			t.Fatalf("BIT 0,(HL) result=%+v F=%02X, want F=%02X from operand $28", result, cpu.F, wantFlags)
		}
	})

	t.Run("indexed effective-address high byte", func(t *testing.T) {
		cpu, memory, _ := newTestCPU(0xDD, 0xCB, 0x05, 0x46) // BIT 0,(IX+5)
		cpu.IX = 0x2830
		cpu.F = flagC
		memory.data[0x2835] = 0x01
		result := cpu.Step()
		const wantFlags = flagC | flagH | flagX | flagY
		if result.TStates != 20 || cpu.F != wantFlags {
			t.Fatalf("BIT 0,(IX+5) result=%+v F=%02X, want F=%02X from address high byte $28", result, cpu.F, wantFlags)
		}
	})
}

const (
	oracleFlagC  byte = 0x01
	oracleFlagN  byte = 0x02
	oracleFlagPV byte = 0x04
	oracleFlagX  byte = 0x08
	oracleFlagH  byte = 0x10
	oracleFlagY  byte = 0x20
	oracleFlagZ  byte = 0x40
	oracleFlagS  byte = 0x80
)

type cbOracleResult struct {
	value  byte
	flags  byte
	writes bool
	cycles uint32
}

func expectedCBResult(opcode, operand, initialFlags byte, address uint16, indexed bool) cbOracleResult {
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	result := cbOracleResult{value: operand, flags: initialFlags}
	memoryOperand := indexed || z == 6

	switch x {
	case 0:
		carryIn := initialFlags & oracleFlagC
		carryOut := byte(0)
		switch y {
		case 0:
			carryOut = operand >> 7
			result.value = operand<<1 | carryOut
		case 1:
			carryOut = operand & 1
			result.value = operand>>1 | carryOut<<7
		case 2:
			carryOut = operand >> 7
			result.value = operand<<1 | carryIn
		case 3:
			carryOut = operand & 1
			result.value = operand>>1 | carryIn<<7
		case 4:
			carryOut = operand >> 7
			result.value = operand << 1
		case 5:
			carryOut = operand & 1
			result.value = operand>>1 | operand&0x80
		case 6:
			carryOut = operand >> 7
			result.value = operand<<1 | 1
		case 7:
			carryOut = operand & 1
			result.value = operand >> 1
		}
		result.flags = oracleSZ53Parity(result.value) | carryOut
		result.writes = true
	case 1:
		mask := byte(1 << y)
		result.flags = initialFlags&oracleFlagC | oracleFlagH
		if operand&mask == 0 {
			result.flags |= oracleFlagZ | oracleFlagPV
		}
		if y == 7 && operand&mask != 0 {
			result.flags |= oracleFlagS
		}
		flagSource := operand
		if indexed {
			flagSource = byte(address >> 8)
		}
		result.flags |= flagSource & (oracleFlagX | oracleFlagY)
	case 2:
		result.value = operand &^ byte(1<<y)
		result.writes = true
	case 3:
		result.value = operand | byte(1<<y)
		result.writes = true
	}

	switch {
	case indexed && x == 1:
		result.cycles = 20
	case indexed:
		result.cycles = 23
	case z == 6 && x == 1:
		result.cycles = 12
	case z == 6:
		result.cycles = 15
	default:
		result.cycles = 8
	}
	if !memoryOperand {
		result.writes = false
	}
	return result
}

func oracleSZ53Parity(value byte) byte {
	flags := value & (oracleFlagS | oracleFlagX | oracleFlagY)
	if value == 0 {
		flags |= oracleFlagZ
	}
	oneBits := 0
	for remaining := value; remaining != 0; remaining &= remaining - 1 {
		oneBits++
	}
	if oneBits%2 == 0 {
		flags |= oracleFlagPV
	}
	return flags
}

func testCBRegisterState(cpu *CPU) [8]byte {
	return [8]byte{cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L, 0, cpu.A}
}

func setTestCBRegister(cpu *CPU, code byte, value byte) {
	switch code {
	case 0:
		cpu.B = value
	case 1:
		cpu.C = value
	case 2:
		cpu.D = value
	case 3:
		cpu.E = value
	case 4:
		cpu.H = value
	case 5:
		cpu.L = value
	case 7:
		cpu.A = value
	}
}

func TestAllCBOpcodeSemanticsAgainstOracle(t *testing.T) {
	operands := []byte{0x00, 0x01, 0x03, 0x80, 0x81, 0x28, 0xFF}
	cpu, memory, _ := newTestCPU()
	const hlAddress = uint16(0x8200)

	for opcode := 0; opcode < 256; opcode++ {
		byteOpcode := byte(opcode)
		x, z := byteOpcode>>6, byteOpcode&7
		for operandIndex, operand := range operands {
			for carry := byte(0); carry <= 1; carry++ {
				cpu.Reset()
				memory.data[0], memory.data[1] = 0xCB, byteOpcode
				memory.data[hlAddress] = operand
				memory.writes = 0
				memory.writeAddrs = memory.writeAddrs[:0]
				cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L, cpu.A = 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77
				if z == 6 {
					cpu.H, cpu.L = byte(hlAddress>>8), byte(hlAddress&0xFF)
				} else {
					setTestCBRegister(cpu, z, operand)
				}
				cpu.F = byte((opcode*37+operandIndex*53)&0xFE) | carry
				beforeRegisters := testCBRegisterState(cpu)
				initialFlags := cpu.F
				want := expectedCBResult(byteOpcode, operand, initialFlags, hlAddress, false)

				step := cpu.Step()
				if step.TStates != want.cycles || cpu.PC != 2 {
					t.Fatalf("CB %02X operand=%02X carry=%d: Step=%+v PC=%04X, want %d T-states and PC=0002", byteOpcode, operand, carry, step, cpu.PC, want.cycles)
				}
				if cpu.F != want.flags {
					t.Fatalf("CB %02X operand=%02X carry=%d: F=%02X, want %02X", byteOpcode, operand, carry, cpu.F, want.flags)
				}
				wantRegisters := beforeRegisters
				if z != 6 && x != 1 {
					wantRegisters[z] = want.value
				}
				if got := testCBRegisterState(cpu); got != wantRegisters {
					t.Fatalf("CB %02X operand=%02X carry=%d: registers=%02X, want %02X", byteOpcode, operand, carry, got, wantRegisters)
				}
				wantWrites := want.writes && z == 6
				if wantWrites {
					if memory.writes != 1 || len(memory.writeAddrs) != 1 || memory.writeAddrs[0] != hlAddress || memory.data[hlAddress] != want.value {
						t.Fatalf("CB %02X operand=%02X: writes=%d addresses=%v value=%02X, want one write of %02X to %04X", byteOpcode, operand, memory.writes, memory.writeAddrs, memory.data[hlAddress], want.value, hlAddress)
					}
				} else if memory.writes != 0 || memory.data[hlAddress] != operand {
					t.Fatalf("CB %02X operand=%02X: unexpected memory write count=%d value=%02X", byteOpcode, operand, memory.writes, memory.data[hlAddress])
				}
			}
		}
	}
}

func TestAllIndexedCBOpcodeSemanticsAgainstOracle(t *testing.T) {
	operands := []byte{0x00, 0x01, 0x03, 0x80, 0x81, 0x28, 0xFF}
	displacementCases := []struct {
		name         string
		ddBase       uint16
		fdBase       uint16
		displacement byte
	}{
		{name: "positive signed displacement", ddBase: 0x12FC, fdBase: 0x24FC, displacement: 0x05},
		{name: "negative signed displacement", ddBase: 0x1301, fdBase: 0x2501, displacement: 0xFE},
		{name: "address underflow", ddBase: 0x0001, fdBase: 0x0001, displacement: 0xFE},
		{name: "address overflow", ddBase: 0xFFFC, fdBase: 0xFFFC, displacement: 0x05},
	}
	cpu, memory, _ := newTestCPU()

	for _, prefix := range []byte{0xDD, 0xFD} {
		for _, displacementCase := range displacementCases {
			base := displacementCase.ddBase
			if prefix == 0xFD {
				base = displacementCase.fdBase
			}
			address := uint16(int32(base) + int32(int8(displacementCase.displacement)))
			for opcode := 0; opcode < 256; opcode++ {
				byteOpcode := byte(opcode)
				x, z := byteOpcode>>6, byteOpcode&7
				for operandIndex, operand := range operands {
					for carry := byte(0); carry <= 1; carry++ {
						cpu.Reset()
						memory.data[0x4000], memory.data[0x4001], memory.data[0x4002], memory.data[0x4003] = prefix, 0xCB, displacementCase.displacement, byteOpcode
						memory.data[address] = operand
						memory.writes = 0
						memory.writeAddrs = memory.writeAddrs[:0]
						cpu.PC = 0x4000
						cpu.B, cpu.C, cpu.D, cpu.E, cpu.H, cpu.L, cpu.A = 0x11, 0x22, 0x33, 0x44, 0x55, 0x66, 0x77
						if prefix == 0xDD {
							cpu.IX = base
						} else {
							cpu.IY = base
						}
						cpu.F = byte((opcode*37+operandIndex*53)&0xFE) | carry
						beforeRegisters := testCBRegisterState(cpu)
						initialFlags := cpu.F
						want := expectedCBResult(byteOpcode, operand, initialFlags, address, true)

						step := cpu.Step()
						if step.TStates != want.cycles || cpu.PC != 0x4004 {
							t.Fatalf("%02XCB %02X (%s) operand=%02X carry=%d: Step=%+v PC=%04X, want %d T-states and PC=4004", prefix, byteOpcode, displacementCase.name, operand, carry, step, cpu.PC, want.cycles)
						}
						if cpu.F != want.flags {
							t.Fatalf("%02XCB %02X (%s) operand=%02X carry=%d address=%04X: F=%02X, want %02X", prefix, byteOpcode, displacementCase.name, operand, carry, address, cpu.F, want.flags)
						}
						wantRegisters := beforeRegisters
						if x != 1 && z != 6 {
							wantRegisters[z] = want.value
						}
						if got := testCBRegisterState(cpu); got != wantRegisters {
							t.Fatalf("%02XCB %02X (%s): registers=%02X, want %02X", prefix, byteOpcode, displacementCase.name, got, wantRegisters)
						}
						if want.writes {
							if memory.writes != 1 || len(memory.writeAddrs) != 1 || memory.writeAddrs[0] != address || memory.data[address] != want.value {
								t.Fatalf("%02XCB %02X (%s): writes=%d addresses=%v value=%02X, want one write of %02X to %04X", prefix, byteOpcode, displacementCase.name, memory.writes, memory.writeAddrs, memory.data[address], want.value, address)
							}
						} else if memory.writes != 0 || memory.data[address] != operand {
							t.Fatalf("%02XCB %02X (%s): unexpected BIT write count=%d value=%02X", prefix, byteOpcode, displacementCase.name, memory.writes, memory.data[address])
						}
					}
				}
			}
		}
	}
}

func indexPrefixName(prefix, opcode byte) string {
	return baseOpcodeName(prefix) + baseOpcodeName(opcode)
}

func indexSubstitutionOpcode(opcode byte) bool {
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	if x == 0 {
		if z == 1 && (y&1 == 1 || y>>1 == 2) || z == 2 && y>>1 == 2 || z == 3 && y>>1 == 2 {
			return true
		}
		if (z == 4 || z == 5) && (y == 4 || y == 5 || y == 6) {
			return true
		}
		if z == 6 && (y == 4 || y == 5 || y == 6) {
			return true
		}
	}
	if x == 1 && opcode != 0x76 {
		if y == 6 || z == 6 {
			return true
		}
		return y == 4 || y == 5 || z == 4 || z == 5
	}
	if x == 2 {
		return z == 6 || z == 4 || z == 5
	}
	switch opcode {
	case 0xE1, 0xE5, 0xE3, 0xE9, 0xF9:
		return true
	}
	return false
}

func seedIndexedOracleCase(cpu *CPU, memory *testMemory, prefix, opcode byte) {
	cpu.PC, cpu.SP = 0x4000, 0x9ABC
	cpu.A, cpu.F = 0xA7^opcode, 0xD5^opcode&0x28
	cpu.B, cpu.C, cpu.D, cpu.E = 0x13^opcode, 0x27+opcode, 0x39^opcode, 0x4B+opcode
	cpu.H, cpu.L = 0x5D^opcode, 0x6F+opcode
	cpu.AAlt, cpu.FAlt, cpu.BAlt, cpu.CAlt = 0x81, 0x42, 0x23, 0x64
	cpu.DAlt, cpu.EAlt, cpu.HAlt, cpu.LAlt = 0x45, 0x86, 0xA7, 0xC8
	cpu.IX, cpu.IY, cpu.I, cpu.R, cpu.IM = 0x1357, 0x2468, 0x39, 0xFC, 2
	cpu.IFF1, cpu.IFF2, cpu.IRQ, cpu.AcknowledgeByte = true, false, false, 0x6E
	memory.data[cpu.PC], memory.data[cpu.PC+1] = prefix, opcode
	memory.data[cpu.PC+2], memory.data[cpu.PC+3], memory.data[cpu.PC+4] = 0x34, 0x12, 0xA9
	memory.data[0x306F] = 0xB6
	memory.data[0x1234], memory.data[0x1235] = 0xD2, 0xE4
	memory.data[cpu.SP], memory.data[cpu.SP+1] = 0x68, 0x24
}

func refreshOracleRegister(value byte) byte {
	return value&0x80 | (value+1)&0x7F
}

func indexedBaseRegister(state upperBaseState, code byte) byte {
	indexes := [8]int{2, 3, 4, 5, 6, 7, -1, 0}
	return state.registers[indexes[code]]
}

func setIndexedBaseRegister(state *upperBaseState, code, value byte) {
	indexes := [8]int{2, 3, 4, 5, 6, 7, -1, 0}
	if code != 6 {
		state.registers[indexes[code]] = value
	}
}

func indexedHalf(state upperBaseState, prefix, code byte) byte {
	pair := state.ix
	if prefix == 0xFD {
		pair = state.iy
	}
	if code == 4 {
		return byte(pair >> 8)
	}
	if code == 5 {
		return byte(pair)
	}
	return indexedBaseRegister(state, code)
}

func setIndexedHalf(state *upperBaseState, prefix, code, value byte) {
	pair := state.ix
	if prefix == 0xFD {
		pair = state.iy
	}
	if code == 4 {
		pair = uint16(value)<<8 | pair&0x00FF
	} else if code == 5 {
		pair = pair&0xFF00 | uint16(value)
	} else {
		setIndexedBaseRegister(state, code, value)
		return
	}
	if prefix == 0xDD {
		state.ix = pair
	} else {
		state.iy = pair
	}
}

func indexedPair(state upperBaseState, prefix byte) uint16 {
	if prefix == 0xDD {
		return state.ix
	}
	return state.iy
}

func setIndexedPair(state *upperBaseState, prefix byte, value uint16) {
	if prefix == 0xDD {
		state.ix = value
	} else {
		state.iy = value
	}
}

func indexedIncDecFlags(old, result, initialFlags byte, decrement bool) byte {
	flags := initialFlags & oracleFlagC
	flags |= result & (oracleFlagS | oracleFlagX | oracleFlagY)
	if result == 0 {
		flags |= oracleFlagZ
	}
	if decrement {
		flags |= oracleFlagN
		if old&0x0F == 0 {
			flags |= oracleFlagH
		}
		if old == 0x80 {
			flags |= oracleFlagPV
		}
	} else {
		if old&0x0F == 0x0F {
			flags |= oracleFlagH
		}
		if old == 0x7F {
			flags |= oracleFlagPV
		}
	}
	return flags
}

func expectedIndexedSubstitution(prefix, opcode byte, before upperBaseState, memory *testMemory) upperBaseExpected {
	want := upperBaseExpected{state: before}
	pc := before.pc
	read := func(address uint16) byte {
		value := memory.data[address]
		want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'R', address: address, value: value})
		return value
	}
	write := func(address uint16, value byte) {
		want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'W', address: address, value: value})
	}
	fetchByte := func() byte {
		value := read(pc)
		pc++
		return value
	}
	read(before.pc)
	pc++
	want.state.r = refreshOracleRegister(want.state.r)
	_ = fetchByte()
	want.state.r = refreshOracleRegister(want.state.r)
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	pair := indexedPair(before, prefix)
	cycles := uint32(8)

	if x == 0 && z == 1 && (y&1 == 1 || y>>1 == 2) {
		if y&1 == 0 {
			low := uint16(fetchByte())
			high := uint16(fetchByte())
			setIndexedPair(&want.state, prefix, low|high<<8)
			cycles = 14
		} else {
			other := uint32(pair)
			selectedPair := (y >> 1) & 3
			selected := uint32(upperPair(before, selectedPair))
			if selectedPair == 2 {
				selected = uint32(pair)
			} else if selectedPair == 3 {
				selected = uint32(before.sp)
			}
			sum := other + selected
			result := uint16(sum)
			flags := before.registers[1] & (oracleFlagS | oracleFlagZ | oracleFlagPV)
			flags |= byte(result>>8) & (oracleFlagX | oracleFlagY)
			if (other&0x0FFF)+(selected&0x0FFF) > 0x0FFF {
				flags |= oracleFlagH
			}
			if sum > 0xFFFF {
				flags |= oracleFlagC
			}
			want.state.registers[1] = flags
			setIndexedPair(&want.state, prefix, result)
			cycles = 15
		}
	} else if x == 0 && z == 2 && y>>1 == 2 {
		low := uint16(fetchByte())
		high := uint16(fetchByte())
		address := low | high<<8
		if y&1 == 0 {
			write(address, byte(pair))
			write(address+1, byte(pair>>8))
		} else {
			lowValue := uint16(read(address))
			highValue := uint16(read(address + 1))
			setIndexedPair(&want.state, prefix, lowValue|highValue<<8)
		}
		cycles = 20
	} else if x == 0 && z == 3 && y>>1 == 2 {
		if y&1 == 0 {
			pair++
		} else {
			pair--
		}
		setIndexedPair(&want.state, prefix, pair)
		cycles = 10
	} else if x == 0 && (z == 4 || z == 5) && y == 6 {
		displacement := int8(fetchByte())
		address := uint16(int32(pair) + int32(displacement))
		old := read(address)
		result := old + 1
		if z == 5 {
			result = old - 1
		}
		want.state.registers[1] = indexedIncDecFlags(old, result, before.registers[1], z == 5)
		write(address, result)
		cycles = 23
	} else if x == 0 && z == 6 && y == 6 {
		displacement := int8(fetchByte())
		value := fetchByte()
		address := uint16(int32(pair) + int32(displacement))
		write(address, value)
		cycles = 19
	} else if x == 1 && opcode != 0x76 && (y == 6 || z == 6) {
		displacement := int8(fetchByte())
		address := uint16(int32(pair) + int32(displacement))
		if z == 6 {
			value := read(address)
			setIndexedBaseRegister(&want.state, y, value)
		} else {
			value := indexedBaseRegister(before, z)
			write(address, value)
		}
		cycles = 19
	} else if x == 2 && z == 6 {
		displacement := int8(fetchByte())
		address := uint16(int32(pair) + int32(displacement))
		value := read(address)
		want.state.registers[0], want.state.registers[1] = expectedBaseALU(y, before.registers[0], value, before.registers[1])
		cycles = 19
	} else if x == 0 && (z == 4 || z == 5) && (y == 4 || y == 5) {
		old := indexedHalf(before, prefix, y)
		result := old + 1
		if z == 5 {
			result = old - 1
		}
		setIndexedHalf(&want.state, prefix, y, result)
		want.state.registers[1] = indexedIncDecFlags(old, result, before.registers[1], z == 5)
		cycles = 8
	} else if x == 0 && z == 6 && (y == 4 || y == 5) {
		value := fetchByte()
		setIndexedHalf(&want.state, prefix, y, value)
		cycles = 11
	} else if x == 1 && opcode != 0x76 {
		value := indexedHalf(before, prefix, z)
		setIndexedHalf(&want.state, prefix, y, value)
		cycles = 8
	} else if x == 2 {
		value := indexedHalf(before, prefix, z)
		want.state.registers[0], want.state.registers[1] = expectedBaseALU(y, before.registers[0], value, before.registers[1])
		cycles = 8
	} else {
		switch opcode {
		case 0xE1:
			low := uint16(read(before.sp))
			high := uint16(read(before.sp + 1))
			setIndexedPair(&want.state, prefix, low|high<<8)
			want.state.sp = before.sp + 2
			cycles = 14
		case 0xE5:
			want.state.sp = before.sp - 2
			write(want.state.sp+1, byte(pair>>8))
			write(want.state.sp, byte(pair))
			cycles = 15
		case 0xE3:
			low := uint16(read(before.sp))
			high := uint16(read(before.sp + 1))
			write(before.sp, byte(pair))
			write(before.sp+1, byte(pair>>8))
			setIndexedPair(&want.state, prefix, low|high<<8)
			cycles = 23
		case 0xE9:
			want.state.pc = pair
		case 0xF9:
			want.state.sp = pair
			cycles = 10
		}
	}
	if opcode != 0xE9 {
		want.state.pc = pc
	}
	want.cycles = cycles
	return want
}

func expectedIgnoredIndexPrefix(prefix, opcode byte, before upperBaseState, memory *testMemory, ioRead byte) upperBaseExpected {
	if opcode < 0x40 {
		lowerBefore := lowerBaseState{registers: before.registers, pc: before.pc + 1, sp: before.sp}
		lower := expectedLowerBase(opcode, lowerBefore, memory)
		want := upperBaseExpected{state: before, cycles: lower.cycles + 4}
		want.state.pc, want.state.sp = lower.state.pc, lower.state.sp
		want.state.registers = lower.state.registers
		want.state.r = refreshOracleRegister(refreshOracleRegister(before.r))
		want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'R', address: before.pc, value: memory.data[before.pc]})
		for _, address := range lower.reads {
			want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'R', address: address, value: memory.data[address]})
		}
		for index, address := range lower.writes {
			want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'W', address: address, value: lower.writeValues[index]})
		}
		return want
	}
	if opcode < 0x40 {
		panic("unreachable lower opcode")
	}
	if opcode < 0xC0 {
		want := upperBaseExpected{state: before, cycles: 8}
		want.state.pc = before.pc + 2
		want.state.r = refreshOracleRegister(refreshOracleRegister(before.r))
		want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'R', address: before.pc, value: memory.data[before.pc]}, testTransaction{device: 'M', operation: 'R', address: before.pc + 1, value: memory.data[before.pc+1]})
		x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
		if x == 1 {
			if opcode == 0x76 {
				want.state.halted = true
				want.cycles = 8
			} else {
				value := indexedBaseRegister(before, z)
				if z == 6 {
					address := upperPair(before, 2)
					value = memory.data[address]
					want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'R', address: address, value: value})
				}
				if y == 6 {
					address := upperPair(before, 2)
					want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'W', address: address, value: value})
				} else {
					setIndexedBaseRegister(&want.state, y, value)
				}
				if y == 6 || z == 6 {
					want.cycles = 11
				}
			}
		} else {
			value := indexedBaseRegister(before, z)
			if z == 6 {
				address := upperPair(before, 2)
				value = memory.data[address]
				want.transactions = append(want.transactions, testTransaction{device: 'M', operation: 'R', address: address, value: value})
				want.cycles = 11
			}
			want.state.registers[0], want.state.registers[1] = expectedBaseALU(y, before.registers[0], value, before.registers[1])
		}
		return want
	}
	preSuffix := before
	preSuffix.pc++
	preSuffix.r = refreshOracleRegister(preSuffix.r)
	want := upperBaseOracle(opcode, preSuffix, memory, ioRead)
	want.cycles += 4
	want.transactions = append([]testTransaction{{device: 'M', operation: 'R', address: before.pc, value: memory.data[before.pc]}}, want.transactions...)
	return want
}

func TestAllOrdinaryDDFDSuffixesAgainstIndependentOracle(t *testing.T) {
	cpu, memory, io := newTestCPU()
	for _, prefix := range []byte{0xDD, 0xFD} {
		for opcodeValue := 0; opcodeValue < 256; opcodeValue++ {
			opcode := byte(opcodeValue)
			name := indexPrefixName(prefix, opcode)
			switch opcode {
			case 0xCB:
				continue // The complete DDCB/FDCB map is exercised by its independent matrix.
			case 0xED:
				t.Run(name+"/ED-ignored", func(t *testing.T) {
					cpu.Reset()
					clearBaseMemoryTrace(memory)
					memory.data[0x4000], memory.data[0x4001], memory.data[0x4002] = prefix, 0xED, 0x44
					cpu.PC, cpu.A, cpu.F, cpu.IX, cpu.IY, cpu.R = 0x4000, 1, 0xD5, 0x1357, 0x2468, 0xFC
					before := snapshotUpperBase(cpu)
					want := before
					want.registers[0], want.registers[1] = expectedBaseALU(2, 0, 1, before.registers[1])
					want.pc, want.r = 0x4003, refreshOracleRegister(refreshOracleRegister(refreshOracleRegister(before.r)))
					result := cpu.Step()
					if result.TStates != 12 || result.MachineTicks != 36 {
						t.Fatalf("Step=%+v, want 12 T-states / 36 ticks", result)
					}
					if got := snapshotUpperBase(cpu); got != want {
						t.Fatalf("state=%+v, want %+v", got, want)
					}
					wantTransactions := []testTransaction{
						{device: 'M', operation: 'R', address: 0x4000, value: prefix},
						{device: 'M', operation: 'R', address: 0x4001, value: 0xED},
						{device: 'M', operation: 'R', address: 0x4002, value: 0x44},
					}
					if !reflect.DeepEqual(*memory.transactions, wantTransactions) {
						t.Fatalf("transactions=%+v, want %+v", *memory.transactions, wantTransactions)
					}
				})
				continue
			case 0xDD, 0xFD:
				for _, lastPrefix := range []byte{0xDD, 0xFD} {
					lastPrefix := lastPrefix
					t.Run(name+"/last-"+baseOpcodeName(lastPrefix), func(t *testing.T) {
						cpu.Reset()
						clearBaseMemoryTrace(memory)
						memory.data[0x4000], memory.data[0x4001] = prefix, lastPrefix
						memory.data[0x4002], memory.data[0x4003], memory.data[0x4004] = 0x21, 0x34, 0x12
						cpu.PC, cpu.IX, cpu.IY, cpu.R = 0x4000, 0xAAAA, 0xBBBB, 0xFC
						before := snapshotUpperBase(cpu)
						want := before
						if lastPrefix == 0xDD {
							want.ix = 0x1234
						} else {
							want.iy = 0x1234
						}
						want.pc = 0x4005
						want.r = refreshOracleRegister(refreshOracleRegister(refreshOracleRegister(before.r)))
						result := cpu.Step()
						if result.TStates != 18 || result.MachineTicks != 54 {
							t.Fatalf("Step=%+v, want 18 T-states / 54 ticks", result)
						}
						if got := snapshotUpperBase(cpu); got != want {
							t.Fatalf("state=%+v, want %+v", got, want)
						}
						wantTransactions := []testTransaction{
							{device: 'M', operation: 'R', address: 0x4000, value: prefix},
							{device: 'M', operation: 'R', address: 0x4001, value: lastPrefix},
							{device: 'M', operation: 'R', address: 0x4002, value: 0x21},
							{device: 'M', operation: 'R', address: 0x4003, value: 0x34},
							{device: 'M', operation: 'R', address: 0x4004, value: 0x12},
						}
						if !reflect.DeepEqual(*memory.transactions, wantTransactions) {
							t.Fatalf("transactions=%+v, want %+v", *memory.transactions, wantTransactions)
						}
					})
				}
				continue
			}
			if indexSubstitutionOpcode(opcode) {
				continue
			}
			t.Run(name+"/ignored", func(t *testing.T) {
				cpu.Reset()
				clearBaseMemoryTrace(memory)
				io.reads, io.writes = io.reads[:0], io.writes[:0]
				seedIndexedOracleCase(cpu, memory, prefix, opcode)
				before := snapshotUpperBase(cpu)
				want := expectedIgnoredIndexPrefix(prefix, opcode, before, memory, io.readValue)
				result := cpu.Step()
				if result.TStates != want.cycles || result.MachineTicks != want.cycles*3 || result.TotalTStates != uint64(want.cycles) {
					t.Fatalf("Step=%+v, want %d T-states / %d ticks", result, want.cycles, want.cycles*3)
				}
				if got := snapshotUpperBase(cpu); got != want.state {
					t.Fatalf("state=%+v, want %+v", got, want.state)
				}
				if !reflect.DeepEqual(*memory.transactions, want.transactions) {
					t.Fatalf("transactions=%+v, want %+v", *memory.transactions, want.transactions)
				}
			})
		}
	}
}

func TestAllIndexedSubstitutionOpcodesAgainstIndependentOracle(t *testing.T) {
	profiles := []struct {
		name         string
		base         uint16
		displacement byte
	}{
		{name: "negative", base: 0x1301, displacement: 0xFE},
		{name: "zero", base: 0x2468, displacement: 0},
		{name: "positive", base: 0x12FC, displacement: 0x05},
		{name: "wrap", base: 0x0001, displacement: 0xFE},
		{name: "wrap-high", base: 0xFFFC, displacement: 0x05},
	}
	stackProfiles := []struct {
		name string
		sp   uint16
	}{
		{name: "stack-zero", sp: 0x0000},
		{name: "stack-one", sp: 0x0001},
		{name: "stack-wrap", sp: 0xFFFF},
	}
	cpu, memory, _ := newTestCPU()
	for _, prefix := range []byte{0xDD, 0xFD} {
		for opcodeValue := 0; opcodeValue < 256; opcodeValue++ {
			opcode := byte(opcodeValue)
			if !indexSubstitutionOpcode(opcode) {
				continue
			}
			cases := profiles[:1]
			if (opcode>>6 == 1 && ((opcode>>3)&7 == 6 || opcode&7 == 6)) || (opcode>>6 == 2 && opcode&7 == 6) || (opcode>>6 == 0 && ((opcode&7 == 4 || opcode&7 == 5) && (opcode>>3)&7 == 6 || opcode&7 == 6 && (opcode>>3)&7 == 6)) {
				cases = profiles
			}
			if opcode == 0xE1 || opcode == 0xE3 || opcode == 0xE5 {
				for _, stackProfile := range stackProfiles {
					stackProfile := stackProfile
					t.Run(indexPrefixName(prefix, opcode)+"/"+stackProfile.name, func(t *testing.T) {
						cpu.Reset()
						clearBaseMemoryTrace(memory)
						seedIndexedOracleCase(cpu, memory, prefix, opcode)
						cpu.SP = stackProfile.sp
						memory.data[cpu.PC+2], memory.data[cpu.PC+3] = 0x34, 0x12
						memory.data[cpu.SP], memory.data[cpu.SP+1] = 0x72, 0xA4
						before := snapshotUpperBase(cpu)
						want := expectedIndexedSubstitution(prefix, opcode, before, memory)
						result := cpu.Step()
						if result.TStates != want.cycles || result.MachineTicks != want.cycles*3 {
							t.Fatalf("Step=%+v, want %d T-states / %d ticks", result, want.cycles, want.cycles*3)
						}
						if got := snapshotUpperBase(cpu); got != want.state {
							t.Fatalf("state=%+v, want %+v", got, want.state)
						}
						if !reflect.DeepEqual(*memory.transactions, want.transactions) {
							t.Fatalf("transactions=%+v, want %+v", *memory.transactions, want.transactions)
						}
					})
				}
				continue
			}
			for _, profile := range cases {
				profile := profile
				t.Run(indexPrefixName(prefix, opcode)+"/"+profile.name, func(t *testing.T) {
					cpu.Reset()
					clearBaseMemoryTrace(memory)
					seedIndexedOracleCase(cpu, memory, prefix, opcode)
					indexValue := profile.base
					if prefix == 0xDD {
						cpu.IX = indexValue
					} else {
						cpu.IY = indexValue
					}
					memory.data[cpu.PC+2] = profile.displacement
					if opcode == 0x21 {
						memory.data[cpu.PC+2], memory.data[cpu.PC+3] = 0x34, 0x12
					}
					if opcode == 0x22 || opcode == 0x2A {
						memory.data[cpu.PC+2], memory.data[cpu.PC+3] = 0xFF, 0xFF
						memory.data[0xFFFF], memory.data[0] = 0x72, 0xA4
					}
					if opcode == 0x26 || opcode == 0x2E || opcode == 0x36 || opcode == 0xE5 {
						memory.data[cpu.PC+3] = 0xA9
					}
					address := uint16(int32(indexValue) + int32(int8(profile.displacement)))
					memory.data[address] = 0x96
					before := snapshotUpperBase(cpu)
					want := expectedIndexedSubstitution(prefix, opcode, before, memory)
					result := cpu.Step()
					if result.TStates != want.cycles || result.MachineTicks != want.cycles*3 || result.TotalTStates != uint64(want.cycles) {
						t.Fatalf("Step=%+v, want %d T-states / %d ticks", result, want.cycles, want.cycles*3)
					}
					if got := snapshotUpperBase(cpu); got != want.state {
						t.Fatalf("state=%+v, want %+v", got, want.state)
					}
					if !reflect.DeepEqual(*memory.transactions, want.transactions) {
						t.Fatalf("transactions=%+v, want %+v", *memory.transactions, want.transactions)
					}
				})
			}
		}
	}
}
