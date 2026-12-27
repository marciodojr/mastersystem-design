//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

var launch, lift uint8
var secondRise bool

// The half-tile position borrows unused art for the current scene.
// Each group lists 96 slots on the Strawberry Lane sheet. Keep the
// ranges clear of the active map, actors, captions and pickup poses.
// The transition restores these slots before loading the next group.
func reserveView() {
	if phase <= yard {
		sms.AddHeaderTiles(24, 4)
		sms.AddHeaderTiles(32, 12)
		sms.AddHeaderTiles(48, 12)
		sms.AddHeaderTiles(82, 8)
		sms.AddHeaderTiles(175, 8)
		sms.AddHeaderTiles(190, 26)
		sms.AddHeaderTiles(221, 6)
		sms.AddHeaderTiles(232, 12)
		if phase == yard {
			sms.AddHeaderTiles(157, 8)
		} else {
			sms.AddHeaderTiles(244, 8)
		}
	} else if phase < loadingDock {
		sms.AddHeaderTiles(24, 8)
		sms.AddHeaderTiles(36, 12)
		sms.AddHeaderTiles(52, 12)
		sms.AddHeaderTiles(82, 8)
		sms.AddHeaderTiles(157, 8)
		sms.AddHeaderTiles(175, 8)
		sms.AddHeaderTiles(184, 6)
		sms.AddHeaderTiles(194, 16)
		sms.AddHeaderTiles(223, 2)
		sms.AddHeaderTiles(228, 4)
		sms.AddHeaderTiles(236, 12)
	} else if phase == loadingDock {
		sms.AddHeaderTiles(24, 4)
		sms.AddHeaderTiles(75, 3)
		sms.AddHeaderTiles(79, 1)
		sms.AddHeaderTiles(86, 4)
		sms.AddHeaderTiles(107, 3)
		sms.AddHeaderTiles(111, 2)
		sms.AddHeaderTiles(155, 20)
		sms.AddHeaderTiles(184, 22)
		sms.AddHeaderTiles(210, 6)
		sms.AddHeaderTiles(218, 2)
		sms.AddHeaderTiles(221, 2)
		sms.AddHeaderTiles(225, 27)
	} else if phase == rooftop {
		sms.AddHeaderTiles(24, 12)
		sms.AddHeaderTiles(40, 24)
		sms.AddHeaderTiles(140, 10)
		sms.AddHeaderTiles(151, 32)
		sms.AddHeaderTiles(221, 10)
		sms.AddHeaderTiles(240, 8)
	} else if phase >= pharmacy {
		sms.AddHeaderTiles(24, 4)
		sms.AddHeaderTiles(65, 4)
		sms.AddHeaderTiles(72, 1)
		sms.AddHeaderTiles(75, 3)
		sms.AddHeaderTiles(79, 1)
		sms.AddHeaderTiles(82, 9)
		sms.AddHeaderTiles(92, 1)
		sms.AddHeaderTiles(107, 6)
		sms.AddHeaderTiles(129, 1)
		sms.AddHeaderTiles(136, 1)
		sms.AddHeaderTiles(138, 1)
		sms.AddHeaderTiles(140, 2)
		sms.AddHeaderTiles(145, 2)
		sms.AddHeaderTiles(150, 1)
		sms.AddHeaderTiles(155, 20)
		sms.AddHeaderTiles(176, 5)
		sms.AddHeaderTiles(182, 1)
		sms.AddHeaderTiles(217, 3)
		sms.AddHeaderTiles(221, 2)
		sms.AddHeaderTiles(224, 24)
		if phase == clinic {
			sms.AddHeaderTiles(147, 3)
			sms.AddHeaderTiles(151, 1)
		} else {
			sms.AddHeaderTiles(208, 4)
		}
	} else {
		sms.AddHeaderTiles(28, 12)
		sms.AddHeaderTiles(44, 8)
		sms.AddHeaderTiles(60, 4)
		// Keep the folded cloak in slots 88 and 89.
		sms.AddHeaderTiles(82, 6)
		sms.AddHeaderTiles(155, 20)
		sms.AddHeaderTiles(184, 32)
		sms.AddHeaderTiles(224, 14)
	}
}

func prepareView() bool {
	// The second span is always free. Borrow unused poses for the first
	// span while the warehouse uses the stair and rooftop patterns.
	if phase == loadingDock {
		return sms.PrepareHeader(Art, dog, 292)
	}
	if phase == rooftop {
		return sms.PrepareHeader(Art, 184, 292)
	}
	if phase >= pharmacy {
		return sms.PrepareHeader(Art, 28, 256)
	}
	return sms.PrepareHeader(Art, 256, 292)
}

// A full single jump rises 40 pixels. Only follow the second ascent,
// taking one two-pixel step at 56, 64 and 72 pixels above takeoff.
func followJump(support uint8) {
	if !secondRise && lift == 0 {
		return
	}
	clearance := lift + lift
	next := launch + 56 + clearance + clearance
	if secondRise {
		if height >= next && lift < 6 {
			lift = lift + 2
		}
	} else if height <= next-12 || height <= support+clearance {
		// Return four pixels below each threshold. Allow room to
		// settle sooner when a high platform breaks the fall.
		lift = lift - 2
	}
}

func cameraFrame() {
	sms.PanHeader(lift)
}
