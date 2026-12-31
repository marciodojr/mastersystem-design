//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Refitting lets the player spend an independent budget on the selected
// scouting encounter. A retry starts before the first purchase.
const (
	refitBudget = 11
	improveSign = 560
	scoutBack   = 570
	moveSign    = 580
	lockedSign  = 590
	maxSign     = 600
	branchSign  = 610
	cancelSign  = 620
	refitSign   = 630
)

var refit, improving bool
var gunMod, beatMod, choice uint8

// Upgrades are numbered in purchase order. Odd numbers are the first
// purchase of a branch. The next number adds a second pip to its badge.
var firstMod = [6]uint8{pierce, wideShell, deepChill, relay, searchlight, cadence}
var badge = [25]uint16{0, 338, 338, 339, 339, 340, 340, 341, 341, 342, 342, 343, 343, 344, 344, 345, 345, 346, 346, 347, 347, 348, 348, 349, 349}
var modName = [25]uint16{0, 640, 660, 680, 700, 720, 740, 760, 780, 800, 820, 840, 860, 880, 900, 920, 940, 960, 980, 1000, 1020, 1040, 1060, 1080, 1100}

func installed() uint8 {
	if focus == support {
		return beatMod
	}
	return gunMod
}

func extraCost() uint8 {
	m := installed()
	if m == 0 {
		return 0
	}
	if m&1 == 1 {
		return 1
	}
	return 3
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

func price() uint8 {
	if installed() == 0 {
		return 1
	}
	return 2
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
	if coins < price() {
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
		coins = coins - price()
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
	sms.WaitVBlank()
	stamp(straight, 6)
	stamp(bend, 19)
	sms.SetBackgroundTile(20, 2, 0)
	if improving {
		sms.SetBackgroundTile(20, 2, badge[choice])
		prompt(modName[choice])
		sms.RestoreMapTile(20, 14, Pier)
		sms.SetBackgroundTile(20, 15, 1+uint16(price()))
		label(20, 20, modName[choice]+10)
		label(22, 1, branchSign)
		label(22, 11, cancelSign)
		reason := refusal()
		if reason != 0 {
			clearCost()
			label(22, 21, reason)
		} else {
			label(22, 21, 1120) // Z BUY
		}
		return
	}
	label(22, 1, moveSign)
	label(22, 11, improveSign)
	label(22, 21, scoutBack)
}
