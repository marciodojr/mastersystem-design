//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

var launch, lift uint8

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
	} else {
		sms.AddHeaderTiles(28, 12)
		sms.AddHeaderTiles(44, 8)
		sms.AddHeaderTiles(60, 4)
		sms.AddHeaderTiles(82, 8)
		sms.AddHeaderTiles(155, 20)
		sms.AddHeaderTiles(184, 32)
		sms.AddHeaderTiles(224, 12)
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
	return sms.PrepareHeader(Art, 256, 292)
}

// Follow height above takeoff. Take a two-pixel step at a time.
func followJump(support uint8) {
	above := uint8(0)
	// A one-way platform can be level with her feet on the way up.
	if height > launch && (rise > 0 || height > support) {
		above = height - launch
		if rise == 0 && support > launch {
			above = height - support
		}
	}
	// Hold at the crest and never chase an edge on the way down.
	if above > lift+lift+8 && lift < 24 && fall == 0 {
		lift = lift + 2
	} else if lift > 0 && (above < lift+lift+4 || fall >= 12) {
		// A fast double-jump descent needs all twelve steps to settle
		// before touchdown, even while she is still high above the roof.
		lift = lift - 2
	}
}

func cameraFrame() {
	sms.PanHeader(lift)
}
