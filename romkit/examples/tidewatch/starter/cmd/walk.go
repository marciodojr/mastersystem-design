//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// The spawn just before the first plank selects the Skitter's graphic. Read the
// actor directory once, before turning on the display.
var steps, holds [2]uint8
var stride, ticks uint8

func graphic(index uint8) uint16 {
	// One eight-byte definition follows the three-byte header.
	slot := uint16(index - 1)
	at := 11 + slot + slot
	high := uint16(sms.ActorByte(Walkers, at+1))
	for bit := uint8(0); bit < 8; bit++ {
		high = high + high
	}
	return high + uint16(sms.ActorByte(Walkers, at))
}

func readWalk() bool {
	if sms.EntityCount(Markers) != 1 || sms.EntityPosition(Markers, 0) != startY*32+startX-1 || sms.EntityDefinition(Markers, 0) != 1 || sms.ActorByte(Walkers, 0) != 1 {
		return false
	}
	a := graphic(sms.ActorByte(Walkers, 3))
	// Two frames, one part per pose, loop on.
	if sms.ActorByte(Walkers, a) != 130 || sms.ActorByte(Walkers, a+1) != 1 || sms.ActorByte(Walkers, a+2) != 1 {
		return false
	}
	for i := uint8(0); i < 2; i++ {
		pose := graphic(sms.ActorByte(Walkers, a+5))
		if sms.ActorByte(Walkers, pose+1) != 0 || sms.ActorByte(Walkers, pose+2) != 0 || sms.ActorByte(Walkers, a+7) != 0 {
			return false
		}
		steps[i] = sms.ActorByte(Walkers, pose+3)
		holds[i] = sms.ActorByte(Walkers, a+6)
		a = a + 3
	}
	return true
}

func animate() {
	ticks++
	if ticks == holds[stride] {
		ticks = 0
		stride = 1 - stride
	}
}
