package gocompile

import "fmt"

// Track playback uses a fixed-size snapshot per step in ROM. Each channel
// has a latch, high bits and attenuation. Zero latch means unclaimed.
// Expanding holds at link time lets a stolen channel resume mid-note.
const (
	recordSize = 1 + 4*3
	// Each stream stores a loop address, current record, countdown and fade.
	trackSize = 6
	music     = 0
	ambience  = trackSize
	cue       = 2 * trackSize
	lastNoise = 3 * trackSize
	trackRAM  = lastNoise + 1
)

func trackRecords(data []byte) ([]byte, error) {
	var record [recordSize]byte
	var out []byte
	for len(data) > 0 && data[0] != 0 {
		if len(data) < 2 || int(data[1])+2 > len(data) {
			return nil, fmt.Errorf("truncated track")
		}
		record[0] = data[0]
		end := 2 + int(data[1])
		for writes := data[2:end]; len(writes) > 0; {
			latch := writes[0]
			channel := int(latch>>5) & 3
			n := 3
			if channel == 3 {
				n = 2
			}
			if len(writes) < n || latch&0x90 != 0x80 || writes[n-1]&0xf0 != latch&0xe0|0x10 ||
				(channel == 3 && latch&8 != 0) || (channel != 3 && writes[1] > 63) {
				return nil, fmt.Errorf("track requires complete PSG channel updates")
			}
			i := 1 + 3*channel
			record[i] = latch
			if channel != 3 {
				record[i+1] = writes[1]
			}
			record[i+2] = writes[n-1] & 15
			writes = writes[n:]
		}
		if record[10]&3 == 3 && record[7] == 0 {
			return nil, fmt.Errorf("tone-clocked noise requires tone 2 in the same track")
		}
		out = append(out, record[:]...)
		data = data[end:]
	}
	if len(data) != 1 || len(out) == 0 {
		return nil, fmt.Errorf("expected a nonempty terminated track")
	}
	return append(out, 0), nil
}

func (c *compiler) startTrack(slot int) {
	base := c.psgState + slot
	c.prologue(0)
	c.loadArgument(4)
	c.word(0x22, base+2) // cursor
	if slot != cue {
		c.word(0x22, base)
	}
	c.emit(0x7e) // LD A,(HL)
	c.word(0x32, base+4)
	c.emit(0xaf)
	c.word(0x32, base+5)
	c.epilogue()
}

func (c *compiler) stopAmbience() {
	c.word(loadHL, 0)
	c.word(0x22, c.psgState+ambience+2)
	c.emit(0xc9)
}

func (c *compiler) attenuate(slot int) {
	c.prologue(0)
	c.loadArgument(4)
	c.word(loadDE, 16)
	c.checkBelow()
	c.emit(0x7d)
	c.word(0x32, c.psgState+slot+5)
	c.epilogue()
}

// Advance every cursor after mixing, including streams hidden by a cue.
func (c *compiler) advanceTrack(slot int) {
	base := c.psgState + slot
	done, store, count := c.label(), c.label(), c.label()
	c.word(0x2a, base+2)
	c.emit(0x7c, 0xb5) // LD A,H; OR L
	c.branch(jumpZ, done)
	c.word(0x3a, base+4)
	c.emit(0x3d)
	c.branch(jumpNZ, count)
	c.word(loadDE, recordSize)
	c.emit(0x19, 0x7e, 0xb7) // ADD HL,DE; LD A,(HL); OR A
	c.branch(jumpNZ, store)
	if slot == cue {
		c.word(loadHL, 0)
	} else {
		c.word(0x2a, base)
		c.emit(0x7e)
	}
	c.bind(store)
	c.word(0x22, base+2)
	c.bind(count)
	c.word(0x32, base+4)
	c.bind(done)
}

func (c *compiler) stepAudio() {
	for channel := 0; channel < 4; channel++ {
		c.mixChannel(channel)
	}
	for _, slot := range []int{music, ambience, cue} {
		c.advanceTrack(slot)
	}
	c.emit(0xc9)
}

// Highest active owner wins. B retains the owner of tone 2 so a stolen
// divider cannot accidentally retune another stream's dependent noise.
func (c *compiler) mixChannel(channel int) {
	play, mute, done := c.label(), c.label(), c.label()
	for _, slot := range []int{cue, ambience, music} {
		base := c.psgState + slot
		next := c.label()
		c.word(0x2a, base+2)
		c.emit(0x7c, 0xb5)
		c.branch(jumpZ, next)
		c.word(loadDE, 1+3*channel)
		c.emit(0x19, 0x7e, 0xb7)
		c.branch(jumpZ, next)
		if channel == 2 {
			c.emit(0x06, byte(slot))
		}
		if channel == 3 {
			independent := c.label()
			c.emit(0xe6, 3, 0xfe, 3) // AND 3; CP 3
			c.branch(jumpNZ, independent)
			c.emit(0x78, 0xfe, byte(slot))
			c.branch(jumpNZ, mute)
			c.bind(independent)
		}
		c.word(0x3a, base+5)
		c.emit(0x4f) // LD C,fade
		c.branch(jump, play)
		c.bind(next)
	}
	c.bind(mute)
	volume := byte(0x90 | channel<<5)
	c.emit(0x3e, volume|15, 0xd3, psgPort)
	c.branch(jump, done)
	c.bind(play)
	if channel == 3 {
		// Rewriting noise control would reseed the shift register.
		same := c.label()
		c.word(0x3a, c.psgState+lastNoise)
		c.emit(0xbe) // CP (HL)
		c.branch(jumpZ, same)
		c.emit(0x7e, 0xd3, psgPort)
		c.word(0x32, c.psgState+lastNoise)
		c.bind(same)
		c.emit(0x23)
	} else {
		c.emit(0x7e, 0xd3, psgPort, 0x23, 0x7e, 0xd3, psgPort)
	}
	c.emit(0x23, 0x7e, 0x81, 0xfe, 16) // INC HL; LD A,(HL); ADD A,C; CP 16
	c.branch(jumpNC, mute)
	c.emit(0xf6, volume, 0xd3, psgPort)
	c.bind(done)
}
