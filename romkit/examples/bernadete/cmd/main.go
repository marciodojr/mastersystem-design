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
	rafters       = 7
	sortingFloor  = 8
	endX          = 688
	ledgeX        = 640
	jumpRiseTicks = 16
	bootHoldTicks = 24 // About 0.4 seconds at 60 Hz.
)

var phase uint8
var x, camera uint16
var height, rise, fall, boostIn uint8
var facingLeft, walking, heldJump, heldAction, dropping bool
var hasBoots, hasRope, hasCloak, invisible bool
var lives uint8 = 3
var lifeItem bool
var hundreds, thousands uint8
var berryGone [3]bool

// Each nine-entry table runs from the garden to the sorting floor.
// The three strawberry positions along X are shared across phases.
// Thorn positions are horizontal distances from the start of the map.
// Middle berry and ledge heights are measured above the ground.
var middleBerry = [9]uint8{40, 32, 48, 72, 88, 64, 56, 84, 72}
var berryX = [3]uint16{96, 272, 448}
var thornA = [9]uint16{176, 148, 200, 168, 192, 164, 184, 212, 144}
var thornB = [9]uint16{356, 382, 336, 368, 344, 392, 352, 380, 328}
var ledge = [9]uint8{0, 0, 64, 64, 112, 112, 104, 104, 0}
var target = [9]uint8{bandages, key, cage, grain, treetopMarker, hen, dockCat, loftCat, loftCat}
var hints = [9]uint16{firstHint, secondHint, yardHint, farmHint, treeHint, henHint, dockHint, shelfHint, beamHint}
var goals = [9]uint16{firstGoal, secondGoal, dogGoal, grainGoal, forkGoal, henGoal, catGoal, searchGoal, finalGoal}
var hint uint16
var attackX uint16
var fighting, fedHen, firstCatSafe bool
var sensor bool

func main() {
	sms.FillScreen(16)
	sms.WaitVBlank()
	sms.StageTilemap(Garden)
	sms.UploadPalette(Daylight)
	sms.UploadSpritePalette(Friends)
	count := sms.TileCount(Art)
	for i := uint16(0); i < count; i++ {
		sms.UploadTile(i, Art, i)
	}
	playArea()
	panel(title, escape, arrival, bus)
	panel(birth, born, later, cradle)
	panel(grandpa, caged, help, grandpaPose)
	for {
		startPhase()
		for !step() {
		}
		award(5)
		celebrate()
		phase++
		if phase == farm || phase == loadingDock {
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
	if phase < farm {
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
	height = 0
	rise = 0
	fall = 0
	dropping = false
	facingLeft = false
	invisible = false
	sensor = false
	fighting = false
	attackX = 0
	hint = hints[phase]
	if phase == yard && hasBoots {
		hint = jumpHigh
	}
	if phase == treetop && hasRope {
		hint = feed
		if fedHen {
			hint = lower
		}
	}

	scene()
}

func award(points uint8) {
	// All awards are in hundreds. Keep both decimal digits across retries.
	hundreds = hundreds + points
	if hundreds >= 10 {
		hundreds = hundreds - 10
		thousands++
		lives++
		lifeItem = true
	}
	sms.WaitVBlank()
	score()
	sms.PlayCue(Pop)
	sms.StepAudio()
}

func celebrate() {
	done := goals[phase]
	if phase == yard {
		panel(done, home, uncle, dog)
	} else if phase == treetop {
		panel(done, warehouse, dock, hen)
	} else if phase == loadingDock {
		firstCatSafe = true
		panel(done, catTwo, shelfHint, dockCat)
	} else if phase == sortingFloor {
		sms.StartMusic(HomeTheme)
		panel(done, allSafe, win, loftCat)
		panel(ending, family, dogHen, 0)
		// Restart clears the mixer state but leaves the PSG registers live.
		sms.SetMusicAttenuation(15)
		musicFrame()
		sms.Restart()
	} else {
		panel(done, hints[phase+1], life, target[phase])
	}
}

func hurt() {
	lives--
	lifeItem = false
	if lives == 0 {
		sms.SetMusicAttenuation(15)
		panel(lost, life, controls, 0)
		sms.Restart()
	}
	if fighting {
		playArea()
	}
	panel(retry, safe, controls, 0)
	startPhase()
}

func floorHeight() uint8 {
	if x >= ledgeX && height >= ledge[phase] {
		return ledge[phase]
	}
	if (phase == fork || phase == treetop) && x >= 576 && x < ledgeX && height >= 48 {
		return 48
	}
	return 0
}

func follow() {
	if fighting {
		camera = arenaCamera
	} else if x < 112 {
		camera = 0
	} else if x > 576 {
		camera = 464
	} else {
		camera = x - 112
	}
}

func move(jump, left, right bool) {
	walking = false
	if left && x > 16 {
		x = x - 2
		facingLeft = true
		walking = true
	} else if right && x < endX {
		x = x + 2
		facingLeft = false
		walking = true
	}
	if fighting && x < chargeEnd {
		x = chargeEnd
	}
	if fighting && x > stopSwitch {
		x = stopSwitch
	}
	if sensor && !invisible && x < 544 {
		x = 544
	}
	if phase == sortingFloor && !invisible && x > 624 {
		x = 624
	}
	follow()

	// A tap always starts the same 40-pixel jump. Only a continuous
	// hold from takeoff can fire the boots, once per jump.
	support := floorHeight()
	if !jump {
		boostIn = 0
	} else if !heldJump && rise == 0 && height == support && height < 64 {
		rise = jumpRiseTicks
		if hasBoots {
			boostIn = bootHoldTicks - jumpRiseTicks
		}
		fall = 0
	}
	if rise > 0 {
		height = height + speed(rise)
		rise--
	} else if boostIn > 0 {
		// Hold at the crest until tick 24. The kick adds 44 pixels
		// from the ground or 32 from the branch to stay below the HUD.
		boostIn--
		if boostIn == 0 {
			rise = jumpRiseTicks
			if height > 40 {
				rise = 13
			}
			height = height + 4
		}
	} else if height > 0 && height != support {
		before := height
		if fall < 24 {
			fall++
		}
		dy := speed(fall)
		if height <= dy {
			height = 0
		} else {
			height = height - dy
		}
		if before >= support && height <= support {
			height = support
			fall = 0
		}
	}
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

func near(at uint16) bool { return x+9 >= at && x <= at+9 }

func step() bool {
	// Sample directions alongside the buttons before processing a drop.
	// The full boss sprite list leaves little time before the next frame.
	one := sms.Button1Pressed()
	two := sms.Button2Pressed()
	left := sms.LeftPressed()
	right := sms.RightPressed()
	action := two && !heldAction
	before := height
	// An airborne press commits to the seated drop. It can't also
	// operate a hook, cloak or goal on the frame Bernadete lands.
	if action && height > floorHeight() {
		action = false
		if impact == 0 {
			dropping = true
			rise = 0
			boostIn = 0
		}
	}
	move(one, left, right)
	if dropping && height == floorHeight() {
		dropping = false
	}
	heldJump = one
	heldAction = two
	if height < 7 && (near(thornA[phase]) || near(thornB[phase])) {
		hurt()
		return false
	}
	for i := uint8(0); i < 3; i++ {
		top := uint8(40)
		if i == 1 {
			top = middleBerry[phase]
		}
		if !berryGone[i] && near(berryX[i]) && height+22 >= top && height < top {
			berryGone[i] = true
			award(1)
		}
	}
	if boss(before) {
		return false
	}
	if phase == sortingFloor && hasCloak && !invisible {
		if !sensor && x >= 544 {
			sensor = true
			hint = hide
			scene()
			return false
		}
		if action && sensor {
			invisible = true
			hint = takeCat
			scene()
		}
		if x >= 624 && !invisible {
			panel(sensed, hide, beamHint, sensorLight)
			hurt()
			return false
		}
	}
	if action && (phase == loadingDock || phase == rafters) && hasRope && x >= 592 && x < ledgeX {
		height = ledge[phase]
		x = ledgeX
		rise = 0
		fall = 0
		boostIn = 0
		climbing()
	}
	if action && x >= 654 && height == ledge[phase] {
		if phase == treetop && !fedHen {
			fedHen = true
			panel(fed, lower, henHint, hen)
			hint = lower
			scene()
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
	arenaCamera = 432
	chargeEnd   = 464
	calmWind    = 552
	stopSwitch  = 600
)

var waves, hits, opening, impact uint8

func attack() {
	attackX = 672
	waves = 0
}

func challenge(name, advice, prompt, instruction uint16, icon uint8) {
	sms.StartMusic(BossTheme)
	panel(name, advice, prompt, icon)
	hint = instruction
	fighting = true
	dropping = false
	camera = arenaCamera
	hits = 0
	opening = 0
	impact = 0
	attack()
	scene()
}

func reward() {
	fighting = false
	follow()
	playArea()
	if phase == yard {
		hasBoots = true
		hint = jumpHigh
		panel(boots, tapJump, holdJump, 8)
	} else if phase == treetop {
		hasRope = true
		hint = feed
		panel(rope, feed, henHint, climbingPose)
	} else {
		hasCloak = true
		sensor = true
		hint = hide
		panel(cloak, hide, beamHint, cloakPose)
	}
	scene()
}

// Distance from the ground to the top of the vulnerable sprite.
func targetHeight() uint8 {
	if phase == treetop {
		return 34
	}
	return 16
}

// Return true when a panel or recovery has already redrawn the scene.
func boss(before uint8) bool {
	if !fighting {
		if x < 544 {
			return false
		}
		if phase == yard && !hasBoots {
			challenge(keeper, leap, counter, fightHint, keeperPose)
		} else if phase == treetop && !hasRope {
			challenge(wind, shelter, counter, windHint, gust)
		} else if phase == sortingFloor && !hasCloak {
			challenge(sorter, crates, switchHint, sortHint, machine)
		} else {
			return false
		}
		return true
	}
	if impact > 0 {
		impact--
		if impact == 0 {
			if hits == 3 {
				reward()
				return true
			}
			attack()
		}
		return false
	}
	if opening > 0 {
		// Sweep the seat across the top edge so fast falls still hit.
		// Side contact, ordinary jumps and drops from below miss.
		top := targetHeight()
		if dropping && before >= top && height <= top && height < before && near(attackX) {
			height = top
			dropping = false
			fall = 0
			rise = 9 // Bounce up for half of the 18-frame impact.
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

	attackX = attackX - 2
	if phase == treetop {
		// Only the leaves on the left protect Bernadete from the gust.
		if attackX > 544 {
			return false
		}
		if x > 506 {
			hurt()
			return true
		}
		attackX = calmWind
	} else {
		if x+12 >= attackX && x <= attackX+12 && height < 14 {
			hurt()
			return true
		}
		if phase == yard {
			if attackX > chargeEnd {
				return false
			}
		} else {
			// Both crates must leave the belt before the switch opens.
			if attackX > 448 {
				return false
			}
			waves++
			if waves < 2 {
				attackX = 672
				return false
			}
			attackX = stopSwitch
		}
	}
	opening = 150
	return false
}
