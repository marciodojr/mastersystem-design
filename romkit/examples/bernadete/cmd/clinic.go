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

	// Neither the road sign nor the pills appear inside the clinic.
	strideLeft  = vetSign
	strideRight = pill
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
	if phase == clinic {
		sms.UploadTile(strideLeft, Art, 329)
		sms.UploadTile(strideRight, Art, 330)
	} else {
		sms.UploadTile(vetSign, Art, 324)
	}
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

// Fire from the right, the left and the right again. Let the fan
// clear before crossing the hill so there is time for a second jump.
const (
	tickLeft  = arenaCamera + 56
	tickRight = arenaCamera + 200
	fireStart = 24
	walkStart = 70
)

var ballX, ballY [5]uint8

// Keep hit detection and drawing on the same trajectory. X is a world
// coordinate and h is the height of the ball’s center above the floor.
func bloodBall(i uint8, center uint16, h uint8) {
	ballX[i] = project(center)
	ballY[i] = ground - h - 4
	if ballX[i] != 0 && x+10 >= center && x <= center+10 && height <= h+3 && height+19 >= h {
		hurt()
	}
}

func advanceTick() {
	if stagger > 0 {
		stagger--
		return
	}
	legTick++
	if legTick >= walkStart {
		if waves == 2 {
			opening = 150
			return
		}
		if waves == 0 {
			attackX = attackX - 2
		} else {
			attackX = attackX + 2
		}
		if attackX == tickLeft || attackX == tickRight {
			waves++
			legTick = 0
		}
	} else if legTick >= fireStart {
		// Five rays from the shell. Horizontal shots move four pixels
		// per frame and the diagonals move two pixels on each axis.
		d := uint16(legTick - fireStart + 6)
		d = d + d
		bloodBall(0, attackX-d-d, 16)
		bloodBall(1, attackX+d+d, 16)
		bloodBall(2, attackX-d, 16+uint8(d))
		bloodBall(3, attackX+d, 16+uint8(d))
		bloodBall(4, attackX, 34+uint8(d))
	}
	if x+20 >= attackX && x <= attackX+20 && height < 32+landHeight(uint8(attackX)) {
		hurt()
	}
}

func drawTick(left, top uint8) {
	sms.SetSprite16(4, left-8, top-16, bigTick)
	sms.SetSprite16(8, left+8, top-16, bigTick+4)
	sms.SetSprite16(12, left-8, top, bigTick+8)
	sms.SetSprite16(16, left+8, top, bigTick+12)
}

func drawVolley(left, top uint8) {
	if stagger&4 != 0 {
		sms.SetSpriteCount(4)
		return
	}
	drawTick(left, top)
	if legTick >= walkStart && legTick&4 != 0 {
		// Only the two outside feet change during a stride.
		sms.SetSprite(14, left-8, top+8, strideLeft)
		sms.SetSprite(19, left+16, top+8, strideRight)
	}
	if legTick >= fireStart && legTick < walkStart {
		for i := uint8(0); i < 5; i++ {
			sms.SetSprite(20+i, ballX[i], ballY[i]+lift, blood)
		}
		sms.SetSpriteCount(25)
	} else {
		sms.SetSpriteCount(20)
	}
}
