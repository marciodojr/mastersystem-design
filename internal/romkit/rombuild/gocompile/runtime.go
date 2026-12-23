package gocompile

import "encoding/binary"

const (
	vdpControl = 0xbf
	vdpData    = 0xbe
)

func (c *compiler) startup(entry int, banks *bankLayout) {
	copy(c.code, []byte{0xf3, 0x31, byte(stackTop & 0xff), byte(stackTop >> 8), jump, byte(codeStart & 0xff), byte(codeStart >> 8)})
	copy(c.code[0x38:], []byte{0xed, 0x4d}) // RETI
	copy(c.code[0x66:], []byte{0xed, 0x45}) // RETN
	if c.bankShadow != 0 {
		// codeStart is in the mapper's permanently visible first KiB.
		for i, bank := range []byte{0, 0, 1, 2} {
			c.emit(0x3e, bank)
			c.word(0x32, 0xfffc+i)
		}
	}
	c.emit(0xed, 0x56) // IM 1
	if banks == nil || !c.copyInitialRAM(banks) {
		c.initializeRAM()
	}
	if c.bankShadow != 0 {
		c.emit(0x3e, 2)
		c.word(0x32, c.bankShadow)
	}
	c.branch(call, entry)
	c.bind(c.trap)
	c.emit(0x76) // HALT
	c.branch(jump, c.trap)
}

// copyInitialRAM uses a switched image only when it saves space overall.
// The copy costs 21 fixed bytes versus 15 for the normal zero-fill loop.
// Sparse tables and full banks retain the existing inline stores.
func (c *compiler) copyInitialRAM(banks *bankLayout) bool {
	size := c.static - staticStart
	stores := 0
	for _, item := range c.data {
		if item.value > 0xff {
			stores += 6
		} else if item.value != 0 {
			stores += 5
		}
	}
	if stores <= size+6 {
		return false
	}
	image := make([]byte, size)
	for _, item := range c.data {
		binary.LittleEndian.PutUint16(image[item.address-staticStart:], uint16(item.value))
	}
	entry, err := banks.place("initial RAM", image)
	if err != nil {
		return false
	}
	c.emit(0x3e, entry[0])
	c.word(0x32, 0xffff)
	c.word(loadHL, 0x8000+int(binary.LittleEndian.Uint16(entry[1:])))
	c.word(loadDE, staticStart)
	c.word(loadBC, size)
	c.emit(0xed, 0xb0) // LDIR
	c.emit(0x3e, 2)
	c.word(0x32, 0xffff) // Restore slot 2 before startup sets its shadow.
	return true
}

func (c *compiler) initializeRAM() {
	if c.static > staticStart {
		c.word(loadHL, staticStart)
		c.clearMemory(c.static - staticStart)
	}
	for _, item := range c.data {
		// Static slots start cleared. Leave the high byte untouched when
		// only the low byte needs a value, as in a table of dialogue glyphs.
		if item.value == 0 {
			continue
		}
		if item.value <= 0xff {
			c.emit(0x3e, byte(item.value)) // LD A,n
			c.word(0x32, item.address)     // LD (nn),A
		} else {
			c.word(loadHL, item.value)
			c.word(0x22, item.address) // LD (nn), HL
		}
	}
}

func (e *emitter) clearMemory(bytes int) {
	if bytes == 0 {
		return
	}
	loop := e.label()
	e.word(loadBC, bytes)
	e.bind(loop)
	e.emit(0x36, 0x00, 0x23, 0x0b, 0x78, 0xb1) // LD (HL),0; INC HL; DEC BC; LD A,B; OR C
	e.branch(jumpNZ, loop)
}

func (c *compiler) fillScreen() {
	c.prologue(0)
	c.videoRegister(1, 0)
	c.videoRegister(0, 4)
	c.videoRegister(2, 0x0e)
	c.videoRegister(5, 0x7e)
	c.videoRegister(6, 0)
	c.videoRegister(7, 0)
	c.videoRegister(8, 0)
	c.videoRegister(9, 0)
	c.videoAddress(0x4000)
	c.clearVRAM(32) // Pattern zero
	c.videoAddress(0x7800)
	c.clearVRAM(32 * 24 * 2)
	c.videoAddress(0x7f00)
	c.emit(0x3e, 0xd0, 0xd3, vdpData) // Sprite list terminator
	c.videoAddress(0xc000)
	c.emit(0xdd, 0x7e, 0x04, 0xe6, 0x3f, 0xd3, vdpData) // LD A,(IX+4); AND $3F; OUT
	c.videoRegister(1, 0x40)
	c.epilogue()
}

func (e *emitter) videoRegister(register, value byte) {
	e.emit(0x3e, value, 0xd3, vdpControl, 0x3e, 0x80|register, 0xd3, vdpControl)
}

func (e *emitter) videoAddress(address int) {
	e.emit(0x3e, byte(address), 0xd3, vdpControl, 0x3e, byte(address>>8), 0xd3, vdpControl)
}

func (e *emitter) clearVRAM(bytes int) {
	loop := e.label()
	e.word(loadBC, bytes)
	e.bind(loop)
	e.emit(0xaf, 0xd3, vdpData, 0x0b, 0x78, 0xb1) // XOR A; OUT; DEC BC; LD A,B; OR C
	e.branch(jumpNZ, loop)
}

func (e *emitter) prologue(frame int) {
	e.emit(0xdd, 0xe5, 0xdd, 0x21, 0, 0, 0xdd, 0x39) // PUSH IX; LD IX,0; ADD IX,SP
	if frame > 0 {
		e.word(loadHL, -frame)
		e.emit(0x39, 0xf9) // ADD HL,SP; LD SP,HL
	}
}

func (e *emitter) epilogue() {
	e.emit(0xdd, 0xf9, 0xdd, 0xe1, 0xc9) // LD SP,IX; POP IX; RET
}
