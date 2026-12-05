package z80

func (cpu *CPU) executeIndex(prefix byte) uint32 {
	index := byte(1)
	if prefix == 0xFD {
		index = 2
	}
	prefixes := uint32(1)
	opcode := cpu.fetchOpcode()
	for opcode == 0xDD || opcode == 0xFD {
		prefixes++
		if opcode == 0xFD {
			index = 2
		} else {
			index = 1
		}
		opcode = cpu.fetchOpcode()
	}
	extra := (prefixes - 1) * 4
	if opcode == 0xED {
		return prefixes*4 + cpu.executeED(cpu.fetchOpcode())
	}
	if opcode == 0xCB {
		displacement := int8(cpu.fetchByte())
		cbOpcode := cpu.fetchByte()
		address := uint16(int32(cpu.getPair(2, index)) + int32(displacement))
		return extra + cpu.executeCB(cbOpcode, index, &address) + 8
	}

	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	if x == 1 && opcode != 0x76 && (y == 6 || z == 6) {
		displacement := int8(cpu.fetchByte())
		address := uint16(int32(cpu.getPair(2, index)) + int32(displacement))
		if z == 6 {
			value := cpu.Memory.Read(address)
			cpu.writeRegister(y, 0, value, 0, false)
		} else {
			value, _, _ := cpu.readRegister(z, 0, false)
			cpu.Memory.Write(address, value)
		}
		return extra + 19
	}
	if x == 2 && z == 6 {
		displacement := int8(cpu.fetchByte())
		address := uint16(int32(cpu.getPair(2, index)) + int32(displacement))
		cpu.alu(y, cpu.Memory.Read(address))
		return extra + 19
	}
	if x == 0 && (z == 4 || z == 5) && y == 6 {
		displacement := int8(cpu.fetchByte())
		address := uint16(int32(cpu.getPair(2, index)) + int32(displacement))
		value := cpu.Memory.Read(address)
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
		cpu.Memory.Write(address, value)
		return extra + 23
	}
	if x == 0 && z == 6 && y == 6 {
		displacement := int8(cpu.fetchByte())
		value := cpu.fetchByte()
		address := uint16(int32(cpu.getPair(2, index)) + int32(displacement))
		cpu.Memory.Write(address, value)
		return extra + 19
	}
	return extra + 4 + cpu.executeBase(opcode, index)
}

func (cpu *CPU) executeED(opcode byte) uint32 {
	x, y, z := opcode>>6, (opcode>>3)&7, opcode&7
	p, q := y>>1, y&1
	if x == 1 {
		switch z {
		case 0:
			value := cpu.IO.ReadPort(byte(cpu.getPair(0, 0)))
			if y != 6 {
				cpu.writeRegister(y, 0, value, 0, false)
			}
			cpu.F = (cpu.F & flagC) | sz53(value) | parityFlag(value)
			return 12
		case 1:
			value := byte(0)
			if y != 6 {
				value, _, _ = cpu.readRegister(y, 0, false)
			}
			cpu.IO.WritePort(byte(cpu.getPair(0, 0)), value)
			return 12
		case 2:
			left := cpu.getPair(2, 0)
			right := cpu.getPair(p, 0)
			carry := uint32(0)
			if cpu.F&flagC != 0 {
				carry = 1
			}
			if q == 0 {
				result := uint32(left) - uint32(right) - carry
				out := uint16(result)
				cpu.F = byte(out>>8)&(flagS|flagX|flagY) | flagN
				if out == 0 {
					cpu.F |= flagZ
				}
				if (left^right^out)&0x1000 != 0 {
					cpu.F |= flagH
				}
				if ((left ^ right) & (left ^ out) & 0x8000) != 0 {
					cpu.F |= flagPV
				}
				if uint32(left) < uint32(right)+carry {
					cpu.F |= flagC
				}
				cpu.setPair(2, 0, out)
			} else {
				result := uint32(left) + uint32(right) + carry
				out := uint16(result)
				cpu.F = byte(out>>8) & (flagS | flagX | flagY)
				if out == 0 {
					cpu.F |= flagZ
				}
				if (left&0x0FFF)+(right&0x0FFF)+uint16(carry) > 0x0FFF {
					cpu.F |= flagH
				}
				if (^(left ^ right) & (left ^ out) & 0x8000) != 0 {
					cpu.F |= flagPV
				}
				if result > 0xFFFF {
					cpu.F |= flagC
				}
				cpu.setPair(2, 0, out)
			}
			return 15
		case 3:
			address := cpu.fetchWord()
			if q == 0 {
				value := cpu.getPair(p, 0)
				cpu.Memory.Write(address, byte(value))
				cpu.Memory.Write(address+1, byte(value>>8))
			} else {
				value := uint16(cpu.Memory.Read(address)) | uint16(cpu.Memory.Read(address+1))<<8
				cpu.setPair(p, 0, value)
			}
			return 20
		case 4:
			old := cpu.A
			cpu.A = 0
			cpu.F = flagN
			cpu.alu(2, old)
			return 8
		case 5:
			cpu.PC = cpu.pop()
			cpu.IFF1 = cpu.IFF2
			return 14
		case 6:
			switch y {
			case 0, 1, 4, 5:
				cpu.IM = 0
			case 2, 6:
				cpu.IM = 1
			default:
				cpu.IM = 2
			}
			return 8
		case 7:
			cycles := uint32(8)
			switch y {
			case 0:
				cpu.I = cpu.A
				cycles = 9
			case 1:
				cpu.R = cpu.A
				cycles = 9
			case 2:
				cpu.A = cpu.I
				cpu.F = (cpu.F & flagC) | sz53(cpu.A)
				if cpu.IFF2 {
					cpu.F |= flagPV
				}
				cpu.pvResetOnInterrupt = true
				cycles = 9
			case 3:
				cpu.A = cpu.R
				cpu.F = (cpu.F & flagC) | sz53(cpu.A)
				if cpu.IFF2 {
					cpu.F |= flagPV
				}
				cpu.pvResetOnInterrupt = true
				cycles = 9
			case 4:
				cpu.nibbleRotate(false)
				cycles = 18
			case 5:
				cpu.nibbleRotate(true)
				cycles = 18
			}
			return cycles
		}
	}
	if x == 2 && y >= 4 && z <= 3 {
		return cpu.blockOperation(y, z)
	}
	// Undefined ED encodings are deterministic 8-T-state no-ops.
	return 8
}

func (cpu *CPU) nibbleRotate(left bool) {
	address := cpu.getPair(2, 0)
	memory := cpu.Memory.Read(address)
	if left {
		cpu.Memory.Write(address, memory<<4|cpu.A&0x0F)
		cpu.A = cpu.A&0xF0 | memory>>4
	} else {
		cpu.Memory.Write(address, cpu.A<<4|memory>>4)
		cpu.A = cpu.A&0xF0 | memory&0x0F
	}
	cpu.F = (cpu.F & flagC) | sz53(cpu.A) | parityFlag(cpu.A)
}

func (cpu *CPU) blockOperation(y, z byte) uint32 {
	decrement := y&1 != 0
	repeat := y&2 != 0
	delta := uint16(1)
	if decrement {
		delta = 0xFFFF
	}
	bc := cpu.getPair(0, 0)
	hl := cpu.getPair(2, 0)
	de := cpu.getPair(1, 0)
	var repeatAgain bool
	switch z {
	case 0: // LDI/LDD/LDIR/LDDR
		value := cpu.Memory.Read(hl)
		cpu.Memory.Write(de, value)
		hl += delta
		de += delta
		bc--
		cpu.setPair(2, 0, hl)
		cpu.setPair(1, 0, de)
		cpu.setPair(0, 0, bc)
		sum := cpu.A + value
		cpu.F = (cpu.F & (flagS | flagZ | flagC)) | (sum & flagX) | (sum&0x02)<<4
		if bc != 0 {
			cpu.F |= flagPV
		}
		repeatAgain = bc != 0
	case 1: // CPI/CPD/CPIR/CPDR
		value := cpu.Memory.Read(hl)
		result := cpu.A - value
		half := (cpu.A^value^result)&0x10 != 0
		hl += delta
		bc--
		cpu.setPair(2, 0, hl)
		cpu.setPair(0, 0, bc)
		adjusted := result
		if half {
			adjusted--
		}
		cpu.F = (cpu.F & flagC) | flagN | (result & flagS)
		if result == 0 {
			cpu.F |= flagZ
		}
		if half {
			cpu.F |= flagH
		}
		if bc != 0 {
			cpu.F |= flagPV
		}
		cpu.F |= adjusted&flagX | (adjusted&0x02)<<4
		repeatAgain = bc != 0 && result != 0
	case 2: // INI/IND/INIR/INDR
		value := cpu.IO.ReadPort(cpu.C)
		cpu.Memory.Write(hl, value)
		hl += delta
		cpu.B--
		cpu.setPair(2, 0, hl)
		adjust := uint16(value) + uint16(cpu.C) + 1
		if decrement {
			adjust = uint16(value) + uint16(cpu.C-1)
		}
		cpu.blockIOFlags(value, adjust)
		repeatAgain = cpu.B != 0
	case 3: // OUTI/OUTD/OTIR/OTDR
		value := cpu.Memory.Read(hl)
		cpu.IO.WritePort(cpu.C, value)
		hl += delta
		cpu.B--
		cpu.setPair(2, 0, hl)
		cpu.blockIOFlags(value, uint16(value)+uint16(byte(hl)))
		repeatAgain = cpu.B != 0
	}
	if repeat && repeatAgain {
		cpu.PC -= 2
		return 21
	}
	return 16
}

func (cpu *CPU) blockIOFlags(value byte, sum uint16) {
	cpu.F = cpu.B & (flagS | flagX | flagY)
	if cpu.B == 0 {
		cpu.F |= flagZ
	}
	if value&0x80 != 0 {
		cpu.F |= flagN
	}
	if sum > 0xFF {
		cpu.F |= flagH | flagC
	}
	parityInput := byte(sum&7) ^ cpu.B
	cpu.F |= parityFlag(parityInput) | (cpu.B & (flagX | flagY))
}
