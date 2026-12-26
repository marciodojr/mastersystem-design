//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

var launch, lift uint8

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

// Follow height above takeoff. The intermediate header positions divide
// each tile into steps of three, two and three pixels.
func followJump(support uint8) {
	above := uint8(0)
	// A one-way platform can be level with her feet on the way up.
	if height > launch && (rise > 0 || height > support) {
		above = height - launch
		if rise == 0 && support > launch {
			above = height - support
		}
	}
	// Follow roughly half her rise. Leave the first eight pixels alone
	// and use a lower return threshold to avoid jitter at the crest.
	// Walking off an edge must never start an upward pan.
	if above > lift+lift+8 && lift < 24 && fall == 0 {
		if lift&7 == 3 {
			lift = lift + 2
		} else {
			lift = lift + 3
		}
	} else if lift > 0 && above < lift+lift+2 {
		if lift&7 == 5 {
			lift = lift - 2
		} else {
			lift = lift - 3
		}
	}
}

func cameraFrame() {
	sms.PanHeader(lift)
}
