package gocompile

import "github.com/marciodojr/mastersystem-design/internal/romkit/tilemap"

const (
	controllerPortA = 0xdc
	controllerPortB = 0xdd
	psgPort         = 0x7f
)

func (c *compiler) loadArgument(offset byte) {
	c.emit(0xdd, 0x6e, offset, 0xdd, 0x66, offset+1) // LD L,(IX+n); LD H,(IX+n+1)
}

// checkBelow traps when HL >= DE and otherwise preserves HL.
func (c *compiler) checkBelow() {
	c.emit(0xb7, 0xed, 0x52) // OR A; SBC HL,DE
	c.branch(jumpNC, c.trap)
	c.emit(0x19) // ADD HL,DE
}

func (c *compiler) vramWriteAddress() {
	c.emit(0x7d, 0xd3, vdpControl, 0x7c, 0xf6, 0x40, 0xd3, vdpControl)
}

func (c *compiler) sendVDPBytes(count byte) {
	c.emit(0x06, count) // LD B,count
	loop := c.label()
	c.bind(loop)
	c.emit(0x7e, 0xd3, vdpData, 0x23, 0x05) // LD A,(HL); OUT; INC HL; DEC B
	c.branch(jumpNZ, loop)
}

func (c *compiler) waitVBlank() {
	c.pollVBlank()
	c.emit(0xc9)
}

func (c *compiler) pollVBlank() {
	loop := c.label()
	c.bind(loop)
	c.emit(0xdb, vdpControl, 0xe6, 0x80) // IN A,($BF); AND $80
	c.branch(jumpZ, loop)
}

func (c *compiler) setHorizontalScroll() {
	c.prologue(0)
	// Preserve the FillScreen Mode 4 setup. Boolean arguments are 0 or 1.
	c.emit(0xdd, 0x7e, 6, 0x87, 0xdd, 0xb6, 8) // A = 2*lockTop | maskLeft
	c.emit(0x0f, 0x0f, 0x0f, 0xf6, 4)          // RRCA × 3 moves the flags to bits 6 and 5
	c.emit(0xd3, vdpControl, 0x3e, 0x80, 0xd3, vdpControl)
	c.emit(0xdd, 0x7e, 4, 0xd3, vdpControl, 0x3e, 0x88, 0xd3, vdpControl)
	c.epilogue()
}

func (c *compiler) buttonPressed(port, mask byte) {
	c.emit(0xdb, port, 0xe6, mask)
	c.word(loadHL, 0)
	c.emit(0xc0, 0x23, 0xc9) // RET NZ; INC HL; RET
}

func (c *compiler) uploadTile() {
	c.prologue(0)
	c.selectAsset(6)
	c.loadArgument(6)
	c.emit(0x5e, 0x23, 0x56) // Source tile count into DE.
	c.loadArgument(8)
	c.checkBelow()
	for range 5 {
		c.emit(0x29) // ADD HL,HL
	}
	c.emit(0xeb) // Source byte offset into DE.
	c.loadArgument(6)
	c.emit(0x23, 0x23, 0x19, pushHL) // Skip the count prefix and keep the source pointer.
	c.loadArgument(4)
	c.word(loadDE, 448)
	c.checkBelow()
	for range 5 {
		c.emit(0x29)
	}
	c.vramWriteAddress()
	c.emit(popHL)
	c.sendVDPBytes(32)
	c.restoreBank()
	c.epilogue()
}

func (c *compiler) uploadPalette() {
	c.uploadColorBank(0xc000)
}

func (c *compiler) uploadSpritePalette() {
	c.uploadColorBank(0xc010)
}

func (c *compiler) uploadColorBank(address int) {
	c.prologue(0)
	c.videoAddress(address)
	c.loadArgument(4)
	c.sendVDPBytes(16)
	c.epilogue()
}

func (c *compiler) assetWord(switched bool) {
	c.prologue(0)
	if switched {
		c.selectAsset(4)
	}
	c.loadArgument(4)
	c.emit(0x5e, 0x23, 0x66, 0x6b) // Read the first little-endian word into HL.
	if switched {
		c.restoreBank()
	}
	c.epilogue()
}

func (c *compiler) uploadTilemap(staged bool) {
	c.prologue(0)
	c.selectAsset(4)
	c.videoRegister(1, 0) // Blank the display for the full name-table transfer.
	c.loadArgument(4)
	c.emit(0x7e, 0x23, 0xb7) // LD A,(HL); INC HL; OR A
	noPalette := c.label()
	c.branch(jumpZ, noPalette)
	c.videoAddress(0xc010)
	c.sendVDPBytes(16)
	c.bind(noPalette)
	c.videoAddress(0x7800)
	if staged {
		// With the display off each OTIR copies 256 bytes, leaving B at zero.
		// Six blocks fit between successive NTSC vertical blanks.
		c.word(loadBC, vdpData)
		for range tilemap.Size / 256 {
			c.emit(0xed, 0xb3)
		}
	} else {
		c.word(loadBC, tilemap.Size)
		loop := c.label()
		c.bind(loop)
		c.emit(0x7e, 0xd3, vdpData, 0x23) // LD A,(HL); OUT; INC HL
		c.emit(0x0b, 0x78, 0xb1)          // DEC BC; LD A,B; OR C
		c.branch(jumpNZ, loop)
		c.videoRegister(1, 0x40)
	}
	c.restoreBank()
	c.epilogue()
}

func (c *compiler) setBackgroundColor() {
	c.prologue(0)
	c.loadArgument(4)
	c.word(loadDE, 16)
	c.checkBelow()
	c.emit(0x7d, 0xd3, vdpControl) // LD A,L; OUT: low byte of the CRAM address.
	c.emit(0x3e, 0xc0, 0xd3, vdpControl)
	c.loadArgument(6)
	c.emit(0x7d, 0xe6, 0x3f, 0xd3, vdpData)
	c.epilogue()
}

func (c *compiler) setBackgroundTile(rows int) {
	c.prologue(0)
	c.loadArgument(8)
	c.word(loadDE, 448)
	c.checkBelow()
	c.nameTableOffset(rows)
	c.word(loadDE, 0x3800)
	c.emit(0x19)
	c.vramWriteAddress()
	c.loadArgument(8)
	c.emit(0x7d, 0xd3, vdpData, 0x7c, 0xd3, vdpData)
	c.epilogue()
}

func (c *compiler) nameTableOffset(rows int) {
	c.loadArgument(4)
	c.word(loadDE, rows)
	c.checkBelow()
	for range 6 {
		c.emit(0x29)
	}
	c.emit(0x44, 0x4d) // Keep row * 64 in BC.
	c.loadArgument(6)
	c.word(loadDE, 32)
	c.checkBelow()
	c.emit(0x29, 0x09) // Column * 2 + row offset.
}

func (c *compiler) restoreMapTile() {
	c.writeMapTile(false)
}

func (c *compiler) lowerMapTile() {
	c.writeMapTile(true)
}

func (c *compiler) writeMapTile(lower bool) {
	c.prologue(0)
	c.selectAsset(8)
	c.nameTableOffset(24)
	c.emit(pushHL)
	c.word(loadDE, 0x3800)
	c.emit(0x19)
	c.vramWriteAddress()
	c.loadArgument(8)
	c.emit(0x7e, 0x23, 0xb7) // Skip the palette flag and optional colors.
	patterns := c.label()
	c.branch(jumpZ, patterns)
	c.word(loadDE, 16)
	c.emit(0x19)
	c.bind(patterns)
	c.emit(0xd1, 0x19) // POP DE; ADD HL,DE
	if lower {
		c.emit(0x7e, 0xd3, vdpData, 0x23, 0x7e, 0xe6, 0xef, 0xd3, vdpData)
	} else {
		c.sendVDPBytes(2)
	}
	c.restoreBank()
	c.epilogue()
}

func (c *compiler) checkByte(offset, limit byte) {
	c.emit(0xdd, 0x7e, offset, 0xfe, limit) // LD A,(IX+n); CP limit
	c.branch(jumpNC, c.trap)
}

func (c *compiler) setSprite() {
	c.prologue(0)
	// The entire attribute table fits on page $3F. Use byte arguments
	// directly to leave room for scrolling and tile writes during VBlank.
	c.checkByte(8, 192)
	c.checkByte(4, 64)
	c.emit(0x87, 0xf6, 0x80) // A = $80 + slot*2
	c.spriteAddress()
	c.emit(0xdd, 0x7e, 6, 0xd3, vdpData, 0xdd, 0x7e, 10, 0xd3, vdpData)
	c.emit(0xdd, 0x7e, 4)
	c.spriteAddress()
	c.emit(0xdd, 0x7e, 8, 0x3d, 0xd3, vdpData) // The sprite table stores Y minus one.
	c.epilogue()
}

// Set four row-major patterns as a single 16x16 pose. Each half of
// the Mode 4 attribute table needs just one address and one transfer.
func (c *compiler) setSprite16() {
	c.prologue(0)
	c.checkByte(6, 248)         // Both X coordinates must fit in a byte.
	c.emit(0x57, 0xc6, 8, 0x5f) // D = x, E = x+8
	c.checkByte(8, 184)
	c.checkByte(10, 253)
	c.emit(0x47) // B = pattern
	c.checkByte(4, 61)
	c.emit(0x87, 0xf6, 0x80)
	c.spriteAddress()
	for i := range 4 {
		if i%2 == 0 {
			c.emit(0x7a) // LD A,D
		} else {
			c.emit(0x7b) // LD A,E
		}
		c.emit(0xd3, vdpData, 0x78, 0xd3, vdpData) // X, pattern
		if i < 3 {
			c.emit(0x04) // INC B
		}
	}
	c.emit(0xdd, 0x7e, 4)
	c.spriteAddress()
	c.emit(0xdd, 0x7e, 8, 0x3d, 0xd3, vdpData, 0xd3, vdpData) // y-1 twice
	c.emit(0xc6, 8, 0xd3, vdpData, 0xd3, vdpData)             // y+7 twice
	c.epilogue()
}

func (c *compiler) spriteAddress() {
	c.emit(0xd3, vdpControl, 0x3e, 0x7f, 0xd3, vdpControl)
}

func (c *compiler) setSpriteRowY() {
	c.prologue(0)
	c.checkByte(8, 192)
	c.checkByte(6, 65)
	c.emit(0xb7) // OR A
	c.branch(jumpZ, c.trap)
	c.emit(0x47) // LD B,A
	c.checkByte(4, 64)
	c.emit(0x80, 0xfe, 65) // first + count <= 64
	c.branch(jumpNC, c.trap)
	c.emit(0x90) // SUB B
	c.spriteAddress()
	c.emit(0xdd, 0x7e, 8, 0x3d, 0xd3, vdpData, 0x10, 0xfc) // OUT; DJNZ -4
	c.epilogue()
}

func (c *compiler) spriteYAddress() {
	c.word(loadDE, 0x3f00)
	c.emit(0x19)
	c.vramWriteAddress()
}

func (c *compiler) hideSprite() {
	c.prologue(0)
	c.loadArgument(4)
	c.word(loadDE, 64)
	c.checkBelow()
	c.spriteYAddress()
	c.emit(0x3e, 0xe0, 0xd3, vdpData)
	c.epilogue()
}

func (c *compiler) setSpriteCount() {
	c.prologue(0)
	c.loadArgument(4)
	c.word(loadDE, 65)
	c.checkBelow()
	c.emit(0x7d, 0xfe, 64)
	full := c.label()
	c.branch(jumpZ, full)
	c.spriteYAddress()
	c.emit(0x3e, 0xd0, 0xd3, vdpData)
	c.bind(full)
	c.epilogue()
}

func (c *compiler) environmentFlags() {
	c.prologue(0)
	c.loadArgument(6)
	c.word(loadDE, tilemap.Rows*tilemap.Columns)
	c.checkBelow()
	if !c.byteEnvironments {
		c.emit(0x29) // ADD HL,HL for two-byte cells.
	}
	c.emit(0xeb) // EX DE,HL
	c.loadArgument(4)
	c.emit(0x19) // ADD HL,DE
	if c.byteEnvironments {
		c.emit(0x6e, 0x26, 0) // LD L,(HL); LD H,0
		// Match the word reader's timing so later PSG writes stay aligned.
		c.word(loadDE, 0)
		c.emit(0x19) // LD DE,0 + ADD HL,DE take 21 T-states.
	} else {
		c.emit(0x5e, 0x23, 0x66, 0x6b)
	}
	c.epilogue()
}

func (c *compiler) entityAddress() {
	c.loadArgument(4)
	c.emit(0x5e, 0x23, 0x56) // Read record count into DE.
	c.loadArgument(6)
	c.checkBelow()
	c.emit(0x29, 0x29, 0xeb) // Four bytes per record.
	c.loadArgument(4)
	c.emit(0x23, 0x23, 0x19)
}

func (c *compiler) entityPosition() {
	c.prologue(0)
	c.entityAddress()
	c.emit(0x5e, 0x23, 0x66, 0x6b)
	c.epilogue()
}

func (c *compiler) entityType() {
	c.prologue(0)
	c.entityAddress()
	c.emit(0x23, 0x23, 0x6e, 0x26, 0)
	c.epilogue()
}

func (c *compiler) entityDefinition() {
	c.prologue(0)
	c.entityAddress()
	c.emit(0x23, 0x23, 0x23, 0x6e, 0x26, 0)
	c.epilogue()
}

func (c *compiler) actorByte() {
	c.prologue(0)
	c.loadArgument(4)
	c.emit(0x5e, 0x23, 0x56)
	c.loadArgument(6)
	c.checkBelow()
	c.emit(0xeb)
	c.loadArgument(4)
	c.emit(0x23, 0x23, 0x19, 0x6e, 0x26, 0)
	c.epilogue()
}

func (c *compiler) mutePSG() {
	for _, value := range []byte{0x9f, 0xbf, 0xdf, 0xff} {
		c.emit(0x3e, value, 0xd3, psgPort)
	}
}

func (c *compiler) startEffect() {
	c.prologue(0)
	c.mutePSG()
	for _, value := range []byte{0x80, 0, 0xa0, 0, 0xc0, 0, 0xe0} {
		c.emit(0x3e, value, 0xd3, psgPort)
	}
	c.loadArgument(4)
	c.word(0x22, c.psgState)
	c.emit(0xaf) // XOR A
	c.word(0x32, c.psgState+2)
	c.epilogue()
}

func (c *compiler) stepEffect() {
	decrement, terminate, write, store := c.label(), c.label(), c.label(), c.label()
	c.word(0x2a, c.psgState) // LD HL,(cursor)
	c.emit(0x7c, 0xb5, 0xc8) // LD A,H; OR L; RET Z
	c.word(0x3a, c.psgState+2)
	c.emit(0xb7)
	c.branch(jumpNZ, decrement)
	c.emit(0x7e, 0x23, 0xb7) // Duration
	c.branch(jumpZ, terminate)
	c.emit(0x4f, 0x46, 0x23, 0x78, 0xb7) // Keep duration in C and count in B.
	c.branch(jumpZ, store)
	c.bind(write)
	c.emit(0x7e, 0xd3, psgPort, 0x23, 0x05)
	c.branch(jumpNZ, write)
	c.bind(store)
	c.word(0x22, c.psgState)
	c.emit(0x79) // LD A,C
	c.bind(decrement)
	c.emit(0x3d) // DEC A
	c.word(0x32, c.psgState+2)
	c.emit(0xc9)
	c.bind(terminate)
	c.mutePSG()
	c.word(loadHL, 0)
	c.word(0x22, c.psgState)
	c.emit(0xc9)
}
