package gocompile

// Three rows of name entries for the unshifted header and its
// intermediate positions. The remaining space holds cache state and a dirty
// flag per column. These pages sit immediately below the stack.
const (
	hudRaw       = staticLimit
	hudLow       = hudRaw + 256
	hudHigh      = hudLow + 256
	hudMiddle    = hudHigh + 256
	hudExtra     = hudMiddle + 256
	hudLift      = hudRaw + 192
	hudPending   = hudLift + 1
	hudReady     = hudPending + 1
	hudFirst     = hudReady + 1
	hudRest      = hudFirst + 2
	hudColumn    = hudRest + 2
	hudCount     = hudColumn + 1
	hudSources   = hudCount + 1 // Three pointers into the tile asset.
	hudLength    = hudSources + 6
	hudDirty     = hudRaw + 224
	hudBytes     = 3 * 256
	hudFineBytes = 4*256 + 96
)

// ResetHeader invalidates the pattern cache. Capture the new name entries
// on the first PrepareHeader, after the application has drawn the scene.
func (c *compiler) resetHeader() {
	c.emit(0xaf)
	c.word(0x32, hudLift)
	c.word(0x32, hudReady)
	if c.headerRAM == hudFineBytes {
		c.word(0x32, hudLength)
	}
	c.videoRegister(9, 0)
	c.emit(0xc9)
}

// Append a range of spare pattern IDs to the four-pixel cache.
func (c *compiler) addHeaderTiles() {
	c.prologue(0)
	c.checkByte(6, 97)
	c.emit(0xb7)
	c.branch(jumpZ, c.trap)
	c.emit(0x47, 0xdd, 0x56, 4) // B=count, D=first
	c.word(0x3a, hudLength)
	c.emit(0x6f, 0x26, hudExtra>>8, 0x80, 0xfe, 97)
	c.branch(jumpNC, c.trap)
	c.word(0x32, hudLength)
	c.emit(0x78, 0x3d, 0x82)
	c.branch(jumpC, c.trap)
	c.emit(0x72, 0x14, 0x23, 0x10, 0xfb) // (HL)=D; INC D; INC HL; DJNZ
	c.epilogue()
}

// Check the pattern number in HL against the tiles argument. Return
// the 32-byte pattern offset in HL and the first pattern address in DE.
func (c *compiler) headerPatternOffset() {
	c.emit(0xdd, 0x5e, 4, 0xdd, 0x56, 5, 0x1a, 0x4f, 0x13, 0x1a, 0x47, 0x13)
	c.emit(0xb7, 0xed, 0x42)
	c.branch(jumpNC, c.trap)
	c.emit(0x09)
	for range 5 {
		c.emit(0x29)
	}
}

// Reload one half of the optional slot list from its original tile
// numbers while the display is blank. Use unrolled OUTI so that a
// 48-tile batch and the audio driver fit within a single frame.
func (c *compiler) restoreHeaderTiles() {
	c.prologue(0)
	c.selectAsset(4)
	c.emit(0xdd, 0x7e, 6, 0xb7, 0x3e, 0, 0x28, 2, 0x3e, 48)
	c.word(0x32, hudColumn)
	c.emit(0x3e, 48)
	c.word(0x32, hudCount)
	loop := c.label()
	c.bind(loop)
	c.word(0x3a, hudColumn)
	c.emit(0x6f, 0x26, hudExtra>>8, 0x6e, 0x26, 0) // HL = original tile
	c.headerPatternOffset()
	c.vramWriteAddress()
	c.emit(0x19, 0x0e, vdpData)
	for range 32 {
		c.emit(0xed, 0xa3)
	}
	c.word(loadHL, hudColumn)
	c.emit(0x34, 0x23, 0x35)
	c.branch(jumpNZ, loop)
	c.restoreBank()
	c.epilogue()
}

func (c *compiler) setHeaderTile() {
	c.prologue(0)
	c.loadArgument(8)
	c.word(loadDE, 448)
	c.checkBelow()
	c.nameTableOffset(2)
	c.word(loadDE, hudRaw)
	c.emit(0x19, 0xdd, 0x7e, 8, 0x46, 0x77, 0xa8, 0x4f) // C = old low XOR new low
	c.emit(0x23, 0xdd, 0x7e, 9, 0x46, 0x77, 0x2b, 0xa8, 0xb1)
	unchanged := c.label()
	c.branch(jumpZ, unchanged)
	c.emit(0xdd, 0x7e, 6, 0xc6, byte(hudDirty&255), 0x5f, 0x16, hudDirty>>8, 0x3e, 1, 0x12)
	c.bind(unchanged)
	// Unaligned glyphs span two cells. Leave the visible patterns alone
	// until PrepareHeader rebuilds the affected column.
	c.word(0x3a, hudLift)
	c.emit(0xe6, 7)
	done := c.label()
	c.branch(jumpNZ, done)
	c.word(0x3a, hudLift)
	c.emit(0x0f, 0x0f, 0x0f, 0x47, 0x7d, 0x07, 0x07, 0xe6, 3, 0x90) // row - lift/8
	c.emit(0x30, 2, 0xc6, 28)                                       // wrap negative rows
	c.emit(0x57, 0x7d, 0xe6, 63, 0x5f, 0x7a, 0x0f, 0x0f, 0x57, 0xe6, 0xc0, 0xb3, 0xd3, vdpControl)
	c.emit(0x7a, 0xe6, 7, 0xf6, 0x78, 0xd3, vdpControl)
	c.emit(0xdd, 0x7e, 8, 0xd3, vdpData, 0xdd, 0x7e, 9, 0xd3, vdpData)
	c.bind(done)
	c.epilogue()
}

// Index a word at base + 2 * column. Source and cache pages are aligned.
func (c *compiler) headerIndex(base int) {
	c.word(0x3a, hudColumn)
	c.emit(0x87, 0xc6, byte(base), 0x6f, 0x26, byte(base>>8))
}

// Build a shifted column from a tile asset. A pair of adjacent patterns
// contributes a suffix and prefix to each composite. The first partial
// row is clipped by the top of the display.
func (c *compiler) headerColumn() {
	// Gather the three pattern pointers before streaming to the VDP.
	for i := range 3 {
		c.headerIndex(hudRaw + 64*i)
		c.emit(0x5e, 0x23, 0x56, 0xeb) // HL = pattern
		c.headerPatternOffset()
		c.emit(0x19)
		c.word(0x22, hudSources+2*i)
	}
	// Each cached offset needs three patterns per column.
	if c.headerRAM == hudFineBytes {
		c.headerSlice(hudLow, 2)
		c.headerSlice(hudHigh, 6)
		c.headerSlice(hudMiddle, 4)
	} else {
		c.headerSlice(hudLow, 3)
		c.headerSlice(hudHigh, 5)
	}
}

func (c *compiler) headerSlice(base, pixels int) {
	shift := pixels * 4 // Four bitplanes per scanline.
	for row := range 3 {
		if base == hudMiddle {
			// The middle position uses a list of free pattern numbers.
			c.word(0x3a, hudColumn)
			c.emit(0xc6, byte(32*row), 0x6f, 0x26, hudExtra>>8, 0x5e, 0x16, 0)
		} else {
			i := row
			if base == hudHigh {
				i += 3
			}
			start, index := hudFirst, 32*i
			if i >= 2 {
				start, index = hudRest, index-36
			}
			c.word(0x2a, start)
			c.word(0x3a, hudColumn)
			if i == 1 {
				// The second row straddles the two ranges at column 4.
				c.emit(0xfe, 4)
				low := c.label()
				c.branch(jumpC, low)
				c.word(0x2a, hudRest)
				c.emit(0xd6, 36)
				c.bind(low)
			}
			c.emit(0xc6, byte(index), 0x5f, 0x16, 0, 0x19, 0xeb)
		}
		c.headerIndex(base + 64*row)
		c.emit(0x73, 0x23, 0x72, 0xeb)
		for range 5 {
			c.emit(0x29)
		}
		c.vramWriteAddress()
		c.word(loadBC, (32-shift)<<8|vdpData)
		if row == 0 {
			c.emit(0xaf, 0xd3, vdpData, 0, 0, 0x10, 0xfa) // Blank clipped pixels.
		} else {
			c.word(0x2a, hudSources+2*(row-1))
			c.word(loadDE, shift)
			c.emit(0x19, 0xed, 0xa3, 0x20, 0xfc) // ADD HL,DE; OUTI; JR NZ
		}
		c.word(0x2a, hudSources+2*row)
		c.emit(0x06, byte(shift), 0xed, 0xa3, 0x20, 0xfc)
	}
}

func (c *compiler) prepareHeader() {
	c.prologue(0)
	c.selectAsset(4)
	c.word(0x3a, hudReady)
	c.emit(0xb7)
	ready := c.label()
	c.branch(jumpNZ, ready)
	if c.headerRAM == hudFineBytes {
		c.word(0x3a, hudLength)
		c.emit(0xfe, 96)
		c.branch(jumpNZ, c.trap)
	}
	for i, start := range []int{hudFirst, hudRest} {
		c.loadArgument(byte(6 + 2*i))
		c.word(loadDE, []int{448 - 36 + 1, 448 - 156 + 1}[i])
		c.checkBelow()
		c.word(0x22, start)
	}
	c.videoAddress(0x3800)
	c.word(loadHL, hudRaw)
	c.word(loadBC, 192<<8|vdpData)
	c.emit(0xed, 0xa2, 0x20, 0xfc)
	c.word(loadHL, hudDirty)
	// All columns need to be generated on the first pass.
	c.emit(0x06, 32, 0x36, 1, 0x23, 0x10, 0xfb)
	c.emit(0x3e, 1)
	c.word(0x32, hudReady)
	busy, done := c.label(), c.label()
	c.branch(jump, busy)
	c.bind(ready)
	// CPIR skips clean columns. A third position leaves time to
	// refresh one nine-pattern column instead of two six-pattern columns.
	if c.headerRAM == hudBytes {
		c.emit(0x3e, 2)
		c.word(0x32, hudCount)
	}
	loop, clean := c.label(), c.label()
	c.bind(loop)
	c.word(loadHL, hudDirty)
	c.word(loadBC, 32)
	c.emit(0x3e, 1, 0xed, 0xb1)
	c.branch(jumpNZ, clean)
	c.emit(0x2b, 0x36, 0, 0x7d, 0xd6, byte(hudDirty&255))
	c.word(0x32, hudColumn)
	c.headerColumn()
	if c.headerRAM == hudBytes {
		c.word(loadHL, hudCount)
		c.emit(0x35)
		c.branch(jumpNZ, loop)
	}
	c.bind(busy)
	c.word(loadHL, 0)
	c.branch(jump, done)
	c.bind(clean)
	c.word(loadHL, 1)
	c.bind(done)
	c.restoreBank()
	c.epilogue()
}

func (c *compiler) panHeader() {
	c.prologue(0)
	c.checkByte(4, 25)
	c.emit(0xe6, 7)
	c.word(loadHL, hudRaw)
	emit := c.label()
	c.branch(jumpZ, emit)
	if c.headerRAM == hudFineBytes {
		for i, page := range []int{hudLow, hudMiddle, hudHigh} {
			c.emit(0xfe, byte(2+i*2))
			c.word(loadHL, page)
			c.branch(jumpZ, emit)
		}
		c.branch(jump, c.trap)
	} else {
		c.emit(0xfe, 3)
		c.word(loadHL, hudLow)
		c.branch(jumpZ, emit)
		c.emit(0xfe, 5)
		c.branch(jumpNZ, c.trap)
		c.word(loadHL, hudHigh)
	}
	c.bind(emit)
	c.word(0x3a, hudLift)
	c.emit(0xdd, 0xbe, 4)
	changed := c.label()
	c.branch(jumpNZ, changed)
	c.pollVBlank()
	c.epilogue()
	c.bind(changed)
	c.emit(0xdd, 0x7e, 4)
	c.word(0x32, hudLift)
	// R9 wraps at 224 lines. The first row is floor(R9 / 8).
	c.emit(0x47, 0x3e, 224, 0x90, 0xfe, 224, 0x38, 1, 0xaf)
	c.word(0x32, hudPending)
	c.emit(0x0f, 0x0f, 0x0f, 0xe6, 31, 0x57, 0x0e, vdpData)
	// Use unrolled OUTI as in ScrollHeader. A pan leaves the old
	// copy of the scenery row immediately below the new one.
	c.pollVBlank()
	c.emit(0x7a)
	for i := range 3 {
		if i != 0 {
			c.nextRow()
		}
		c.rowAddress(true)
		for range 64 {
			c.emit(0xed, 0xa3)
		}
	}
	c.word(0x3a, hudPending)
	c.writeVerticalScroll()
	c.epilogue()
}
