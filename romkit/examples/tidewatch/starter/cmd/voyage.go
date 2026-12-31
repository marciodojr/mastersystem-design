//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Waves 1–4 introduce one threat at a time. The second line of a
// mixed wave arrives without a shopping stop. This keeps the reserved
// hatchling slot free even when two full groups share the same wave.
// Entry zero is practice. Chart can look two entries past wave 30.
var firstGroup = [33]uint8{
	0,
	openingGroup, barnacles, shellbacks, brood, runners, barnacles, shellbacks, brood, shellbacks, 0,
	rays, inklings, menders, couriers, rays, couriers, menders, barnacles, rays, inklings,
	jammers, burrowers, leeches, conductors, jammers, leeches, conductors, burrowers, jammers, jammers,
	runners, barnacles,
}

var secondGroup = [31]uint8{
	0,
	0, 0, 0, 0, barnacles, brood, runners, barnacles, barnacles, 0,
	0, 0, 0, 0, inklings, runners, barnacles, rays, inklings, 0,
	0, 0, 0, 0, barnacles, burrowers, runners, leeches, rays, rays,
}

func waveTitle(n uint8) uint16 {
	if n == 10 {
		return crabTitle
	}
	if n == 20 {
		return queenTitle
	}
	if n == 30 {
		return eelTitle
	}
	return briefing[firstGroup[n]]
}

// Both locks start two cells farther east than the Pier. The vertical
// section consumes those sixteen steps before the routes join. Store the
// upper approach and reflect it about row 14 for the lower entrance.
func waterways(turn uint8) {
	x := uint8(32)
	y := uint8(96)
	for d := uint8(0); d < finish; d++ {
		pathX[d] = x
		pathY[d] = y
		if x == 200 {
			y--
		} else if x == turn && y < 112 {
			y++
		} else {
			x++
		}
	}
}

func laneY(i, d uint8) uint8 {
	y := pathY[d]
	if y < 112 && d < 112 && (lower || (coast == 2 && i&1 != 0)) {
		return 224 - y
	}
	return y
}

// Only a change of shore replaces the background and the two boss
// sprite patterns. All three rooms reuse the same two pad coordinates.
func landAt(place uint8) {
	coast = place
	blank()
	sms.SetSpriteCount(0)
	var art uint16
	if coast == 2 {
		sms.StageTilemap(Locks)
		waterways(96)
		art = 376
	} else if coast == 3 {
		sms.StageTilemap(Steps)
		waterways(128)
		art = 378
	} else {
		sms.StageTilemap(Pier)
		readRoute()
		art = 44
	}
	sms.UploadTile(44, Patterns, art)
	sms.UploadTile(45, Patterns, art+1)
	// The Pier has no Rays or Inklings. Borrow their sprite slots for
	// the raised claws, leaving the chilled escort poses untouched.
	if coast == 1 {
		sms.UploadTile(58, Patterns, 380)
		sms.UploadTile(59, Patterns, 381)
	} else {
		sms.UploadTile(58, Patterns, 58)
		sms.UploadTile(59, Patterns, 59)
	}
	shownCoins = 255
	shownHealth = 255
	blank()
	sms.ShowDisplay()
}

func leaveFleet() {
	stage = 0
	trial = 0
	refit = false
	continuing = false
	rescued = false
	admiral = false
	lower = false
	storm = false
	mist = false
	landAt(0)
	retry()
}

func newFleet() {
	continuing = false
	rescued = false
	fleetHint = false
	refit = true
	mist = false
	stage = 1
	round = 1
	landAt(1)
	brief()
}

func brief() {
	trial = firstGroup[stage]
	reserve = secondGroup[stage]
	storm = stage == 10
	admiral = round == 10
	lower = coast == 3 && round&1 == 0
	retry()
	heading := uint16(pierTitle)
	if coast == 2 {
		heading = locksTitle
	}
	if coast == 3 {
		heading = stepsTitle
	}
	label(1, 0, heading)
	blank()
	coordinateAt(1, 7, round)
	// One lamp for every shore already saved.
	for n := uint8(1); n < coast; n++ {
		sms.SetBackgroundTile(1, 28+n, 49)
	}
	if coast == 3 {
		top := uint16(372)
		bottom := uint16(373)
		if lower {
			top = 373
			bottom = 372
		}
		sms.SetBackgroundTile(12, 3, top)
		sms.SetBackgroundTile(16, 3, bottom)
	}
	warning := uint16(blankSign)
	if admiral {
		if coast == 1 {
			sms.StartEffect(Claw)
			warning = flankSign
		} else if coast == 2 {
			sms.StartEffect(Ink)
			warning = revealSign
			// The Ink Queen floods the lower lock just before the hidden escort.
			blank()
			for x := uint8(4); x <= 12; x++ {
				sms.SetBackgroundTile(16, x, 375)
			}
		} else {
			sms.StartEffect(Shock)
			warning = jamSign
		}
		blank()
		sms.SetBackgroundTile(9, 8, 371)
		sms.SetBackgroundTile(9, 21, 371)
	} else if reserve != 0 {
		warning = thenSign
	}
	label(19, 1, warning)
	if reserve == 0 {
		label(19, 12, blankSign)
	} else {
		label(19, 12, briefing[reserve])
	}
}

func nextBattle() {
	stage++
	round++
	if round == 11 {
		continuing = false
		round = 1
		landAt(coast + 1)
	}
	brief()
}

// Start another group with the same purse, health and spent supplies.
// A held Net and the first-shot pull belong to the whole wave.
func reinforcement() {
	trial = reserve
	reserve = 0
	admiral = false
	spawned = 0
	split = false
	linked = false
	clock = 0
	linger = 0
	silence = 0
	for i := uint8(0); i < limit; i++ {
		distance[i] = 0
		cold[i] = 0
		markedTarget[i] = false
	}
	count = groups[trial]
	remaining = count
	spawn()
	label(1, 18, briefing[trial])
	label(19, 1, blankSign)
	label(19, 12, blankSign)
	blank()
}

// The last room is a postcard. No enemies or HUD sprites remain.
func homecoming() {
	rescued = true
	blank()
	sms.SetSpriteCount(0)
	sms.StageTilemap(Harbor)
	blank()
	sms.ShowDisplay()
}
