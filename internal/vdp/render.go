package vdp

func (device *VDP) renderLine(line uint16) {
	if line >= activePixelHeight {
		return
	}
	start := int(line) * activePixelWidth * 3
	if device.registers[1]&0x40 == 0 {
		clear(device.workingPixels[start : start+activePixelWidth*3])
		return
	}

	var priority [activePixelWidth]bool
	backdrop := 0x10 | device.registers[7]&0x0F
	for x := 0; x < activePixelWidth; x++ {
		index, highPriority, exposed := device.backgroundPixel(x, int(line))
		if exposed {
			device.writePixel(int(line), x, backdrop)
			continue
		}
		priority[x] = highPriority && index&0x0F != 0
		device.writePixel(int(line), x, index)
	}

	device.renderSprites(int(line), priority)
	if device.registers[0]&0x20 != 0 {
		for x := 0; x < 8; x++ {
			device.writePixel(int(line), x, backdrop)
		}
	}
}

func (device *VDP) backgroundPixel(x, y int) (byte, bool, bool) {
	horizontalScroll := int(device.registers[8])
	if device.registers[0]&0x40 != 0 && y < 16 {
		horizontalScroll = 0
	}
	verticalScroll := int(device.registers[9])
	if device.registers[0]&0x80 != 0 && x >= 248 {
		verticalScroll = 0
	}
	if horizontalScroll&7 != 0 && x < horizontalScroll&7 {
		return 0, false, true
	}
	sourceX := (x - horizontalScroll + 256) & 0xFF
	sourceY := (y + verticalScroll) % 224
	nameBase := int(device.registers[2]&0x0E) << 10
	nameAddress := nameBase + (sourceY/8)*64 + (sourceX/8)*2
	entry := uint16(device.vram[nameAddress&0x3FFF]) | uint16(device.vram[(nameAddress+1)&0x3FFF])<<8
	tile := int(entry & 0x01FF)
	row := sourceY & 7
	column := sourceX & 7
	if entry&0x0400 != 0 {
		row = 7 - row
	}
	if entry&0x0200 != 0 {
		column = 7 - column
	}
	pattern := tile*32 + row*4
	bit := uint(7 - column)
	color := byte(0)
	for plane := 0; plane < 4; plane++ {
		color |= ((device.vram[(pattern+plane)&0x3FFF] >> bit) & 1) << plane
	}
	palette := byte(0)
	if entry&0x0800 != 0 {
		palette = 16
	}
	return palette | color, entry&0x1000 != 0, false
}

func (device *VDP) renderSprites(line int, backgroundPriority [activePixelWidth]bool) {
	base := int(device.registers[5]&0x7E) << 7
	zoom := 1
	height := 8
	if device.registers[1]&0x01 != 0 {
		zoom = 2
	}
	if device.registers[1]&0x02 != 0 {
		height = 16
	}
	var selected [8]int
	selectedCount := 0
	for sprite := 0; sprite < 64; sprite++ {
		yValue := device.vram[(base+sprite)&0x3FFF]
		if yValue == 0xD0 {
			break
		}
		spriteY := int(yValue) + 1
		if yValue >= 0xD1 {
			spriteY -= 256
		}
		if line < spriteY || line >= spriteY+height*zoom {
			continue
		}
		if selectedCount == len(selected) {
			device.status = (device.status & 0xE0) | 0x40 | byte(sprite&0x1F)
			break
		}
		selected[selectedCount] = sprite
		selectedCount++
	}

	var occupied [activePixelWidth]bool
	for selectedIndex := 0; selectedIndex < selectedCount; selectedIndex++ {
		sprite := selected[selectedIndex]
		xValue := int(device.vram[(base+0x80+sprite*2)&0x3FFF])
		tile := int(device.vram[(base+0x81+sprite*2)&0x3FFF])
		if device.registers[0]&0x08 != 0 {
			xValue -= 8
		}
		spriteY := int(device.vram[(base+sprite)&0x3FFF]) + 1
		if spriteY >= 0xD2 {
			spriteY -= 256
		}
		row := (line - spriteY) / zoom
		if height == 16 {
			tile &= 0x1FE
			if row >= 8 {
				tile++
				row -= 8
			}
		}
		patternBase := int(device.registers[6]&0x04) << 11
		pattern := (patternBase + tile*32 + row*4) & 0x3FFF
		for column := 0; column < 8; column++ {
			bit := uint(7 - column)
			color := byte(0)
			for plane := 0; plane < 4; plane++ {
				color |= ((device.vram[(pattern+plane)&0x3FFF] >> bit) & 1) << plane
			}
			if color == 0 {
				continue
			}
			for scaleX := 0; scaleX < zoom; scaleX++ {
				x := xValue + column*zoom + scaleX
				if x < 0 || x >= activePixelWidth {
					continue
				}
				if occupied[x] {
					device.status |= 0x20
				} else {
					occupied[x] = true
					if !backgroundPriority[x] {
						device.writePixel(line, x, 16|color)
					}
				}
			}
		}
	}
}

func (device *VDP) writePixel(y, x int, paletteIndex byte) {
	color := device.cram[paletteIndex&0x1F]
	position := (y*activePixelWidth + x) * 3
	device.workingPixels[position] = (color & 0x03) * 85
	device.workingPixels[position+1] = ((color >> 2) & 0x03) * 85
	device.workingPixels[position+2] = ((color >> 4) & 0x03) * 85
}

// CompletedFrame returns a caller-owned copy of the most recently completed frame.
func (device *VDP) CompletedFrame() Frame {
	if !device.frameAvailable {
		return Frame{}
	}
	pixels := make([]byte, len(device.completedPixels))
	copy(pixels, device.completedPixels)
	return Frame{
		Width:       InitialFrameWidth,
		Height:      InitialFrameHeight,
		PixelFormat: PixelFormatRGB24,
		Display:     AspectRatio{Width: InitialDisplayAspectWidth, Height: InitialDisplayAspectHeight},
		Pixels:      pixels,
	}
}

var _ FrameSource = (*VDP)(nil)
