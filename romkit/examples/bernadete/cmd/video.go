//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

const (
	ground = 160
	digit  = 96

	// Starting pattern numbers on the Strawberry Lane sheet. A pose
	// uses four consecutive 8 x 8 tiles in row-major order.
	cloakPose     = 24
	dog           = 28
	hen           = 32
	gingerCat     = 36
	greyCat       = 40
	keeperPose    = 44
	gust          = 48
	machine       = 52
	crate         = 56
	cage          = 60
	strawberry    = 64
	spike         = 65
	bandages      = 66
	key           = 67
	grain         = 68
	sensorLight   = 72
	treetopMarker = 77
	grandpaPose   = 186
	unclePose     = 190
	mother        = 194
	cradle        = 198
	bus           = 202
	climbingPose  = 206
	platform      = 216
	hook          = 217
	beam          = 218
	heart         = 220
	bramble       = 222
	gear          = 223
	tether        = 224
	basket        = 225
)

func score() {
	if lifeItem {
		sms.SetBackgroundTile(0, 28, heart)
	}

	sms.SetBackgroundTile(0, 15, digit+uint16(thousands))
	sms.SetBackgroundTile(0, 16, digit+uint16(hundreds))
	if lives == 10 {
		sms.SetBackgroundTile(0, 29, digit+1)
		sms.SetBackgroundTile(0, 30, digit)
	} else {
		sms.SetBackgroundTile(0, 29, digit)
		sms.SetBackgroundTile(0, 30, digit+uint16(lives))
	}
}

func line(row uint8, offset uint16) {
	for col := uint8(2); col < 30; col++ {
		sms.SetBackgroundTile(row, col, 48+uint16(captions[offset]))
		offset++
	}
}

// During blanked map transfers and dialogue, split work across frames
// so that the music and five-frame pickup keep their normal tempo.
func musicFrame() {
	sms.WaitVBlank()
	sms.StepAudio()
}

func backdrop() {
	musicFrame()
	sms.SetSpriteCount(0)
	sms.SetHorizontalScroll(0, true, true)
	if phase < farm {
		sms.StageTilemap(Garden)
	} else if phase < loadingDock {
		sms.StageTilemap(Orchard)
	} else {
		sms.StageTilemap(Warehouse)
	}
	sms.UploadPalette(Daylight)
	if phase == 1 || phase == fork {
		sms.SetBackgroundColor(11, 62)
	}
	if phase == yard || phase == treetop {
		sms.SetBackgroundColor(11, 43)
		sms.SetBackgroundColor(10, 47)
	}
	score()
	var part uint16 = 1
	n := phase
	for n >= 3 {
		n = n - 3
		part++
	}
	sms.SetBackgroundTile(0, 2, digit+part)
	sms.SetBackgroundTile(0, 4, digit+1+uint16(n))
}

func scene() {
	backdrop()
	nextX = 320
	column = 8
	for camera >= nextX {
		prepareColumn()
		putColumn()
	}
	if fighting && phase == treetop {
		for j := uint8(28); j < 32; j++ {
			sms.SetBackgroundTile(16, j, 173)
		}
	}
	if sensor && !invisible {
		for j := uint8(12); j < 19; j++ {
			sms.SetBackgroundTile(j, 15, beam)
		}
	}
	musicFrame()
	line(1, hint)
	heldAction = sms.Button2Pressed()
	heldJump = sms.Button1Pressed()
	draw()
	sms.ShowDisplay()
}

// Panels are drawn with the display blank. Releasing Button 2 is
// mandatory between panels, even across a cartridge restart.
func panel(a, b, c uint16, icon uint8) {
	backdrop()
	if a == ending {
		musicFrame()
		sms.StageTilemap(Garden)
		score()
		sms.SetBackgroundTile(0, 2, digit+3)
		sms.SetBackgroundTile(0, 4, digit+3)
	}
	musicFrame()
	for col := uint8(2); col < 30; col++ {
		sms.SetBackgroundTile(3, col, 183)
		sms.SetBackgroundTile(11, col, 183)
	}
	for row := uint8(5); row < 11; row = row + 2 {
		musicFrame()
		for col := uint8(2); col < 30; col++ {
			sms.SetBackgroundTile(row, col, 139)
		}
	}
	musicFrame()
	line(4, a)
	musicFrame()
	line(6, b)
	musicFrame()
	line(8, c)
	musicFrame()
	if a == ending || a == lost {
		line(10, again)
	} else {
		line(10, next)
	}
	sms.SetBackgroundTile(4, 1, 184)
	sms.SetBackgroundTile(4, 30, 184)
	musicFrame()
	if a == ending {
		actor(0, 40, 144, dog)
		actor(4, 68, 144, hen)
		actor(8, 106, 144, 0)
		actor(12, 144, 144, mother)
		actor(16, 178, 112, gingerCat)
		actor(20, 206, 112, greyCat)
		sms.SetSpriteCount(24)
	} else {
		actor(0, 104, 144, 0)
		if a == title || a == birth {
			actor(0, 104, 144, mother)
		}
		if icon == 0 {
			sms.SetSpriteCount(4)
		} else if icon >= strawberry && icon < 80 {
			sms.SetSprite(4, 140, 150, icon)
			sms.SetSpriteCount(5)
		} else {
			actor(4, 136, 144, icon)
			sms.SetSpriteCount(8)
		}
	}
	musicFrame()
	sms.ShowDisplay()
	released := false
	for {
		musicFrame()
		if !sms.Button2Pressed() {
			released = true
		} else if released {
			return
		}
	}
}

// The hardware sprite list uses slots 0-3 for Bernadete, 4-6 for berries,
// 7-8 for hazards and 9 onward for the encounter or a rescue sequence.
func actor(slot, px, py, pattern uint8) {
	sms.SetSprite(slot, px, py, pattern)
	sms.SetSprite(slot+1, px+8, py, pattern+1)
	sms.SetSprite(slot+2, px, py+8, pattern+2)
	sms.SetSprite(slot+3, px+8, py+8, pattern+3)
}

// Zero is hidden by the left mask. Cull in world coordinates before
// reducing positions to bytes so objects cannot wrap to the opposite edge.
func project(at uint16) uint8 {
	dx := at - camera
	if dx < 5 || dx > 259 {
		return 0
	}
	return uint8(dx - 4)
}

func berry(i uint8) uint8 {
	if berryGone[i] {
		return 0
	}
	return project(berryX[i])
}

func draw() {
	prepareColumn()
	px := uint8(x-camera) - 8
	py := ground - 16 - height
	pose := uint8(0)
	if height != floorHeight() {
		pose = 8
	} else if walking && x&8 != 0 {
		pose = 4
	}
	if facingLeft {
		pose = pose + 12
	}
	if invisible {
		pose = cloakPose
	}
	obj := target[phase]
	at := uint16(672)
	top := ground - 16 - ledge[phase]
	if fighting {
		at = attackX
		obj = keeperPose
		if phase == treetop {
			obj = gust
			top = 104
		} else if phase == sortingFloor {
			obj = crate
			top = 144
		} else {
			top = 144
		}
	} else if waitingSwitch {
		obj = machine
		at = 600
	} else if sensor && !invisible {
		obj = sensorLight
		at = 632
	}
	dx := at - camera
	b0 := berry(0)
	b1 := berry(1)
	b2 := berry(2)
	a := project(thornA[phase])
	b := project(thornB[phase])
	middleY := ground - middleBerry[phase]
	hazard := uint8(spike)
	if phase >= farm {
		hazard = bramble
	}
	if phase >= loadingDock {
		hazard = gear
	}
	sms.WaitVBlank()
	sms.SetHorizontalScroll(0-uint8(camera), true, true)
	putColumn()
	actor(0, px, py, pose)
	sms.SetSprite(4, b0, 120, strawberry)
	sms.SetSprite(5, b1, middleY, strawberry)
	sms.SetSprite(6, b2, 120, strawberry)
	sms.SetSprite(7, a, 152, hazard)
	sms.SetSprite(8, b, 152, hazard)
	if dx >= 256 {
		sms.SetSpriteCount(9)
	} else if obj >= strawberry && obj < 80 {
		sms.SetSprite(9, uint8(dx)-4, top+8, obj)
		sms.SetSpriteCount(10)
	} else {
		actor(9, uint8(dx)-8, top, obj)
		sms.SetSpriteCount(13)
	}
	sms.StepAudio()
}

func freeDog() {
	// Grandpa waits below as the dog comes out of the open cage.
	for py := uint8(80); py < 144; py = py + 2 {
		sms.WaitVBlank()
		actor(9, 212, py, dog)
		actor(13, 228, 144, grandpaPose)
		sms.SetSpriteCount(17)
		sms.StepAudio()
	}
}

func climbing() {
	// The hook is at column 12 of the wrapped background.
	for row := uint8(8); row < 19; row++ {
		musicFrame()
		sms.SetBackgroundTile(row, 12, tether)
	}
	for py := uint8(144); py > 40; py = py - 2 {
		sms.WaitVBlank()
		actor(0, 140, py, climbingPose)
		sms.StepAudio()
	}
}

func lowerBasket() {
	for py := uint8(32); py < 144; py = py + 2 {
		sms.WaitVBlank()
		actor(9, 200, py, hen)
		sms.SetSprite(17, 200, py+14, basket)
		sms.SetSprite(18, 208, py+14, basket)
		actor(13, 224, 144, unclePose)
		sms.SetSpriteCount(19)
		sms.StepAudio()
	}
}

// The name table repeats every 256 pixels. Change the column hidden by
// the left mask just as it wraps around. Restore the painted cell when
// walking back. Rebuild the same span after a dialogue panel.
var nextX uint16
var column, updateRow, updateCol uint8
var updateTile uint16

func prepareColumn() {
	updateRow = 0
	if camera >= nextX {
		updateCol = column
		column++
		nextX = nextX + 8
	} else if column > 8 && camera < nextX-8 {
		column--
		nextX = nextX - 8
		updateCol = column
	} else {
		return
	}
	updateTile = platform
	if updateCol >= 16 && updateCol < 24 {
		if phase == yard || phase == farm {
			updateRow = 12
		}
		if phase == fork || phase == treetop {
			updateRow = 6
		}
		if phase == loadingDock || phase == rafters {
			updateRow = 7
		}
	} else if updateCol < 16 {
		if phase == fork || phase == treetop {
			updateRow = 14
		}
		if (phase == loadingDock || phase == rafters) && updateCol == 12 {
			updateRow = 7
			updateTile = hook
		}
	}
	if column == updateCol {
		updateTile = 0
	}
}

func putColumn() {
	if updateRow == 0 {
		return
	}
	if updateTile != 0 {
		sms.SetBackgroundTile(updateRow, updateCol, updateTile)
	} else if phase < farm {
		sms.RestoreMapTile(updateRow, updateCol, Garden)
	} else if phase < loadingDock {
		sms.RestoreMapTile(updateRow, updateCol, Orchard)
	} else {
		sms.RestoreMapTile(updateRow, updateCol, Warehouse)
	}
}
