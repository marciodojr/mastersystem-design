//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// X is the center of Bernadete's feet. Height is measured up from the
// ground. Only the renderer converts world positions to SMS coordinates.
const (
	yard          = 2
	farm          = 3
	fork          = 4
	treetop       = 5
	loadingDock   = 6
	rooftop       = 7
	sortingFloor  = 8
	pharmacy      = 9
	vetRoad       = 10
	clinic        = 11
	endX          = 688
	endCamera     = 464
	ledgeX        = 640
	jumpRiseTicks = 16
	doubleDelay   = 12
	recoveryTicks = 72
	recoilTicks   = 16
	fullHearts    = 3
	retryTicks    = 2 * 60 // NTSC frames before accepting a restart.
	pickupTicks   = 5 * 60
)

var phase uint8
var x, camera uint16
var height, rise, fall, doubleIn uint8
var canDouble, jumpArc bool
var hearts uint8 = fullHearts
var recovery uint8
var facingLeft, walking, heldJump, heldAction, dropping bool
var hasBoots, hasRope, hasCloak, invisible bool
var lives uint8 = 3
var lifeItem bool
var hundreds, thousands uint8
var berryGone [3]bool

// Two tiles above the original position, easing at each end of the bob.
// The renderer and the pickup test use the same eight-frame steps.
var pickupLift = [16]uint8{16, 17, 18, 19, 19, 19, 18, 17, 16, 15, 14, 13, 13, 13, 14, 15}
var pickupStep uint8

// Each table runs from the garden to the clinic.
// The last rooftop strawberry moves past the wide gap in startPhase.
// Each thorn position is the center of three adjacent hazards.
// Middle berry and ledge heights are measured above the ground.
var middleBerry = [12]uint8{40, 32, 48, 72, 88, 64, 56, 80, 72, 64, 80, 72}
var berryX = [3]uint16{96, 272, 448}
var thornA = [12]uint16{176, 182, 174, 178, 180, 184, 186, 172, 176, 180, 182, 176}
var thornB = [12]uint16{368, 378, 376, 368, 366, 374, 364, 370, 372, 376, 374, 372}
var ledge = [12]uint8{0, 0, 64, 64, 112, 112, 104, 88, 0, 0, 0, 0}
var target = [12]uint8{bandages, key, cage, grain, treetopMarker, hen, 0, roofCat, loftCat, pill, vetSign, dot}
var hints = [12]uint16{firstHint, secondHint, yardHint, farmHint, treeHint, henHint, dockHint, roofHint, beamHint, pillHint, escortHint, clinicHint}
var hint uint16
var attackX uint16
var approaching, fighting, fedHen, firstCatSafe bool
var sensor bool

func main() {
	sms.FillScreen(16)
	sms.WaitVBlank()
	sms.StageTilemap(Garden)
	sms.UploadPalette(Daylight)
	sms.UploadSpritePalette(Friends)
	count := uint16(292) // The clinic loads its own art after the warehouse.
	for i := uint16(0); i < count; i++ {
		sms.UploadTile(i, Art, i)
	}
	playArea()
	panel(title, escape, arrival, bus)
	panel(birth, born, later, cradle)
	for {
		startPhase()
		// Retries call startPhase directly and skip these introductions.
		if phase == 0 {
			meetFamily(grandpaPose, grandpa, caged, help)
		} else if phase == farm {
			meetFamily(unclePose, uncle, henReply, 0)
		} else if phase == loadingDock {
			meetFamily(grammaPose, gramma, warehouse, dock)
		} else if phase == pharmacy {
			meetFamily(auntPose, aunt, dotLine, findPills)
		}
		for !step() {
		}
		celebrate()
		phase++
		if phase == farm || phase == loadingDock || phase == pharmacy {
			playArea()
		}
		lifeItem = false
		for i := uint8(0); i < 3; i++ {
			berryGone[i] = false
		}
	}
}

// Keep the same tune across all three phases. Return to it after a boss,
// including a failed attempt, without restarting it on ordinary retries.
func playArea() {
	if phase < farm || phase >= pharmacy {
		sms.StartMusic(LaneTheme)
	} else if phase < loadingDock {
		sms.StartMusic(OrchardTheme)
	} else {
		sms.StartMusic(LoftTheme)
	}
}

func startPhase() {
	x = 24
	camera = 0
	tower = false
	rung = 0
	berryX[2] = 448
	if phase == rooftop {
		berryX[2] = 544
	}
	patrolTick = 0
	beetleX = firstBeetle
	beetleGone[0] = false
	beetleGone[1] = false
	height = 0
	rise = 0
	fall = 0
	canDouble = false
	jumpArc = false
	recovery = 0
	pickupStep = 0
	impact = 0
	dropping = false
	walking = false
	facingLeft = false
	invisible = false
	sensor = false
	fighting = false
	approaching = (phase == yard && !hasBoots) || (phase == treetop && !hasRope) || (phase == sortingFloor && !hasCloak) || (phase == clinic && !hasCollar)
	attackX = 0
	hint = hints[phase]
	if phase == clinic && hasCollar {
		hint = callDot
	}
	if phase == yard && hasBoots {
		hint = doubleJump
	}
	if phase == treetop && hasRope {
		hint = feed
		if fedHen {
			hint = lower
		}
	}

	scene()
}

func addPoints(points uint8) {
	// All awards are in hundreds. Keep both decimal digits across retries.
	hundreds = hundreds + points
	if hundreds >= 10 {
		hundreds = hundreds - 10
		thousands++
		lives++
		lifeItem = true
	}
}

func chime() {
	sms.WaitVBlank()
	score()
	sms.PlayCue(Pop)
	sms.StepAudio()
}

func isPickup(item uint8) bool {
	return item == bandages || item == key || item == grain || item == pill
}

func celebrate() {
	addPoints(5)
	item := target[phase]
	if isPickup(item) {
		showPickup(item)
		return
	}
	chime()
	if phase == yard {
		status(dogGoal)
		message(mapBorderRow, 4, home, 0)
		waitDialogue(dogGoal, dog)
	} else if phase == treetop {
		status(henGoal)
		message(henBorderRow, henBorderRow+3, win, life)
		waitDialogue(henGoal, hen)
	} else if phase == loadingDock {
		ascendStairs()
	} else if phase == rooftop {
		firstCatSafe = true
		status(catGoal)
		message(12, 14, beamHint, 0)
		waitDialogue(catGoal, roofCat)
	} else if phase == sortingFloor {
		// Step clear of the cat before taking off the cloak.
		for px := uint8(x-camera) - 8; px > 184; px = px - 2 {
			musicFrame()
			sms.SetSprite16(0, px-2, 144, cloakPose)
		}
		musicFrame()
		sms.SetSprite16(0, 184, 144, 0)
		status(finalGoal)
		message(mapBorderRow, 5, allSafe, win)
		waitDialogue(finalGoal, loftCat)
	} else if phase == clinic {
		sms.StartMusic(HomeTheme)
		musicFrame()
		sms.SetSprite16(0, 184, 144, 0)
		status(dotSafe)
		message(mapBorderRow, 4, win, 0)
		waitDialogue(dotSafe, dot)
		panel(ending, family, dogHen, 0)
		// Restart clears the mixer state but leaves the PSG registers live.
		sms.SetMusicAttenuation(15)
		musicFrame()
		sms.Restart()
	}
}

// Keep the last direction of travel throughout the recoil. The remaining
// blink time protects Bernadete while the player regains control.
func hurt() {
	if recovery > 0 {
		return
	}
	sms.PlayCue(PlayerHit)
	hearts--
	recovery = recoveryTicks
	secondRise = false
	jumpArc = false
	dropping = false
	canDouble = false
	rise = 8
	fall = 0
}

// Check each button independently. Holding one through the pause
// still lets the player press the other to restart.
func waitForRestart() {
	one := sms.Button1Pressed()
	two := sms.Button2Pressed()
	for {
		musicFrame()
		nextOne := sms.Button1Pressed()
		nextTwo := sms.Button2Pressed()
		if (nextOne && !one) || (nextTwo && !two) {
			return
		}
		one = nextOne
		two = nextTwo
	}
}

func loseLife() {
	lives--
	lifeItem = false
	// Leave the camera and the last splash or recoil frame intact.
	// Only the HUD changes, even when this was the last life.
	sms.SetMusicAttenuation(15)
	sms.PlayCue(LifeLost)
	sms.WaitVBlank()
	score()
	sms.StepAudio()
	for tick := uint16(1); tick < retryTicks; tick++ {
		musicFrame()
	}
	if lives == 0 {
		panel(lost, life, restart, 0)
		sms.Restart()
	}
	status(restart)
	waitForRestart()
	sms.SetMusicAttenuation(0)
	if fighting {
		playArea()
	}
	hearts = fullHearts
	startPhase()
}

// The 256-pixel background repeats twice before the goal. The same
// offsets place its solid slopes, one-way ledges and gaps in the floor.
const (
	hillStart = 40
	rockLeft  = 56
	rockRight = 72
	hillEnd   = 88
	// Keep the raised third berry clear of the upper platform.
	lowStart   = 104
	highStart  = 144
	waterStart = 224
)

func rocky() bool {
	return phase == 1 || phase == fork || phase == vetRoad
}

func landHeight(at uint8) uint8 {
	if phase == rooftop {
		if !tower && at >= 56 && at < 88 {
			return 32
		}
		return 0
	}
	if at < hillStart || at >= hillEnd {
		return 0
	}
	if at < rockLeft {
		return at - hillStart
	}
	if at >= rockRight {
		return hillEnd - at
	}
	if rocky() {
		return 32
	}
	return 16
}

func floorHeight() uint8 {
	if tower {
		return towerFloor()
	}
	if phase == rooftop {
		return landHeight(uint8(x))
	}
	if fighting || (approaching && x >= leftBranch) {
		if phase == yard {
			// Keep the landing clear below the high branch until the walk-in.
			if fighting && height >= 64 && x >= centerBranch && x < centerBranch+branchWidth {
				return 64
			}
			if height >= 32 && ((x >= leftBranch && x < leftBranch+branchWidth) || (x >= rightBranch && x < rightBranch+branchWidth)) {
				return 32
			}
		}
		return landHeight(uint8(x))
	}
	if x >= ledgeX && height >= ledge[phase] {
		return ledge[phase]
	}
	if (phase == fork || phase == treetop) && x >= 576 && x < ledgeX && height >= 48 {
		return 48
	}
	// A seated drop goes through the one-way platforms to reach the
	// beetles below. The last approach stays clear for the boots and rope.
	if dropping || x >= 512 {
		return landHeight(uint8(x))
	}
	at := uint8(x)
	if at >= lowStart && at < lowStart+branchWidth && height >= 32 {
		return 32
	}
	if at >= highStart && at < highStart+branchWidth && height >= 56 {
		return 56
	}
	return landHeight(uint8(x))
}

func follow() {
	old := camera
	if x < 112 {
		camera = 0
	} else if x > 576 {
		camera = endCamera
	} else {
		camera = x - 112
		if approaching && x > entranceX-walkDistance {
			// Ease the last sixteen pixels ahead of Bernadete.
			camera = camera + (x - (entranceX - walkDistance))
		}
	}
	// Catch up from the locked arena camera after collecting the rope, cloak or collar.
	if camera > old+2 && ((phase == treetop && hasRope) || (phase == sortingFloor && hasCloak) || (phase == clinic && hasCollar)) {
		camera = old + 2
	}
}

func move(jump, left, right bool) {
	oldX := x
	onLand := rise == 0 && height == landHeight(uint8(x))
	walking = false
	if recovery > recoveryTicks-recoilTicks {
		if facingLeft {
			x = x + 2
		} else {
			x = x - 2
		}
	} else if left && x > 16 {
		x = x - 2
		facingLeft = true
		walking = true
	} else if right && x < endX {
		x = x + 2
		facingLeft = false
		walking = true
	}
	if fighting {
		// Leave only the masked column and the two halves of the sprite.
		if x < arenaLeft {
			x = arenaLeft
		}
		if x > arenaCamera+248 {
			x = arenaCamera + 248
		}
	} else {
		if x < 16 {
			x = 16
		}
		if x > endX {
			x = endX
		}
		if phase == loadingDock && x > 664 {
			x = 664
		}
		if phase == rooftop && !tower && x > towerDoor {
			x = towerDoor
		}
		if tower && x > 240 {
			x = 240
		}
		if sensor && !invisible && x < 544 {
			x = 544
		}
		if phase == sortingFloor && !invisible && x > 624 {
			x = 624
		}
		if approaching && x > entranceX {
			x = entranceX
		}
	}
	// Walk along the slope in either direction. A boulder has a
	// vertical face, so its top can only be reached from above.
	level := landHeight(uint8(x))
	if level == 32 && height < level {
		x = oldX
		walking = false
	} else if (onLand && level <= height+2 && height <= level+2) || height < level {
		height = level
		fall = 0
		canDouble = false
	}

	if !fighting && !tower {
		follow()
	}
	support := floorHeight()
	if doubleIn > 0 {
		doubleIn--
	}
	if jump && !heldJump && !dropping && recovery <= recoveryTicks-recoilTicks {
		if rise == 0 && height == support {
			launch = height
			rise = jumpRiseTicks
			jumpArc = true
			fall = 0
			canDouble = hasBoots
			doubleIn = doubleDelay
		} else if canDouble && doubleIn == 0 {
			secondRise = true
			canDouble = false
			rise = jumpRiseTicks
			jumpArc = true
			fall = 0
		}
	}
	if rise > 0 {
		height = height + jumpStep(rise)
		rise--
		if height >= 120 {
			height = 120
			rise = 0
		}
	} else if height > 0 && height != support {
		before := height
		if fall < 24 {
			fall++
		}
		dy := jumpStep(fall)
		if height <= dy {
			height = 0
		} else {
			height = height - dy
		}
		if before >= support && height <= support {
			height = support
			fall = 0
			canDouble = false
		}
	}
	if rise == 0 {
		if height == support {
			jumpArc = false
		}
		secondRise = false
	}
}

// Move the last pixel of ascent three frames earlier and mirror
// that change on descent. Only player jumps use the rounded peak.
func jumpStep(ticks uint8) uint8 {
	if jumpArc {
		if ticks == 1 {
			return 0
		}
		if ticks == 4 {
			return 2
		}
	}
	return speed(ticks)
}

func speed(ticks uint8) uint8 {
	if ticks > 20 {
		return 6
	}
	if ticks > 16 {
		return 5
	}
	if ticks > 12 {
		return 4
	}
	if ticks > 8 {
		return 3
	}
	if ticks > 4 {
		return 2
	}
	return 1
}

func advancePickups() {
	if animationTicks&7 == 0 {
		pickupStep = (pickupStep + 1) & 15
	}
}

func berryHeight(i uint8) uint8 {
	base := uint8(40)
	if phase == rooftop || i == 1 {
		base = middleBerry[phase]
	}
	return base + pickupLift[pickupStep]
}

func near(at uint16) bool { return x+9 >= at && x <= at+9 }

// The outer tips are eight pixels either side of the middle one.
func touchesRow(at uint16) bool { return x+17 >= at && x <= at+17 }

const (
	firstBeetle  = 114
	lastBeetle   = 436
	beetleHeight = 14
)

var patrolTick uint8
var beetleX uint16
var beetleGone [2]bool

// The two beetles fly in opposite directions. Their paths are more
// than a screen apart, so only one can be visible or touch Bernadete.
func patrol(before uint8) {
	if animationTicks&1 == 0 {
		patrolTick++
		if patrolTick == 40 {
			patrolTick = 0
		}
	}
	offset := uint16(patrolTick)
	if offset > 20 {
		offset = 40 - offset
	}
	i := uint8(0)
	beetleX = firstBeetle + offset
	// At scroll 152 both patrols are offscreen, even with wings spread.
	if phase == rooftop {
		beetleX = 224 + offset
		if camera >= 248 {
			i = 1
			beetleX = 520 - offset
		}
	} else if camera >= 152 {
		i = 1
		beetleX = lastBeetle - offset
	}
	if beetleGone[i] {
		beetleX = 0
	} else if !invisible && near(beetleX) && height <= beetleHeight {
		if dropping && before >= beetleHeight && before > height {
			beetleGone[i] = true
			beetleX = 0
			height = beetleHeight
			dropping = false
			fall = 0
			rise = 9
			sms.PlayCue(BossHit)
		} else if height < beetleHeight {
			hurt()
		}
	}
}

func step() bool {
	// Sample directions alongside the buttons before processing a drop.
	// The full boss sprite list leaves little time before the next frame.
	one := sms.Button1Pressed()
	two := sms.Button2Pressed()
	left := sms.LeftPressed()
	right := sms.RightPressed()
	action := two && !heldAction
	if recovery > 0 {
		recovery--
		if recovery == recoveryTicks-recoilTicks && hearts == 0 {
			loseLife()
			return false
		}
		if recovery > recoveryTicks-recoilTicks {
			action = false
		}
	}
	before := height
	// An airborne press commits to the seated drop. It can't also
	// operate a hook, cloak or goal on the frame Bernadete lands.
	if action && height > floorHeight() {
		action = false
		if impact == 0 {
			dropping = true
			jumpArc = false
			rise = 0
			canDouble = false
		}
	}
	move(one, left, right)
	if dropping && height == floorHeight() {
		dropping = false
	}
	heldJump = one
	heldAction = two
	if fighting {
		if !boss(before) {
			draw()
		}
		return false
	}
	if tower {
		return climbStep(action)
	}
	if phase == rooftop {
		if height == 0 && roofGap() {
			plunge()
			return false
		}
		if x >= towerDoor && height == 0 {
			enterTower()
			return false
		}
	} else if uint8(x) >= waterStart && height == 0 {
		hearts = 0
		sms.PlayCue(PlayerHit)
		splash()
		loseLife()
		return false
	}
	patrol(before)
	if phase != rooftop && phase != vetRoad && height < 6 && (touchesRow(thornA[phase]) || touchesRow(thornB[phase])) {
		hurt()
	}
	advancePickups()
	for i := uint8(0); i < 3; i++ {
		if !berryGone[i] && near(berryX[i]) {
			top := berryHeight(i)
			// A 16-pixel player, an 8-pixel berry and four pixels of
			// reach keep even the highest fruit reachable at the crest.
			if height+28 >= top && height < top {
				berryGone[i] = true
				addPoints(1)
				chime()
			}
		}
	}
	// Let a jump across the water finish before taking over the walk.
	if approaching && x == entranceX && height == 0 && rise == 0 {
		startBoss()
		return false
	}
	if phase == sortingFloor && hasCloak && !invisible {
		if !sensor && x >= 544 {
			sensor = true
			status(hide)
			drawBeam()
		} else if action && sensor {
			invisible = true
			status(takeCat)
			drawBeam()
		} else if x >= 624 {
			// Recoil from the beam just like any other hazard.
			hurt()
		}
	}
	if phase == pharmacy {
		return gatherPills()
	}
	if action && phase == loadingDock && hasRope && x >= 592 && x < ledgeX {
		height = ledge[phase]
		x = ledgeX
		rise = 0
		fall = 0
		canDouble = false
		climbing()
		action = false
	}
	if phase == loadingDock && action && height == ledge[phase] && x >= ledgeX {
		return true
	}
	// The orchard exit opens on landing at the fork, without a button press.
	if (action || phase == fork && rise == 0) && x >= 654 && height == ledge[phase] {
		if phase == treetop && !fedHen {
			fedHen = true
			status(lower)
			message(henBorderRow, henBorderRow+2, fed, 0)
			waitDialogue(fed, hen)
			clearDialogue(henBorderRow, henBorderRow+2)
			latchButtons()
			return false
		}
		if phase == sortingFloor && (!firstCatSafe || !invisible) {
			return false
		}
		if phase == yard {
			freeDog()
		}
		if phase == treetop {
			lowerBasket()
		}
		return true
	}
	draw()
	return false
}

// Each attack must finish before the boss exposes a target. Hitting it
// consumes that opening. Letting the timer expire repeats the attack.
const (
	arenaCamera    = 432
	walkDistance   = 16
	entranceX      = arenaCamera + 112 - walkDistance
	prizeCenter    = 128
	prizeX         = arenaCamera + prizeCenter
	leftBranch     = arenaCamera + 40
	centerBranch   = arenaCamera + 88
	rightBranch    = arenaCamera + 160
	branchWidth    = 40
	arenaLeft      = arenaCamera + 16
	arenaRight     = arenaCamera + 240
	windTurns      = 3 * 2
	leafTop        = 140
	windCruise     = 104
	windRestHeight = 34
	stopSwitch     = 600
)

var waves, hits, opening, impact uint8

func attack() {
	attackX = arenaRight
	if phase == clinic {
		attackX = tickRight
	}
	leafX = 0
	windY = windCruise
	waves = 0
	keeperLeg = rushLeft
	stagger = 0
	legTick = 0
	keeperHeight = 0
}

// Pause attacks until a fresh press dismisses the exchange.
func challenge(name, warning, reply, instruction uint16, icon, left, top uint8) {
	sms.StartMusic(BossTheme)
	fighting = true
	hits = 0
	opening = 0
	attack()
	meet(icon, left, top)
	approaching = false
	status(name)
	conversation(warning, reply, 0)
	status(instruction)
	heldAction = true
	heldJump = sms.Button1Pressed()
}

func reward() {
	playArea()
	// Keep the arena in view and the player in control until pickup.
	exitTick = 0
	exitY = ground - targetHeight()
	if phase == yard {
		exitPose = keeperPose
		prize = springBoot
		prizeRight = springBoot
		status(takeBoots)
	} else if phase == treetop {
		exitPose = gust
		prize = ropeCoil
		prizeRight = ropeCoil + 1
		status(takeRope)
	} else if phase == clinic {
		exitPose = smallTick
		prize = collar
		prizeRight = collar + 1
		status(takeTag)
	} else {
		exitPose = machine
		prize = foldedCloak
		prizeRight = foldedCloak + 1
		status(takeCloak)
	}
}

// Defeated bosses leap toward the center, then fall through the floor.
// The prize stays on the hill and waits for Bernadete.
var exitTick, exitY, exitPose, prize, prizeRight uint8

func bossExit() bool {
	if exitY < 192 {
		exitTick++
		if attackX > prizeX {
			attackX = attackX - 4
		}
		if exitTick <= 24 {
			exitY = exitY - speed(25-exitTick)
		} else {
			exitY = exitY + speed(exitTick-24)
		}
		return false
	}
	if !near(prizeX) || height > 24 {
		return false
	}
	showPickup(prize)
	fighting = false
	height = landHeight(uint8(x))
	rise = 0
	fall = 0
	dropping = false
	if phase == yard {
		hasBoots = true
		hint = doubleJump
		follow()
		scene()
	} else {
		if phase == treetop {
			hasRope = true
			hint = feed
		} else if phase == clinic {
			hasCollar = true
		} else {
			hasCloak = true
			sensor = true
		}
		resumeMap()
	}
	return true
}

// Distance from the ground to the top of the vulnerable sprite.
func targetHeight() uint8 {
	// The keeper rises and sinks as he catches his breath.
	if phase == yard && opening&16 != 0 {
		return 17
	}
	if phase == treetop {
		return windRestHeight
	}
	return 16
}

func startBoss() {
	if phase == yard {
		challenge(keeper, keeperLine, dogReply, fightHint, keeperPose, arenaRight-arenaCamera-8, ground-16)
	} else if phase == treetop {
		challenge(wind, windLine, henReply, windHint, gust, arenaRight-arenaCamera-8, windCruise)
	} else if phase == clinic {
		challenge(tickName, tickLine, dotReply, tickHint, smallTick, tickRight-arenaCamera-8, ground-16)
	} else {
		challenge(sorter, sorterLine, catReply, sortHint, machine, stopSwitch-arenaCamera-8, ground-40)
	}
}

// At two pixels per frame the keeper crosses the yard in 112 frames.
// Each leg advances the jump arc once per four pixels of travel.
const (
	keeperSpeed = 2
	rushLeft    = 0
	doubleRight = 1
	rushCenter  = 2
	jumpLeft    = 3
	rushRight   = 4
	doubleLeft  = 5
	lastRush    = 6
)

var keeperLeg, legTick, keeperHeight, stagger uint8

func advanceKeeper() {
	// Give Bernadete time to land and jump clear after a successful hit.
	if stagger > 0 {
		stagger--
		return
	}
	if keeperLeg == doubleRight || keeperLeg == rushRight || keeperLeg == lastRush {
		attackX = attackX + keeperSpeed
	} else {
		attackX = attackX - keeperSpeed
	}
	// Preserve the jump path while checking contact on every frame.
	if attackX&3 == 0 {
		legTick++
		if keeperLeg == jumpLeft || keeperLeg == doubleRight || keeperLeg == doubleLeft {
			// Start the second jump partway down the first arc.
			if legTick <= 14 {
				keeperHeight = keeperHeight + speed(15-legTick)
			} else if keeperLeg == jumpLeft || legTick <= 20 {
				keeperHeight = keeperHeight - speed(legTick-14)
			} else if legTick <= 35 {
				keeperHeight = keeperHeight + speed(36-legTick)
			} else if legTick <= 55 {
				keeperHeight = keeperHeight - speed(legTick-35)
			}
		}
	}
	top := keeperHeight + landHeight(uint8(attackX))
	if x+12 >= attackX && x <= attackX+12 && height < top+14 && height+14 > top {
		hurt()
	}
	if legTick == 56 || (legTick == 28 && (keeperLeg == rushCenter || keeperLeg == jumpLeft)) {
		legTick = 0
		if keeperLeg == lastRush {
			opening = 150
		} else {
			keeperLeg++
		}
	}
}

// Each turn sends a pair of leaves ahead of the cloud at twice its
// speed. The last pair must clear the whole arena before the puff appears.
var leafX uint16
var windY uint8

func advanceWind() {
	if stagger > 0 {
		stagger--
		return
	}
	if leafX != 0 {
		if waves&1 != 0 {
			leafX = leafX + 4
		} else {
			leafX = leafX - 4
		}
		if leafX <= arenaLeft || leafX >= arenaRight {
			leafX = 0
			if waves == windTurns {
				opening = 150
				return
			}
		}
	}
	if waves < windTurns {
		if waves&1 == 0 {
			attackX = attackX - 2
		} else {
			attackX = attackX + 2
		}
		// Dip to throwing height near each edge, then climb over the hill.
		windY = windCruise
		if attackX < arenaLeft+32 {
			windY = windCruise + uint8(arenaLeft+32-attackX)
		} else if waves > 0 && attackX > arenaRight-32 {
			windY = windCruise + uint8(attackX-(arenaRight-32))
		}
		if attackX == arenaLeft || attackX == arenaRight {
			waves++
			leafX = attackX
		}
	} else if windY > ground-windRestHeight {
		windY--
	}
	if leafX != 0 && x+12 >= leafX && x <= leafX+12 && height < ground-leafTop {
		hurt()
	}
	top := ground - windY
	if x+12 >= attackX && x <= attackX+12 && height < top && height+16 > top-16 {
		hurt()
	}
}

// True when the reward has already drawn this frame.
func boss(before uint8) bool {
	if impact > 0 {
		impact--
		if impact == 0 {
			if hits == 3 {
				reward()
				return true
			}
			attack()
			// Keep the boss blinking while Bernadete lands from the bounce.
			if phase != sortingFloor {
				stagger = 26
			}
		}
		return false
	}
	if hits == 3 {
		return bossExit()
	}
	if opening > 0 {
		// Sweep the seat across the top edge so fast falls still hit.
		// Side contact, ordinary jumps and drops from below miss.
		top := targetHeight()
		if dropping && before >= top && height <= top && height < before && near(attackX) {
			height = top
			dropping = false
			canDouble = false
			fall = 0
			rise = 9 // Bounce up for half of the 18-frame impact.
			sms.PlayCue(BossHit)
			hits++
			opening = 0
			impact = 18
		} else {
			opening--
			if opening == 0 {
				attack()
			}
		}
		return false
	}

	if phase == yard {
		advanceKeeper()
		return false
	}
	if phase == treetop {
		advanceWind()
		return false
	}
	if phase == clinic {
		advanceTick()
		return false
	}
	attackX = attackX - 2
	if x+12 >= attackX && x <= attackX+12 && height < landHeight(uint8(attackX))+14 {
		hurt()
	}
	// Both crates must leave the belt before the switch opens.
	if attackX > arenaLeft {
		return false
	}
	waves++
	if waves < 2 {
		attackX = arenaRight
		return false
	}
	attackX = stopSwitch
	opening = 150
	return false
}
