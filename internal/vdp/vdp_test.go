package vdp

import "testing"

func TestResetAndPortProtocol(t *testing.T) {
	device := New()
	if device.Register(0) != 0x04 || device.Register(1) != 0 || device.InterruptRequested() {
		t.Fatalf("reset registers/IRQ = (%#02x, %#02x, %v)", device.Register(0), device.Register(1), device.InterruptRequested())
	}
	if frame := device.CompletedFrame(); frame.Width != 0 || frame.Height != 0 || frame.Pixels != nil {
		t.Fatal("reset produced a completed frame")
	}
	if device.FrameNumber() != 0 {
		t.Fatalf("reset frame number = %d, want 0", device.FrameNumber())
	}
	for index := range device.vram {
		if device.vram[index] != 0 {
			t.Fatalf("VRAM[%#x] after reset = %#02x", index, device.vram[index])
		}
	}
	for index := range device.cram {
		if device.cram[index] != 0 {
			t.Fatalf("CRAM[%#x] after reset = %#02x", index, device.cram[index])
		}
	}

	setRegister(device, 5, 0xA6)
	if got := device.Register(5); got != 0xA6 {
		t.Fatalf("register 5 = %#02x, want %#02x", got, 0xA6)
	}
	for index := uint8(11); index < 16; index++ {
		device.WriteControl(0x5A)
		device.WriteControl(0x80 | index)
	}
	if got := device.Register(5); got != 0xA6 {
		t.Fatalf("ignored register writes changed register 5 to %#02x", got)
	}

	writeVRAM(device, 0x3FFF, 0x11, 0x22)
	setAddress(device, 0x3FFF, 0)
	if got := device.ReadData(); got != 0x11 {
		t.Fatalf("first buffered VRAM read = %#02x, want %#02x", got, 0x11)
	}
	if got := device.ReadData(); got != 0x22 {
		t.Fatalf("wrapped buffered VRAM read = %#02x, want %#02x", got, 0x22)
	}
	if device.address != 2 {
		t.Fatalf("VRAM address after wrapped reads = %#04x, want 2", device.address)
	}

	setAddress(device, 0x20, 3)
	device.WriteData(0x2D)
	if device.cram[0] != 0x2D {
		t.Fatalf("CRAM mirrored write stored %#02x at entry 0, want %#02x", device.cram[0], 0x2D)
	}
	if device.readBuffer != 0x2D {
		t.Fatalf("data write read buffer = %#02x, want %#02x", device.readBuffer, 0x2D)
	}
	device.WriteControl(0x66)
	device.WriteData(0x77)
	if device.commandLatched {
		t.Fatal("data write did not clear the half-command latch")
	}

	device.registers[0] |= 0x10
	device.registers[1] |= 0x20
	device.lineIRQPending = true
	device.frameIRQPending = true
	device.status = 0x60
	if !device.InterruptRequested() {
		t.Fatal("enabled pending IRQs did not assert")
	}
	device.WriteControl(0x12)
	if got := device.ReadStatus(); got != 0xE0 {
		t.Fatalf("status = %#02x, want overflow, collision, and frame pending", got)
	}
	if device.InterruptRequested() || device.status != 0 || device.commandLatched {
		t.Fatalf("status read did not acknowledge state: IRQ=%v status=%#02x latch=%v", device.InterruptRequested(), device.status, device.commandLatched)
	}
	device.WriteControl(0x34)
	if !device.commandLatched || device.address != 0x34 {
		t.Fatalf("control latch after status read = (%v, %#04x), want first-byte state", device.commandLatched, device.address)
	}

	device.vram[0] = 0xFF
	device.cram[0] = 0x3F
	device.Reset()
	if device.vram[0] != 0 || device.cram[0] != 0 || device.line != 0 || device.pixel != 0 || device.tickRemainder != 0 || device.frameAvailable || device.InterruptRequested() {
		t.Fatal("reset did not restore deterministic memory, raster, frame, and IRQ state")
	}
}

func TestVCounterSequenceAndFrameWrap(t *testing.T) {
	tests := []struct {
		name string
		line uint64
		want byte
	}{
		{"first line", 0, 0x00},
		{"last unadjusted line", 218, 0xDA},
		{"first adjusted line", 219, 0xD5},
		{"last frame line", 261, 0xFF},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := New()
			device.Advance(test.line * rasterPixels * 2)
			if got := device.ReadVCounter(); got != test.want {
				t.Fatalf("V counter at line %d = $%02X, want $%02X", test.line, got, test.want)
			}
		})
	}

	device := New()
	device.Advance(uint64(rasterPixels*rasterLines) * 2)
	if got := device.ReadVCounter(); got != 0x00 || device.FrameNumber() != 1 {
		t.Fatalf("V counter/frame at frame wrap = $%02X/%d, want $00/1", got, device.FrameNumber())
	}
}

func TestHCounterLatchResetCaptureAndStability(t *testing.T) {
	device := New()
	if got := device.ReadHCounter(); got != 0x00 {
		t.Fatalf("reset H counter = $%02X, want $00", got)
	}

	tests := []struct {
		name  string
		pixel uint64
		want  byte
	}{
		{"zero", 0, 0x00},
		{"middle", 254, 0x7F},
		{"maximum", 340, 0xAA},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			device := New()
			device.Advance(test.pixel * 2)
			device.LatchHCounter()
			if got := device.ReadHCounter(); got != test.want {
				t.Fatalf("H counter at pixel %d = $%02X, want $%02X", test.pixel, got, test.want)
			}
			device.Advance(1000)
			if got := device.ReadHCounter(); got != test.want {
				t.Fatalf("H counter changed without another latch: got $%02X, want $%02X", got, test.want)
			}
		})
	}

	device.Advance(254 * 2)
	device.LatchHCounter()
	device.Reset()
	if got := device.ReadHCounter(); got != 0x00 {
		t.Fatalf("H counter after reset = $%02X, want $00", got)
	}
}

func TestBackgroundPaletteFlipsBackdropAndLeftMask(t *testing.T) {
	device := New()
	device.registers[1] = 0x40
	device.registers[2] = 0x0E
	setPatternPixel(device, 1, 0, 0, 1)
	setPatternPixel(device, 1, 0, 7, 2)
	setPatternPixel(device, 1, 7, 0, 3)
	setNameEntry(device, 0, 0, 1)
	device.cram[1] = 0x01
	device.cram[2] = 0x0C
	device.cram[3] = 0x30
	device.cram[17] = 0x0C
	device.cram[18] = 0x01

	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{85, 0, 0})

	setNameEntry(device, 0, 0, 1|0x0200)
	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{0, 255, 0})

	setNameEntry(device, 0, 0, 1|0x0400)
	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{0, 0, 255})

	setNameEntry(device, 0, 0, 1|0x0800)
	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{0, 255, 0})

	device.registers[8] = 1
	device.registers[7] = 2
	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{85, 0, 0})
	assertPixel(t, device, 0, 1, [3]byte{0, 255, 0})

	device.registers[0] = 0x20
	device.registers[8] = 0
	device.registers[7] = 2
	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{85, 0, 0})
}

func TestBackdropUsesSpritePalette(t *testing.T) {
	device := New()
	device.registers[1] = 0x40
	device.registers[7] = 2
	device.registers[8] = 1
	device.cram[2] = 0x03
	device.cram[18] = 0x0C

	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{0, 255, 0})

	device.registers[8] = 0
	device.registers[0] = 0x20
	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{0, 255, 0})
}

func TestBackgroundScrollLocksAndVerticalWrap(t *testing.T) {
	device := New()
	device.registers[1] = 0x40
	device.registers[2] = 0x0E
	device.registers[8] = 8
	fillPattern(device, 1, 1)
	fillPattern(device, 2, 2)
	for row := 0; row < 28; row++ {
		for column := 0; column < 32; column++ {
			setNameEntry(device, column, row, 1)
		}
	}
	setNameEntry(device, 31, 0, 2)
	setNameEntry(device, 31, 2, 2)
	device.cram[1] = 0x01
	device.cram[2] = 0x0C

	device.registers[0] = 0x40
	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{85, 0, 0})
	device.registers[0] = 0
	device.renderLine(0)
	assertPixel(t, device, 0, 0, [3]byte{0, 255, 0})

	device.registers[0] = 0x40
	device.renderLine(16)
	assertPixel(t, device, 16, 0, [3]byte{0, 255, 0})

	device.registers[8] = 0
	device.registers[9] = 223
	device.registers[0] = 0
	device.renderLine(1)
	assertPixel(t, device, 1, 0, [3]byte{85, 0, 0})

	setPatternRow(device, 1, 1, 2)
	device.registers[9] = 223
	device.registers[0] = 0x80
	device.renderLine(1)
	assertPixel(t, device, 1, 248, [3]byte{0, 255, 0})
}

func TestSpritePlacementPriorityCollisionAndOverflow(t *testing.T) {
	device := New()
	device.registers[1] = 0x40
	device.cram[17] = 0x01
	device.cram[18] = 0x0C
	setPatternPixel(device, 1, 0, 0, 1)
	setPatternPixel(device, 2, 0, 0, 2)
	setSprite(device, 0, 0, 10, 1)
	device.vram[1] = 0xD0
	device.renderLine(0)
	assertPixel(t, device, 0, 10, [3]byte{0, 0, 0})
	device.renderLine(1)
	assertPixel(t, device, 1, 10, [3]byte{85, 0, 0})

	setSprite(device, 1, 0, 10, 2)
	device.vram[2] = 0xD0
	device.renderLine(1)
	if device.status&0x20 == 0 {
		t.Fatal("opaque overlapping sprites did not set collision status")
	}
	assertPixel(t, device, 1, 10, [3]byte{85, 0, 0})

	priority := New()
	priority.registers[1] = 0x40
	priority.registers[2] = 0x0E
	priority.cram[1] = 0x01
	priority.cram[18] = 0x0C
	setPatternPixel(priority, 1, 0, 0, 1)
	setPatternPixel(priority, 1, 1, 0, 1)
	setPatternPixel(priority, 2, 0, 0, 2)
	setNameEntry(priority, 0, 0, 1|0x1000)
	setSprite(priority, 0, 0, 0, 2)
	priority.vram[1] = 0xD0
	priority.renderLine(1)
	assertPixel(t, priority, 1, 0, [3]byte{85, 0, 0})

	overflow := New()
	overflow.registers[1] = 0x40
	for index := 0; index < 9; index++ {
		setSprite(overflow, index, 0, 250, 0)
	}
	overflow.vram[9] = 0xD0
	overflow.renderLine(1)
	if overflow.status&0x40 == 0 || overflow.status&0x1F != 8 {
		t.Fatalf("ninth matching sprite status = %#02x, want overflow and index 8", overflow.status)
	}
}

func TestSpriteTableBaseAndTransparentPaletteZero(t *testing.T) {
	device := New()
	device.registers[1] = 0x40
	device.registers[2] = 0x0E
	device.registers[5] = 0x02
	device.registers[6] = 0x04
	device.cram[1] = 0x01
	device.cram[17] = 0x0C
	setPatternPixel(device, 1, 1, 4, 1)
	setNameEntry(device, 2, 0, 1)
	setSprite(device, 0, 0, 20, 2)
	base := int(device.registers[5]&0x7E) << 7
	device.vram[base+1] = 0xD0
	device.renderLine(1)
	assertPixel(t, device, 1, 20, [3]byte{85, 0, 0})

	setSpritePatternPixel(device, 2, 0, 0, 1)
	device.renderLine(1)
	assertPixel(t, device, 1, 20, [3]byte{0, 255, 0})
}

func TestSpriteSizeScaleAndShift(t *testing.T) {
	device := New()
	device.registers[0] = 0x08
	device.registers[1] = 0x40 | 0x02 | 0x01
	device.cram[17] = 0x01
	setPatternPixel(device, 3, 0, 0, 1)
	setSprite(device, 0, 0, 20, 3)
	device.vram[1] = 0xD0
	device.renderLine(17)
	assertPixel(t, device, 17, 12, [3]byte{85, 0, 0})
	assertPixel(t, device, 17, 13, [3]byte{85, 0, 0})
	assertPixel(t, device, 17, 20, [3]byte{0, 0, 0})
}

func TestRasterTickBoundariesAndInterrupts(t *testing.T) {
	split := New()
	combined := New()
	split.Advance(1)
	split.Advance(2)
	combined.Advance(3)
	if split.line != combined.line || split.pixel != combined.pixel || split.tickRemainder != combined.tickRemainder {
		t.Fatalf("split tick advancement = (%d,%d,%d), combined = (%d,%d,%d)", split.line, split.pixel, split.tickRemainder, combined.line, combined.pixel, combined.tickRemainder)
	}

	device := New()
	device.Advance(683)
	if device.line != 0 || device.pixel != 341 || device.tickRemainder != 1 {
		t.Fatalf("raster after 683 ticks = line %d pixel %d remainder %d", device.line, device.pixel, device.tickRemainder)
	}
	device.Advance(1)
	if device.line != 1 || device.pixel != 0 || device.tickRemainder != 0 {
		t.Fatalf("raster after 684 ticks = line %d pixel %d remainder %d", device.line, device.pixel, device.tickRemainder)
	}
	if device.InterruptRequested() {
		t.Fatal("disabled line IRQ asserted")
	}
	device.registers[0] |= 0x10
	if !device.InterruptRequested() {
		t.Fatal("pending line IRQ did not assert after enabling")
	}
	device.ReadStatus()
	if device.InterruptRequested() {
		t.Fatal("status read did not clear line IRQ")
	}

	lineIRQ := New()
	lineIRQ.registers[0] = 0x10
	lineIRQ.registers[10] = 1
	lineIRQ.lineCounter = 1
	lineIRQ.Advance(684)
	if lineIRQ.lineIRQPending {
		t.Fatal("line IRQ underflowed before the counter reached zero")
	}
	lineIRQ.Advance(684)
	if !lineIRQ.lineIRQPending || !lineIRQ.InterruptRequested() {
		t.Fatal("line counter underflow did not request enabled IRQ")
	}

	frameIRQ := New()
	frameIRQ.registers[1] = 0x20
	frameIRQ.Advance(uint64(342*193*2 - 1))
	if frameIRQ.frameIRQPending {
		t.Fatal("frame IRQ asserted before line 193")
	}
	frameIRQ.Advance(1)
	if !frameIRQ.frameIRQPending || !frameIRQ.InterruptRequested() {
		t.Fatal("line 193 did not assert enabled frame IRQ")
	}
	if got := frameIRQ.ReadStatus(); got&0x80 == 0 || frameIRQ.InterruptRequested() {
		t.Fatalf("frame status/acknowledgement = %#02x, IRQ=%v", got, frameIRQ.InterruptRequested())
	}
}

func TestExactFrameAndCallerOwnedSnapshots(t *testing.T) {
	device := New()
	device.Advance(179207)
	if device.frameAvailable || device.line != 261 || device.pixel != 341 || device.tickRemainder != 1 {
		t.Fatalf("frame state one tick early: available=%v line=%d pixel=%d remainder=%d", device.frameAvailable, device.line, device.pixel, device.tickRemainder)
	}
	device.Advance(1)
	if device.FrameNumber() != 1 {
		t.Fatalf("first completed frame number = %d, want 1", device.FrameNumber())
	}
	first := device.CompletedFrame()
	if first.Width != 256 || first.Height != 192 || first.PixelFormat != PixelFormatRGB24 || first.Display != (AspectRatio{Width: 8, Height: 7}) || len(first.Pixels) != 256*192*3 {
		t.Fatalf("frame metadata/size = %+v, pixel bytes %d", first, len(first.Pixels))
	}
	for index, value := range first.Pixels {
		if value != 0 {
			t.Fatalf("display-disabled pixel byte %d = %d, want black", index, value)
		}
	}

	device.registers[1] = 0x40
	device.registers[2] = 0x0E
	device.cram[1] = 0x1B
	for row := 0; row < 8; row++ {
		setPatternPixel(device, 0, row, 0, 1)
	}
	device.Advance(179208)
	if device.FrameNumber() != 2 {
		t.Fatalf("second completed frame number = %d, want 2", device.FrameNumber())
	}
	second := device.CompletedFrame()
	if got := pixelAt(second, 0, 0); got != [3]byte{255, 170, 85} {
		t.Fatalf("RGB expansion/channel order = %v, want [255 170 85]", got)
	}
	if first.Pixels[0] != 0 {
		t.Fatal("later frame mutated a previously returned snapshot")
	}
	line, pixel := device.line, device.pixel
	_ = device.CompletedFrame()
	if device.line != line || device.pixel != pixel {
		t.Fatal("frame retrieval advanced the raster")
	}
	device.Reset()
	if device.FrameNumber() != 0 || device.CompletedFrame().Pixels != nil {
		t.Fatalf("reset did not clear completed frame state: number=%d", device.FrameNumber())
	}
}

func setRegister(device *VDP, index uint8, value byte) {
	device.WriteControl(value)
	device.WriteControl(0x80 | index)
}

func setAddress(device *VDP, address uint16, command byte) {
	device.WriteControl(byte(address))
	device.WriteControl(command<<6 | byte(address>>8)&0x3F)
}

func writeVRAM(device *VDP, address uint16, values ...byte) {
	setAddress(device, address, 1)
	for _, value := range values {
		device.WriteData(value)
	}
}

func setPatternPixel(device *VDP, tile, row, column int, color byte) {
	bit := byte(1 << (7 - column))
	for plane := 0; plane < 4; plane++ {
		address := tile*32 + row*4 + plane
		if color&(1<<plane) != 0 {
			device.vram[address] |= bit
		} else {
			device.vram[address] &^= bit
		}
	}
}

func setSpritePatternPixel(device *VDP, tile, row, column int, color byte) {
	base := int(device.registers[6]&0x04) << 11
	bit := byte(1 << (7 - column))
	for plane := 0; plane < 4; plane++ {
		address := base + tile*32 + row*4 + plane
		if color&(1<<plane) != 0 {
			device.vram[address] |= bit
		} else {
			device.vram[address] &^= bit
		}
	}
}

func fillPattern(device *VDP, tile int, color byte) {
	for row := 0; row < 8; row++ {
		for column := 0; column < 8; column++ {
			setPatternPixel(device, tile, row, column, color)
		}
	}
}

func setPatternRow(device *VDP, tile, row int, color byte) {
	for column := 0; column < 8; column++ {
		setPatternPixel(device, tile, row, column, color)
	}
}

func setNameEntry(device *VDP, column, row int, entry uint16) {
	base := int(device.registers[2]&0x0E) << 10
	address := (base + (row*32+column)*2) & 0x3FFF
	device.vram[address] = byte(entry)
	device.vram[(address+1)&0x3FFF] = byte(entry >> 8)
}

func setSprite(device *VDP, index, y, x, tile int) {
	base := int(device.registers[5]&0x7E) << 7
	device.vram[(base+index)&0x3FFF] = byte(y)
	device.vram[(base+0x80+index*2)&0x3FFF] = byte(x)
	device.vram[(base+0x81+index*2)&0x3FFF] = byte(tile)
}

func assertPixel(t *testing.T, device *VDP, y, x int, want [3]byte) {
	t.Helper()
	if got := pixelAt(Frame{Pixels: device.workingPixels}, x, y); got != want {
		t.Fatalf("pixel (%d,%d) = %v, want %v", x, y, got, want)
	}
}

func pixelAt(frame Frame, x, y int) [3]byte {
	position := (y*activePixelWidth + x) * 3
	return [3]byte{frame.Pixels[position], frame.Pixels[position+1], frame.Pixels[position+2]}
}
