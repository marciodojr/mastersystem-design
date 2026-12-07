package vdp

// Advance moves the VDP by an exact number of machine oscillator ticks.
func (device *VDP) Advance(ticks uint64) {
	positions := ticks / 2
	remainder := uint8(ticks%2) + device.tickRemainder
	if remainder >= 2 {
		positions++
		remainder -= 2
	}
	device.tickRemainder = remainder

	for positions > 0 {
		if !device.lineRendered {
			device.renderLine(device.line)
			device.lineRendered = true
		}
		untilLineEnd := uint64(rasterPixels - int(device.pixel))
		if positions < untilLineEnd {
			device.pixel += uint16(positions)
			break
		}
		positions -= untilLineEnd
		device.pixel = 0
		device.lineRendered = false
		device.advanceLine()
	}
}

func (device *VDP) advanceLine() {
	previousLine := device.line
	device.line++
	if device.line == rasterLines {
		device.line = 0
		device.completedPixels = append(device.completedPixels[:0], device.workingPixels...)
		device.frameAvailable = true
		device.frameNumber++
	}
	if device.line == 193 {
		device.frameIRQPending = true
	}
	if previousLine <= 192 {
		if device.lineCounter == 0 {
			device.lineIRQPending = true
			device.lineCounter = device.registers[10]
		} else {
			device.lineCounter--
		}
	} else {
		device.lineCounter = device.registers[10]
	}
}
