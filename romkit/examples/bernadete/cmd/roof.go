//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	stairTread   = 256
	stairRiser   = 257
	stairArrow   = 258
	stairDoor    = 259
	deck         = 260
	openSky      = 261
	chimneyLip   = 263
	masonry      = 265
	plankPattern = 86 // Unused font slot in the lower sprite bank.
	towerDoor    = 558
	wideGapStart = 384
	wideGapEnd   = 464
)

// A fresh action on the landing walks up three steps into the roof hatch.
func ascendStairs() {
	for x < 664 {
		x = x + 2
		musicFrame()
		actor(0, uint8(x-camera)-8, 40, 4)
	}
	for offset := uint8(0); offset <= 24; offset++ {
		pose := uint8(0)
		if offset&4 != 0 {
			pose = 4
		}
		musicFrame()
		actor(0, 192+offset, 40-offset, pose)
		musicFrame()
	}
}

// The first and second spans are 40 and 80 pixels. A single jump
// covers 64 pixels at full speed. The second hole needs the boots.
func roofGap() bool {
	return (x >= 152 && x < 192) || (x >= wideGapStart && x < wideGapEnd)
}

// Calculate which copy of the roof this column will show before
// VBlank. A backward wrap uncovers the original column on the left.
func prepareRoofColumn() {
	at := nextX
	if column != updateCol {
		at = nextX - 8 + 256
	}
	updateTile = 0
	if updateCol >= 7 && updateCol <= 10 {
		updateRow = 12
		if at >= 512 {
			updateTile = masonry + 1
			if updateCol == 7 {
				updateTile = masonry
			}
			if updateCol == 10 {
				updateTile = masonry + 2
			}
		}
	} else if (updateCol >= 16 && updateCol < 19) || (updateCol >= 24 && updateCol < 26) {
		// Add five tiles to the hole on the second span.
		updateRow = 20
		if at >= wideGapStart && at < wideGapEnd {
			updateTile = openSky
		}
	}
}

func roofColumn() {
	end := uint8(24)
	if updateRow == 12 {
		end = 17
	}
	if updateTile == 0 {
		for row := updateRow; row < end; row++ {
			sms.RestoreMapTile(row, updateCol, Rooftop)
		}
	} else {
		if updateRow == 12 {
			sms.SetBackgroundTile(12, updateCol, chimneyLip)
			updateRow++
		}
		for row := updateRow; row < end; row++ {
			sms.SetBackgroundTile(row, updateCol, updateTile)
		}
	}
}

func plunge() {
	hearts = 0
	sms.PlayCue(PlayerHit)
	for y := uint8(144); y < 176; y = y + 2 {
		musicFrame()
		actor(0, uint8(x-camera)-8, y, 8)
	}
	musicFrame()
	hideActor(0)
	loseLife()
}

// The roof ends in a close-up of the tall chimney. Rung zero is the
// approach. Each pair climbs 88 pixels, beyond the 80-pixel double jump.
// The same edges drive both the plank sprites and the landing checks.
var tower bool
var rung, reached uint8
var plankLeft = [11]uint8{104, 160, 112, 56, 104, 160, 112, 64, 112, 160, 104}
var plankRight = [11]uint8{152, 200, 144, 88, 152, 192, 152, 88, 144, 200, 152}

func enterTower() {
	tower = true
	reached = 0
	x = 128
	camera = 0
	height = 0
	rise = 0
	fall = 0
	canDouble = false
	walking = false
	dropping = false
	hint = climbHint
	scene()
}

func overPlank(i uint8) bool {
	return x >= uint16(plankLeft[i]) && x < uint16(plankRight[i])
}

func stepHeight() uint8 {
	if rung&1 == 0 {
		return 32
	}
	return 56
}

func towerFloor() uint8 {
	if !dropping {
		if height >= 88 && overPlank(rung+2) {
			return 88
		}
		if height >= stepHeight() && overPlank(rung+1) {
			return stepHeight()
		}
	}
	return 0
}

// The roof supports the whole starting area, even if the player is
// still walking right when the camera switches to the climb.
func baseDeck(show bool) {
	for col := uint8(0); col < 32; col++ {
		if col&7 == 0 {
			musicFrame()
		}
		if show {
			sms.SetBackgroundTile(20, col, deck)
		} else {
			sms.RestoreMapTile(20, col, Chimney)
		}
	}
}

// Keep the next jump in view. On a miss, lower the view until
// Bernadete catches a ledge or lands back on the roof.
func climbStep(action bool) bool {
	if height == 88 && rise == 0 && fall == 0 && overPlank(rung+2) {
		reached = rung + 2
		if rung == 8 {
			if action {
				return true
			}
		} else {
			if rung == 0 {
				baseDeck(false)
			}
			distance := stepHeight()
			for dy := uint8(4); dy < distance; dy = dy + 4 {
				scrollTower(56+dy, 0, dy)
			}
			height = height - distance
			rung++
			if rung == 8 {
				summit(true)
			}
			arrangeTower()
			latchButtons()
		}
	} else if height == 0 && rung > 0 && !overPlank(rung) {
		if rung == 8 {
			summit(false)
		}
		rung--
		reached = rung
		height = stepHeight()
		for dy := height; dy > 0; dy = dy - 4 {
			scrollTower(144-height+dy, 8, dy)
		}
		if rung == 0 {
			baseDeck(true)
		}
		arrangeTower()
		latchButtons()
	} else if rise == 0 && fall == 0 {
		if height == stepHeight() && overPlank(rung+1) {
			reached = rung + 1
		} else if height == 0 {
			reached = rung
		}
	}
	draw()
	return false
}

// Expose the sky above the last ledge and the lip of the chimney.
func summit(show bool) {
	for row := uint8(2); row <= 10; row++ {
		musicFrame()
		for col := uint8(13); col < 19; col++ {
			if !show {
				sms.RestoreMapTile(row, col, Chimney)
			} else if row == 10 {
				sms.SetBackgroundTile(row, col, chimneyLip)
			} else {
				sms.SetBackgroundTile(row, col, 150)
			}
		}
	}
}

// Give each six-sprite plank its own VBlank on a camera move. The
// hardware retains the positions between moves, even during a jump.
func plank(slot, i, y uint8) {
	left := plankLeft[i]
	right := plankRight[i]
	if i == 0 {
		right = left
	}
	end := slot + 6
	musicFrame()
	for slot < end {
		if y <= 184 && left < right {
			sms.SetSprite(slot, left, y, plankPattern)
		} else {
			sms.HideSprite(slot)
		}
		slot++
		left = left + 8
	}
}

func arrangeTower() {
	plank(8, rung+2, 72)
	plank(14, rung+1, ground-stepHeight())
	plank(20, rung, ground)
}

func scrollTower(py, pose, shift uint8) {
	plank(8, rung+2, 72+shift)
	actor(0, uint8(x)-8, py, pose)
	plank(14, rung+1, ground-stepHeight()+shift)
	plank(20, rung, ground+shift)
}

func drawTower(px, py, pose uint8) {
	animationTicks++
	musicFrame()
	drawPlayer(px, py, pose)
	if reached == 10 {
		sms.SetBackgroundTile(1, 25, digit+1)
		sms.SetBackgroundTile(1, 26, digit)
	} else {
		sms.SetBackgroundTile(1, 25, digit)
		sms.SetBackgroundTile(1, 26, digit+uint16(reached))
	}
	if rung == 8 {
		drawAnimal(4, 132, 56, roofCat, animationTicks)
	} else {
		hideActor(4)
	}
	sms.SetSpriteCount(26)
}
