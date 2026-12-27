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
	roofCat       = 36
	loftCat       = 40
	keeperPose    = 44
	keeperStride  = 75
	gust          = 48
	machine       = 52
	crate         = 56
	cage          = 60
	strawberry    = 64
	spike         = 65
	bandages      = 66
	key           = 67
	grain         = 68
	beetleUp      = 69
	sensorLight   = 72
	beetleDown    = 73
	treetopMarker = 77
	spark         = 78
	springBoot    = 79
	grammaPose    = 82 // Four unused punctuation slots in the font.
	foldedCloak   = 88 // Two unused font slots.
	grandpaPose   = 186
	unclePose     = 190
	mother        = 194
	cradle        = 198
	bus           = 202
	climbingPose  = 206
	ropeCoil      = 210
	leaves        = 212
	platform      = 216
	hook          = 217
	beam          = 218
	heart         = 220
	bramble       = 222
	gear          = 223
	tether        = 224
	basket        = 225
	cageWag       = 244
	breathPuff    = 248
	dropPose      = 252
)

func score() {
	for i := uint8(0); i < fullHearts; i++ {
		if i < hearts {
			sms.SetHeaderTile(0, 6+i, heart)
		} else {
			sms.SetHeaderTile(0, 6+i, 80)
		}
	}
	if lifeItem {
		sms.SetHeaderTile(0, 28, 91) // Plus by the life count.
	} else {
		sms.SetHeaderTile(0, 28, 80)
	}

	sms.SetHeaderTile(0, 16, digit+uint16(thousands))
	sms.SetHeaderTile(0, 17, digit+uint16(hundreds))
	if lives >= 10 {
		sms.SetHeaderTile(0, 29, digit+1)
		sms.SetHeaderTile(0, 30, digit+uint16(lives-10))
	} else {
		sms.SetHeaderTile(0, 29, digit)
		sms.SetHeaderTile(0, 30, digit+uint16(lives))
	}
}

const (
	captionFrames = 4
	borderTile    = 183
	mapBorderRow  = 2
	henBorderRow  = 7 // Just below the high branch, clear of the basket landing.
)

// Shared cursors keep the tile loops small enough for the fixed ROM banks.
var textColumn, textFrame, textCell, textRow uint8

// Fill a pair of rows in the panel or on the scrolling map.
// On the map, write seven columns per VBlank. While the display is
// blank, write twice as many so the panels open promptly.
func fillRows(top, bottom uint8, tile uint16, live bool) {
	textColumn = 2
	if live {
		textColumn = dialogueColumn()
	}
	for textFrame = 0; textFrame < captionFrames; textFrame++ {
		if live || textFrame&1 == 0 {
			musicFrame()
		}
		for textCell = 0; textCell < 28/captionFrames; textCell++ {
			sms.SetBackgroundTile(top, textColumn, tile)
			sms.SetBackgroundTile(bottom, textColumn, tile)
			textColumn = (textColumn + 1) & 31
		}
	}
}

// Dialogue can start at a map entrance, in an arena or at the rescue ledge.
func dialogueColumn() uint8 {
	if camera == endCamera {
		return (endCamera/8 + 2) & 31
	}
	if camera == arenaCamera {
		return (arenaCamera/8 + 2) & 31
	}
	return 2
}

func status(offset uint16) {
	caption(1, offset, true)
}

// Write seven cells per VBlank with the display on.
func caption(row uint8, offset uint16, live bool) {
	length := captions[offset]
	offset++
	pad := uint8(0)
	for space := uint8(28) - length; space >= 2; space = space - 2 {
		pad++
	}
	textColumn = 2
	if live && row >= mapBorderRow {
		textColumn = dialogueColumn()
	}
	for textFrame = 0; textFrame < captionFrames; textFrame++ {
		if live {
			musicFrame()
		}
		for textCell = 0; textCell < 28/captionFrames; textCell++ {
			glyph := uint16(80)
			if pad > 0 {
				pad--
			} else if length > 0 {
				glyph = 48 + uint16(captions[offset])
				offset++
				length--
			}
			if live && row == 1 {
				sms.SetHeaderTile(1, textColumn, glyph)
			} else {
				sms.SetNameTile(row, textColumn, glyph)
			}
			textColumn = (textColumn + 1) & 31
		}
	}
}

// During blanked map transfers and dialogue, split work across frames
// so that the music and five-frame pickup keep their normal tempo.
func musicFrame() {
	// Score and hint changes can also arrive during a frozen jump.
	if lift&7 != 0 {
		prepareView()
	}
	sms.WaitVBlank()
	sms.StepAudio()
}

func backdrop() {
	musicFrame()
	sms.SetSpriteCount(0)
	sms.SetHorizontalScroll(0, true, true)
	sms.ResetHeader()
	launch = height
	secondRise = false
	lift = 0

	if phase < yard {
		sms.StageTilemap(Garden)
	} else if phase < loadingDock {
		sms.StageTilemap(Orchard)
	} else if tower {
		sms.StageTilemap(Chimney)
	} else if phase == rooftop {
		sms.StageTilemap(Rooftop)
	} else if phase == pharmacy {
		sms.StageTilemap(Pharmacy)
	} else if phase == vetRoad {
		sms.StageTilemap(VetRoad)
	} else if phase == clinic {
		sms.StageTilemap(Clinic)
	} else {
		sms.StageTilemap(Warehouse)
		if phase == sortingFloor {
			sms.UploadTile(platform, Art, platform)
			sms.UploadTile(beam, Art, beam)
		}
	}
	sms.UploadPalette(Daylight)
	if phase == 1 || phase == fork {
		sms.SetBackgroundColor(11, 62)
	}
	if phase == yard || phase == treetop || phase == rooftop {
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
	sms.SetHeaderTile(0, 2, digit+part)
	sms.SetHeaderTile(0, 4, digit+1+uint16(n))
}

// Wrap the world positions into the background's 32 tile columns.
func branch(col, row uint8) {
	for i := uint8(0); i < branchWidth/8; i++ {
		sms.SetBackgroundTile(row, (col+i)&31, platform)
	}
}

// The ground-level maps share the same hill and water positions.
// Each list ends with the optional boulder on top of the hill.
var groundRow = [30]uint8{
	18, 18, 18, 18, 19, 19, 19, 19, 19, 19,
	20, 20, 20, 20, 21, 21, 21, 21, 22, 22, 22, 22, 23, 23, 23, 23,
	16, 16, 17, 17,
}
var groundCol = [30]uint8{
	6, 7, 8, 9, 5, 6, 7, 8, 9, 10,
	28, 29, 30, 31, 28, 29, 30, 31, 28, 29, 30, 31, 28, 29, 30, 31,
	7, 8, 7, 8,
}

// The last ten entries replace the grassy hill with warehouse tiles.
var groundTile = [40]uint8{
	140, 155, 155, 141, 140, 156, 156, 156, 156, 141,
	152, 153, 152, 153, 154, 154, 154, 154, 144, 144, 144, 144, 144, 144, 144, 144,
	147, 148, 149, 151,
	142, 181, 181, 143, 142, 175, 175, 175, 175, 143,
}

func terrain() {
	musicFrame()
	reserveView()
	branch(lowStart/8, 16)
	branch(highStart/8, 13)
	count := uint8(26)
	if rocky() {
		count = 30
	}
	for i := uint8(0); i < count; i++ {
		if i == 10 {
			musicFrame()
		}
		index := i
		if i < 10 && phase >= loadingDock {
			index = i + 30
		}
		sms.SetBackgroundTile(groundRow[i], groundCol[i], uint16(groundTile[index]))
	}
}

// Ignore buttons held across scene changes and introductions.
func latchButtons() {
	heldJump = sms.Button1Pressed()
	heldAction = sms.Button2Pressed()
}

var previousPhase uint8

func restoreView() {
	musicFrame()
	sms.RestoreHeaderTiles(Art, false)
	musicFrame()
	sms.RestoreHeaderTiles(Art, true)
}

func scene() {
	backdrop()
	if previousPhase != phase {
		previousPhase = phase
		restoreView()
		if phase >= pharmacy {
			loadClinicArt()
		}
	}
	// Start earlier for the arena platforms. Skip those columns when
	// rebuilding the scrolling map after a reward.
	firstX = 320
	column = 8
	if approaching {
		firstX = leftBranch - 256
		column = (leftBranch / 8) & 31
	}
	if phase == rooftop {
		reserveView()
		firstX = 128
		column = 16
	} else {
		terrain()
	}
	nextX = firstX
	// A scene can reopen anywhere along the scrolling map.
	hideActor(4)
	for camera >= nextX {
		prepareColumn()
		putColumn()
	}
	musicFrame()
	caption(1, hint, false)
	if phase == pharmacy {
		sms.SetHeaderTile(1, 25, digit+uint16(collected))
	}
	if tower {
		// Begin preparing the status bar during the deck transfer.
		prepareView()
		baseDeck(true)
		arrangeTower()
	}
	latchButtons()
	paint(false)
	sms.ShowDisplay()
}

// Panels are drawn with the display blank. Interactive panels wait
// for a fresh press, even across a cartridge restart.
func panel(a, b, c uint16, icon uint8) {
	backdrop()
	if a == ending {
		restoreView()
		musicFrame()
		sms.StageTilemap(Garden)
		// The clinic camera borrows the first four pets' portraits.
		for tile := uint16(dog); tile < keeperPose; tile++ {
			sms.UploadTile(tile, Art, tile)
		}
		for tile := uint16(mother); tile < mother+4; tile++ {
			sms.UploadTile(tile, Art, tile)
		}
		score()
		sms.SetHeaderTile(0, 2, digit+4)
		sms.SetHeaderTile(0, 4, digit+3)
	}
	fillRows(3, 11, borderTile, false)
	fillRows(4, 6, 139, false)
	fillRows(8, 10, 139, false)
	musicFrame()
	caption(5, a, false)
	musicFrame()
	caption(7, b, false)
	musicFrame()
	caption(9, c, false)
	sms.UploadTile(184, Art, 184)
	sms.SetBackgroundTile(5, 1, 184)
	sms.SetBackgroundTile(5, 30, 184)
	musicFrame()
	if a == ending {
		sms.SetSprite16(0, 40, 144, dog)
		sms.SetSprite16(4, 68, 144, hen)
		sms.SetSprite16(8, 106, 144, 0)
		// Four characters fit on the ground. Mother waves from the window.
		sms.SetSprite16(12, 52, 112, mother)
		sms.SetSprite16(16, 178, 112, roofCat)
		sms.SetSprite16(20, 206, 112, loftCat)
		sms.SetSprite16(24, 210, 144, dot)
		sms.SetSpriteCount(28)
	} else {
		sms.SetSprite16(0, 104, 144, 0)
		if a == title || a == birth {
			sms.SetSprite16(0, 104, 144, mother)
		}
		if icon == 0 {
			sms.SetSpriteCount(4)
		} else {
			sms.SetSprite16(4, 136, 144, icon)
			sms.SetSpriteCount(8)
		}
	}
	musicFrame()
	sms.ShowDisplay()
	if a == lost {
		waitForRestart()
		return
	}
	waitDialogue(a, icon)
}

// A held rescue button must not also advance the conversation.
func waitDialogue(caption uint16, icon uint8) {
	released := false
	ticks := uint8(0)
	for {
		musicFrame()
		ticks++
		animateDialogue(caption, icon, ticks)
		if !sms.Button2Pressed() {
			released = true
		} else if released {
			return
		}
	}
}

// The hardware sprite list uses slots 0-3 for Bernadete, 4-6 for berries,
// 7-8 for the beetle and 9 onward for hazards or the goal.
func hideActor(slot uint8) {
	sms.HideSprite(slot)
	sms.HideSprite(slot + 1)
	sms.HideSprite(slot + 2)
	sms.HideSprite(slot + 3)
}

func drawPlayer(px, py, pose uint8) {
	// Only rewrite the lost heart on the damage frame.
	if recovery == recoveryTicks {
		sms.SetHeaderTile(0, 6+hearts, 80)
	}
	if recovery&4 != 0 {
		hideActor(0)
	} else {
		sms.SetSprite16(0, px, py, pose)
	}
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

// Each animal has two four-tile poses on Strawberry Lane. Match the
// 16-tick holds in the project's Sprites editor.
func animal(pattern, ticks uint8) uint8 {
	if ticks&16 != 0 {
		if pattern >= dog && pattern <= loftCat {
			return pattern + 200
		}
		if pattern == dot {
			return dot + 4
		}
		if pattern == cage {
			return cageWag
		}
	}
	return pattern
}

var animationTicks uint8

// Reuse the same sprite call for each animated dialogue portrait.
func drawAnimal(slot, left, top, pattern, ticks uint8) {
	pose := animal(pattern, ticks)
	sms.SetSprite16(slot, left, top, pose)
}

// Stagger the five reunion poses so only one sprite group changes in
// any VBlank. Each animal still alternates every 16 frames.
func animateDialogue(caption uint16, icon, ticks uint8) {
	if caption == ending {
		if ticks&15 == 0 {
			drawAnimal(0, 40, 144, dog, ticks)
		} else if ticks&15 == 4 {
			drawAnimal(4, 68, 144, hen, ticks)
		} else if ticks&15 == 8 {
			drawAnimal(16, 178, 112, roofCat, ticks)
		} else if ticks&15 == 2 {
			drawAnimal(24, 210, 144, dot, ticks)
		} else if ticks&15 == 12 {
			drawAnimal(20, 206, 112, loftCat, ticks)
		}
	} else if ticks&15 == 0 {
		if icon == dog {
			drawAnimal(9, 212, 144, dog, ticks)
		} else if icon == hen {
			if caption == fed {
				drawAnimal(9, 200, 32, hen, ticks)
			} else {
				drawAnimal(9, 200, 142, hen, ticks)
			}
		} else if icon == roofCat {
			drawAnimal(4, 132, 56, roofCat, ticks)
		} else if icon == dot {
			drawAnimal(9, 200, 144, dot, ticks)
		} else if icon == loftCat {
			drawAnimal(9, 200, 144, loftCat, ticks)
		}
	}
}

// Leave the reward above the hill as the boss falls out of sight.
func drawBossExit(px, py, pose uint8) {
	advancePickups()
	animationTicks++
	top := ground - landHeight(uint8(prizeX&255)) - 8 - pickupLift[pickupStep]
	top = top + lift
	cameraFrame()
	drawPlayer(px, py, pose)
	y := exitY + lift
	if y < 184 {
		sms.SetSprite16(4, uint8(attackX-camera)-8, y, exitPose)
	} else if y < 192 {
		// The lower tiles are already offscreen. Sprite Y must be below 192.
		sms.SetSprite(4, prizeCenter-8, y, exitPose)
		sms.SetSprite(5, prizeCenter, y, exitPose+1)
		sms.HideSprite(6)
		sms.HideSprite(7)
	} else {
		hideActor(4)
	}
	if exitY >= ground-16 {
		sms.SetSprite(8, prizeCenter-8, top, prize)
		sms.SetSprite(9, prizeCenter, top, prizeRight)
		if animationTicks&16 != 0 {
			top = top - 8
		}
		sms.SetSprite(10, prizeCenter-20, top, spark)
		sms.SetSprite(11, prizeCenter+12, top, spark)
		sms.SetSpriteCount(12)
	} else {
		sms.SetSpriteCount(8)
	}
	sms.StepAudio()
}

// The last crossing becomes a bridge as the two characters approach.
// Keep the scrolling map, palette and fixed status rows throughout.
func meet(icon, left, top uint8) {
	prepareColumn()
	musicFrame()
	sms.SetHorizontalScroll(0-uint8(camera), true, true)
	sms.SetSpriteCount(4)
	putColumn()
	for col := uint8(waterStart / 8); col < 32; col++ {
		sms.SetBackgroundTile(20, col, platform)
	}
	// Take three video frames per pixel and alternate feet every four pixels.
	for distance := uint8(walkDistance); distance > 0; distance-- {
		x++
		pose := uint8(0)
		dy := uint8(0)
		if distance&4 != 0 {
			pose = 4
			dy = 1
		}
		musicFrame()
		sms.SetSprite16(0, uint8(x-camera)-8, ground-16, pose)
		foeX := left + distance - 1
		if phase == clinic {
			drawTick(foeX, top-dy)
			sms.SetSpriteCount(20)
		} else {
			sms.SetSprite16(4, foeX, top-dy, icon)
			if icon == keeperPose && dy != 0 {
				sms.SetSprite(6, foeX, top+7, keeperStride)
				sms.SetSprite(7, foeX+8, top+7, keeperStride+1)
			}
			sms.SetSpriteCount(8)
		}
		musicFrame()
		musicFrame()
	}
}

// The map stays still until the relative walks off the left edge.
// Slots 12–15 follow the first row of hazards.
func meetFamily(pose uint8, first, second, third uint16) {
	musicFrame()
	sms.SetSprite16(12, 56, 128, pose)
	sms.SetSpriteCount(16)
	conversation(first, second, third)
	for center := uint8(64); center > 0; center-- {
		top := ground - 16 - landHeight(center)
		if center&4 != 0 {
			top--
		}
		// Warm the cache while the relative leaves.
		if center > 30 {
			prepareView()
		}
		musicFrame()
		// Refill the stair and roof art before reaching the far end.
		if phase == loadingDock && center <= 36 {
			tile := uint16(center) + 255
			sms.UploadTile(tile, Art, tile)
		}
		if center >= 8 {
			sms.SetSprite16(12, center-8, top, pose)
		} else {
			// Only the right half still crosses the left mask.
			sms.SetSprite(12, center, top, pose+1)
			sms.SetSprite(13, center, top+8, pose+3)
			sms.SetSpriteCount(14)
		}
	}
	musicFrame()
	sms.SetSpriteCount(12)
	latchButtons()
}

// Draw the borders and the first two lines on the scrolling map.
func message(top, bottom uint8, first, second uint16) {
	fillRows(top, bottom, borderTile, true)
	caption(top+1, first, true)
	if second != 0 {
		caption(top+2, second, true)
	}
}

func conversation(first, second, third uint16) {
	bottom := uint8(5)
	if third != 0 {
		bottom = 6
	}
	message(mapBorderRow, bottom, first, second)
	if third != 0 {
		caption(5, third, true)
	}
	waitDialogue(first, 0)
	clearDialogue(mapBorderRow, bottom)
}

// Restore the original map behind the text and both rules.
func clearDialogue(top, bottom uint8) {
	updateCol = dialogueColumn()
	for textCell = 0; textCell < 28; textCell++ {
		if textCell&1 == 0 {
			musicFrame()
		}
		for textRow = top; textRow <= bottom; textRow++ {
			restoreColumnTile(textRow)
		}
		updateCol = (updateCol + 1) & 31
	}
}

// The arena has fixed horizontal bounds and its own sprite list. During a
// counterattack the breath puff gives way to a short burst of sparks.
func drawBoss(px, py, pose uint8) {
	if hits == 3 && impact == 0 {
		drawBossExit(px, py, pose)
		return
	}
	left := uint8(attackX-camera) - 8
	top := ground - targetHeight()
	foe := uint8(keeperPose)
	if phase == yard {
		top = top - keeperHeight - landHeight(uint8(attackX))
	} else if phase == treetop {
		foe = gust
		if opening == 0 && impact == 0 {
			top = windY
		}
	} else if phase == clinic {
		foe = smallTick
		if legTick >= walkStart && opening == 0 && impact == 0 {
			top = top - landHeight(uint8(attackX))
			if legTick&4 != 0 {
				top--
			}
		}
	} else if phase == sortingFloor {
		foe = machine
		if opening == 0 && impact == 0 {
			foe = crate
			top = top - landHeight(uint8(attackX))
		}
	}
	puffY := top - 20
	if opening&8 != 0 {
		puffY = top - 24
	}
	if impact > 0 && impact < 18 {
		top = top + 2
	}
	top = top + lift
	puffY = puffY + lift
	cameraFrame()
	// Only rewrite the counter on contact.
	if impact == 18 {
		sms.SetHeaderTile(1, 27, digit+uint16(hits))
	}
	drawPlayer(px, py, pose)
	if phase == clinic && opening == 0 && impact == 0 {
		drawVolley(left, top)
		sms.StepAudio()
		return
	}
	if phase != sortingFloor && (impact&4 != 0 || stagger&4 != 0) {
		hideActor(4)
	} else {
		sms.SetSprite16(4, left, top, foe)
	}
	if opening > 0 && !dropping {
		sms.SetSprite16(8, left, puffY, breathPuff)
		sms.SetSpriteCount(12)
	} else if impact > 0 {
		sms.SetSprite(8, left-6, top-32+impact, spark)
		sms.SetSprite(9, left+14, top-36+impact, spark)
		sms.SetSpriteCount(10)
	} else if leafX != 0 {
		pxLeaf := uint8(leafX-camera) - 8
		frame := uint8(leaves)
		// Four pixels per frame gives eight frames per flutter pose.
		if leafX&32 != 0 {
			frame = leaves + 2
		}
		sms.SetSprite(8, pxLeaf, leafTop+lift, frame)
		sms.SetSprite(9, pxLeaf+8, leafTop+lift, frame+1)
		sms.SetSpriteCount(10)
	} else if foe == crate {
		sms.SetSprite16(8, 160, 120+lift, machine)
		sms.SetSpriteCount(12)
	} else {
		sms.SetSpriteCount(8)
	}
	sms.StepAudio()
}

// Only the middle stretch of a map can show both rows of hazards.
// Each row extends 12 pixels from its center. The visible area runs
// from camera+8 (past the mask) to camera+256, exclusive.
func bothRows() bool {
	return camera+268 > thornB[phase] && camera < thornA[phase]+4
}

func draw() {
	paint(true)
}

func paint(track bool) {
	px := uint8(x-camera) - 8
	support := floorHeight()
	oldLift := lift
	if !fighting && !tower {
		prepareColumn()
	}
	// Keep following the landing while the cache refreshes a hint or
	// score. Reserve the full VBlank for the busiest roof columns.
	if track && (prepareView() || lift > 0) && (phase != rooftop || tower || updateRow == 0) {
		followJump(support)
	}
	py := ground - 16 - height + lift
	pose := uint8(0)
	if height != support {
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
	// Keep the seated pose through contact and the start of the bounce.
	if dropping || impact >= 16 {
		pose = dropPose
	}
	if fighting {
		drawBoss(px, py, pose)
		return
	}
	if tower {
		drawTower(px, py, pose, oldLift != lift)
		return
	}
	animationTicks++
	obj := animal(target[phase], animationTicks)
	at := uint16(672)
	top := ground + lift - 16 - ledge[phase]
	if isPickup(obj) {
		top = top - pickupLift[pickupStep]
	}
	dx := at - camera
	firstFruit := berry(0)
	middleFruit := berry(1)
	lastFruit := berry(2)
	wings := uint8(beetleUp)
	if animationTicks&8 != 0 {
		wings = beetleDown
	}
	left := project(beetleX - 4)
	right := project(beetleX + 4)
	// Project each tip independently to clip both edges of the screen.
	a := thornA[phase]
	b := thornB[phase]
	twoRows := bothRows()
	if camera >= a+4 {
		a = b
	}
	a0 := project(a - 8)
	a1 := project(a)
	a2 := project(a + 8)
	b0 := project(b - 8)
	b1 := project(b)
	b2 := project(b + 8)
	berryY := ground + lift - berryHeight(0)
	middleY := ground + lift - berryHeight(1)
	hazard := uint8(spike)
	if phase >= farm {
		hazard = bramble
	}
	if phase >= loadingDock {
		hazard = gear
	}
	thornY := ground + lift - 6
	beetleY := ground + lift - beetleHeight
	cameraFrame()
	sms.SetHorizontalScroll(0-uint8(camera), true, true)
	putColumn()
	drawPlayer(px, py, pose)
	// Stop writing a berry once it has scrolled out of view. Allow
	// one hidden frame on either side, including when walking back.
	// This keeps the next controller sample within the same frame.
	if camera < 104 {
		sms.SetSprite(4, firstFruit, berryY, strawberry)
	}
	if camera < 280 {
		sms.SetSprite(5, middleFruit, middleY, strawberry)
	}
	if camera >= 184 {
		sms.SetSprite(6, lastFruit, berryY, strawberry)
	}
	sms.SetSprite(7, left, beetleY, wings)
	sms.SetSprite(8, right, beetleY, wings+1)
	// The rescue target only appears after the fight.
	if phase == vetRoad {
		// Dot takes the hazard slots along the tree-lined road.
		escort(px, py)
		if dx < 256 {
			sms.SetSprite(13, uint8(dx)-4, top+8, vetSign)
			sms.SetSpriteCount(14)
		} else {
			sms.SetSpriteCount(13)
		}
	} else if phase == pharmacy && camera >= 400 {
		drawPills()
	} else if phase == rooftop || (phase == loadingDock && dx < 256) {
		sms.SetSpriteCount(9)
	} else if approaching || dx >= 256 {
		// Sink the bottom two rows into the turf. The six tips and
		// Bernadete's boots fit the eight sprites allowed on a line.
		sms.SetSprite(9, a0, thornY, hazard)
		sms.SetSprite(10, a1, thornY, hazard)
		sms.SetSprite(11, a2, thornY, hazard)
		if twoRows {
			sms.SetSprite(12, b0, thornY, hazard)
			sms.SetSprite(13, b1, thornY, hazard)
			sms.SetSprite(14, b2, thornY, hazard)
			sms.SetSpriteCount(15)
		} else {
			sms.SetSpriteCount(12)
		}
	} else if obj >= strawberry && obj < 80 {
		sms.SetSprite(9, uint8(dx)-4, top+8, obj)
		sms.SetSpriteCount(10)
	} else {
		sms.SetSprite16(9, uint8(dx)-8, top, obj)
		if sensor && !invisible {
			sms.SetSprite(13, uint8(632-camera)-4, top+8, sensorLight)
			sms.SetSpriteCount(14)
		} else {
			sms.SetSpriteCount(13)
		}
	}
	sms.StepAudio()
}

// Award the item in the current scene. Move its original sprite above
// Bernadete and alternate the glints while the fanfare plays.
func showPickup(item uint8) {
	px := uint8(x-camera) - 4
	py := ground + lift - height - 24
	sms.PlayCue(FoundIt)
	glint := uint8(10)
	tick := uint16(0)
	if item == ropeCoil || item == foldedCloak || item == collar {
		glint = 6
		if item == ropeCoil {
			status(feed)
			message(mapBorderRow, 4, rope, 0)
		} else if item == collar {
			status(callDot)
			message(mapBorderRow, 4, tagLine, 0)
		} else {
			status(hide)
			message(mapBorderRow, 4, cloak, 0)
		}
		tick = 3 * captionFrames
	} else if item == springBoot {
		glint = 6
		status(boots)
		message(mapBorderRow, 5, tapJump, jumpAgain)
		tick = 4 * captionFrames
	}
	for ; tick < pickupTicks; tick++ {
		if lift&7 != 0 && tick < 16 {
			prepareView()
		}
		if tick < 32 && tick&1 == 0 {
			py--
		}
		sms.WaitVBlank()
		if tick == 0 {
			score()
		}
		if fighting { // Boss rewards span two tiles.
			sms.SetSprite(4, px-4, py, prize)
			sms.SetSprite(5, px+4, py, prizeRight)
			sms.SetSpriteCount(8)
		} else {
			sms.SetSprite(9, px, py, item)
			sms.SetSpriteCount(12)
		}
		if tick&16 == 0 {
			sms.SetSprite(glint, px-12, py+4, spark)
			sms.SetSprite(glint+1, px+12, py-4, spark)
		} else {
			sms.SetSprite(glint, px-12, py-4, spark)
			sms.SetSprite(glint+1, px+12, py+4, spark)
		}
		sms.StepAudio()
	}
}

// The beam occupies a wrapped column of the warehouse. Restore the
// original tiles in place when Bernadete activates the cloak.
func drawBeam() {
	for row := uint8(12); row < 19; row++ {
		if row == 12 || row == 16 {
			musicFrame()
		}
		if invisible {
			sms.RestoreMapTile(row, 15, Warehouse)
		} else {
			sms.SetBackgroundTile(row, 15, beam)
		}
	}
}

// Reopen the orchard, warehouse or clinic without blanking the display.
func resumeMap() {
	clearDialogue(mapBorderRow, 4)
	musicFrame()
	// Hide the reward and glints without leaving a list terminator in the
	// offscreen berry slots. The animal occupies slots 9–12 after the fight.
	hideActor(4)
	for col := uint8(waterStart / 8); col < 32; col++ {
		sms.SetBackgroundTile(20, col, 152+uint16(col&1))
	}
	firstX = 320
	nextX = firstX
	column = 8
	for camera >= nextX {
		prepareColumn()
		musicFrame()
		putColumn()
	}
	if sensor {
		drawBeam()
	}
	draw()
	latchButtons()
}

// Sink below the foam in two stages. Keep the last scrolled view
// steady and use the two blue droplets from the breath sprite.
func splash() {
	px := uint8(x-camera) - 8
	slot := uint8(12)
	if phase == vetRoad {
		slot = 13
	} else if bothRows() {
		slot = 15
	}
	for tick := uint8(0); tick < 24; tick++ {
		dy := tick
		if tick > 12 {
			dy = 24 - tick
		}
		sms.WaitVBlank()
		if tick == 0 {
			score()
		}
		if tick < 8 {
			// Drift away from the bank when stepping off the edge.
			if uint8(x) < waterStart+8 {
				px++
			} else if uint8(x) > 248 {
				px--
			}
			sms.SetSprite16(0, px, ground-16+tick, 8)
		} else if tick < 16 {
			sms.SetSprite(0, px, ground-16+tick, 8)
			sms.SetSprite(1, px+8, ground-16+tick, 9)
			sms.HideSprite(2)
			sms.HideSprite(3)
		} else {
			hideActor(0)
		}
		sms.SetSprite(slot, px-tick, ground-6-dy, breathPuff+2)
		sms.SetSprite(slot+1, px+8+tick, ground-8-dy, breathPuff+3)
		sms.SetSpriteCount(slot + 2)
		sms.StepAudio()
	}
}

func freeDog() {
	// Grandpa waits below as the dog comes out of the open cage.
	for py := uint8(80); py <= 144; py = py + 2 {
		animationTicks++
		sms.WaitVBlank()
		drawAnimal(9, 212, py, dog, animationTicks)
		sms.SetSprite16(13, 228, 144, grandpaPose)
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
	for i := uint8(0); i < 3; i++ {
		musicFrame()
		sms.SetBackgroundTile(6-i, 19+i, stairTread)
		for row := uint8(7) - i; row < 7; row++ {
			sms.SetBackgroundTile(row, 19+i, stairRiser)
		}
	}
	musicFrame()
	sms.SetBackgroundTile(3, 22, stairArrow)
	sms.SetBackgroundTile(4, 22, stairDoor)
	for py := uint8(144); py > 40; py = py - 2 {
		sms.WaitVBlank()
		sms.SetSprite16(0, 140, py, climbingPose)
		sms.StepAudio()
	}
}

func lowerBasket() {
	for py := uint8(32); py < 144; py = py + 2 {
		animationTicks++
		sms.WaitVBlank()
		drawAnimal(9, 200, py, hen, animationTicks)
		sms.SetSprite(17, 200, py+14, basket)
		sms.SetSprite(18, 208, py+14, basket)
		sms.SetSprite16(13, 224, 144, unclePose)
		sms.SetSpriteCount(19)
		sms.StepAudio()
	}
}

// The name table repeats every 256 pixels. Change the column hidden by
// the left mask just as it wraps around. Restore the painted cell when
// walking back. Rebuild the same span after a dialogue panel.
var firstX, nextX uint16
var column, updateRow, updateCol, branchRow uint8
var updateTile uint16

// Platform rows for the last stretch of the wooded yard. The left
// branch spans columns 27..31, then the map wraps back to column 0.
var yardRows = [32]uint8{
	0, 12, 12, 12, 12, 12, 0, 0, 0, 0, 16, 16, 16, 16, 16, 0,
	0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 16, 16, 16, 16, 16,
}

func prepareColumn() {
	updateRow = 0
	branchRow = 0
	if camera >= nextX {
		updateCol = column
		column = (column + 1) & 31
		nextX = nextX + 8
	} else if nextX > firstX && camera < nextX-8 {
		column = (column - 1) & 31
		nextX = nextX - 8
		updateCol = column
	} else {
		return
	}
	if phase == rooftop {
		prepareRoofColumn()
		return
	}
	// On the last wrap, remove the two platforms as their columns
	// pass behind the left mask. Bring them back when walking left.
	if updateCol >= lowStart/8 && updateCol < (lowStart+branchWidth)/8 {
		branchRow = 16
	} else if updateCol >= highStart/8 && updateCol < (highStart+branchWidth)/8 {
		branchRow = 13
	}
	updateTile = platform
	if approaching {
		if phase == yard {
			updateRow = yardRows[updateCol]
		}
	} else if updateCol >= 16 && updateCol < 24 {
		if phase == yard || phase == farm {
			updateRow = 12
		}
		if phase == fork || phase == treetop {
			updateRow = 6
		}
		if phase == loadingDock {
			updateRow = 7
			updateTile = deck
		}
	} else if updateCol >= 8 && updateCol < 16 {
		if phase == fork || phase == treetop {
			updateRow = 14
		}
		if phase == loadingDock && updateCol == 12 {
			updateRow = 7
			updateTile = hook
		}
	}
	if column == updateCol {
		updateTile = 0
	}
}

func putColumn() {
	if phase == rooftop {
		if updateRow != 0 {
			roofColumn()
		}
		return
	}
	if branchRow != 0 {
		if column == updateCol {
			sms.SetBackgroundTile(branchRow, updateCol, platform)
		} else {
			restoreColumnTile(branchRow)
		}
	}
	if updateRow == 0 {
		return
	}
	if updateTile != 0 {
		sms.SetBackgroundTile(updateRow, updateCol, updateTile)
	} else {
		restoreColumnTile(updateRow)
	}
}

func restoreColumnTile(row uint8) {
	if phase < yard {
		sms.RestoreMapTile(row, updateCol, Garden)
	} else if phase < loadingDock {
		sms.RestoreMapTile(row, updateCol, Orchard)
	} else if phase == pharmacy {
		sms.RestoreMapTile(row, updateCol, Pharmacy)
	} else if phase == vetRoad {
		sms.RestoreMapTile(row, updateCol, VetRoad)
	} else if phase == clinic {
		sms.RestoreMapTile(row, updateCol, Clinic)
	} else {
		sms.RestoreMapTile(row, updateCol, Warehouse)
	}
}
