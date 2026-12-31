//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Refitting lets the player spend an independent budget on the selected
// scouting encounter. A retry starts before the first purchase.
const (
	refitBudget = 11
	improveSign = 280
	scoutBack   = 285
	moveSign    = 290
	lockedSign  = 295
	maxSign     = 300
	branchSign  = 305
	cancelSign  = 310
	refitSign   = 315
)

var refit, improving bool
var gunMod, beatMod, choice uint8

// Upgrades are numbered in purchase order. Odd numbers are the first
// purchase of a branch. The next number adds a second pip to its badge.
var firstMod = [6]uint8{pierce, wideShell, deepChill, relay, searchlight, cadence}
var badge = [25]uint16{0, 338, 338, 339, 339, 340, 340, 341, 341, 342, 342, 343, 343, 344, 344, 345, 345, 346, 346, 347, 347, 348, 348, 349, 349}
var modName = [25]uint16{0, 320, 330, 340, 350, 360, 370, 380, 390, 400, 410, 420, 430, 440, 450, 460, 470, 480, 490, 500, 510, 520, 530, 540, 550}

func installed() uint8 {
	if focus == support {
		return beatMod
	}
	return gunMod
}

// Use the same prices when buying, previewing a sale and refunding
// both ranks of an upgraded tower.
func price(mod uint8) uint8 {
	if mod == pierce {
		return piercePrice
	}
	if mod&1 == 1 {
		return 1
	}
	return 2
}

func extraCost() uint8 {
	m := installed()
	if m == 0 {
		return 0
	}
	if m&1 == 1 {
		return price(m)
	}
	return price(m-1) + price(m)
}

func openBranch() {
	improving = true
	choice = installed()
	if choice == 0 {
		choice = firstMod[weapon]
		if focus == support {
			choice = cadence
		}
	} else if choice&1 == 1 {
		choice++
	}
}

func refusal() uint16 {
	have := installed()
	if have != 0 {
		if badge[have] != badge[choice] {
			return lockedSign
		}
		if have&1 == 0 {
			return maxSign
		}
	}
	if coins < price(choice) {
		return empty
	}
	return 0
}

func upgrade(k uint8) {
	if k == back {
		improving = false
	} else if k == left || k == right {
		// Toggle the branch within a block of four, keeping the
		// installed branch on its next rank and the other at rank one.
		first := firstMod[weapon]
		if focus == support {
			first = cadence
		}
		if choice < first+2 {
			choice = first + 2
		} else {
			choice = first
		}
		if installed() != 0 && badge[installed()] == badge[choice] {
			choice++
		}
	} else if k == accept && refusal() == 0 {
		coins = coins - price(choice)
		if focus == support {
			beatMod = choice
		} else {
			gunMod = choice
		}
		improving = false
	}
}

func drawBadge(col, id uint8) {
	if id == 0 {
		sms.RestoreMapTile(10, col, Pier)
		sms.RestoreMapTile(10, col+1, Pier)
		return
	}
	sms.SetBackgroundTile(10, col, badge[id])
	if id&1 == 0 {
		sms.SetBackgroundTile(10, col+1, 49)
	} else {
		sms.SetBackgroundTile(10, col+1, 0)
	}
}

func stamp(which, col uint8) {
	if which == tower {
		drawBadge(col, gunMod)
	} else if which == support {
		drawBadge(col, beatMod)
	} else {
		drawBadge(col, 0)
	}
}

func refitBoard() {
	blank()
	stamp(straight, 6)
	stamp(bend, 19)
	sms.SetBackgroundTile(20, 2, 0)
	if improving {
		sms.SetBackgroundTile(20, 2, badge[choice])
		prompt(modName[choice])
		sms.RestoreMapTile(20, 14, Pier)
		sms.SetBackgroundTile(20, 15, 1+uint16(price(choice)))
		label(20, 20, modName[choice]+5)
		label(22, 1, branchSign)
		label(22, 11, cancelSign)
		reason := refusal()
		if reason != 0 {
			clearCost()
			label(22, 21, reason)
		} else {
			label(22, 21, buySign) // Z BUY
		}
		return
	}
	label(22, 1, moveSign)
	if focus == send && !continuing && stage == 0 {
		label(22, 11, crabSign)
	} else {
		label(22, 11, improveSign)
	}
	if stage != 0 {
		label(22, 21, leaveFleetSign)
	} else {
		label(22, 21, scoutBack)
	}
}
