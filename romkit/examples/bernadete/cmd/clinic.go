//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// The last part reuses the lower sprite bank after the warehouse.
const (
	bigTick   = 184
	auntPose  = 184
	dot       = 200
	smallTick = 208
	pill      = 212
	blood     = 213
	collar    = 214
	vetSign   = 71
	tickX     = arenaCamera + 200
)

var hasCollar bool
var pills [3]bool
var collected uint8
var pillX = [3]uint16{528, 592, 672}
var pillHeight = [3]uint8{4, 40, 4}

func loadClinicArt() {
	// The camera cache ends at pattern 411. Load the scenery above it.
	for i := uint16(412); i < 447; i++ {
		if i&7 == 0 {
			musicFrame()
		}
		sms.UploadTile(i, Art, i)
	}
	for i := uint16(184); i < 216; i++ {
		if i&7 == 0 {
			musicFrame()
		}
		sms.UploadTile(i, Art, i+108)
	}
	sms.UploadTile(vetSign, Art, 324)
	if phase == pharmacy {
		musicFrame()
		for i := uint16(184); i < 188; i++ {
			sms.UploadTile(i, Art, i+141)
		}
	}
}

func gatherPills() bool {
	for i := uint8(0); i < 3; i++ {
		if !pills[i] && near(pillX[i]) {
			h := pillHeight[i] + pickupLift[pickupStep]
			if height+24 >= h && height < h+4 {
				pills[i] = true
				collected++
				if collected == 3 {
					sms.WaitVBlank()
					sms.SetHeaderTile(1, 25, digit+3)
					sms.StepAudio()
					return true
				}
				chime()
				sms.SetHeaderTile(1, 25, digit+uint16(collected))
			}
		}
	}
	draw()
	return false
}

func drawPills() {
	for i := uint8(0); i < 3; i++ {
		if pills[i] {
			sms.HideSprite(9 + i)
		} else {
			sms.SetSprite(9+i, project(pillX[i]), ground+lift-pillHeight[i]-pickupLift[pickupStep], pill)
		}
	}
	sms.SetSpriteCount(12)
}

// Dot bounds alongside Bernadete, including over the two water crossings.
func escort(px, py uint8) {
	if px >= 26 {
		px = px - 18
	} else {
		px = px + 18
	}
	drawAnimal(9, px, py, dot, animationTicks)
}

// Each volley occupies five positions twelve pixels apart. The leading
// ball travels four pixels per frame. Keep a quiet beat between volleys.
func advanceTick() {
	legTick++
	if legTick == 24 {
		leafX = tickX - 16
	}
	if leafX != 0 {
		leafX = leafX - 4
		// Four low shots and one high shot keep every ball visible
		// within the eight sprites per scanline limit. A single jump
		// clears the low row without reaching the high ball.
		if x+10 >= leafX && x <= leafX+46 && height < 20 && x < tickX {
			hurt()
		}
		if leafX+48 <= tickX-16 && x >= leafX+38 && x <= leafX+58 && height > 40 && height < 64 {
			hurt()
		}
		if leafX <= arenaCamera-48 {
			leafX = 0
			waves++
			legTick = 0
			if waves == 3 {
				opening = 150
			}
		}
	}
	if stagger == 0 && x+20 >= tickX && x <= tickX+20 && height < 32 {
		hurt()
	}
	if stagger > 0 {
		stagger--
	}
}

// The tick stays at the exam table while firing. Build two rows per
// VBlank on the approach, then move only the Y coordinates when panning.
var tickLift uint8
var balls [5]uint8

func tickRow(slot, left, top, tile uint8) {
	sms.SetSprite(slot, left, top, tile)
	sms.SetSprite(slot+1, left+8, top, tile+1)
	sms.SetSprite(slot+2, left+16, top, tile+4)
	sms.SetSprite(slot+3, left+24, top, tile+5)
}

func drawTick(left, top uint8) {
	tickLift = lift
	tickRow(4, left-8, top-16, bigTick)
	tickRow(8, left-8, top-8, bigTick+2)
	// The walk has already mixed its frame. In combat the normal
	// audio step follows the redraw, so finish the first half here.
	if approaching {
		musicFrame()
	} else {
		sms.StepAudio()
		sms.WaitVBlank()
	}
	tickRow(12, left-8, top, bigTick+8)
	tickRow(16, left-8, top+8, bigTick+10)
	sms.SetSpriteCount(20)
}

func prepareVolley() {
	at := leafX
	for i := uint8(0); i < 5; i++ {
		balls[i] = 0
		if at <= tickX-16 {
			balls[i] = project(at)
		}
		at = at + 12
	}
}

func drawVolley(left, top uint8) {
	if legTick == 0 && waves == 0 {
		drawTick(left, top)
		return
	}
	if stagger&4 != 0 {
		sms.SetSpriteCount(4)
		return
	}
	if tickLift != lift || stagger != 0 {
		tickLift = lift
		sms.SetSpriteRowY(4, 4, top-16)
		sms.SetSpriteRowY(8, 4, top-8)
		sms.SetSpriteRowY(12, 4, top)
		sms.SetSpriteRowY(16, 4, top+8)
	}
	if leafX == 0 {
		sms.SetSpriteCount(20)
	} else {
		for i := uint8(0); i < 4; i++ {
			sms.SetSprite(20+i, balls[i], top-4, blood)
		}
		sms.SetSprite(24, balls[4], top-48, blood)
		sms.SetSpriteCount(25)
	}
}
