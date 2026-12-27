package gocompile

func (c *compiler) setVerticalScroll() {
	c.prologue(0)
	c.checkByte(4, 224)
	c.writeVerticalScroll()
	c.epilogue()
}

func (c *compiler) writeVerticalScroll() {
	c.emit(0xd3, vdpControl, 0x3e, 0x89, 0xd3, vdpControl)
}

// Set up a 64-byte transfer at name-table row A. D keeps the row
// number, HL the buffer and C the data port across both transfers.
func (c *compiler) rowAddress(write bool) {
	high := byte(0x38)
	if write {
		high |= 0x40
	}
	c.emit(0x57, 0x0f, 0x0f, 0x5f)                      // LD D,A; RRCA twice; LD E,A
	c.emit(0xe6, 0xc0, 0xd3, vdpControl)                // low byte = (row & 3) * 64
	c.emit(0x7b, 0xe6, 7, 0xf6, high, 0xd3, vdpControl) // high = base + row/4
}

func (c *compiler) nextRow() {
	c.emit(0x7a, 0x3c, 0xfe, 28, 0x38, 1, 0xaf) // A = (D+1) % 28
}

const headerBytes = 3 * 64 // Two status rows and one row of scenery.

func (c *compiler) scrollHeader() {
	c.prologue(headerBytes)
	c.checkByte(4, 28)
	c.emit(0x57) // LD D,A
	c.checkByte(6, 28)
	// Adjacent rows differ by ±1 or ±27 across the name-table wrap.
	c.emit(0x92) // SUB D
	valid := c.label()
	for _, delta := range []byte{1, 255, 27, 229} {
		c.emit(0xfe, delta)
		c.branch(jumpZ, valid)
	}
	c.branch(jump, c.trap)
	c.bind(valid)

	// Read the overlapping source rows into a temporary stack buffer
	// before VBlank. Allow extra time between reads during active display.
	c.word(loadHL, 0)
	c.emit(0x39, 0x0e, vdpData, 0x7a) // ADD HL,SP; LD C,$BE; LD A,D
	for i := range 3 {
		if i != 0 {
			c.nextRow()
		}
		c.rowAddress(false)
		c.emit(0x06, 64, 0xed, 0xa2, 0x20, 0xfc) // LD B,64; INI; JR NZ,-4
	}

	c.pollVBlank()
	c.word(loadHL, 0)
	c.emit(0x39, 0xdd, 0x7e, 6)
	done := c.label()
	for i := range 3 {
		if i == 2 {
			// Only an upward pan exposes a new row below the header.
			// Extend the top of the playfield into that row.
			c.emit(0xdd, 0x7e, 4, 0xba) // LD A,(IX+4); CP D
			c.branch(jumpNZ, done)
		}
		if i != 0 {
			c.nextRow()
		}
		c.rowAddress(true)
		// Unrolled OUTI saves five T-states per byte during VBlank.
		// The VDP sees only the low byte (C) of the port address.
		for range 64 {
			c.emit(0xed, 0xa3)
		}
	}
	c.bind(done)
	c.emit(0xdd, 0x7e, 6, 0x87, 0x87, 0x87) // row * 8
	c.writeVerticalScroll()
	c.epilogue()
}
