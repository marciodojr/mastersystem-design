//go:build smsrom

package main

import "github.com/marciodojr/mastersystem-design/romkit/sms"

// Each row of Market is a six-offer rotation. Item zero is an empty slot.
const (
	castNet   = 1
	oil       = 2
	flarePot  = 3
	mine      = 4
	horn      = 5
	fuse      = 6
	lens      = 7
	spring    = 8
	compass   = 9
	hook      = 10
	wire      = 11
	salt      = 12
	purse     = 13
	anchor    = 14
	shell     = 15
	medal     = 16
	chart     = 17
	lantern   = 18
	itemPrice = 2
)

var shopping, checking, onDrum bool
var item, rowStart uint8

// Offsets in the packed Pier signs table.
const (
	buySign        = 560
	netSign        = 565
	supplySign     = 655
	fittingSign    = 660
	charmSign      = 665
	changeTypeSign = 670
	exitShopSign   = 675
	takeSign       = 680
	replaceSign    = 685
	noTowerSign    = 690
	packFullSign   = 695
	gunSign        = 700
	drumSocketSign = 705
	swapSign       = 710
	nextWaveSign   = 715
	alreadySign    = 720
	packSign       = 725
	crabSign       = 730
	futureSign     = 735
	blankSign      = 740
	useSign        = 745
)

// A practice victory can lead into another scouting encounter. Snapshot
// the next budget before planning so a retry cannot duplicate rewards.
var continuing, oldGun, oldDrum bool
var bank, hearts, home, homeDrum, homeWeapon, homeMod, homeBeat uint8
var stockA, stockB, stockGun, stockDrum, stockCharm uint8
var returnTrial uint8

func resetPack() {
	shopping = false
	checking = false
	supplies[0] = 0
	supplies[1] = 0
	charm = 0
	gunKit = 0
	drumKit = 0
	oldGun = false
	oldDrum = false
	if continuing {
		coins = bank
		health = hearts
		tower = home
		support = homeDrum
		weapon = homeWeapon
		gunMod = homeMod
		beatMod = homeBeat
		oldGun = tower != noTower
		oldDrum = support != noTower
		supplies[0] = stockA
		supplies[1] = stockB
		gunKit = stockGun
		drumKit = stockDrum
		charm = stockCharm
	}
}

func following(group uint8) uint8 {
	// The Harbor Crab follows Conductor and precedes Skitter.
	if group == conductors {
		return 0
	}
	return group + 1
}

func sail() {
	continuing = true
	// Leave space in the two-digit counter for a full refund of
	// both towers plus the largest kill reward and interest.
	bank = coins + 2
	if bank > 75 {
		bank = 75
	}
	hearts = health
	home = tower
	homeDrum = support
	homeWeapon = weapon
	homeMod = gunMod
	homeBeat = beatMod
	stockA = supplies[0]
	stockB = supplies[1]
	stockGun = gunKit
	stockDrum = drumKit
	stockCharm = charm
	if stage != 0 {
		nextBattle()
		return
	}
	trial = following(trial)
	storm = trial == 0
	if !storm {
		returnTrial = trial
	}
	retry()
}

func refundValue(kind uint8) uint8 {
	value := cost[kind] + extraCost()
	if charm != medal && ((kind == drum && oldDrum) || (kind != drum && oldGun)) {
		value--
	}
	return value
}

func openPack() {
	shopping = true
	checking = false
	rowStart = castNet
	item = castNet
}

func lastItem() uint8 {
	if coast == 1 {
		return rowStart + 1
	}
	if coast == 2 {
		return rowStart + 3
	}
	return rowStart + 5
}

func nextItem() uint8 {
	if item == lastItem() {
		return rowStart
	}
	return item + 1
}

func switchKit() bool {
	if onDrum {
		return gunKit == item
	}
	return drumKit == item
}

func objection() uint16 {
	if item < lens {
		if supplies[0] != 0 && supplies[1] != 0 {
			return packFullSign
		}
	} else if item < purse {
		if (onDrum && support == noTower) || (!onDrum && tower == noTower) {
			return noTowerSign
		}
		if (onDrum && drumKit == item) || (!onDrum && gunKit == item) {
			return alreadySign
		}
		if switchKit() {
			return 0
		}
	} else if charm == item {
		return alreadySign
	}
	if coins < itemPrice {
		return empty
	}
	return 0
}

func take() {
	if objection() != 0 {
		return
	}
	if item >= lens && item < purse && switchKit() {
		temp := gunKit
		gunKit = drumKit
		drumKit = temp
	} else {
		coins = coins - itemPrice
		if item >= purse {
			charm = item
		} else if item >= lens {
			if onDrum {
				drumKit = item
			} else {
				gunKit = item
			}
		} else if supplies[0] == 0 {
			supplies[0] = item
		} else {
			supplies[1] = item
		}
	}
	checking = false
}

func shopPack(k uint8) {
	if checking {
		if k == back {
			checking = false
		} else if k == accept {
			take()
		} else if (k == left || k == right) && item >= lens && item < purse {
			onDrum = !onDrum
		}
		return
	}
	if k == back {
		shopping = false
	} else if k == accept {
		checking = true
		onDrum = false
	} else if k == right {
		item = nextItem()
	} else if k == left {
		if item == rowStart {
			item = lastItem()
		} else {
			item--
		}
	} else if k == effects || k == wave {
		if k == effects {
			if rowStart == purse {
				rowStart = castNet
			} else {
				rowStart = rowStart + 6
			}
		} else if rowStart == castNet {
			rowStart = purse
		} else {
			rowStart = rowStart - 6
		}
		item = rowStart
	}
}

func itemTitle(id uint8) uint16 {
	n := uint16(id - 1)
	return netSign + n + n + n + n + n
}

func icon(column, id uint8) {
	tile := uint16(0)
	if id != 0 {
		tile = 349 + uint16(id)
	}
	sms.SetBackgroundTile(21, column, tile)
}

func inventory() {
	blank()
	icon(2, supplies[0])
	icon(5, supplies[1])
	icon(9, gunKit)
	icon(12, drumKit)
	icon(15, charm)
	if !refit || (!shopping && supplies[0] == 0 && supplies[1] == 0 && gunKit == 0 && drumKit == 0 && charm == 0) {
		sms.SetBackgroundTile(21, 1, 0)
		sms.SetBackgroundTile(21, 4, 0)
		sms.SetBackgroundTile(21, 8, 0)
		sms.SetBackgroundTile(21, 11, 0)
		sms.SetBackgroundTile(21, 14, 0)
		return
	}
	sms.SetBackgroundTile(21, 1, 36)  // Z
	sms.SetBackgroundTile(21, 4, 34)  // X
	sms.SetBackgroundTile(21, 8, 17)  // G
	sms.SetBackgroundTile(21, 11, 14) // D
	sms.SetBackgroundTile(21, 14, 13) // C
}

func drawPack() {
	inventory()
	blank()
	sms.SetBackgroundTile(20, 2, 349+uint16(item))
	sms.RestoreMapTile(20, 14, Pier)
	sms.SetBackgroundTile(20, 15, 1+itemPrice)
	sms.SetBackgroundTile(20, 16, 0)
	prompt(itemTitle(item))
	if !checking {
		label(20, 20, itemTitle(nextItem()))
		if charm == chart {
			n := following(trial)
			// Leave a space between full-width names such as CRAB AND 4
			// and 4 SKITTERS so the two counts cannot run together.
			label(22, 1, futureSign) // NEXT TWO
			if stage != 0 {
				label(22, 10, waveTitle(stage+1))
			} else {
				label(22, 10, briefing[n])
			}
			sms.SetBackgroundTile(22, 20, 0)
			if stage != 0 {
				label(22, 21, waveTitle(stage+2))
			} else {
				label(22, 21, briefing[following(n)])
			}
		} else {
			category := uint16(supplySign)
			if rowStart == lens {
				category = fittingSign
			} else if rowStart == purse {
				category = charmSign
			}
			label(22, 1, category)
			label(22, 11, changeTypeSign) // UD TYPE
			label(22, 21, exitShopSign)   // X LEAVE
		}
		return
	}
	action := uint16(takeSign) // TAKE
	target := uint16(supplySign)
	if item >= purse {
		target = charmSign
		if charm != 0 {
			action = replaceSign
		}
	} else if item >= lens {
		target = gunSign
		if onDrum {
			target = drumSocketSign
		}
		if switchKit() {
			action = swapSign
			clearCost()
		} else if (onDrum && drumKit != 0) || (!onDrum && gunKit != 0) {
			action = replaceSign
		}
	}
	reason := objection()
	if reason != 0 {
		action = reason
		clearCost()
	}
	label(20, 20, action)
	label(22, 1, target)
	label(22, 11, cancelSign)
	if item >= lens && item < purse {
		label(22, 21, chooseSign)
	} else if reason == 0 {
		label(22, 21, buySign)
	} else {
		label(22, 21, exitShopSign)
	}
}
