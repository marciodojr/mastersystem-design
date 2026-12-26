//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Track height above takeoff so a jump from a high branch still lifts
// the view. Keep the landing in sight even at the top of a double jump.
var launch, lift, scoreRow, hintRow uint8

func followJump(support uint8) {
	above := uint8(0)
	// A one-way platform can briefly be level with her feet on the way up.
	if height > launch && (rise > 0 || height > support) {
		above = height - launch
		if rise == 0 && support > launch {
			above = height - support
		}
	}
	// A 32-pixel bounce alone must not trigger a one-frame second step.
	target := uint8(0)
	if above >= 56 {
		target = 24
	} else if above > 32 || above == 32 && lift >= 16 {
		target = 16
	} else if above >= 16 {
		target = 8
	}
	// Never pan upward on a fall past the edge of a platform.
	if lift < target && fall == 0 {
		lift = lift + 8
	} else if lift > target {
		lift = lift - 8
	}
}

// Move the two status rows around the 28-row name table as the scenery
// slides under them. The horizontal scroll lock keeps them fixed in X.
func cameraFrame() {
	row := uint8(0)
	if lift == 8 {
		row = 27
	} else if lift == 16 {
		row = 26
	} else if lift == 24 {
		row = 25
	}
	if row == scoreRow {
		sms.WaitVBlank()
		return
	}
	old := scoreRow
	scoreRow = row
	hintRow = row + 1
	if hintRow == 28 {
		hintRow = 0
	}
	sms.ScrollHeader(old, row)
}
