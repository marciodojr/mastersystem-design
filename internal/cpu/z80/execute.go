package z80

const (
	flagC  byte = 1 << 0
	flagN  byte = 1 << 1
	flagPV byte = 1 << 2
	flagX  byte = 1 << 3
	flagH  byte = 1 << 4
	flagY  byte = 1 << 5
	flagZ  byte = 1 << 6
	flagS  byte = 1 << 7
)

func (cpu *CPU) executeOpcode(opcode byte) uint32 {
	switch opcode {
	case 0xCB:
		return cpu.executeCB(cpu.fetchOpcode(), 0, nil)
	case 0xED:
		return cpu.executeED(cpu.fetchOpcode())
	case 0xDD, 0xFD:
		return cpu.executeIndex(opcode)
	}
	return cpu.executeBase(opcode, 0)
}

func (cpu *CPU) executeBase(opcode byte, index byte) uint32 {
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	p, q := y>>1, y&1
	if x == 0 {
		switch z {
		case 0:
			switch y {
			case 0:
				return 4
			case 1:
				cpu.A, cpu.AAlt = cpu.AAlt, cpu.A
				cpu.F, cpu.FAlt = cpu.FAlt, cpu.F
				return 4
			case 2:
				displacement := int8(cpu.fetchByte())
				cpu.B--
				if cpu.B != 0 {
					cpu.PC = uint16(int32(cpu.PC) + int32(displacement))
					return 13
				}
				return 8
			case 3:
				displacement := int8(cpu.fetchByte())
				cpu.PC = uint16(int32(cpu.PC) + int32(displacement))
				return 12
			default:
				displacement := int8(cpu.fetchByte())
				if cpu.condition(y - 4) {
					cpu.PC = uint16(int32(cpu.PC) + int32(displacement))
					return 12
				}
				return 7
			}
		case 1:
			if q == 0 {
				cpu.setPair(p, index, cpu.fetchWord())
				return 10
			}
			left := cpu.getPair(2, index)
			right := cpu.getPair(p, index)
			result := uint32(left) + uint32(right)
			cpu.F = (cpu.F & (flagS | flagZ | flagPV)) | byte(result>>8)&(flagX|flagY)
			if (left&0x0FFF)+(right&0x0FFF) > 0x0FFF {
				cpu.F |= flagH
			}
			if result > 0xFFFF {
				cpu.F |= flagC
			}
			cpu.setPair(2, index, uint16(result))
			return 11
		case 2:
			address := uint16(0)
			switch p {
			case 0:
				address = cpu.getPair(0, 0)
				if q == 0 {
					cpu.Memory.Write(address, cpu.A)
				} else {
					cpu.A = cpu.Memory.Read(address)
				}
				return 7
			case 1:
				address = cpu.getPair(1, 0)
				if q == 0 {
					cpu.Memory.Write(address, cpu.A)
				} else {
					cpu.A = cpu.Memory.Read(address)
				}
				return 7
			case 2:
				address = cpu.fetchWord()
				pair := cpu.getPair(2, index)
				if q == 0 {
					cpu.Memory.Write(address, byte(pair))
					cpu.Memory.Write(address+1, byte(pair>>8))
				} else {
					cpu.setPair(2, index, uint16(cpu.Memory.Read(address))|uint16(cpu.Memory.Read(address+1))<<8)
				}
				return 16
			default:
				address = cpu.fetchWord()
				if q == 0 {
					cpu.Memory.Write(address, cpu.A)
				} else {
					cpu.A = cpu.Memory.Read(address)
				}
				return 13
			}
		case 3:
			value := cpu.getPair(p, index)
			if q == 0 {
				value++
			} else {
				value--
			}
			cpu.setPair(p, index, value)
			return 6
		case 4, 5:
			value, address, memory := cpu.readRegister(y, index, false)
			oldCarry := cpu.F & flagC
			if z == 4 {
				value++
				cpu.F = oldCarry | sz53(value)
				if value == 0x80 {
					cpu.F |= flagPV
				}
				if value&0x0F == 0 {
					cpu.F |= flagH
				}
			} else {
				old := value
				value--
				cpu.F = oldCarry | flagN | sz53(value)
				if old == 0x80 {
					cpu.F |= flagPV
				}
				if old&0x0F == 0 {
					cpu.F |= flagH
				}
			}
			cpu.writeRegister(y, index, value, address, memory)
			if memory {
				return 11
			}
			return 4
		case 6:
			value := cpu.fetchByte()
			if y == 6 {
				address := cpu.getPair(2, index)
				cpu.Memory.Write(address, value)
				return 10
			}
			cpu.writeRegister(y, index, value, 0, false)
			return 7
		case 7:
			cpu.accumulatorOperation(y)
			return 4
		}
	}
	if x == 1 {
		if opcode == 0x76 {
			cpu.Halted = true
			return 4
		}
		value, address, memory := cpu.readRegister(z, index, y == 6)
		if memory && y != 6 {
			cpu.writeRegister(y, index, value, 0, false)
		} else if y == 6 && !memory {
			address = cpu.getPair(2, index)
			cpu.writeRegister(y, index, value, address, false)
		} else {
			cpu.writeRegister(y, index, value, address, memory)
		}
		if y == 6 || z == 6 {
			return 7
		}
		return 4
	}
	if x == 2 {
		value, _, memory := cpu.readRegister(z, index, false)
		cpu.alu(y, value)
		if memory {
			return 7
		}
		return 4
	}
	switch z {
	case 0:
		if cpu.condition(y) {
			cpu.PC = cpu.pop()
			return 11
		}
		return 5
	case 1:
		if q == 0 {
			value := cpu.pop()
			cpu.setStackPair(p, index, value)
			return 10
		}
		switch p {
		case 0:
			cpu.PC = cpu.pop()
			return 10
		case 1:
			cpu.B, cpu.BAlt = cpu.BAlt, cpu.B
			cpu.C, cpu.CAlt = cpu.CAlt, cpu.C
			cpu.D, cpu.DAlt = cpu.DAlt, cpu.D
			cpu.E, cpu.EAlt = cpu.EAlt, cpu.E
			cpu.H, cpu.HAlt = cpu.HAlt, cpu.H
			cpu.L, cpu.LAlt = cpu.LAlt, cpu.L
			return 4
		case 2:
			cpu.PC = cpu.getPair(2, index)
			return 4
		default:
			cpu.SP = cpu.getPair(2, index)
			return 6
		}
	case 2:
		address := cpu.fetchWord()
		if cpu.condition(y) {
			cpu.PC = address
		}
		return 10
	case 3:
		switch y {
		case 0:
			cpu.PC = cpu.fetchWord()
			return 10
		case 1:
			return cpu.executeCB(cpu.fetchOpcode(), 0, nil)
		case 2:
			port := cpu.fetchByte()
			cpu.IO.WritePort(port, cpu.A)
			return 11
		case 3:
			port := cpu.fetchByte()
			cpu.A = cpu.IO.ReadPort(port)
			return 11
		case 4:
			low := cpu.Memory.Read(cpu.SP)
			high := cpu.Memory.Read(cpu.SP + 1)
			value := cpu.getPair(2, index)
			cpu.Memory.Write(cpu.SP, byte(value))
			cpu.Memory.Write(cpu.SP+1, byte(value>>8))
			cpu.setPair(2, index, uint16(low)|uint16(high)<<8)
			return 19
		case 5:
			de, hl := cpu.getPair(1, 0), cpu.getPair(2, 0)
			cpu.setPair(1, 0, hl)
			cpu.setPair(2, 0, de)
			return 4
		case 6:
			cpu.IFF1, cpu.IFF2 = false, false
			cpu.eiDelay = 0
			return 4
		case 7:
			cpu.IFF1, cpu.IFF2 = true, true
			cpu.eiDelay = 2
			return 4
		}
	case 4:
		address := cpu.fetchWord()
		if cpu.condition(y) {
			cpu.push(cpu.PC)
			cpu.PC = address
			return 17
		}
		return 10
	case 5:
		if q == 0 {
			cpu.push(cpu.getStackPair(p, index))
			return 11
		}
		if p == 0 {
			address := cpu.fetchWord()
			cpu.push(cpu.PC)
			cpu.PC = address
			return 17
		}
		return 4
	case 6:
		cpu.alu(y, cpu.fetchByte())
		return 7
	case 7:
		cpu.push(cpu.PC)
		cpu.PC = uint16(y) * 8
		return 11
	}
	return 4
}

func (cpu *CPU) executeCB(opcode, index byte, address *uint16) uint32 {
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	var value byte
	var target uint16
	memory := z == 6
	if index != 0 {
		memory = true
		target = *address
		value = cpu.Memory.Read(target)
	} else if memory {
		target = cpu.getPair(2, 0)
		value = cpu.Memory.Read(target)
	} else {
		value, _, _ = cpu.readRegister(z, 0, false)
	}
	if x == 1 {
		carry := cpu.F & flagC
		bitSet := value&(1<<y) != 0
		cpu.F = carry | flagH
		if !bitSet {
			cpu.F |= flagZ | flagPV
		}
		if y == 7 && bitSet {
			cpu.F |= flagS
		}
		flagSource := value
		if index != 0 {
			flagSource = byte(target >> 8)
		}
		cpu.F |= flagSource & (flagX | flagY)
		if memory {
			return 12
		}
		return 8
	}
	if x == 2 {
		value &^= 1 << y
	} else if x == 3 {
		value |= 1 << y
	} else {
		carryOut := byte(0)
		switch y {
		case 0:
			carryOut = value >> 7
			value = value<<1 | carryOut
		case 1:
			carryOut = value & 1
			value = value>>1 | carryOut<<7
		case 2:
			carryOut = value >> 7
			value = value<<1 | (cpu.F & flagC)
		case 3:
			carryOut = value & 1
			value = value>>1 | (cpu.F&flagC)<<7
		case 4:
			carryOut = value >> 7
			value <<= 1
		case 5:
			carryOut = value & 1
			value = (value >> 1) | (value & 0x80)
		case 6:
			carryOut = value >> 7
			value = value<<1 | 1
		case 7:
			carryOut = value & 1
			value >>= 1
		}
		cpu.F = sz53(value) | parityFlag(value) | carryOut
	}
	if memory {
		cpu.Memory.Write(target, value)
		if index != 0 && z != 6 {
			cpu.writeRegister(z, 0, value, 0, false)
		}
	} else {
		cpu.writeRegister(z, 0, value, 0, false)
	}
	if memory {
		return 15
	}
	return 8
}

func (cpu *CPU) readRegister(code, index byte, indexedMemory bool) (byte, uint16, bool) {
	if code == 6 {
		address := cpu.getPair(2, index)
		return cpu.Memory.Read(address), address, true
	}
	if index != 0 && code == 4 {
		return byte(cpu.getPair(2, index) >> 8), 0, false
	}
	if index != 0 && code == 5 {
		return byte(cpu.getPair(2, index)), 0, false
	}
	switch code {
	case 0:
		return cpu.B, 0, false
	case 1:
		return cpu.C, 0, false
	case 2:
		return cpu.D, 0, false
	case 3:
		return cpu.E, 0, false
	case 4:
		return cpu.H, 0, false
	case 5:
		return cpu.L, 0, false
	default:
		return cpu.A, 0, false
	}
}

func (cpu *CPU) writeRegister(code, index, value byte, address uint16, memory bool) {
	if memory || code == 6 {
		cpu.Memory.Write(address, value)
		return
	}
	if index != 0 && code == 4 {
		pair := cpu.getPair(2, index)
		cpu.setPair(2, index, uint16(value)<<8|pair&0xFF)
		return
	}
	if index != 0 && code == 5 {
		pair := cpu.getPair(2, index)
		cpu.setPair(2, index, pair&0xFF00|uint16(value))
		return
	}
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

func (cpu *CPU) getPair(pair, index byte) uint16 {
	switch pair {
	case 0:
		return uint16(cpu.B)<<8 | uint16(cpu.C)
	case 1:
		return uint16(cpu.D)<<8 | uint16(cpu.E)
	case 2:
		if index == 1 {
			return cpu.IX
		}
		if index == 2 {
			return cpu.IY
		}
		return uint16(cpu.H)<<8 | uint16(cpu.L)
	default:
		return cpu.SP
	}
}

func (cpu *CPU) setPair(pair, index byte, value uint16) {
	switch pair {
	case 0:
		cpu.B, cpu.C = byte(value>>8), byte(value)
	case 1:
		cpu.D, cpu.E = byte(value>>8), byte(value)
	case 2:
		if index == 1 {
			cpu.IX = value
		} else if index == 2 {
			cpu.IY = value
		} else {
			cpu.H, cpu.L = byte(value>>8), byte(value)
		}
	case 3:
		cpu.SP = value
	}
}

func (cpu *CPU) getStackPair(pair, index byte) uint16 {
	if pair == 3 {
		return uint16(cpu.A)<<8 | uint16(cpu.F)
	}
	return cpu.getPair(pair, index)
}
func (cpu *CPU) setStackPair(pair, index byte, value uint16) {
	if pair == 3 {
		cpu.A, cpu.F = byte(value>>8), byte(value)
		return
	}
	cpu.setPair(pair, index, value)
}
func (cpu *CPU) push(value uint16) {
	cpu.SP--
	cpu.Memory.Write(cpu.SP, byte(value>>8))
	cpu.SP--
	cpu.Memory.Write(cpu.SP, byte(value))
}
func (cpu *CPU) pop() uint16 {
	low := uint16(cpu.Memory.Read(cpu.SP))
	cpu.SP++
	high := uint16(cpu.Memory.Read(cpu.SP))
	cpu.SP++
	return low | high<<8
}

func (cpu *CPU) condition(condition byte) bool {
	switch condition {
	case 0:
		return cpu.F&flagZ == 0
	case 1:
		return cpu.F&flagZ != 0
	case 2:
		return cpu.F&flagC == 0
	case 3:
		return cpu.F&flagC != 0
	case 4:
		return cpu.F&flagPV == 0
	case 5:
		return cpu.F&flagPV != 0
	case 6:
		return cpu.F&flagS == 0
	default:
		return cpu.F&flagS != 0
	}
}

func (cpu *CPU) alu(operation, value byte) {
	carry := byte(0)
	if cpu.F&flagC != 0 {
		carry = 1
	}
	switch operation {
	case 0, 1:
		if operation == 0 {
			carry = 0
		}
		result := uint16(cpu.A) + uint16(value) + uint16(carry)
		out := byte(result)
		cpu.F = sz53(out)
		if (cpu.A^value^out)&0x10 != 0 {
			cpu.F |= flagH
		}
		if (^(cpu.A ^ value) & (cpu.A ^ out) & 0x80) != 0 {
			cpu.F |= flagPV
		}
		if result > 0xFF {
			cpu.F |= flagC
		}
		cpu.A = out
	case 2, 3, 7:
		if operation == 2 || operation == 7 {
			carry = 0
		}
		result := int16(cpu.A) - int16(value) - int16(carry)
		out := byte(result)
		cpu.F = sz53(out) | flagN
		if (cpu.A^value^out)&0x10 != 0 {
			cpu.F |= flagH
		}
		if ((cpu.A ^ value) & (cpu.A ^ out) & 0x80) != 0 {
			cpu.F |= flagPV
		}
		if result < 0 {
			cpu.F |= flagC
		}
		if operation == 7 {
			cpu.F = cpu.F&^(flagX|flagY) | value&(flagX|flagY)
		}
		if operation != 7 {
			cpu.A = out
		}
	case 4:
		cpu.A &= value
		cpu.F = sz53(cpu.A) | parityFlag(cpu.A) | flagH
	case 5:
		cpu.A ^= value
		cpu.F = sz53(cpu.A) | parityFlag(cpu.A)
	case 6:
		cpu.A |= value
		cpu.F = sz53(cpu.A) | parityFlag(cpu.A)
	}
}

func (cpu *CPU) accumulatorOperation(operation byte) {
	carry := byte(0)
	switch operation {
	case 0:
		carry = cpu.A >> 7
		cpu.A = cpu.A<<1 | carry
	case 1:
		carry = cpu.A & 1
		cpu.A = cpu.A>>1 | carry<<7
	case 2:
		carry = cpu.A >> 7
		cpu.A = cpu.A<<1 | (cpu.F & flagC)
	case 3:
		carry = cpu.A & 1
		cpu.A = cpu.A>>1 | (cpu.F&flagC)<<7
	case 4:
		cpu.decimalAdjust()
		return
	case 5:
		cpu.A = ^cpu.A
		cpu.F = (cpu.F & (flagS | flagZ | flagPV | flagC)) | (cpu.A & (flagX | flagY)) | flagH | flagN
		return
	case 6:
		cpu.F = (cpu.F & (flagS | flagZ | flagPV)) | (cpu.A & (flagX | flagY)) | flagC
		return
	case 7:
		oldCarry := cpu.F & flagC
		cpu.F = (cpu.F & (flagS | flagZ | flagPV)) | (cpu.A & (flagX | flagY))
		if oldCarry != 0 {
			cpu.F |= flagH
		} else {
			cpu.F |= flagC
		}
		return
	}
	cpu.F = (cpu.F & (flagS | flagZ | flagPV)) | (cpu.A & (flagX | flagY)) | carry
}

func (cpu *CPU) decimalAdjust() {
	old := cpu.A
	correction := byte(0)
	carry := cpu.F&flagC != 0
	if cpu.F&flagH != 0 || (cpu.F&flagN == 0 && cpu.A&0x0F > 9) {
		correction |= 0x06
	}
	if carry || (cpu.F&flagN == 0 && cpu.A > 0x99) {
		correction |= 0x60
		carry = true
	}
	if cpu.F&flagN == 0 {
		cpu.A += correction
	} else {
		cpu.A -= correction
	}
	cpu.F = (cpu.F & flagN) | sz53(cpu.A) | parityFlag(cpu.A)
	if (old^cpu.A)&0x10 != 0 {
		cpu.F |= flagH
	}
	if carry {
		cpu.F |= flagC
	}
}

func sz53(value byte) byte {
	flags := value & (flagS | flagX | flagY)
	if value == 0 {
		flags |= flagZ
	}
	return flags
}
func parityFlag(value byte) byte {
	value ^= value >> 4
	value &= 0x0F
	value ^= value >> 2
	value ^= value >> 1
	if value&1 == 0 {
		return flagPV
	}
	return 0
}
