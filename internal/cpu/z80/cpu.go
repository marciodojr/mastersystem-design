package z80

// CPU is an instruction-stepped Z80-compatible processor. Memory and IO are
// deliberately separate; IRQ is a logical assertion of the active-low /INT pin.
type CPU struct {
	A, F, B, C, D, E, H, L                         byte
	AAlt, FAlt, BAlt, CAlt, DAlt, EAlt, HAlt, LAlt byte
	IX, IY, SP, PC                                 uint16
	I, R                                           byte
	IFF1, IFF2                                     bool
	IM                                             byte
	Halted                                         bool

	Memory          Memory
	IO              IO
	IRQ             bool
	AcknowledgeByte byte

	totalTStates       uint64
	eiDelay            uint8
	pvResetOnInterrupt bool
}

// StepResult reports one instruction, interrupt entry, or HALT cycle.
type StepResult struct {
	TStates      uint32
	MachineTicks uint32
	TotalTStates uint64
}

// NewCPU creates a CPU with deterministic defaults. memory must be non-nil;
// a nil IO boundary behaves as an undriven port returning $FF.
func NewCPU(memory Memory, io IO) *CPU {
	if memory == nil {
		panic("z80: memory must not be nil")
	}
	if io == nil {
		io = nullIO{}
	}
	cpu := &CPU{Memory: memory, IO: io}
	cpu.Reset()
	return cpu
}

// Reset applies the project reset policy: all visible registers and transient
// state are zeroed, IM is 0, interrupts are disabled, and accounting is cleared.
func (cpu *CPU) Reset() {
	*cpu = CPU{Memory: cpu.Memory, IO: cpu.IO, AcknowledgeByte: 0xFF}
}

// SetInterrupt supplies the logical /INT level and the separate acknowledge
// byte used by IM 0 and IM 2. Passing no source leaves the deterministic $FF.
func (cpu *CPU) SetInterrupt(asserted bool, acknowledgeByte byte) {
	cpu.IRQ = asserted
	cpu.AcknowledgeByte = acknowledgeByte
}

// SetInterruptLine updates only /INT, retaining the current acknowledge byte.
func (cpu *CPU) SetInterruptLine(asserted bool) { cpu.IRQ = asserted }

// TotalTStates returns cumulative CPU time since the last reset.
func (cpu *CPU) TotalTStates() uint64 { return cpu.totalTStates }

// Step executes one instruction, accepts a pending maskable interrupt, or
// advances one repeated HALT cycle.
func (cpu *CPU) Step() StepResult {
	tStates := cpu.step()
	cpu.totalTStates += uint64(tStates)
	return StepResult{
		TStates:      tStates,
		MachineTicks: tStates * 3,
		TotalTStates: cpu.totalTStates,
	}
}

func (cpu *CPU) step() uint32 {
	acceptingInterrupt := cpu.IRQ && cpu.IFF1 && cpu.eiDelay == 0
	if cpu.pvResetOnInterrupt {
		if acceptingInterrupt {
			cpu.F &^= flagPV
		}
		cpu.pvResetOnInterrupt = false
	}
	if acceptingInterrupt {
		return cpu.acceptInterrupt()
	}
	if cpu.Halted {
		cpu.incrementRefresh()
		return 4
	}
	opcode := cpu.fetchOpcode()
	var cycles uint32
	switch opcode {
	case 0x00:
		cycles = 4
	case 0x76:
		cpu.Halted = true
		cycles = 4
	default:
		cycles = cpu.executeOpcode(opcode)
	}
	if cpu.eiDelay > 0 {
		cpu.eiDelay--
	}
	return cycles
}

func (cpu *CPU) acceptInterrupt() uint32 {
	cpu.Halted = false
	cpu.IFF1, cpu.IFF2 = false, false
	cpu.incrementRefresh()
	switch cpu.IM {
	case 0:
		cycles := cpu.executeOpcode(cpu.AcknowledgeByte)
		if cpu.eiDelay > 0 {
			cpu.eiDelay--
		}
		return cycles + 2
	case 2:
		address := uint16(cpu.I)<<8 | uint16(cpu.AcknowledgeByte)
		low := uint16(cpu.Memory.Read(address))
		high := uint16(cpu.Memory.Read(address + 1))
		cpu.push(cpu.PC)
		cpu.PC = low | high<<8
		return 19
	default:
		cpu.push(cpu.PC)
		cpu.PC = 0x0038
		return 13
	}
}

func (cpu *CPU) fetchOpcode() byte {
	value := cpu.Memory.Read(cpu.PC)
	cpu.PC++
	cpu.incrementRefresh()
	return value
}

func (cpu *CPU) fetchByte() byte {
	value := cpu.Memory.Read(cpu.PC)
	cpu.PC++
	return value
}

func (cpu *CPU) fetchWord() uint16 {
	low := uint16(cpu.fetchByte())
	return low | uint16(cpu.fetchByte())<<8
}

func (cpu *CPU) incrementRefresh() { cpu.R = (cpu.R & 0x80) | ((cpu.R + 1) & 0x7F) }

type nullIO struct{}

func (nullIO) ReadPort(uint8) uint8   { return 0xFF }
func (nullIO) WritePort(uint8, uint8) {}
